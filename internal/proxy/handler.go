package proxy

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"math"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"strings"
	"time"

	"edgeflow-gateway/internal/auth"
	"edgeflow-gateway/internal/config"
	"edgeflow-gateway/internal/lb"
	"edgeflow-gateway/internal/limit"
	"edgeflow-gateway/internal/metrics"
	"edgeflow-gateway/internal/state"
	"edgeflow-gateway/internal/traffic"
)

type Runtime interface {
	Compiled() *config.Compiled
	Auth() *auth.Manager
	Limits() *limit.Registry
	Pool(id string) *lb.Pool
	Circuit(routeID string) *state.Circuit
	Metrics() *metrics.Metrics
	Traffic() *traffic.Recorder
	Logger() *slog.Logger
}

type Handler struct {
	rt Runtime
}

type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
}

type readCloser struct {
	io.Reader
	io.Closer
}

var errRetryStatus = errors.New("upstream returned a retryable status")

func New(rt Runtime) *Handler {
	return &Handler{rt: rt}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	cfg := h.rt.Compiled()
	route, ok := Match(r, cfg.Routes)
	if !ok {
		h.rt.Traffic().RecordUnmatched()
		http.NotFound(w, r)
		return
	}
	requestID := requestID(r)
	r.Header.Set("X-Request-ID", requestID)
	sw := &statusWriter{ResponseWriter: w, status: 200}
	trace := h.rt.Traffic().Begin(traffic.Request{RequestID: requestID, StartedAt: start, Route: route.ID, Pool: route.BackendPool, Method: r.Method, Path: path.Clean(r.URL.Path)})
	defer func() {
		trace.End(sw.status)
		h.rt.Metrics().Observe(route.ID, r.Method, sw.status, start)
		h.rt.Logger().Info("request completed", "request_id", requestID, "route", route.ID, "method", r.Method, "path", path.Clean(r.URL.Path), "status", sw.status, "duration", time.Since(start).String())
	}()
	if route.CORSPolicy != "" && h.handleCORS(sw, r, cfg.CORS[route.CORSPolicy]) {
		trace.Step(traffic.Step{Stage: traffic.StageCORS, Outcome: traffic.Passed, Detail: route.CORSPolicy})
		return
	}
	if route.RequestBodyLimit > 0 {
		r.Body = http.MaxBytesReader(sw, r.Body, route.RequestBodyLimit)
	}
	id, err := h.rt.Auth().Authenticate(r, route.ID, route.AuthPolicy)
	if err != nil {
		h.rt.Metrics().AuthFailures.WithLabelValues(route.ID).Inc()
		trace.Step(traffic.Step{Stage: traffic.StageAuth, Outcome: traffic.Refused, Detail: route.AuthPolicy})
		http.Error(sw, "authentication failed", http.StatusUnauthorized)
		sw.status = http.StatusUnauthorized
		return
	}
	trace.Step(traffic.Step{Stage: traffic.StageAuth, Outcome: traffic.Passed, Detail: id.Type})
	if route.RateLimitPolicy != "" {
		policy := cfg.RateLimits[route.RateLimitPolicy]
		identity := rateIdentity(policy.Scope, id, route.ID, ClientIP(r, cfg))
		allowed, status, remaining := h.rt.Limits().Allow(policy, identity)
		if policy.ResponseHeaders {
			sw.Header().Set("RateLimit-Remaining", strconvI(remaining))
			sw.Header().Set("RateLimit-Limit", strconvI(policy.Burst))
		}
		if !allowed {
			h.rt.Metrics().RateRejected.WithLabelValues(policy.ID).Inc()
			trace.Step(traffic.Step{Stage: traffic.StageLimit, Outcome: traffic.Refused, Detail: policy.ID})
			h.rt.Traffic().EmitOncePerMinute(traffic.Event{Kind: traffic.LimitReached, Route: route.ID, Detail: policy.ID})
			http.Error(sw, "rate limit exceeded", status)
			sw.status = status
			return
		}
		trace.Step(traffic.Step{Stage: traffic.StageLimit, Outcome: traffic.Passed, Detail: policy.ID})
	}
	circuit := h.rt.Circuit(route.ID)
	if circuit != nil && !circuit.Allow() {
		trace.Step(traffic.Step{Stage: traffic.StageCircuit, Outcome: traffic.Refused, Detail: string(circuit.State())})
		http.Error(sw, "upstream unavailable", http.StatusServiceUnavailable)
		sw.status = http.StatusServiceUnavailable
		return
	}
	if circuit != nil {
		trace.Step(traffic.Step{Stage: traffic.StageCircuit, Outcome: traffic.Passed, Detail: string(circuit.State())})
	}
	attempts := 1
	if route.RetryPolicy != "" {
		attempts = cfg.Retries[route.RetryPolicy].MaxAttempts
	}
	var lastStatus int
	var lastErr error
	var body []byte
	if attempts > 1 && r.Body != nil {
		limit := cfg.Retries[route.RetryPolicy].BodyBufferLimit
		if limit <= 0 {
			limit = 1 << 20
		}
		body, lastErr = io.ReadAll(io.LimitReader(r.Body, limit+1))
		if lastErr != nil {
			trace.Step(traffic.Step{Stage: traffic.StageBody, Outcome: traffic.Refused})
			http.Error(sw, "request body too large or unreadable", http.StatusRequestEntityTooLarge)
			return
		}
		if int64(len(body)) > limit {
			// Too large to replay: send it once, including the part already read.
			attempts = 1
			r.Body = readCloser{io.MultiReader(bytes.NewReader(body), r.Body), r.Body}
			body = nil
		}
	}
	ctx := r.Context()
	if route.Timeout > 0 && !(route.WebSocket && r.Header.Get("Upgrade") != "") {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, route.Timeout)
		defer cancel()
	}
	for attempt := 1; attempt <= attempts; attempt++ {
		if len(body) > 0 {
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		req := r.WithContext(ctx)
		var step traffic.Step
		lastStatus, step, lastErr = h.proxyOnce(sw, req, route, id, attempt, attempts)
		trace.Step(step)
		if !shouldRetry(r, cfg, route, attempt, attempts, lastStatus, lastErr) {
			break
		}
		h.rt.Metrics().Retries.WithLabelValues(route.ID).Inc()
		select {
		case <-time.After(retryDelay(cfg.Retries[route.RetryPolicy], attempt)):
		case <-ctx.Done():
		}
		trace.Step(traffic.Step{Stage: traffic.StageWait, Outcome: traffic.Passed})
	}
	if circuit != nil {
		circuit.Observe(lastErr == nil && lastStatus < 500)
	}
	if errors.Is(lastErr, context.Canceled) {
		sw.status = statusClientClosed
	}
	if lastErr != nil && !errors.Is(lastErr, context.Canceled) {
		h.rt.Metrics().ProxyErrors.WithLabelValues(route.ID, "upstream").Inc()
		http.Error(sw, "upstream error", http.StatusBadGateway)
		sw.status = http.StatusBadGateway
	}
}

