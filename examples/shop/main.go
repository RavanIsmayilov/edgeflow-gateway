package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type service struct {
	name    string
	ports   []int
	latency time.Duration
	load    int
	paths   []string
}

var services = []service{
	{name: "catalog", ports: []int{7101, 7102, 7103}, latency: 18 * time.Millisecond, load: 52, paths: []string{"/catalog/lamps", "/catalog/desks", "/catalog/rugs"}},
	{name: "search", ports: []int{7201, 7202}, latency: 40 * time.Millisecond, load: 31, paths: []string{"/search"}},
	{name: "orders", ports: []int{7301, 7302}, latency: 28 * time.Millisecond, load: 21, paths: []string{"/orders", "/orders/5512"}},
	{name: "accounts", ports: []int{7401, 7402}, latency: 12 * time.Millisecond, load: 13, paths: []string{"/accounts/me"}},
	{name: "payments", ports: []int{7501, 7502}, latency: 90 * time.Millisecond, load: 7, paths: []string{"/payments/8841"}},
}

const (
	gateway     = "http://127.0.0.1:8080"
	brokenPort  = 7502
	brokenAfter = 20 * time.Second
	brokenFor   = 40 * time.Second
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup
	for _, s := range services {
		for _, port := range s.ports {
			wg.Go(func() { runServer(ctx, s, port) })
		}
		wg.Go(func() { sendTraffic(ctx, s) })
	}
	log.Printf("shop is running, traffic goes to %s", gateway)
	wg.Wait()
}

func runServer(ctx context.Context, s service, port int) {
	for ctx.Err() == nil {
		up, cancel := context.WithCancel(ctx)
		if port == brokenPort {
			up, cancel = context.WithTimeout(ctx, brokenAfter)
		}
		serve(up, s, port)
		cancel()
		pause(ctx, brokenFor)
	}
}

func serve(ctx context.Context, s service, port int) {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", port),
		ReadHeaderTimeout: time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/health" {
				time.Sleep(s.latency/2 + rand.N(s.latency))
			}
			fmt.Fprintf(w, "%s on port %d\n", s.name, port)
		}),
	}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Printf("%s: %v", s.name, err)
	}
}

func sendTraffic(ctx context.Context, s service) {
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 64}}
	for pause(ctx, time.Second/time.Duration(s.load)) {
		go visit(ctx, client, gateway+s.paths[rand.IntN(len(s.paths))])
	}
}

func visit(ctx context.Context, client *http.Client, url string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return
	}
	if resp, err := client.Do(req); err == nil {
		_ = resp.Body.Close()
	}
}

func pause(ctx context.Context, d time.Duration) bool {
	select {
	case <-time.After(d):
		return true
	case <-ctx.Done():
		return false
	}
}
