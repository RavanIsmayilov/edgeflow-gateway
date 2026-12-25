package traffic

import "net/http"

type second struct {
	at        int64
	unmatched int
	routes    map[string]*counters
}

func (s *second) route(id string) *counters {
	c := s.routes[id]
	if c == nil {
		c = newCounters()
		s.routes[id] = c
	}
	return c
}

type counters struct {
	requests int
	errors   int
	limited  int
	latency  histogram
	targets  map[string]targetCounters
}

type targetCounters struct {
	attempts int
	failures int
}

func newCounters() *counters {
	return &counters{targets: map[string]targetCounters{}}
}

func (c *counters) add(r Request) {
	c.requests++
	if r.Status >= http.StatusInternalServerError {
		c.errors++
	}
	if r.refusedByLimit() {
		c.limited++
	}
	if r.Status != http.StatusSwitchingProtocols {
		c.latency.observe(r.DurationMS)
	}
	for _, s := range r.Steps {
		if s.Stage != StageAttempt || s.Target == "" {
			continue
		}
		t := c.targets[s.Target]
		t.attempts++
		if s.Outcome == Failed {
			t.failures++
		}
		c.targets[s.Target] = t
	}
}

func (c *counters) merge(o *counters) {
	c.requests += o.requests
	c.errors += o.errors
	c.limited += o.limited
	c.latency.merge(&o.latency)
	for id, t := range o.targets {
		sum := c.targets[id]
		sum.attempts += t.attempts
		sum.failures += t.failures
		c.targets[id] = sum
	}
}
