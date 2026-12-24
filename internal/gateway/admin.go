package gateway

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (g *Gateway) adminHandler() http.Handler {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return g.adminAuth(next)
	})
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true})
	})
	r.Get("/ready", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ready": true, "version": g.version.Load()})
	})
	r.Get("/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, g.Status())
	})
	r.Get("/config/version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"version": g.version.Load()})
	})
	r.Get("/routes", func(w http.ResponseWriter, r *http.Request) {
		s := g.snapshot()
		out := make([]map[string]any, 0, len(s.compiled.Routes))
		for _, route := range s.compiled.Routes {
			out = append(out, map[string]any{
				"id":                     route.ID,
				"enabled":                route.Enabled,
				"hosts":                  route.Hosts,
				"exact_path":             route.ExactPath,
				"path_prefix":            route.PathPrefix,
				"methods":                route.Methods,
				"priority":               route.Priority,
				"backend_pool":           route.BackendPool,
				"auth_policy":            route.AuthPolicy,
				"rate_limit_policy":      route.RateLimitPolicy,
				"retry_policy":           route.RetryPolicy,
				"circuit_breaker_policy": route.CircuitBreakerPolicy,
			})
		}
		writeJSON(w, out)
	})
	r.Get("/pools", func(w http.ResponseWriter, r *http.Request) {
		s := g.snapshot()
		out := map[string]any{}
		for id, p := range s.pools {
			out[id] = p.Snapshot()
		}
		writeJSON(w, out)
	})
	r.Get("/targets", func(w http.ResponseWriter, r *http.Request) {
		s := g.snapshot()
		out := []map[string]any{}
		for poolID, p := range s.pools {
			for _, t := range p.Snapshot() {
				t["pool"] = poolID
				out = append(out, t)
			}
		}
		writeJSON(w, out)
	})
	r.Get("/circuits", func(w http.ResponseWriter, r *http.Request) {
		s := g.snapshot()
		out := []map[string]any{}
		for _, c := range s.circuits {
			out = append(out, c.Snapshot())
		}
		writeJSON(w, out)
	})
	r.Get("/rate-limits", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, g.snapshot().limits.Snapshot())
	})
	r.Get("/metrics-summary", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"metrics_endpoint": "/metrics"})
	})
	r.Get("/metrics", func(w http.ResponseWriter, r *http.Request) {
		g.snapshot().metrics.Handler().ServeHTTP(w, r)
	})
	r.Post("/reload", func(w http.ResponseWriter, r *http.Request) {
		if err := g.Reload(); err != nil {
			http.Error(w, "reload failed", http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"reloaded": true, "version": g.version.Load()})
	})
	r.Post("/drain/{pool}/{target}", func(w http.ResponseWriter, r *http.Request) {
		poolID := chi.URLParam(r, "pool")
		targetID := chi.URLParam(r, "target")
		p := g.snapshot().pools[poolID]
		if p == nil {
			http.NotFound(w, r)
			return
		}
		t, ok := p.Target(targetID)
		if !ok {
			http.NotFound(w, r)
			return
		}
		t.SetDraining(true)
		writeJSON(w, t.Snapshot())
	})
	r.Post("/reactivate/{pool}/{target}", func(w http.ResponseWriter, r *http.Request) {
		poolID := chi.URLParam(r, "pool")
		targetID := chi.URLParam(r, "target")
		p := g.snapshot().pools[poolID]
		if p == nil {
			http.NotFound(w, r)
			return
		}
		t, ok := p.Target(targetID)
		if !ok {
			http.NotFound(w, r)
			return
		}
		t.SetDraining(false)
		writeJSON(w, t.Snapshot())
	})
	return r
}
