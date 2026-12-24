package gateway

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"edgeflow-gateway/internal/auth"
	"edgeflow-gateway/internal/config"
	"edgeflow-gateway/internal/health"
	"edgeflow-gateway/internal/lb"
	"edgeflow-gateway/internal/limit"
	"edgeflow-gateway/internal/metrics"
	"edgeflow-gateway/internal/proxy"
	"edgeflow-gateway/internal/state"
)

type Gateway struct {
	path     string
	log      *slog.Logger
	mu       sync.Mutex
	current  atomic.Value
	version  atomic.Int64
	reloadMu sync.Mutex
	public   *http.Server
	admin    *http.Server
}

type Snapshot struct {
	compiled *config.Compiled
	auth     *auth.Manager
	limits   *limit.Registry
	pools    map[string]*lb.Pool
	circuits map[string]*state.Circuit
	health   *health.Manager
	metrics  *metrics.Metrics
	log      *slog.Logger
}

func New(path string, log *slog.Logger) (*Gateway, error) {
	g := &Gateway{path: path, log: log}
	s, err := build(path, log)
	if err != nil {
		return nil, err
	}
	g.current.Store(s)
	g.version.Store(1)
	return g, nil
}

func (g *Gateway) Run(ctx context.Context) error {
	s := g.snapshot()
	cfg := s.compiled.Config
	g.public = &http.Server{
		Addr:              cfg.Public.Address,
		Handler:           proxy.New(s),
		ReadHeaderTimeout: cfg.Public.ReadHeaderTimeout,
		ReadTimeout:       cfg.Public.ReadTimeout,
		WriteTimeout:      cfg.Public.WriteTimeout,
		IdleTimeout:       cfg.Public.IdleTimeout,
		MaxHeaderBytes:    cfg.Public.MaxHeaderBytes,
	}
	if cfg.Admin.Enabled {
		g.admin = &http.Server{
			Addr:              cfg.Admin.Address,
			Handler:           g.adminHandler(),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       30 * time.Second,
			MaxHeaderBytes:    1 << 20,
		}
		go func() {
			if cfg.Admin.TLS.Enabled {
				_ = g.admin.ListenAndServeTLS(cfg.Admin.TLS.CertFile, cfg.Admin.TLS.KeyFile)
			} else {
				_ = g.admin.ListenAndServe()
			}
		}()
	}
	if cfg.Reload.PollEnabled {
		go g.pollReload(ctx, cfg.Reload.PollInterval, cfg.Reload.Debounce)
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGHUP)
	go func() {
		for {
			select {
			case <-sig:
				_ = g.Reload()
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		_ = g.public.Shutdown(shutdownCtx)
		if g.admin != nil {
			_ = g.admin.Shutdown(shutdownCtx)
		}
		g.snapshot().health.Stop()
		g.snapshot().limits.Stop()
	}()
	if cfg.Public.TLS.Enabled {
		return g.public.ListenAndServeTLS(cfg.Public.TLS.CertFile, cfg.Public.TLS.KeyFile)
	}
	return g.public.ListenAndServe()
}

func (g *Gateway) Reload() error {
	g.reloadMu.Lock()
	defer g.reloadMu.Unlock()
	old := g.snapshot()
	next, err := buildNoHealth(g.path, g.log)
	if err != nil {
		old.metrics.Reloads.WithLabelValues("failure").Inc()
		g.log.Error("configuration reload failed", "error", err)
		return err
	}
	old.health.Stop()
	next.health = health.Start(next.compiled, next.pools, g.log)
	g.current.Store(next)
	g.version.Add(1)
	old.limits.Stop()
	old.metrics.Reloads.WithLabelValues("success").Inc()
	g.log.Info("configuration reload succeeded", "version", g.version.Load())
	return nil
}

func build(path string, log *slog.Logger) (*Snapshot, error) {
	s, err := buildNoHealth(path, log)
	if err != nil {
		return nil, err
	}
	s.health = health.Start(s.compiled, s.pools, log)
	return s, nil
}

func buildNoHealth(path string, log *slog.Logger) (*Snapshot, error) {
	c, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	am, err := auth.New(c.Config.Auth)
	if err != nil {
		return nil, err
	}
	s := &Snapshot{compiled: c, auth: am, limits: limit.NewRegistry(), pools: map[string]*lb.Pool{}, circuits: map[string]*state.Circuit{}, metrics: metrics.New(), log: log}
	for _, pcfg := range c.Pools {
		p, err := lb.NewPool(pcfg)
		if err != nil {
			return nil, err
		}
		s.pools[pcfg.ID] = p
	}
	for _, route := range c.Routes {
		if route.CircuitBreakerPolicy == "" {
			continue
		}
		key := route.CircuitBreakerPolicy + ":" + route.ID
		s.circuits[key] = state.NewCircuit(key, c.Circuits[route.CircuitBreakerPolicy], log)
	}
	return s, nil
}

func (g *Gateway) snapshot() *Snapshot {
	return g.current.Load().(*Snapshot)
}

func (s *Snapshot) Compiled() *config.Compiled {
	return s.compiled
}

func (s *Snapshot) Auth() *auth.Manager {
	return s.auth
}

func (s *Snapshot) Limits() *limit.Registry {
	return s.limits
}

func (s *Snapshot) Pool(id string) *lb.Pool {
	return s.pools[id]
}

func (s *Snapshot) Circuit(id string) *state.Circuit {
	for _, c := range s.circuits {
		if c != nil && len(id) > 0 && stringsHasCircuit(c, id) {
			return c
		}
	}
	return nil
}

func (s *Snapshot) Metrics() *metrics.Metrics {
	return s.metrics
}

func (s *Snapshot) Logger() *slog.Logger {
	return s.log
}

func stringsHasCircuit(c *state.Circuit, id string) bool {
	snap := c.Snapshot()
	cid, _ := snap["id"].(string)
	return len(cid) >= len(id) && cid[:len(id)] == id
}

func (g *Gateway) Status() map[string]any {
	s := g.snapshot()
	return map[string]any{
		"version":     g.version.Load(),
		"routes":      len(s.compiled.Routes),
		"pools":       len(s.pools),
		"state_scope": "in_process_per_replica",
	}
}

func (g *Gateway) adminAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg := g.snapshot().compiled.Config.Admin
		r.Body = http.MaxBytesReader(w, r.Body, cfg.MaxRequestBytes)
		if cfg.TokenHash != "" {
			token := stringsTrimBearer(r.Header.Get("Authorization"))
			if token == "" {
				token = r.Header.Get("X-EdgeFlow-Admin-Token")
			}
			sum := sha256.Sum256([]byte(token))
			got := hex.EncodeToString(sum[:])
			if subtle.ConstantTimeCompare([]byte(got), []byte(cfg.TokenHash)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		if cfg.RateLimit.RequestsPerSecond > 0 && cfg.RateLimit.Burst > 0 {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				host = r.RemoteAddr
			}
			policy := cfg.RateLimit
			if policy.ID == "" {
				policy.ID = "admin"
			}
			if policy.MaxIdentities == 0 {
				policy.MaxIdentities = 1024
			}
			if policy.IdleExpiration == 0 {
				policy.IdleExpiration = time.Minute
			}
			if policy.RejectionStatus == 0 {
				policy.RejectionStatus = http.StatusTooManyRequests
			}
			ok, status, _ := g.snapshot().limits.Allow(policy, host)
			if !ok {
				http.Error(w, "rate limit exceeded", status)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (g *Gateway) pollReload(ctx context.Context, interval, debounce time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	if debounce <= 0 {
		debounce = time.Second
	}
	var last time.Time
	if st, err := os.Stat(g.path); err == nil {
		last = st.ModTime()
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			st, err := os.Stat(g.path)
			if err != nil || !st.ModTime().After(last) {
				continue
			}
			last = st.ModTime()
			timer := time.NewTimer(debounce)
			select {
			case <-timer.C:
				_ = g.Reload()
			case <-ctx.Done():
				timer.Stop()
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func stringsTrimBearer(v string) string {
	if len(v) > 7 && v[:7] == "Bearer " {
		return v[7:]
	}
	return ""
}
