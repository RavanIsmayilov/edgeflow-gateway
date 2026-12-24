package gateway

import (
	"bufio"
	"context"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const policies = `
retry_policies:
  - {id: standard, max_attempts: 2, initial_delay: 1ms, retry_statuses: [503], retry_transport_errors: true, body_buffer_limit: 16}
circuit_breakers:
  - {id: default, minimum_request_volume: 2, failure_threshold: 0.5, observation_window: 30s, open_duration: 30s}
`

// newGateway starts the public handler for a config made of the given sections.
func newGateway(t *testing.T, sections string) (*Gateway, *httptest.Server) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "edgeflow.yaml")
	writeConfig(t, path, sections)
	g, err := New(path, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(g.publicHandler())
	t.Cleanup(func() {
		srv.Close()
		g.snapshot().health.Stop()
	})
	return g, srv
}

func writeConfig(t *testing.T, path, sections string) {
	t.Helper()
	body := "environment: development\npublic: {address: \"127.0.0.1:0\"}\n" + policies + sections
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func onePool(url string) string {
	return fmt.Sprintf(`
backend_pools:
  - {id: app, targets: [{id: a, url: %q, enabled: true}]}
routes:
  - {id: api, enabled: true, path_prefix: /, backend_pool: app, retry_policy: standard, websocket: true}
`, url)
}

func backend(t *testing.T, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(body)
}

func TestRetryHidesTheFailedResponse(t *testing.T) {
	var calls atomic.Int32
	up := backend(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, "ok")
	})
	_, srv := newGateway(t, onePool(up.URL))
	if status, body := get(t, srv.URL); status != 200 || body != "ok" {
		t.Fatalf("got %d %q, want 200 \"ok\"", status, body)
	}
}

func TestLastFailedResponseIsReturned(t *testing.T) {
	up := backend(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "busy", http.StatusServiceUnavailable)
	})
	_, srv := newGateway(t, onePool(up.URL))
	if status, body := get(t, srv.URL); status != 503 || body != "busy\n" {
		t.Fatalf("got %d %q, want 503 \"busy\"", status, body)
	}
}

func TestBodyLargerThanTheRetryBufferIsNotCut(t *testing.T) {
	up := backend(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(w, r.Body)
	})
	_, srv := newGateway(t, onePool(up.URL))
	want := strings.Repeat("x", 100)
	resp, err := http.Post(srv.URL, "text/plain", strings.NewReader(want))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if got, _ := io.ReadAll(resp.Body); string(got) != want {
		t.Fatalf("backend received %d bytes, want %d", len(got), len(want))
	}
}

func TestReloadReachesLiveTraffic(t *testing.T) {
	blue := backend(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "blue") })
	green := backend(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "green") })
	g, srv := newGateway(t, onePool(blue.URL))
	if _, body := get(t, srv.URL); body != "blue" {
		t.Fatalf("got %q before the reload", body)
	}
	writeConfig(t, g.path, onePool(green.URL))
	if err := g.Reload(); err != nil {
		t.Fatal(err)
	}
	if _, body := get(t, srv.URL); body != "green" {
		t.Fatalf("got %q after the reload, want green", body)
	}
}

func TestInvalidReloadKeepsTheOldConfig(t *testing.T) {
	up := backend(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ok") })
	g, srv := newGateway(t, onePool(up.URL))
	writeConfig(t, g.path, "unknown_section: true\n")
	if err := g.Reload(); err == nil {
		t.Fatal("an invalid config was accepted")
	}
	if status, _ := get(t, srv.URL); status != 200 {
		t.Fatalf("got %d after a rejected reload", status)
	}
}

func TestRoutesSharingAPolicyHaveSeparateCircuits(t *testing.T) {
	up := backend(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/bad") {
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	_, srv := newGateway(t, fmt.Sprintf(`
backend_pools:
  - {id: app, targets: [{id: a, url: %q, enabled: true}]}
routes:
  - {id: bad, enabled: true, path_prefix: /bad, backend_pool: app, circuit_breaker_policy: default}
  - {id: good, enabled: true, path_prefix: /good, backend_pool: app, circuit_breaker_policy: default}
`, up.URL))
	for range 2 {
		get(t, srv.URL+"/bad")
	}
	if status, _ := get(t, srv.URL+"/bad"); status != 503 {
		t.Fatalf("bad route: got %d, want 503 from the open circuit", status)
	}
	if status, _ := get(t, srv.URL+"/good"); status != 200 {
		t.Fatalf("good route: got %d, want 200", status)
	}
}

func TestDrainedTargetGetsNoTraffic(t *testing.T) {
	a := backend(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "a") })
	b := backend(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "b") })
	g, srv := newGateway(t, fmt.Sprintf(`
backend_pools:
  - {id: app, targets: [{id: a, url: %q, enabled: true}, {id: b, url: %q, enabled: true}]}
routes:
  - {id: api, enabled: true, path_prefix: /, backend_pool: app}
`, a.URL, b.URL))
	rec := httptest.NewRecorder()
	g.adminHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/drain/app/a", nil))
	if rec.Code != 200 {
		t.Fatalf("drain returned %d", rec.Code)
	}
	for range 4 {
		if _, body := get(t, srv.URL); body != "b" {
			t.Fatalf("the drained target answered: %q", body)
		}
	}
}

