package traffic

import (
	"math"
	"time"
)

type Rates struct {
	RequestsPerSecond float64 `json:"requests_per_second"`
	ErrorRate         float64 `json:"error_rate"`
	LimitedPerSecond  float64 `json:"limited_per_second"`
	P50MS             float64 `json:"p50_ms"`
	P95MS             float64 `json:"p95_ms"`
}

type TargetRates struct {
	RequestsPerSecond float64 `json:"requests_per_second"`
	FailureRate       float64 `json:"failure_rate"`
}

type RouteSummary struct {
	Rates
	Targets map[string]TargetRates
}

type Summary struct {
	Rates
	UnmatchedPerSecond float64
	Routes             map[string]RouteSummary
}

type Point struct {
	At time.Time `json:"at"`
	Rates
}

func (r *Recorder) Summary(window time.Duration) Summary {
	r.mu.Lock()
	defer r.mu.Unlock()
	end := r.now().Unix()
	from := max(end-int64(window/time.Second), r.started.Unix())
	total, routes, unmatched := r.sum(from, end)
	length := float64(max(end-from, 1))
	out := Summary{
		Rates:              total.rates(length),
		UnmatchedPerSecond: round(float64(unmatched) / length),
		Routes:             make(map[string]RouteSummary, len(routes)),
	}
	for id, c := range routes {
		out.Routes[id] = RouteSummary{Rates: c.rates(length), Targets: c.targetRates(length)}
	}
	return out
}

func (r *Recorder) Series(window, step time.Duration) map[string][]Point {
	r.mu.Lock()
	defer r.mu.Unlock()
	width := int64(step / time.Second)
	count := int64(window / step)
	end := r.now().Unix() / width * width
	count = min(count, (end-r.started.Unix())/width)
	out := map[string][]Point{}
	for i := range count {
		from := end - (count-i)*width
		_, routes, _ := r.sum(from, from+width)
		for id, c := range routes {
			if out[id] == nil {
				out[id] = emptyPoints(end, width, count)
			}
			out[id][i].Rates = c.rates(float64(width))
		}
	}
	return out
}

func (r *Recorder) sum(from, to int64) (*counters, map[string]*counters, int) {
	total, routes, unmatched := newCounters(), map[string]*counters{}, 0
	for at := from; at < to; at++ {
		s := &r.seconds[at%int64(len(r.seconds))]
		if s.at != at {
			continue
		}
		unmatched += s.unmatched
		for id, c := range s.routes {
			if routes[id] == nil {
				routes[id] = newCounters()
			}
			routes[id].merge(c)
			total.merge(c)
		}
	}
	return total, routes, unmatched
}

func (c *counters) rates(seconds float64) Rates {
	return Rates{
		RequestsPerSecond: round(float64(c.requests) / seconds),
		ErrorRate:         share(c.errors, c.requests),
		LimitedPerSecond:  round(float64(c.limited) / seconds),
		P50MS:             round(c.latency.quantile(0.5)),
		P95MS:             round(c.latency.quantile(0.95)),
	}
}

func (c *counters) targetRates(seconds float64) map[string]TargetRates {
	out := make(map[string]TargetRates, len(c.targets))
	for id, t := range c.targets {
		out[id] = TargetRates{
			RequestsPerSecond: round(float64(t.attempts) / seconds),
			FailureRate:       share(t.failures, t.attempts),
		}
	}
	return out
}

func emptyPoints(end, width, count int64) []Point {
	points := make([]Point, count)
	for i := range points {
		points[i].At = time.Unix(end-(count-int64(i))*width, 0).UTC()
	}
	return points
}

func share(part, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return math.Round(float64(part)/float64(whole)*1e4) / 1e4
}

func round(v float64) float64 {
	return math.Round(v*100) / 100
}
