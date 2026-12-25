package traffic

import (
	"net/http"
	"time"
)

type Outcome string

const (
	Passed  Outcome = "passed"
	Refused Outcome = "refused"
	Failed  Outcome = "failed"
)

type Stage string

const (
	StageCORS    Stage = "cors"
	StageAuth    Stage = "auth"
	StageLimit   Stage = "rate_limit"
	StageCircuit Stage = "circuit"
	StageBody    Stage = "body"
	StageAttempt Stage = "attempt"
	StageWait    Stage = "retry_wait"
)

type Request struct {
	ID         int64     `json:"id"`
	RequestID  string    `json:"request_id"`
	StartedAt  time.Time `json:"started_at"`
	Route      string    `json:"route"`
	Pool       string    `json:"pool"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	Status     int       `json:"status"`
	DurationMS float64   `json:"duration_ms"`
	Target     string    `json:"target,omitempty"`
	Attempts   int       `json:"attempts"`
	Steps      []Step    `json:"steps,omitempty"`
}

type Step struct {
	Stage      Stage   `json:"stage"`
	Outcome    Outcome `json:"outcome"`
	Detail     string  `json:"detail,omitempty"`
	Target     string  `json:"target,omitempty"`
	Status     int     `json:"status,omitempty"`
	DurationMS float64 `json:"duration_ms"`
}

type Filter struct {
	Route      string
	Problems   bool
	SlowerThan float64
	After      int64
	Limit      int
}

func (f Filter) matches(r Request) bool {
	if f.Route != "" && r.Route != f.Route {
		return false
	}
	if f.Problems && r.Status < http.StatusBadRequest && r.Attempts < 2 {
		return false
	}
	return r.DurationMS >= f.SlowerThan
}

func (r Request) troubled() bool {
	return r.Status >= http.StatusInternalServerError || r.Attempts > 1
}

func (r Request) refusedByLimit() bool {
	for _, s := range r.Steps {
		if s.Stage == StageLimit && s.Outcome == Refused {
			return true
		}
	}
	return false
}