func TestUpstreamConnectionsAreReused(t *testing.T) {
	var conns atomic.Int32
	up := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	up.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			conns.Add(1)
		}
	}
	up.Start()
	t.Cleanup(up.Close)
	_, srv := newGateway(t, onePool(up.URL))
	for range 10 {
		get(t, srv.URL)
	}
	if n := conns.Load(); n != 1 {
		t.Fatalf("10 requests opened %d upstream connections, want 1", n)
	}
}

func TestForwardedHostIsTheClientHost(t *testing.T) {
	up := backend(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, r.Header.Get("X-Forwarded-Host"))
	})
	_, srv := newGateway(t, onePool(up.URL))
	if _, body := get(t, srv.URL); "http://"+body != srv.URL {
		t.Fatalf("X-Forwarded-Host = %q, want the host of %s", body, srv.URL)
	}
}

func TestUpstreamTLSUsesTheConfiguredCA(t *testing.T) {
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ok") }))
	t.Cleanup(up.Close)
	ca := filepath.Join(t.TempDir(), "ca.crt")
	block := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: up.Certificate().Raw})
	if err := os.WriteFile(ca, block, 0o600); err != nil {
		t.Fatal(err)
	}
	route := "\nroutes:\n  - {id: api, enabled: true, path_prefix: /, backend_pool: app}\n"
	pool := "\nbackend_pools:\n  - {id: app, %s targets: [{id: a, url: %q, enabled: true}]}"

	_, untrusted := newGateway(t, fmt.Sprintf(pool, "", up.URL)+route)
	if status, _ := get(t, untrusted.URL); status != http.StatusBadGateway {
		t.Fatalf("unknown CA: got %d, want 502", status)
	}
	_, trusted := newGateway(t, fmt.Sprintf(pool, fmt.Sprintf("tls: {custom_ca_file: %q},", ca), up.URL)+route)
	if status, _ := get(t, trusted.URL); status != 200 {
		t.Fatalf("configured CA: got %d, want 200", status)
	}
}

func TestWebSocketUpgradePassesThrough(t *testing.T) {
	up := backend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") != "websocket" {
			http.Error(w, "no upgrade", http.StatusBadRequest)
			return
		}
		conn, buf, err := http.NewResponseController(w).Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		fmt.Fprint(conn, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n")
		line, _ := buf.ReadString('\n')
		fmt.Fprint(conn, "echo "+line)
	})
	_, srv := newGateway(t, onePool(up.URL))
	conn, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	fmt.Fprint(conn, "GET / HTTP/1.1\r\nHost: x\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n")
	r := bufio.NewReader(conn)
	resp, err := http.ReadResponse(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("got %d, want 101", resp.StatusCode)
	}
	fmt.Fprint(conn, "hi\n")
	if line, _ := r.ReadString('\n'); line != "echo hi\n" {
		t.Fatalf("got %q through the tunnel", line)
	}
}

func TestShutdownWaitsForOpenRequests(t *testing.T) {
	started := make(chan struct{})
	up := backend(t, func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(300 * time.Millisecond)
		fmt.Fprint(w, "done")
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	path := filepath.Join(t.TempDir(), "edgeflow.yaml")
	body := fmt.Sprintf("environment: development\npublic: {address: %q}\n", addr) + policies + onePool(up.URL)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	g, err := New(path, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() { _ = g.Run(ctx); close(stopped) }()
	for range 50 {
		if c, err := net.Dial("tcp", addr); err == nil {
			c.Close()
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	result := make(chan string, 1)
	go func() {
		resp, err := http.Get("http://" + addr)
		if err != nil {
			result <- err.Error()
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		result <- string(b)
	}()
	<-started
	stop()
	<-stopped
	select {
	case got := <-result:
		if got != "done" {
			t.Fatalf("the open request got %q", got)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Run returned while a request was still open")
	}
}

func TestProbesNeedNoTokenButTheRestDoes(t *testing.T) {
	up := backend(t, func(w http.ResponseWriter, r *http.Request) {})
	g, _ := newGateway(t, "admin: {enabled: true, address: \"127.0.0.1:0\", token_hash: abc}\n"+onePool(up.URL))
	for path, want := range map[string]int{"/health": 200, "/ready": 200, "/routes": 401, "/metrics": 401} {
		rec := httptest.NewRecorder()
		g.adminHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("GET %s = %d, want %d", path, rec.Code, want)
		}
	}
}
