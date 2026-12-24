package state

import (
	"log/slog"
	"sync"
	"time"

	"edgeflow-gateway/internal/config"
)

type CircuitState string

const (
	Closed   CircuitState = "closed"
	Open     CircuitState = "open"
	HalfOpen CircuitState = "half_open"
)

type Circuit struct {
	mu       sync.Mutex
	id       string
	cfg      config.CircuitBreakerConfig
	state    CircuitState
	openedAt time.Time
	events   []event
	probes   int
	success  int
	log      *slog.Logger
}

type event struct {
	at     time.Time
	failed bool
}

func NewCircuit(id string, cfg config.CircuitBreakerConfig, log *slog.Logger) *Circuit {
	return &Circuit{id: id, cfg: cfg, state: Closed, log: log}
}

func (c *Circuit) Allow() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	if c.state == Open && now.Sub(c.openedAt) >= c.cfg.OpenDuration {
		c.state = HalfOpen
		c.probes = 0
		c.success = 0
		c.log.Info("circuit state changed", "circuit", c.id, "state", c.state)
	}
	if c.state == Open {
		return false
	}
	if c.state == HalfOpen {
		if c.probes >= c.cfg.HalfOpenRequestLimit {
			return false
		}
		c.probes++
	}
	return true
}

func (c *Circuit) Observe(ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	if c.state == HalfOpen {
		if ok {
			c.success++
			if c.success >= c.cfg.SuccessesRequired {
				c.state = Closed
				c.events = nil
				c.probes = 0
				c.success = 0
				c.log.Info("circuit state changed", "circuit", c.id, "state", c.state)
			}
			return
		}
		c.open(now)
		return
	}
	if c.state == Open {
		return
	}
	c.events = append(c.events, event{at: now, failed: !ok})
	c.compact(now)
	if len(c.events) < c.cfg.MinimumRequestVolume {
		return
	}
	failures := 0
	for _, e := range c.events {
		if e.failed {
			failures++
		}
	}
	if float64(failures)/float64(len(c.events)) >= c.cfg.FailureThreshold {
		c.open(now)
	}
}

func (c *Circuit) Snapshot() map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	return map[string]any{
		"id":               c.id,
		"state":            string(c.state),
		"events":           len(c.events),
		"half_open_probes": c.probes,
	}
}

func (c *Circuit) State() CircuitState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *Circuit) open(now time.Time) {
	c.state = Open
	c.openedAt = now
	c.probes = 0
	c.success = 0
	c.events = nil
	c.log.Warn("circuit state changed", "circuit", c.id, "state", c.state)
}

func (c *Circuit) compact(now time.Time) {
	cut := now.Add(-c.cfg.ObservationWindow)
	n := 0
	for _, e := range c.events {
		if e.at.After(cut) {
			c.events[n] = e
			n++
		}
	}
	c.events = c.events[:n]
}
