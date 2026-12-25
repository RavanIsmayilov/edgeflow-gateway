package state

import (
	"context"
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
	onChange func(CircuitState)
}

type CircuitSnapshot struct {
	ID             string       `json:"id"`
	State          CircuitState `json:"state"`
	Events         int          `json:"events"`
	Failures       int          `json:"failures"`
	HalfOpenProbes int          `json:"half_open_probes"`
	RetryInMS      int64        `json:"retry_in_ms"`
}

type event struct {
	at     time.Time
	failed bool
}

func NewCircuit(id string, cfg config.CircuitBreakerConfig, log *slog.Logger, onChange func(CircuitState)) *Circuit {
	return &Circuit{id: id, cfg: cfg, state: Closed, log: log, onChange: onChange}
}

func (c *Circuit) Allow() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	if c.state == Open && now.Sub(c.openedAt) >= c.cfg.OpenDuration {
		c.probes = 0
		c.success = 0
		c.moveTo(HalfOpen)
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
				c.events = nil
				c.probes = 0
				c.success = 0
				c.moveTo(Closed)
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
	if float64(c.failures())/float64(len(c.events)) >= c.cfg.FailureThreshold {
		c.open(now)
	}
}

func (c *Circuit) Snapshot() CircuitSnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	c.compact(now)
	out := CircuitSnapshot{ID: c.id, State: c.state, Events: len(c.events), Failures: c.failures(), HalfOpenProbes: c.probes}
	if c.state == Open {
		out.RetryInMS = max(c.cfg.OpenDuration-now.Sub(c.openedAt), 0).Milliseconds()
	}
	return out
}

func (c *Circuit) State() CircuitState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *Circuit) open(now time.Time) {
	c.openedAt = now
	c.probes = 0
	c.success = 0
	c.events = nil
	c.moveTo(Open)
}

func (c *Circuit) moveTo(next CircuitState) {
	c.state = next
	level := slog.LevelInfo
	if next == Open {
		level = slog.LevelWarn
	}
	c.log.Log(context.Background(), level, "circuit state changed", "circuit", c.id, "state", next)
	c.onChange(next)
}

func (c *Circuit) failures() int {
	n := 0
	for _, e := range c.events {
		if e.failed {
			n++
		}
	}
	return n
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
