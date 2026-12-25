package traffic

import (
	"math"
	"testing"
	"time"
)

type clock struct{ at time.Time }

func (c *clock) now() time.Time          { return c.at }
func (c *clock) advance(d time.Duration) { c.at = c.at.Add(d) }

func newTestRecorder() (*Recorder, *clock) {
	c := &clock{at: time.Unix(1_800_000_000, 0)}
	return newRecorder(c.now), c
}

func answered(route, target string, status int, ms float64) Request {
	outcome := Passed
	if status >= 500 {
		outcome = Failed
	}
	return Request{Route: route, Status: status, DurationMS: ms, Steps: []Step{{Stage: StageAttempt, Outcome: outcome, Target: target, Status: status}}}
}

func TestSummaryCountsOnlyTheWindow(t *testing.T) {
	r, c := newTestRecorder()
	r.Record(answered("old", "a", 200, 1))
	c.advance(time.Minute)
	for range 20 {
		r.Record(answered("api", "a", 200, 10))
	}
	c.advance(time.Second)
	for range 20 {
		r.Record(answered("api", "b", 502, 10))
	}
	c.advance(time.Second)

	s := r.Summary(10 * time.Second)
	if s.RequestsPerSecond != 4 || s.ErrorRate != 0.5 {
		t.Fatalf("got %+v, want 4 requests a second and half failing", s.Rates)
	}
	if _, ok := s.Routes["old"]; ok {
		t.Fatal("a request outside the window was counted")
	}
	if got := s.Routes["api"].Targets["b"]; got.RequestsPerSecond != 2 || got.FailureRate != 1 {
		t.Fatalf("target b: %+v", got)
	}
}

func TestSummaryAfterAFreshStartUsesTheUptime(t *testing.T) {
	r, c := newTestRecorder()
	for range 10 {
		r.Record(answered("api", "a", 200, 1))
	}
	c.advance(2 * time.Second)
	if got := r.Summary(time.Minute).RequestsPerSecond; got != 5 {
		t.Fatalf("got %v requests a second, want 5", got)
	}
}

func TestOldSecondsAreOverwritten(t *testing.T) {
	r, c := newTestRecorder()
	r.Record(answered("api", "a", 200, 1))
	c.advance(time.Duration(len(r.seconds)) * time.Second)
	r.Record(answered("api", "a", 200, 1))
	c.advance(time.Second)
	if got := r.Summary(time.Second).RequestsPerSecond; got != 1 {
		t.Fatalf("got %v, want 1", got)
	}
}

func TestQuantileStaysCloseToTheRealValue(t *testing.T) {
	var h histogram
	for i := 1; i <= 1000; i++ {
		h.observe(float64(i))
	}
	for q, want := range map[float64]float64{0.5: 500, 0.95: 950} {
		if got := h.quantile(q); math.Abs(got-want)/want > 0.1 {
			t.Errorf("quantile(%v) = %v, want about %v", q, got, want)
		}
	}
}

func TestSeriesHasOnePointPerStep(t *testing.T) {
	r, c := newTestRecorder()
	c.advance(30 * time.Second)
	r.Record(answered("api", "a", 200, 1))
	c.advance(30 * time.Second)
	points := r.Series(time.Minute, 10*time.Second)["api"]
	if len(points) != 6 {
		t.Fatalf("got %d points, want 6", len(points))
	}
	if points[3].RequestsPerSecond != 0.1 || points[4].RequestsPerSecond != 0 {
		t.Fatalf("the request is in the wrong step: %+v", points)
	}
}

func TestSeriesStartsWithTheGateway(t *testing.T) {
	r, c := newTestRecorder()
	r.Record(answered("api", "a", 200, 1))
	if got := r.Series(time.Minute, 10*time.Second); len(got) != 0 {
		t.Fatalf("got points before the first step ended: %+v", got)
	}
	c.advance(20 * time.Second)
	if n := len(r.Series(time.Minute, 10*time.Second)["api"]); n != 2 {
		t.Fatalf("got %d points after two steps, want 2", n)
	}
}

func TestRequestsAreNewestFirstAndFiltered(t *testing.T) {
	r, _ := newTestRecorder()
	for i := range requestHistory + 5 {
		status := 200
		if i%2 == 0 {
			status = 404
		}
		r.Record(answered("api", "a", status, float64(i)))
	}
	got := r.Requests(Filter{Problems: true, Limit: 2})
	if len(got) != 2 || got[0].ID != requestHistory+5 || got[1].ID != requestHistory+3 {
		t.Fatalf("got %+v", got)
	}
	if n := len(r.Requests(Filter{Limit: 1000})); n != requestHistory {
		t.Fatalf("kept %d requests, want %d", n, requestHistory)
	}
	if n := len(r.Requests(Filter{After: requestHistory + 2, Limit: 1000})); n != 3 {
		t.Fatalf("got %d new requests, want 3", n)
	}
	if _, ok := r.Request(1); ok {
		t.Fatal("the oldest request is still kept")
	}
}

func TestProblemsAreKeptLonger(t *testing.T) {
	r, _ := newTestRecorder()
	r.Record(answered("api", "a", 502, 1))
	for range requestHistory {
		r.Record(answered("api", "a", 200, 1))
	}
	if _, ok := r.Request(1); !ok {
		t.Fatal("the failed request is gone")
	}
	if got := r.Requests(Filter{Problems: true, Limit: 10}); len(got) != 1 {
		t.Fatalf("got %d problems, want 1", len(got))
	}
}

func TestRepeatedLimitEventsAreMerged(t *testing.T) {
	r, c := newTestRecorder()
	limit := Event{Kind: LimitReached, Route: "api"}
	r.EmitOncePerMinute(limit)
	r.EmitOncePerMinute(limit)
	r.EmitOncePerMinute(Event{Kind: LimitReached, Route: "other"})
	if n := len(r.Events(10)); n != 2 {
		t.Fatalf("got %d events, want 2", n)
	}
	c.advance(time.Minute)
	r.EmitOncePerMinute(limit)
	if n := len(r.Events(10)); n != 3 {
		t.Fatalf("got %d events a minute later, want 3", n)
	}
}
