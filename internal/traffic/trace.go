package traffic

import "time"

type Trace struct {
	recorder *Recorder
	request  Request
	mark     time.Time
}

func (r *Recorder) Begin(req Request) *Trace {
	return &Trace{recorder: r, request: req, mark: req.StartedAt}
}

func (t *Trace) Step(s Step) {
	now := time.Now()
	s.DurationMS = milliseconds(now.Sub(t.mark))
	t.mark = now
	if s.Stage == StageAttempt {
		t.request.Attempts++
		t.request.Target = s.Target
	}
	t.request.Steps = append(t.request.Steps, s)
}

func (t *Trace) End(status int) {
	t.request.Status = status
	t.request.DurationMS = milliseconds(time.Since(t.request.StartedAt))
	t.recorder.Record(t.request)
}

func milliseconds(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000
}
