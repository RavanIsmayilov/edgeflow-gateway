package gateway

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"edgeflow-gateway/internal/config"
	"edgeflow-gateway/internal/lb"
	"edgeflow-gateway/internal/state"
	"edgeflow-gateway/internal/traffic"
)

const (
	maxSeriesPoints = 300
	maxListLimit    = 200
)

type trafficView struct {
	Version            int64   `json:"version"`
	WindowSeconds      int     `json:"window_seconds"`
	TargetsHealthy     int     `json:"targets_healthy"`
	TargetsTotal       int     `json:"targets_total"`
	UnmatchedPerSecond float64 `json:"unmatched_per_second"`
	traffic.Rates
	Routes []routeTraffic `json:"routes"`
}

type routeTraffic struct {
	ID      string             `json:"id"`
	Path    string             `json:"path"`
	Pool    string             `json:"pool"`
	Circuit state.CircuitState `json:"circuit,omitempty"`
	traffic.Rates
	Targets []targetTraffic `json:"targets"`
}

type targetTraffic struct {
	ID       string `json:"id"`
	Enabled  bool   `json:"enabled"`
	Healthy  bool   `json:"healthy"`
	Draining bool   `json:"draining"`
	Active   int64  `json:"active_requests"`
	traffic.TargetRates
}

type circuitView struct {
	Route string `json:"route"`
	state.CircuitSnapshot
}

func circuitEvents(recorder *traffic.Recorder, routeID string) func(state.CircuitState) {
	kinds := map[state.CircuitState]traffic.EventKind{
		state.Open:     traffic.CircuitOpened,
		state.HalfOpen: traffic.CircuitHalfOpen,
		state.Closed:   traffic.CircuitClosed,
	}
	return func(next state.CircuitState) {
		recorder.Emit(traffic.Event{Kind: kinds[next], Route: routeID})
	}
}

func (g *Gateway) showTraffic(w http.ResponseWriter, r *http.Request) {
	window, ok := secondsParam(r, "window", time.Minute, traffic.History)
	if !ok {
		http.Error(w, "window must be between 1 and 900 seconds", http.StatusBadRequest)
		return
	}
	s := g.snapshot()
	summary := s.traffic.Summary(window)
	view := trafficView{
		Version:            g.version.Load(),
		WindowSeconds:      int(window / time.Second),
		UnmatchedPerSecond: summary.UnmatchedPerSecond,
		Rates:              summary.Rates,
		Routes:             make([]routeTraffic, 0, len(s.compiled.Routes)),
	}
	for _, p := range s.pools {
		for _, t := range p.Targets() {
			view.TargetsTotal++
			if t.Available() {
				view.TargetsHealthy++
			}
		}
	}
	for _, route := range s.compiled.Routes {
		view.Routes = append(view.Routes, s.routeTraffic(route, summary.Routes[route.ID]))
	}
	writeJSON(w, view)
}

func (s *Snapshot) routeTraffic(route config.RouteConfig, summary traffic.RouteSummary) routeTraffic {
	view := routeTraffic{ID: route.ID, Path: routePath(route), Pool: route.BackendPool, Rates: summary.Rates, Targets: []targetTraffic{}}
	if c := s.circuits[route.ID]; c != nil {
		view.Circuit = c.State()
	}
	for _, t := range s.pools[route.BackendPool].Targets() {
		view.Targets = append(view.Targets, newTargetTraffic(t, summary.Targets[t.ID]))
	}
	return view
}

func newTargetTraffic(t *lb.Target, rates traffic.TargetRates) targetTraffic {
	return targetTraffic{ID: t.ID, Enabled: t.Enabled(), Healthy: t.Healthy(), Draining: t.Draining(), Active: t.Active(), TargetRates: rates}
}

func routePath(route config.RouteConfig) string {
	if route.ExactPath != "" {
		return route.ExactPath
	}
	return route.PathPrefix
}

func (g *Gateway) showSeries(w http.ResponseWriter, r *http.Request) {
	window, okWindow := secondsParam(r, "window", traffic.History, traffic.History)
	step, okStep := secondsParam(r, "step", 10*time.Second, window)
	if !okWindow || !okStep || window/step > maxSeriesPoints {
		http.Error(w, "window and step must give between 1 and 300 points", http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"step_seconds": int(step / time.Second), "routes": g.snapshot().traffic.Series(window, step)})
}

func (g *Gateway) listRequests(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, okLimit := intParam(r, "limit", 50, 1, maxListLimit)
	after, okAfter := intParam(r, "after", 0, 0, 1<<62)
	slower, okSlower := intParam(r, "slower_than", 0, 0, 1<<31)
	if !okLimit || !okAfter || !okSlower {
		http.Error(w, "limit, after and slower_than must be valid numbers", http.StatusBadRequest)
		return
	}
	writeJSON(w, g.snapshot().traffic.Requests(traffic.Filter{
		Route:      q.Get("route"),
		Problems:   q.Get("problems") == "true",
		SlowerThan: float64(slower),
		After:      after,
		Limit:      int(limit),
	}))
}

func (g *Gateway) showRequest(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	request, ok := g.snapshot().traffic.Request(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, request)
}

func (g *Gateway) listEvents(w http.ResponseWriter, r *http.Request) {
	limit, ok := intParam(r, "limit", 50, 1, maxListLimit)
	if !ok {
		http.Error(w, "limit must be between 1 and 200", http.StatusBadRequest)
		return
	}
	writeJSON(w, g.snapshot().traffic.Events(int(limit)))
}

func (g *Gateway) listCircuits(w http.ResponseWriter, _ *http.Request) {
	s := g.snapshot()
	out := []circuitView{}
	for _, route := range s.compiled.Routes {
		if c := s.circuits[route.ID]; c != nil {
			out = append(out, circuitView{Route: route.ID, CircuitSnapshot: c.Snapshot()})
		}
	}
	writeJSON(w, out)
}

func secondsParam(r *http.Request, name string, fallback, highest time.Duration) (time.Duration, bool) {
	n, ok := intParam(r, name, int64(fallback/time.Second), 1, int64(highest/time.Second))
	return time.Duration(n) * time.Second, ok
}

func intParam(r *http.Request, name string, fallback, low, high int64) (int64, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback, true
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	return n, err == nil && n >= low && n <= high
}
