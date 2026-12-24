package config

import "time"

type Config struct {
	Environment     string                 `yaml:"environment"`
	Public          ListenerConfig         `yaml:"public"`
	Admin           AdminConfig            `yaml:"admin"`
	Metrics         MetricsConfig          `yaml:"metrics"`
	Logging         LoggingConfig          `yaml:"logging"`
	ShutdownTimeout time.Duration          `yaml:"shutdown_timeout"`
	TrustedProxies  []string               `yaml:"trusted_proxies"`
	Routes          []RouteConfig          `yaml:"routes"`
	BackendPools    []BackendPoolConfig    `yaml:"backend_pools"`
	RateLimits      []RateLimitConfig      `yaml:"rate_limits"`
	RetryPolicies   []RetryPolicyConfig    `yaml:"retry_policies"`
	CircuitBreakers []CircuitBreakerConfig `yaml:"circuit_breakers"`
	HeaderPolicies  []HeaderPolicyConfig   `yaml:"header_policies"`
	CORSPolicies    []CORSConfig           `yaml:"cors_policies"`
	Auth            AuthConfig             `yaml:"auth"`
	Reload          ReloadConfig           `yaml:"reload"`
}

type ListenerConfig struct {
	Address           string        `yaml:"address"`
	TLS               TLSConfig     `yaml:"tls"`
	MaxHeaderBytes    int           `yaml:"max_header_bytes"`
	ReadHeaderTimeout time.Duration `yaml:"read_header_timeout"`
	ReadTimeout       time.Duration `yaml:"read_timeout"`
	WriteTimeout      time.Duration `yaml:"write_timeout"`
	IdleTimeout       time.Duration `yaml:"idle_timeout"`
}

type TLSConfig struct {
	Enabled          bool     `yaml:"enabled"`
	CertFile         string   `yaml:"cert_file"`
	KeyFile          string   `yaml:"key_file"`
	MinVersion       string   `yaml:"min_version"`
	ClientCAFile     string   `yaml:"client_ca_file"`
	RequireClientTLS bool     `yaml:"require_client_tls"`
	CustomCAFile     string   `yaml:"custom_ca_file"`
	ClientCertFile   string   `yaml:"client_cert_file"`
	ClientKeyFile    string   `yaml:"client_key_file"`
	ServerName       string   `yaml:"server_name"`
	AllowedHosts     []string `yaml:"allowed_hosts"`
}

type AdminConfig struct {
	Enabled         bool            `yaml:"enabled"`
	Address         string          `yaml:"address"`
	TLS             TLSConfig       `yaml:"tls"`
	TokenHash       string          `yaml:"token_hash"`
	MaxRequestBytes int64           `yaml:"max_request_bytes"`
	RateLimit       RateLimitConfig `yaml:"rate_limit"`
}

type MetricsConfig struct {
	Enabled bool `yaml:"enabled"`
}

type LoggingConfig struct {
	Level string `yaml:"level"`
}

type ReloadConfig struct {
	PollEnabled  bool          `yaml:"poll_enabled"`
	PollInterval time.Duration `yaml:"poll_interval"`
	Debounce     time.Duration `yaml:"debounce"`
}

type RouteConfig struct {
	ID                   string            `yaml:"id"`
	Enabled              bool              `yaml:"enabled"`
	Hosts                []string          `yaml:"hosts"`
	ExactPath            string            `yaml:"exact_path"`
	PathPrefix           string            `yaml:"path_prefix"`
	Methods              []string          `yaml:"methods"`
	Headers              map[string]string `yaml:"headers"`
	Query                map[string]string `yaml:"query"`
	Priority             int               `yaml:"priority"`
	BackendPool          string            `yaml:"backend_pool"`
	PathRewrite          string            `yaml:"path_rewrite"`
	StripPrefix          string            `yaml:"strip_prefix"`
	Timeout              time.Duration     `yaml:"timeout"`
	AuthPolicy           string            `yaml:"auth_policy"`
	RateLimitPolicy      string            `yaml:"rate_limit_policy"`
	RetryPolicy          string            `yaml:"retry_policy"`
	CircuitBreakerPolicy string            `yaml:"circuit_breaker_policy"`
	RequestBodyLimit     int64             `yaml:"request_body_limit"`
	ResponseBodyLimit    int64             `yaml:"response_body_limit"`
	HeaderPolicy         string            `yaml:"header_policy"`
	CORSPolicy           string            `yaml:"cors_policy"`
	WebSocket            bool              `yaml:"websocket"`
}

type BackendPoolConfig struct {
	ID                    string            `yaml:"id"`
	Targets               []TargetConfig    `yaml:"targets"`
	Strategy              string            `yaml:"strategy"`
	ConsistentHashHeader  string            `yaml:"consistent_hash_header"`
	HealthCheck           HealthCheckConfig `yaml:"health_check"`
	MaxIdleConnections    int               `yaml:"max_idle_connections"`
	MaxConnectionsPerHost int               `yaml:"max_connections_per_host"`
	IdleConnectionTimeout time.Duration     `yaml:"idle_connection_timeout"`
	DialTimeout           time.Duration     `yaml:"dial_timeout"`
	TLSHandshakeTimeout   time.Duration     `yaml:"tls_handshake_timeout"`
	ResponseHeaderTimeout time.Duration     `yaml:"response_header_timeout"`
	TLS                   TLSConfig         `yaml:"tls"`
	HostHeader            string            `yaml:"host_header"`
	ForwardedHeaders      bool              `yaml:"forwarded_headers"`
	FlushInterval         time.Duration     `yaml:"flush_interval"`
}

