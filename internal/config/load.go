package config

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Compiled struct {
	Config          Config
	Routes          []RouteConfig
	Pools           map[string]BackendPoolConfig
	RateLimits      map[string]RateLimitConfig
	Retries         map[string]RetryPolicyConfig
	Circuits        map[string]CircuitBreakerConfig
	Headers         map[string]HeaderPolicyConfig
	CORS            map[string]CORSConfig
	TrustedNetworks []*net.IPNet
	TrustedIPs      map[string]struct{}
}

func Load(path string) (*Compiled, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

func Parse(b []byte) (*Compiled, error) {
	expanded := os.ExpandEnv(string(b))
	var cfg Config
	dec := yaml.NewDecoder(strings.NewReader(expanded))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return nil, err
	}
	if cfg.ShutdownTimeout == 0 {
		cfg.ShutdownTimeout = 15 * time.Second
	}
	c := &Compiled{
		Config:     cfg,
		Pools:      map[string]BackendPoolConfig{},
		RateLimits: map[string]RateLimitConfig{},
		Retries:    map[string]RetryPolicyConfig{},
		Circuits:   map[string]CircuitBreakerConfig{},
		Headers:    map[string]HeaderPolicyConfig{},
		CORS:       map[string]CORSConfig{},
		TrustedIPs: map[string]struct{}{},
	}
	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}

