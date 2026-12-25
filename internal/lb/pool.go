package lb

import (
	"errors"
	"hash/fnv"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"edgeflow-gateway/internal/config"
)

var ErrNoTarget = errors.New("no available target")

type Target struct {
	ID       string
	URL      *url.URL
	Weight   int
	enabled  atomic.Bool
	healthy  atomic.Bool
	draining atomic.Bool
	active   atomic.Int64
	last     atomic.Value
	success  atomic.Int64
	failure  atomic.Int64
}

type Pool struct {
	ID         string
	Strategy   string
	HashHeader string
	Transport  *http.Transport
	targets    []*Target
	byID       map[string]*Target
	mu         sync.Mutex
	next       int
	ring       []*Target
}

func NewPool(cfg config.BackendPoolConfig) (*Pool, error) {
	p := &Pool{ID: cfg.ID, Strategy: cfg.Strategy, HashHeader: cfg.ConsistentHashHeader, byID: map[string]*Target{}}
	transport, err := newTransport(cfg)
	if err != nil {
		return nil, err
	}
	p.Transport = transport
	for _, tc := range cfg.Targets {
		u, err := url.Parse(tc.URL)
		if err != nil {
			return nil, err
		}
		t := &Target{ID: tc.ID, URL: u, Weight: tc.Weight}
		t.enabled.Store(tc.Enabled)
		t.healthy.Store(true)
		p.targets = append(p.targets, t)
		p.byID[t.ID] = t
	}
	p.buildRing()
	return p, nil
}

func (p *Pool) Select(header string) (*Target, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var candidates []*Target
	for _, t := range p.targets {
		if t.Available() {
			candidates = append(candidates, t)
		}
	}
	if len(candidates) == 0 {
		return nil, ErrNoTarget
	}
	switch p.Strategy {
	case "least_active":
		best := candidates[0]
		for _, t := range candidates[1:] {
			if t.Active() < best.Active() || (t.Active() == best.Active() && t.ID < best.ID) {
				best = t
			}
		}
		best.Inc()
		return best, nil
	case "consistent_hash":
		if len(header) > 256 || strings.ContainsAny(header, "\r\n") {
			return nil, ErrNoTarget
		}
		if header == "" {
			header = "empty"
		}
		h := fnv.New64a()
		_, _ = h.Write([]byte(header))
		start := int(h.Sum64() % uint64(len(p.ring)))
		for i := 0; i < len(p.ring); i++ {
			t := p.ring[(start+i)%len(p.ring)]
			if t.Available() {
				t.Inc()
				return t, nil
			}
		}
		return nil, ErrNoTarget
	case "weighted_round_robin":
		for i := 0; i < len(p.ring); i++ {
			t := p.ring[p.next%len(p.ring)]
			p.next++
			if t.Available() {
				t.Inc()
				return t, nil
			}
		}
	default:
		for i := 0; i < len(p.targets); i++ {
			t := p.targets[p.next%len(p.targets)]
			p.next++
			if t.Available() {
				t.Inc()
				return t, nil
			}
		}
	}
	return nil, ErrNoTarget
}

func (p *Pool) Target(id string) (*Target, bool) {
	t, ok := p.byID[id]
	return t, ok
}

func (p *Pool) Targets() []*Target {
	out := make([]*Target, len(p.targets))
	copy(out, p.targets)
	return out
}

func (p *Pool) Snapshot() []map[string]any {
	out := make([]map[string]any, 0, len(p.targets))
	for _, t := range p.targets {
		out = append(out, t.Snapshot())
	}
	return out
}

func (p *Pool) buildRing() {
	for _, t := range p.targets {
		w := t.Weight
		if w > 100 {
			w = 100
		}
		for i := 0; i < w; i++ {
			p.ring = append(p.ring, t)
		}
	}
	sort.SliceStable(p.ring, func(i, j int) bool {
		if p.ring[i].ID == p.ring[j].ID {
			return i < j
		}
		return p.ring[i].ID < p.ring[j].ID
	})
}

func (t *Target) Available() bool {
	return t.enabled.Load() && t.healthy.Load() && !t.draining.Load()
}

func (t *Target) Enabled() bool {
	return t.enabled.Load()
}

func (t *Target) Healthy() bool {
	return t.healthy.Load()
}

func (t *Target) Draining() bool {
	return t.draining.Load()
}

func (t *Target) MarkSuccess(result string) bool {
	t.success.Add(1)
	t.failure.Store(0)
	t.last.Store(result)
	return !t.healthy.Swap(true)
}

func (t *Target) MarkFailure(result string, threshold int) bool {
	n := t.failure.Add(1)
	t.success.Store(0)
	t.last.Store(result)
	return int(n) >= threshold && t.healthy.Swap(false)
}

func (t *Target) SetDraining(v bool) bool {
	return t.draining.Swap(v) != v
}

func (t *Target) Inc() {
	t.active.Add(1)
}

func (t *Target) Dec() {
	t.active.Add(-1)
}

func (t *Target) Active() int64 {
	return t.active.Load()
}

func (t *Target) Snapshot() map[string]any {
	last := ""
	if v := t.last.Load(); v != nil {
		last = v.(string)
	}
	return map[string]any{
		"id":                    t.ID,
		"url":                   t.URL.Redacted(),
		"enabled":               t.enabled.Load(),
		"healthy":               t.healthy.Load(),
		"draining":              t.draining.Load(),
		"active_requests":       t.active.Load(),
		"last_health_check":     last,
		"consecutive_successes": t.success.Load(),
		"consecutive_failures":  t.failure.Load(),
	}
}