func (h *Handler) proxyOnce(w *statusWriter, r *http.Request, route config.RouteConfig, id *auth.Identity, attempt, attempts int) (int, traffic.Step, error) {
	pool := h.rt.Pool(route.BackendPool)
	if pool == nil {
		return http.StatusBadGateway, noTarget("pool_missing"), errors.New("pool missing")
	}
	key := ""
	if pool.HashHeader != "" {
		key = r.Header.Get(pool.HashHeader)
	}
	target, err := pool.Select(key)
	if err != nil {
		return http.StatusServiceUnavailable, noTarget("no_healthy_target"), err
	}
	defer target.Dec()
	start := time.Now()
	poolCfg := h.rt.Compiled().Pools[route.BackendPool]
	var proxyErr error
	var upstreamStatus int
	proxy := &httputil.ReverseProxy{
		Transport: pool.Transport,
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.Out.URL = joinURL(target.URL, rewritePath(pr.In.URL.Path, route))
			pr.Out.URL.RawQuery = pr.In.URL.RawQuery
			upgrade := pr.Out.Header.Get("Upgrade")
			pr.Out.Header = pr.In.Header.Clone()
			removeHop(pr.Out.Header)
			if route.WebSocket && upgrade != "" {
				pr.Out.Header.Set("Connection", "Upgrade")
				pr.Out.Header.Set("Upgrade", upgrade)
			}
			AppendForwarded(pr.Out, ClientIP(pr.In, h.rt.Compiled()))
			pr.Out.Host = target.URL.Host
			auth.ForwardIdentityHeaders(pr.Out.Header, id, h.rt.Compiled().Config.Auth.JWT.ForwardClaims)
			applyRequestHeaders(pr.Out.Header, h.rt.Compiled(), route)
		},
		ModifyResponse: func(resp *http.Response) error {
			upstreamStatus = resp.StatusCode
			// Nothing has reached the client yet, so this response can still be dropped.
			if shouldRetry(r, h.rt.Compiled(), route, attempt, attempts, resp.StatusCode, nil) {
				return errRetryStatus
			}
			if resp.StatusCode != http.StatusSwitchingProtocols {
				removeHop(resp.Header)
			}
			applyResponseHeaders(resp.Header, h.rt.Compiled(), route)
			w.status = resp.StatusCode
			if route.ResponseBodyLimit > 0 && resp.ContentLength > route.ResponseBodyLimit {
				return errors.New("response body too large")
			}
			return nil
		},
		ErrorHandler: func(rw http.ResponseWriter, req *http.Request, err error) {
			proxyErr = err
		},
		FlushInterval: poolCfg.FlushInterval,
	}
	proxy.ServeHTTP(w, r)
	h.rt.Metrics().UpstreamDuration.WithLabelValues(route.ID, target.ID).Observe(time.Since(start).Seconds())
	return w.status, attemptStep(target.ID, upstreamStatus, proxyErr), proxyErr
}

