package health

import (
	"context"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"edgeflow-gateway/internal/config"
	"edgeflow-gateway/internal/lb"
	"edgeflow-gateway/internal/traffic"
)

type Manager struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func Start(c *config.Compiled, pools map[string]*lb.Pool, log *slog.Logger, events *traffic.Recorder) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{cancel: cancel, done: make(chan struct{})}
	var wg sync.WaitGroup
	for _, pcfg := range c.Pools {
		if !pcfg.HealthCheck.Enabled {
			continue
		}
		p := pools[pcfg.ID]
		if p == nil {
			continue
		}
		// Health checks must not wait for a connection slot used by client traffic.
		transport := p.Transport.Clone()
		transport.MaxConnsPerHost = 0
		client := &http.Client{Timeout: pcfg.HealthCheck.Timeout, Transport: transport}
		for _, target := range p.Targets() {
			wg.Add(1)
			go func(poolCfg config.BackendPoolConfig, t *lb.Target) {
				defer wg.Done()
				loop(ctx, poolCfg, t, client, log, events)
			}(pcfg, target)
		}
	}
	go func() {
		wg.Wait()
		close(m.done)
	}()
	return m
}

func (m *Manager) Stop() {
	if m == nil {
		return
	}
	m.cancel()
	<-m.done
}

func loop(ctx context.Context, pcfg config.BackendPoolConfig, target *lb.Target, client *http.Client, log *slog.Logger, events *traffic.Recorder) {
	hc := pcfg.HealthCheck
	failed := func(reason string) {
		if target.MarkFailure(reason, hc.ConsecutiveFailures) {
			events.Emit(traffic.Event{Kind: traffic.TargetDown, Pool: pcfg.ID, Target: target.ID, Detail: reason})
		}
	}
	check := func() {
		checkCtx, cancel := context.WithTimeout(ctx, hc.Timeout)
		defer cancel()
		u := *target.URL
		u.Path = path.Join(target.URL.Path, hc.Path)
		req, err := http.NewRequestWithContext(checkCtx, hc.Method, u.String(), nil)
		if err != nil {
			failed("request build failed")
			return
		}
		for k, v := range hc.ProtectedHeaders {
			req.Header.Set(k, v)
		}
		resp, err := client.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			failed("transport failed")
			log.Warn("target health check failed", "pool", pcfg.ID, "target", target.ID, "error", "transport")
			return
		}
		defer resp.Body.Close()
		ok := false
		for _, s := range hc.ExpectedStatuses {
			if resp.StatusCode == s {
				ok = true
				break
			}
		}
		if ok && hc.BodyContains != "" {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 65536))
			ok = strings.Contains(string(body), hc.BodyContains)
		}
		if ok {
			if target.MarkSuccess("ok") {
				events.Emit(traffic.Event{Kind: traffic.TargetUp, Pool: pcfg.ID, Target: target.ID})
			}
			log.Info("target health check succeeded", "pool", pcfg.ID, "target", target.ID)
		} else {
			failed("unexpected response")
			log.Warn("target health check failed", "pool", pcfg.ID, "target", target.ID, "status", resp.StatusCode)
		}
	}
	check()
	if hc.StartupGrace > 0 {
		select {
		case <-time.After(hc.StartupGrace):
		case <-ctx.Done():
			return
		}
	}
	t := time.NewTimer(nextInterval(hc.Interval, hc.Jitter))
	defer t.Stop()
	for {
		select {
		case <-t.C:
			check()
			t.Reset(nextInterval(hc.Interval, hc.Jitter))
		case <-ctx.Done():
			return
		}
	}
}

func nextInterval(base, jitter time.Duration) time.Duration {
	if jitter <= 0 {
		return base
	}
	return base + time.Duration(rand.Int63n(int64(jitter)))
}
