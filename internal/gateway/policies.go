package gateway

import (
	"cmp"
	"maps"
	"net/http"
	"slices"

	"edgeflow-gateway/internal/config"
)

type policiesView struct {
	RateLimits      []rateLimitView `json:"rate_limits"`
	Retries         []retryView     `json:"retries"`
	CircuitBreakers []breakerView   `json:"circuit_breakers"`
}

type rateLimitView struct {
	ID                string  `json:"id"`
	Scope             string  `json:"scope"`
	RequestsPerSecond float64 `json:"requests_per_second"`
	Burst             int     `json:"burst"`
	TrackedIdentities int     `json:"tracked_identities"`
}

type retryView struct {
	ID              string `json:"id"`
	MaxAttempts     int    `json:"max_attempts"`
	InitialDelayMS  int64  `json:"initial_delay_ms"`
	MaxDelayMS      int64  `json:"max_delay_ms"`
	RetryStatuses   []int  `json:"retry_statuses"`
	TransportErrors bool   `json:"retry_transport_errors"`
}

type breakerView struct {
	ID                  string  `json:"id"`
	MinimumRequests     int     `json:"minimum_request_volume"`
	FailureThreshold    float64 `json:"failure_threshold"`
	ObservationWindowMS int64   `json:"observation_window_ms"`
	OpenDurationMS      int64   `json:"open_duration_ms"`
	SuccessesRequired   int     `json:"successes_required"`
}

func (g *Gateway) listPolicies(w http.ResponseWriter, _ *http.Request) {
	s := g.snapshot()
	tracked := s.limits.Tracked()
	writeJSON(w, policiesView{
		RateLimits: viewAll(s.compiled.RateLimits, func(p config.RateLimitConfig) rateLimitView {
			return rateLimitView{ID: p.ID, Scope: p.Scope, RequestsPerSecond: p.RequestsPerSecond, Burst: p.Burst, TrackedIdentities: tracked[p.ID]}
		}),
		Retries: viewAll(s.compiled.Retries, func(p config.RetryPolicyConfig) retryView {
			return retryView{ID: p.ID, MaxAttempts: p.MaxAttempts, InitialDelayMS: p.InitialDelay.Milliseconds(), MaxDelayMS: p.MaxDelay.Milliseconds(), RetryStatuses: p.RetryStatuses, TransportErrors: p.RetryTransportErrors}
		}),
		CircuitBreakers: viewAll(s.compiled.Circuits, func(p config.CircuitBreakerConfig) breakerView {
			return breakerView{ID: p.ID, MinimumRequests: p.MinimumRequestVolume, FailureThreshold: p.FailureThreshold, ObservationWindowMS: p.ObservationWindow.Milliseconds(), OpenDurationMS: p.OpenDuration.Milliseconds(), SuccessesRequired: p.SuccessesRequired}
		}),
	})
}

func viewAll[K cmp.Ordered, P, V any](policies map[K]P, view func(P) V) []V {
	out := make([]V, 0, len(policies))
	for _, id := range slices.Sorted(maps.Keys(policies)) {
		out = append(out, view(policies[id]))
	}
	return out
}
