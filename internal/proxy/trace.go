package proxy

import (
	"context"
	"errors"
	"net"
	"net/http"
	"syscall"

	"edgeflow-gateway/internal/traffic"
)

const statusClientClosed = 499

func noTarget(reason string) traffic.Step {
	return traffic.Step{Stage: traffic.StageAttempt, Outcome: traffic.Failed, Detail: reason}
}

func attemptStep(target string, status int, err error) traffic.Step {
	step := traffic.Step{Stage: traffic.StageAttempt, Outcome: traffic.Passed, Target: target, Status: status}
	if errors.Is(err, context.Canceled) {
		step.Detail = "client_closed"
		return step
	}
	if status >= http.StatusInternalServerError {
		step.Outcome = traffic.Failed
	}
	if err != nil {
		step.Outcome = traffic.Failed
		step.Detail = failureReason(err)
	}
	return step
}

func failureReason(err error) string {
	var dns *net.DNSError
	var timeout net.Error
	switch {
	case errors.Is(err, errRetryStatus):
		return "retryable_status"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "connection_refused"
	case errors.As(err, &dns):
		return "dns"
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &timeout) && timeout.Timeout():
		return "timeout"
	default:
		return "connection_failed"
	}
}
