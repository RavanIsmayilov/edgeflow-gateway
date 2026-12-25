package traffic

import "time"

type EventKind string

const (
	TargetDown        EventKind = "target_down"
	TargetUp          EventKind = "target_up"
	TargetDrained     EventKind = "target_drained"
	TargetReactivated EventKind = "target_reactivated"
	CircuitOpened     EventKind = "circuit_opened"
	CircuitHalfOpen   EventKind = "circuit_half_open"
	CircuitClosed     EventKind = "circuit_closed"
	LimitReached      EventKind = "limit_reached"
	ReloadSucceeded   EventKind = "reload_succeeded"
	ReloadFailed      EventKind = "reload_failed"
)

const repeatWindow = time.Minute

type Event struct {
	ID     int64     `json:"id"`
	At     time.Time `json:"at"`
	Kind   EventKind `json:"kind"`
	Route  string    `json:"route,omitempty"`
	Pool   string    `json:"pool,omitempty"`
	Target string    `json:"target,omitempty"`
	Detail string    `json:"detail,omitempty"`
}

func (e Event) sameSubject(o Event) bool {
	return e.Kind == o.Kind && e.Route == o.Route && e.Pool == o.Pool && e.Target == o.Target
}

func (r *Recorder) Emit(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.emit(e)
}

func (r *Recorder) EmitOncePerMinute(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for old := range r.events.newest() {
		if r.now().Sub(old.At) >= repeatWindow {
			break
		}
		if old.sameSubject(e) {
			return
		}
	}
	r.emit(e)
}

func (r *Recorder) Events(limit int) []Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []Event{}
	for e := range r.events.newest() {
		if len(out) == limit {
			break
		}
		out = append(out, e)
	}
	return out
}

func (r *Recorder) emit(e Event) {
	r.nextID++
	e.ID = r.nextID
	e.At = r.now().UTC()
	r.events.push(e)
}
