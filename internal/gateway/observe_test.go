package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"edgeflow-gateway/internal/traffic"
)

func adminGet[T any](t *testing.T, g *Gateway, path string) T {
	t.Helper()
	rec := httptest.NewRecorder()
	g.adminHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != 200 {
		t.Fatalf("GET %s = %d %s", path, rec.Code, rec.Body)
	}
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func eventKinds(t *testing.T, g *Gateway) []traffic.EventKind {
	t.Helper()
	var out []traffic.EventKind
	for _, e := range adminGet[[]traffic.Event](t, g, "/events") {
		out = append(out, e.Kind)
	}
	return out
}

func TestTraceShowsTheRetry(t *testing.T) {
	up := backend(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ok") })
	g, srv := newGateway(t, fmt.Sprintf(`
backend_pools:
  - {id: app, targets: [{id: dead, url: "http://127.0.0.1:1", enabled: true}, {id: live, url: %q, enabled: true}]}
routes:
  - {id: api, enabled: true, path_prefix: /, backend_pool: app, retry_policy: standard}
`, up.URL))
	if status, _ := get(t, srv.URL+"/orders?token=secret"); status != 200 {
		t.Fatalf("got %d", status)
	}
	list := adminGet[[]traffic.Request](t, g, "/requests")
	if len(list) != 1 || list[0].Path != "/orders" || list[0].Target != "live" || list[0].Attempts != 2 {
		t.Fatalf("got %+v", list)
	}
	one := adminGet[traffic.Request](t, g, fmt.Sprintf("/requests/%d", list[0].ID))
	var got []string
	for _, s := range one.Steps {
		got = append(got, fmt.Sprintf("%s %s %s", s.Stage, s.Outcome, s.Detail))
	}
	want := []string{"auth passed public", "attempt failed connection_refused", "retry_wait passed ", "attempt passed "}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestTrafficSurvivesAReload(t *testing.T) {
	up := backend(t, func(w http.ResponseWriter, r *http.Request) {})
	g, srv := newGateway(t, onePool(up.URL))
	get(t, srv.URL)
	if err := g.Reload(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond)
	view := adminGet[trafficView](t, g, "/traffic?window=60")
	if view.RequestsPerSecond == 0 || len(view.Routes) != 1 || view.Routes[0].Targets[0].RequestsPerSecond == 0 {
		t.Fatalf("traffic was lost: %+v", view)
	}
	if view.TargetsHealthy != 1 || view.TargetsTotal != 1 {
		t.Fatalf("got %d of %d healthy targets", view.TargetsHealthy, view.TargetsTotal)
	}
	if kinds := eventKinds(t, g); !slices.Equal(kinds, []traffic.EventKind{traffic.ReloadSucceeded}) {
		t.Fatalf("got events %v", kinds)
	}
}

func TestEventsShowCircuitsLimitsAndDraining(t *testing.T) {
	up := backend(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusInternalServerError) })
	g, srv := newGateway(t, fmt.Sprintf(`
backend_pools:
  - {id: app, targets: [{id: a, url: %q, enabled: true}]}
rate_limits:
  - {id: strict, scope: global, requests_per_second: 0.01, burst: 1}
routes:
  - {id: bad, enabled: true, path_prefix: /bad, backend_pool: app, circuit_breaker_policy: default}
  - {id: few, enabled: true, path_prefix: /few, backend_pool: app, rate_limit_policy: strict}
`, up.URL))
	for range 2 {
		get(t, srv.URL+"/bad")
		get(t, srv.URL+"/few")
	}
	for range 2 {
		g.adminHandler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/drain/app/a", nil))
	}
	want := []traffic.EventKind{traffic.TargetDrained, traffic.LimitReached, traffic.CircuitOpened}
	if kinds := eventKinds(t, g); !slices.Equal(kinds, want) {
		t.Fatalf("got %v, want %v", kinds, want)
	}
	circuits := adminGet[[]circuitView](t, g, "/circuits")
	if len(circuits) != 1 || circuits[0].Route != "bad" || circuits[0].RetryInMS == 0 {
		t.Fatalf("got %+v", circuits)
	}
	if limits := adminGet[policiesView](t, g, "/policies").RateLimits; len(limits) != 1 || limits[0].TrackedIdentities != 1 {
		t.Fatalf("got %+v", limits)
	}
}

func TestFailedHealthCheckIsReportedOnce(t *testing.T) {
	g, _ := newGateway(t, `
backend_pools:
  - {id: app, targets: [{id: a, url: "http://127.0.0.1:1", enabled: true}], health_check: {enabled: true, path: /health, interval: 50ms, timeout: 40ms, consecutive_failures: 1}}
routes:
  - {id: api, enabled: true, path_prefix: /, backend_pool: app}
`)
	time.Sleep(200 * time.Millisecond)
	if kinds := eventKinds(t, g); !slices.Equal(kinds, []traffic.EventKind{traffic.TargetDown}) {
		t.Fatalf("got %v, want one target_down", kinds)
	}
}

func TestWrongNumbersAreRefused(t *testing.T) {
	up := backend(t, func(w http.ResponseWriter, r *http.Request) {})
	g, _ := newGateway(t, onePool(up.URL))
	for _, path := range []string{"/traffic?window=0", "/traffic?window=901", "/traffic/series?step=1", "/requests?limit=x", "/events?limit=500"} {
		rec := httptest.NewRecorder()
		g.adminHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s = %d, want 400", path, rec.Code)
		}
	}
}
