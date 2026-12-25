package gateway

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"edgeflow-gateway/internal/traffic"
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
	r.Get("/circuits", g.listCircuits)
	r.Get("/policies", g.listPolicies)
	r.Get("/traffic", g.showTraffic)
	r.Get("/traffic/series", g.showSeries)
	r.Get("/requests", g.listRequests)
	r.Get("/requests/{id}", g.showRequest)
	r.Get("/events", g.listEvents)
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
	r.Post("/drain/{pool}/{target}", g.setDraining(true, traffic.TargetDrained))
	r.Post("/reactivate/{pool}/{target}", g.setDraining(false, traffic.TargetReactivated))
	return r
}

func (g *Gateway) setDraining(draining bool, kind traffic.EventKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := g.snapshot()
		poolID := chi.URLParam(r, "pool")
		p := s.pools[poolID]
		if p == nil {
			http.NotFound(w, r)
			return
		}
		t, ok := p.Target(chi.URLParam(r, "target"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		if t.SetDraining(draining) {
			s.traffic.Emit(traffic.Event{Kind: kind, Pool: poolID, Target: t.ID})
		}
		writeJSON(w, t.Snapshot())
	}
}