func HashSecret(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func (c *Compiled) validate() error {
	cfg := &c.Config
	if cfg.Public.Address == "" {
		return errors.New("public.address is required")
	}
	if cfg.Environment != "development" {
		for _, p := range cfg.BackendPools {
			for _, t := range p.Targets {
				u, _ := url.Parse(t.URL)
				if u != nil && u.Scheme == "http" {
					return fmt.Errorf("backend pool %s target %s uses http outside development", p.ID, t.ID)
				}
			}
		}
	}
	if cfg.Admin.Enabled {
		if cfg.Admin.Address == "" {
			return errors.New("admin.address is required when admin is enabled")
		}
		if !strings.HasPrefix(cfg.Admin.Address, "127.") && !strings.HasPrefix(cfg.Admin.Address, "localhost:") && !strings.HasPrefix(cfg.Admin.Address, "[::1]") && cfg.Admin.TokenHash == "" {
			return errors.New("admin.token_hash is required for non-local admin bind")
		}
		if cfg.Admin.MaxRequestBytes <= 0 {
			cfg.Admin.MaxRequestBytes = 1 << 20
		}
	}
	if err := c.compileTrusted(); err != nil {
		return err
	}
	if err := c.compilePolicies(); err != nil {
		return err
	}
	if err := c.compilePools(); err != nil {
		return err
	}
	if err := c.compileRoutes(); err != nil {
		return err
	}
	if err := validateAuth(&cfg.Auth); err != nil {
		return err
	}
	return nil
}

func (c *Compiled) compileTrusted() error {
	for _, raw := range c.Config.TrustedProxies {
		if strings.Contains(raw, "/") {
			_, n, err := net.ParseCIDR(raw)
			if err != nil {
				return fmt.Errorf("trusted proxy %q: %w", raw, err)
			}
			c.TrustedNetworks = append(c.TrustedNetworks, n)
			continue
		}
		ip := net.ParseIP(raw)
		if ip == nil {
			return fmt.Errorf("trusted proxy %q is not an IP or CIDR", raw)
		}
		c.TrustedIPs[ip.String()] = struct{}{}
	}
	return nil
}

func (c *Compiled) compilePolicies() error {
	for _, p := range c.Config.RateLimits {
		if p.ID == "" {
			return errors.New("rate limit id is required")
		}
		if _, ok := c.RateLimits[p.ID]; ok {
			return fmt.Errorf("duplicate rate limit %s", p.ID)
		}
		if p.RequestsPerSecond <= 0 || p.Burst <= 0 {
			return fmt.Errorf("rate limit %s must set positive requests_per_second and burst", p.ID)
		}
		if p.Scope == "" {
			p.Scope = "route"
		}
		if p.MaxIdentities <= 0 {
			p.MaxIdentities = 10000
		}
		if p.IdleExpiration <= 0 {
			p.IdleExpiration = 5 * time.Minute
		}
		if p.RejectionStatus == 0 {
			p.RejectionStatus = http.StatusTooManyRequests
		}
		c.RateLimits[p.ID] = p
	}
	for _, p := range c.Config.RetryPolicies {
		if p.ID == "" {
			return errors.New("retry policy id is required")
		}
		if p.MaxAttempts <= 0 {
			p.MaxAttempts = 1
		}
		if p.MaxAttempts > 5 {
			return fmt.Errorf("retry policy %s exceeds maximum attempts", p.ID)
		}
		if p.InitialDelay < 0 || p.MaxDelay < 0 {
			return fmt.Errorf("retry policy %s has invalid delay", p.ID)
		}
		if p.Multiplier == 0 {
			p.Multiplier = 2
		}
		c.Retries[p.ID] = p
	}
	for _, p := range c.Config.CircuitBreakers {
		if p.ID == "" {
			return errors.New("circuit breaker id is required")
		}
		if p.MinimumRequestVolume <= 0 {
			p.MinimumRequestVolume = 10
		}
		if p.FailureThreshold <= 0 || p.FailureThreshold > 1 {
			return fmt.Errorf("circuit breaker %s has invalid failure_threshold", p.ID)
		}
		if p.ObservationWindow <= 0 || p.OpenDuration <= 0 {
			return fmt.Errorf("circuit breaker %s has invalid durations", p.ID)
		}
		if p.HalfOpenRequestLimit <= 0 {
			p.HalfOpenRequestLimit = 1
		}
		if p.SuccessesRequired <= 0 {
			p.SuccessesRequired = 1
		}
		c.Circuits[p.ID] = p
	}
	for _, p := range c.Config.HeaderPolicies {
		if p.ID == "" {
			return errors.New("header policy id is required")
		}
		if err := validateHeaderPolicy(p); err != nil {
			return err
		}
		c.Headers[p.ID] = p
	}
	for _, p := range c.Config.CORSPolicies {
		if p.ID == "" {
			return errors.New("cors policy id is required")
		}
		if p.AllowCredentials {
			for _, o := range p.AllowedOrigins {
				if o == "*" {
					return fmt.Errorf("cors policy %s cannot use wildcard origin with credentials", p.ID)
				}
			}
		}
		for _, o := range p.AllowedOrigins {
			if o == "*" {
				continue
			}
			u, err := url.Parse(o)
			if err != nil || u.Scheme == "" || u.Host == "" {
				return fmt.Errorf("cors policy %s has invalid origin %q", p.ID, o)
			}
		}
		c.CORS[p.ID] = p
	}
	return nil
}

func (c *Compiled) compilePools() error {
	for _, p := range c.Config.BackendPools {
		if p.ID == "" {
			return errors.New("backend pool id is required")
		}
		if _, ok := c.Pools[p.ID]; ok {
			return fmt.Errorf("duplicate backend pool %s", p.ID)
		}
		if len(p.Targets) == 0 {
			return fmt.Errorf("backend pool %s must contain targets", p.ID)
		}
		if p.Strategy == "" {
			p.Strategy = "round_robin"
		}
		switch p.Strategy {
		case "round_robin", "weighted_round_robin", "least_active", "consistent_hash":
		default:
			return fmt.Errorf("backend pool %s has invalid strategy", p.ID)
		}
		if p.Strategy == "consistent_hash" && p.ConsistentHashHeader == "" {
			return fmt.Errorf("backend pool %s consistent_hash requires consistent_hash_header", p.ID)
		}
		seen := map[string]struct{}{}
		for i := range p.Targets {
			t := &p.Targets[i]
			if t.ID == "" {
				return fmt.Errorf("backend pool %s target id is required", p.ID)
			}
			if _, ok := seen[t.ID]; ok {
				return fmt.Errorf("backend pool %s duplicate target %s", p.ID, t.ID)
			}
			seen[t.ID] = struct{}{}
			u, err := url.Parse(t.URL)
			if err != nil || u.Scheme == "" || u.Host == "" {
				return fmt.Errorf("backend pool %s target %s has invalid url", p.ID, t.ID)
			}
			if u.User != nil {
				return fmt.Errorf("backend pool %s target %s url must not contain credentials", p.ID, t.ID)
			}
			if u.Scheme != "http" && u.Scheme != "https" {
				return fmt.Errorf("backend pool %s target %s has unsupported scheme", p.ID, t.ID)
			}
			if t.Weight <= 0 {
				t.Weight = 1
			}
		}
		if p.HealthCheck.Enabled {
			if p.HealthCheck.Path == "" {
				p.HealthCheck.Path = "/"
			}
			if p.HealthCheck.Method == "" {
				p.HealthCheck.Method = http.MethodGet
			}
			if p.HealthCheck.Interval <= 0 || p.HealthCheck.Timeout <= 0 {
				return fmt.Errorf("backend pool %s health check requires interval and timeout", p.ID)
			}
			if p.HealthCheck.Timeout >= p.HealthCheck.Interval {
				return fmt.Errorf("backend pool %s health check timeout must be less than interval", p.ID)
			}
			if len(p.HealthCheck.ExpectedStatuses) == 0 {
				p.HealthCheck.ExpectedStatuses = []int{http.StatusOK}
			}
			if p.HealthCheck.ConsecutiveFailures <= 0 {
				p.HealthCheck.ConsecutiveFailures = 2
			}
			if p.HealthCheck.ConsecutiveSuccesses <= 0 {
				p.HealthCheck.ConsecutiveSuccesses = 1
			}
		}
		c.Pools[p.ID] = p
	}
	return nil
}

func (c *Compiled) compileRoutes() error {
	seen := map[string]struct{}{}
	for i := range c.Config.Routes {
		r := c.Config.Routes[i]
		if r.ID == "" {
			return errors.New("route id is required")
		}
		if _, ok := seen[r.ID]; ok {
			return fmt.Errorf("duplicate route %s", r.ID)
		}
		seen[r.ID] = struct{}{}
		if !r.Enabled {
			continue
		}
		if r.BackendPool == "" {
			return fmt.Errorf("route %s backend_pool is required", r.ID)
		}
		if _, ok := c.Pools[r.BackendPool]; !ok {
			return fmt.Errorf("route %s references unknown backend pool %s", r.ID, r.BackendPool)
		}
		if r.ExactPath == "" && r.PathPrefix == "" {
			return fmt.Errorf("route %s requires exact_path or path_prefix", r.ID)
		}
		if r.ExactPath != "" && !strings.HasPrefix(r.ExactPath, "/") {
			return fmt.Errorf("route %s exact_path must start with /", r.ID)
		}
		if r.PathPrefix != "" && !strings.HasPrefix(r.PathPrefix, "/") {
			return fmt.Errorf("route %s path_prefix must start with /", r.ID)
		}
		if r.StripPrefix != "" && !strings.HasPrefix(r.StripPrefix, "/") {
			return fmt.Errorf("route %s strip_prefix must start with /", r.ID)
		}
		if err := validateRewrite(r); err != nil {
			return err
		}
		if r.AuthPolicy == "" {
			r.AuthPolicy = "public"
		}
		switch r.AuthPolicy {
		case "public", "api_key", "jwt", "api_key_or_jwt":
		default:
			return fmt.Errorf("route %s has invalid auth_policy", r.ID)
		}
		if r.RateLimitPolicy != "" {
			if _, ok := c.RateLimits[r.RateLimitPolicy]; !ok {
				return fmt.Errorf("route %s references unknown rate limit %s", r.ID, r.RateLimitPolicy)
			}
		}
		if r.RetryPolicy != "" {
			if _, ok := c.Retries[r.RetryPolicy]; !ok {
				return fmt.Errorf("route %s references unknown retry policy %s", r.ID, r.RetryPolicy)
			}
		}
		if r.CircuitBreakerPolicy != "" {
			if _, ok := c.Circuits[r.CircuitBreakerPolicy]; !ok {
				return fmt.Errorf("route %s references unknown circuit breaker %s", r.ID, r.CircuitBreakerPolicy)
			}
		}
		if r.HeaderPolicy != "" {
			if _, ok := c.Headers[r.HeaderPolicy]; !ok {
				return fmt.Errorf("route %s references unknown header policy %s", r.ID, r.HeaderPolicy)
			}
		}
		if r.CORSPolicy != "" {
			if _, ok := c.CORS[r.CORSPolicy]; !ok {
				return fmt.Errorf("route %s references unknown cors policy %s", r.ID, r.CORSPolicy)
			}
		}
		for _, m := range r.Methods {
			if m != strings.ToUpper(m) {
				return fmt.Errorf("route %s method %s must be uppercase", r.ID, m)
			}
		}
		c.Routes = append(c.Routes, r)
	}
	sort.SliceStable(c.Routes, func(i, j int) bool {
		a, b := c.Routes[i], c.Routes[j]
		if a.Priority != b.Priority {
			return a.Priority > b.Priority
		}
		if (len(a.Hosts) > 0) != (len(b.Hosts) > 0) {
			return len(a.Hosts) > 0
		}
		if (a.ExactPath != "") != (b.ExactPath != "") {
			return a.ExactPath != ""
		}
		if len(a.PathPrefix) != len(b.PathPrefix) {
			return len(a.PathPrefix) > len(b.PathPrefix)
		}
		if len(a.Methods) != len(b.Methods) {
			return len(a.Methods) > len(b.Methods)
		}
		return a.ID < b.ID
	})
	for i := 0; i < len(c.Routes); i++ {
		for j := i + 1; j < len(c.Routes); j++ {
			if ambiguous(c.Routes[i], c.Routes[j]) {
				return fmt.Errorf("routes %s and %s are ambiguous or one is unreachable", c.Routes[i].ID, c.Routes[j].ID)
			}
		}
	}
	return nil
}

func validateAuth(a *AuthConfig) error {
	if a.APIKeyHeader == "" {
		a.APIKeyHeader = "X-API-Key"
	}
	if isHopHeader(a.APIKeyHeader) {
		return errors.New("api key header cannot be hop-by-hop")
	}
	seen := map[string]struct{}{}
	for _, k := range a.APIKeys {
		if k.ID == "" || k.Hash == "" {
			return errors.New("api key id and hash are required")
		}
		if _, ok := seen[k.ID]; ok {
			return fmt.Errorf("duplicate api key %s", k.ID)
		}
		seen[k.ID] = struct{}{}
		if len(k.Hash) != 64 {
			return fmt.Errorf("api key %s hash must be sha256 hex", k.ID)
		}
	}
	for _, alg := range a.JWT.AllowedAlgorithms {
		switch alg {
		case "HS256", "HS384", "HS512", "RS256", "RS384", "RS512", "ES256", "ES384", "ES512":
		default:
			return fmt.Errorf("jwt algorithm %s is not allowed", alg)
		}
	}
	if a.JWT.JWKS.Enabled {
		u, err := url.Parse(a.JWT.JWKS.URL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" {
			return errors.New("jwks.url must be https")
		}
		if !contains(a.JWT.JWKS.AllowedHosts, u.Hostname()) {
			return errors.New("jwks hostname must be allowlisted")
		}
		if a.JWT.JWKS.Timeout <= 0 {
			a.JWT.JWKS.Timeout = 3 * time.Second
		}
		if a.JWT.JWKS.CacheTTL <= 0 {
			a.JWT.JWKS.CacheTTL = 5 * time.Minute
		}
		if a.JWT.JWKS.ResponseLimit <= 0 {
			a.JWT.JWKS.ResponseLimit = 1 << 20
		}
	}
	return nil
}

func validateRewrite(r RouteConfig) error {
	samples := []string{r.ExactPath, r.PathPrefix, path.Join(r.PathPrefix, "x")}
	for _, in := range samples {
		if in == "" {
			continue
		}
		out := in
		if r.StripPrefix != "" {
			if !strings.HasPrefix(out, r.StripPrefix) {
				return fmt.Errorf("route %s strip_prefix is not accepted by matcher", r.ID)
			}
			out = strings.TrimPrefix(out, r.StripPrefix)
			if out == "" {
				out = "/"
			}
		}
		if r.PathRewrite != "" {
			if !strings.HasPrefix(r.PathRewrite, "/") {
				return fmt.Errorf("route %s path_rewrite must start with /", r.ID)
			}
			out = path.Join(r.PathRewrite, out)
		}
		clean := path.Clean("/" + strings.TrimPrefix(out, "/"))
		if hasDotDot(out) || hasDotDot(clean) || collapseUnexpected(out, clean) {
			return fmt.Errorf("route %s rewrite can escape intended path space", r.ID)
		}
	}
	return nil
}

func hasDotDot(p string) bool {
	for _, part := range strings.Split(p, "/") {
		if part == ".." {
			return true
		}
	}
	return false
}

func collapseUnexpected(raw, clean string) bool {
	rawParts := strings.Split(strings.Trim(raw, "/"), "/")
	cleanParts := strings.Split(strings.Trim(clean, "/"), "/")
	for _, p := range rawParts {
		if p == "." || p == ".." {
			return true
		}
	}
	return len(rawParts) > 0 && len(cleanParts) > 0 && rawParts[0] != cleanParts[0]
}

func ambiguous(a, b RouteConfig) bool {
	if a.Priority != b.Priority {
		return false
	}
	if !setsOverlap(a.Hosts, b.Hosts) || !setsOverlap(a.Methods, b.Methods) {
		return false
	}
	if a.ExactPath != "" && b.ExactPath != "" {
		return a.ExactPath == b.ExactPath
	}
	ap := a.PathPrefix
	if ap == "" {
		ap = a.ExactPath
	}
	bp := b.PathPrefix
	if bp == "" {
		bp = b.ExactPath
	}
	return ap != "" && bp != "" && (strings.HasPrefix(ap, bp) || strings.HasPrefix(bp, ap))
}

func setsOverlap(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return true
	}
	for _, x := range a {
		for _, y := range b {
			if strings.EqualFold(x, y) {
				return true
			}
		}
	}
	return false
}