type TargetConfig struct {
	ID      string `yaml:"id"`
	URL     string `yaml:"url"`
	Weight  int    `yaml:"weight"`
	Enabled bool   `yaml:"enabled"`
}

type HealthCheckConfig struct {
	Enabled              bool              `yaml:"enabled"`
	Path                 string            `yaml:"path"`
	Method               string            `yaml:"method"`
	Interval             time.Duration     `yaml:"interval"`
	Timeout              time.Duration     `yaml:"timeout"`
	ExpectedStatuses     []int             `yaml:"expected_statuses"`
	BodyContains         string            `yaml:"body_contains"`
	ConsecutiveFailures  int               `yaml:"consecutive_failures"`
	ConsecutiveSuccesses int               `yaml:"consecutive_successes"`
	Jitter               time.Duration     `yaml:"jitter"`
	StartupGrace         time.Duration     `yaml:"startup_grace"`
	ProtectedHeaders     map[string]string `yaml:"protected_headers"`
}

type RateLimitConfig struct {
	ID                string        `yaml:"id"`
	Scope             string        `yaml:"scope"`
	RequestsPerSecond float64       `yaml:"requests_per_second"`
	Burst             int           `yaml:"burst"`
	MaxIdentities     int           `yaml:"max_identities"`
	IdleExpiration    time.Duration `yaml:"idle_expiration"`
	RejectionStatus   int           `yaml:"rejection_status"`
	ResponseHeaders   bool          `yaml:"response_headers"`
}

type RetryPolicyConfig struct {
	ID                    string        `yaml:"id"`
	MaxAttempts           int           `yaml:"max_attempts"`
	InitialDelay          time.Duration `yaml:"initial_delay"`
	MaxDelay              time.Duration `yaml:"max_delay"`
	Multiplier            float64       `yaml:"multiplier"`
	Jitter                time.Duration `yaml:"jitter"`
	RetryStatuses         []int         `yaml:"retry_statuses"`
	RetryTransportErrors  bool          `yaml:"retry_transport_errors"`
	RetryUnsafeMethods    bool          `yaml:"retry_unsafe_methods"`
	RequireIdempotencyKey bool          `yaml:"require_idempotency_key"`
	BodyBufferLimit       int64         `yaml:"body_buffer_limit"`
}

type CircuitBreakerConfig struct {
	ID                   string        `yaml:"id"`
	Scope                string        `yaml:"scope"`
	MinimumRequestVolume int           `yaml:"minimum_request_volume"`
	FailureThreshold     float64       `yaml:"failure_threshold"`
	ObservationWindow    time.Duration `yaml:"observation_window"`
	OpenDuration         time.Duration `yaml:"open_duration"`
	HalfOpenRequestLimit int           `yaml:"half_open_request_limit"`
	SuccessesRequired    int           `yaml:"successes_required"`
}

type HeaderPolicyConfig struct {
	ID             string            `yaml:"id"`
	AddRequest     map[string]string `yaml:"add_request"`
	SetRequest     map[string]string `yaml:"set_request"`
	RemoveRequest  []string          `yaml:"remove_request"`
	AddResponse    map[string]string `yaml:"add_response"`
	SetResponse    map[string]string `yaml:"set_response"`
	RemoveResponse []string          `yaml:"remove_response"`
	Sensitive      []string          `yaml:"sensitive"`
}

type CORSConfig struct {
	ID               string        `yaml:"id"`
	AllowedOrigins   []string      `yaml:"allowed_origins"`
	AllowedMethods   []string      `yaml:"allowed_methods"`
	AllowedHeaders   []string      `yaml:"allowed_headers"`
	ExposedHeaders   []string      `yaml:"exposed_headers"`
	AllowCredentials bool          `yaml:"allow_credentials"`
	MaxAge           time.Duration `yaml:"max_age"`
}

type AuthConfig struct {
	APIKeyHeader string         `yaml:"api_key_header"`
	APIKeys      []APIKeyConfig `yaml:"api_keys"`
	JWT          JWTConfig      `yaml:"jwt"`
}

type APIKeyConfig struct {
	ID                string     `yaml:"id"`
	Hash              string     `yaml:"hash"`
	Enabled           bool       `yaml:"enabled"`
	AllowedRoutes     []string   `yaml:"allowed_routes"`
	Expiration        *time.Time `yaml:"expiration"`
	RateLimitIdentity string     `yaml:"rate_limit_identity"`
}

type JWTConfig struct {
	Issuer            string            `yaml:"issuer"`
	Audience          []string          `yaml:"audience"`
	AllowedAlgorithms []string          `yaml:"allowed_algorithms"`
	ClockSkew         time.Duration     `yaml:"clock_skew"`
	HMACKeys          []JWTKey          `yaml:"hmac_keys"`
	RSAPublicKeys     []JWTKey          `yaml:"rsa_public_keys"`
	ECDSAPublicKeys   []JWTKey          `yaml:"ecdsa_public_keys"`
	JWKS              JWKSConfig        `yaml:"jwks"`
	ForwardClaims     map[string]string `yaml:"forward_claims"`
}

type JWTKey struct {
	ID     string `yaml:"id"`
	Secret string `yaml:"secret"`
	PEM    string `yaml:"pem"`
}

type JWKSConfig struct {
	Enabled       bool          `yaml:"enabled"`
	URL           string        `yaml:"url"`
	AllowedHosts  []string      `yaml:"allowed_hosts"`
	Timeout       time.Duration `yaml:"timeout"`
	CacheTTL      time.Duration `yaml:"cache_ttl"`
	ResponseLimit int64         `yaml:"response_limit"`
	NoRedirect    bool          `yaml:"no_redirect"`
}
