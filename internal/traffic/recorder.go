package traffic

import (
	"iter"
	"sync"
	"time"
)

const (
	History        = 15 * time.Minute
	requestHistory = 500
	problemHistory = 200
	eventHistory   = 200
)

type Recorder struct {
	mu       sync.Mutex
	now      func() time.Time
	started  time.Time
	seconds  []second
	requests ring[Request]
	problems ring[Request]
	events   ring[Event]
	nextID   int64
}

func NewRecorder() *Recorder {
	return newRecorder(time.Now)
}

func newRecorder(now func() time.Time) *Recorder {
	return &Recorder{
		now:      now,
		started:  now(),
		seconds:  make([]second, int(History/time.Second)+1),
		requests: newRing[Request](requestHistory),
		problems: newRing[Request](problemHistory),
		events:   newRing[Event](eventHistory),
	}
}

func (r *Recorder) Record(req Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	req.ID = r.nextID
	r.requests.push(req)
	if req.troubled() {
		r.problems.push(req)
	}
	r.current().route(req.Route).add(req)
}

func (r *Recorder) RecordUnmatched() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.current().unmatched++
}

func (r *Recorder) Request(id int64) (Request, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for req := range r.kept() {
		if req.ID == id {
			return req, true
		}
	}
	return Request{}, false
}

func (r *Recorder) Requests(f Filter) []Request {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []Request{}
	for req := range r.kept() {
		if len(out) == f.Limit || req.ID <= f.After {
			break
		}
		if f.matches(req) {
			req.Steps = nil
			out = append(out, req)
		}
	}
	return out
}

func (r *Recorder) kept() iter.Seq[Request] {
	return func(yield func(Request) bool) {
		oldest := r.nextID + 1
		for req := range r.requests.newest() {
			oldest = req.ID
			if !yield(req) {
				return
			}
		}
		for req := range r.problems.newest() {
			if req.ID < oldest && !yield(req) {
				return
			}
		}
	}
}

func (r *Recorder) current() *second {
	at := r.now().Unix()
	s := &r.seconds[at%int64(len(r.seconds))]
	if s.at != at {
		*s = second{at: at, routes: map[string]*counters{}}
	}
	return s
}