func validateHeaderPolicy(p HeaderPolicyConfig) error {
	total := 0
	for _, group := range []map[string]string{p.AddRequest, p.SetRequest, p.AddResponse, p.SetResponse} {
		for k, v := range group {
			total++
			if len(k) > 128 || len(v) > 8192 || strings.ContainsAny(v, "\r\n") {
				return fmt.Errorf("header policy %s has invalid header %s", p.ID, k)
			}
			if isHopHeader(k) {
				return fmt.Errorf("header policy %s cannot manipulate hop-by-hop header %s", p.ID, k)
			}
		}
	}
	for _, k := range append(p.RemoveRequest, p.RemoveResponse...) {
		total++
		if len(k) > 128 || isHopHeader(k) {
			return fmt.Errorf("header policy %s cannot remove protected header %s", p.ID, k)
		}
	}
	if total > 100 {
		return fmt.Errorf("header policy %s has too many configured headers", p.ID)
	}
	return nil
}

func isHopHeader(k string) bool {
	switch http.CanonicalHeaderKey(k) {
	case "Connection", "Proxy-Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization", "Te", "Trailer", "Transfer-Encoding", "Upgrade":
		return true
	default:
		return false
	}
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if strings.EqualFold(v, x) {
			return true
		}
	}
	return false
}