func Match(r *http.Request, routes []config.RouteConfig) (config.RouteConfig, bool) {
	for _, route := range routes {
		if !route.Enabled {
			continue
		}
		if len(route.Hosts) > 0 && !stringIn(route.Hosts, hostOnly(r.Host)) {
			continue
		}
		if route.ExactPath != "" && path.Clean(r.URL.Path) != route.ExactPath {
			continue
		}
		if route.PathPrefix != "" && !strings.HasPrefix(path.Clean(r.URL.Path), route.PathPrefix) {
			continue
		}
		if len(route.Methods) > 0 && !stringIn(route.Methods, r.Method) {
			continue
		}
		ok := true
		for k, v := range route.Headers {
			if r.Header.Get(k) != v {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		for k, v := range route.Query {
			if r.URL.Query().Get(k) != v {
				ok = false
				break
			}
		}
		if ok {
			return route, true
		}
	}
	return config.RouteConfig{}, false
}

func rewritePath(p string, r config.RouteConfig) string {
	out := path.Clean(p)
	if r.StripPrefix != "" {
		out = strings.TrimPrefix(out, r.StripPrefix)
		if out == "" {
			out = "/"
		}
	}
	if r.PathRewrite != "" {
		out = path.Join(r.PathRewrite, out)
	}
	return path.Clean("/" + strings.TrimPrefix(out, "/"))
}

func joinURL(base *url.URL, p string) *url.URL {
	u := *base
	u.Path = path.Join(base.Path, p)
	if strings.HasSuffix(p, "/") && !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	return &u
}

func shouldRetry(r *http.Request, cfg *config.Compiled, route config.RouteConfig, attempt, attempts, status int, err error) bool {
	if attempt >= attempts || route.RetryPolicy == "" {
		return false
	}
	p := cfg.Retries[route.RetryPolicy]
	if !safeMethod(r.Method) {
		if !p.RetryUnsafeMethods || r.Header.Get("Idempotency-Key") == "" {
			return false
		}
	}
	if errors.Is(err, errRetryStatus) {
		return true
	}
	if err != nil {
		return p.RetryTransportErrors && !errors.Is(err, context.Canceled)
	}
	for _, s := range p.RetryStatuses {
		if s == status {
			return true
		}
	}
	return false
}

func retryDelay(p config.RetryPolicyConfig, attempt int) time.Duration {
	d := time.Duration(float64(p.InitialDelay) * math.Pow(p.Multiplier, float64(attempt-1)))
	if p.MaxDelay > 0 && d > p.MaxDelay {
		d = p.MaxDelay
	}
	if p.Jitter > 0 {
		d += mathrand.N(p.Jitter)
	}
	return d
}

func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions || m == http.MethodTrace
}

func rateIdentity(scope string, id *auth.Identity, routeID, ip string) string {
	switch scope {
	case "global":
		return "global"
	case "api_key", "authenticated_subject":
		if id != nil && id.RateLimitIdentity != "" {
			return id.RateLimitIdentity
		}
		if id != nil {
			return id.Subject
		}
	case "client_ip":
		return ip
	}
	return routeID
}

func requestID(r *http.Request) string {
	v := r.Header.Get("X-Request-ID")
	if len(v) > 0 && len(v) <= 128 && !strings.ContainsAny(v, "\r\n") {
		return v
	}
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func removeHop(h http.Header) {
	for _, k := range []string{"Connection", "Proxy-Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization", "Te", "Trailer", "Transfer-Encoding", "Upgrade"} {
		h.Del(k)
	}
}

func applyRequestHeaders(h http.Header, c *config.Compiled, r config.RouteConfig) {
	p, ok := c.Headers[r.HeaderPolicy]
	if !ok {
		return
	}
	for _, k := range p.RemoveRequest {
		h.Del(k)
	}
	for k, v := range p.SetRequest {
		h.Set(k, v)
	}
	for k, v := range p.AddRequest {
		h.Add(k, v)
	}
}

func applyResponseHeaders(h http.Header, c *config.Compiled, r config.RouteConfig) {
	p, ok := c.Headers[r.HeaderPolicy]
	if !ok {
		return
	}
	for _, k := range p.RemoveResponse {
		h.Del(k)
	}
	for k, v := range p.SetResponse {
		h.Set(k, v)
	}
	for k, v := range p.AddResponse {
		h.Add(k, v)
	}
}

func (h *Handler) handleCORS(w http.ResponseWriter, r *http.Request, p config.CORSConfig) bool {
	origin := r.Header.Get("Origin")
	if origin == "" || !originAllowed(origin, p.AllowedOrigins) {
		return false
	}
	w.Header().Add("Vary", "Origin")
	w.Header().Set("Access-Control-Allow-Origin", origin)
	if p.AllowCredentials {
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	if len(p.ExposedHeaders) > 0 {
		w.Header().Set("Access-Control-Expose-Headers", strings.Join(p.ExposedHeaders, ", "))
	}
	if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
		w.Header().Add("Vary", "Access-Control-Request-Method")
		w.Header().Add("Vary", "Access-Control-Request-Headers")
		w.Header().Set("Access-Control-Allow-Methods", strings.Join(p.AllowedMethods, ", "))
		w.Header().Set("Access-Control-Allow-Headers", strings.Join(p.AllowedHeaders, ", "))
		if p.MaxAge > 0 {
			w.Header().Set("Access-Control-Max-Age", strconvI(int(p.MaxAge.Seconds())))
		}
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

func originAllowed(origin string, allowed []string) bool {
	for _, v := range allowed {
		if v == "*" || v == origin {
			return true
		}
	}
	return false
}

func hostOnly(host string) string {
	h, _, err := net.SplitHostPort(host)
	if err == nil {
		return h
	}
	return host
}

func stringIn(xs []string, v string) bool {
	for _, x := range xs {
		if strings.EqualFold(x, v) {
			return true
		}
	}
	return false
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach Flush and Hijack.
func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *statusWriter) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	w.bytes += int64(n)
	return n, err
}

func strconvI(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
