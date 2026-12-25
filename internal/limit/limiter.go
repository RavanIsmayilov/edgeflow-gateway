package limit

import (
	"net/http"
	"sync"
	"time"

	"edgeflow-gateway/internal/config"
	"golang.org/x/time/rate"
)

type Registry struct {
	mu    sync.Mutex
	items map[string]*entry
	stop  chan struct{}
}

type entry struct {
	limiter *rate.Limiter
	last    time.Time
	cfg     config.RateLimitConfig
}

func NewRegistry() *Registry {
	r := &Registry{items: map[string]*entry{}, stop: make(chan struct{})}
	go r.cleanup()
	return r
}

func (r *Registry) Stop() {
	close(r.stop)
}

func (r *Registry) Allow(policy config.RateLimitConfig, identity string) (bool, int, int) {
	if identity == "" {
		identity = "anonymous"
	}
	key := policy.ID + ":" + identity
	now := time.Now()
	r.mu.Lock()
	e := r.items[key]
	if e == nil {
		countForPolicy := 0
		for _, existing := range r.items {
			if existing.cfg.ID == policy.ID {
				countForPolicy++
			}
		}
		if countForPolicy >= policy.MaxIdentities {
			r.mu.Unlock()
			return false, policy.RejectionStatus, 0
		}
		e = &entry{limiter: rate.NewLimiter(rate.Limit(policy.RequestsPerSecond), policy.Burst), cfg: policy}
		r.items[key] = e
	}
	e.last = now
	allowed := e.limiter.Allow()
	remaining := int(e.limiter.Tokens())
	r.mu.Unlock()
	if policy.RejectionStatus == 0 {
		policy.RejectionStatus = http.StatusTooManyRequests
	}
	return allowed, policy.RejectionStatus, remaining
}

func (r *Registry) Tracked() map[string]int {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[string]int{}
	for _, e := range r.items {
		out[e.cfg.ID]++
	}
	return out
}

func (r *Registry) Snapshot() map[string]any {
	policies := r.Tracked()
	total := 0
	for _, n := range policies {
		total += n
	}
	return map[string]any{"tracked_identities": total, "policies": policies}
}

func (r *Registry) cleanup() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			now := time.Now()
			r.mu.Lock()
			for k, e := range r.items {
				if e.cfg.IdleExpiration > 0 && now.Sub(e.last) > e.cfg.IdleExpiration {
					delete(r.items, k)
				}
			}
			r.mu.Unlock()
		case <-r.stop:
			return
		}
	}
}
