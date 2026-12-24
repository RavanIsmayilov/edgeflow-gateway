package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"edgeflow-gateway/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

type Identity struct {
	Type              string
	Subject           string
	KeyID             string
	RateLimitIdentity string
	Claims            map[string]string
}

type Manager struct {
	cfg     config.AuthConfig
	apiKeys map[string]config.APIKeyConfig
	jwks    *JWKS
}

func New(cfg config.AuthConfig) (*Manager, error) {
	m := &Manager{cfg: cfg, apiKeys: map[string]config.APIKeyConfig{}}
	for _, k := range cfg.APIKeys {
		m.apiKeys[k.ID] = k
	}
	if cfg.JWT.JWKS.Enabled {
		j, err := NewJWKS(cfg.JWT.JWKS)
		if err != nil {
			return nil, err
		}
		m.jwks = j
	}
	return m, nil
}

func GenerateAPIKey() (string, string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw := "ef_" + base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(raw))
	return raw, hex.EncodeToString(sum[:]), nil
}

func (m *Manager) Authenticate(r *http.Request, routeID, policy string) (*Identity, error) {
	switch policy {
	case "", "public":
		return &Identity{Type: "public", Subject: "public"}, nil
	case "api_key":
		return m.apiKey(r, routeID)
	case "jwt":
		return m.jwt(r)
	case "api_key_or_jwt":
		if id, err := m.apiKey(r, routeID); err == nil {
			return id, nil
		}
		return m.jwt(r)
	default:
		return nil, errors.New("unknown auth policy")
	}
}

func (m *Manager) apiKey(r *http.Request, routeID string) (*Identity, error) {
	raw := r.Header.Get(m.cfg.APIKeyHeader)
	if raw == "" {
		return nil, errors.New("api key missing")
	}
	sum := sha256.Sum256([]byte(raw))
	got := hex.EncodeToString(sum[:])
	now := time.Now()
	for _, k := range m.apiKeys {
		if !k.Enabled {
			continue
		}
		if k.Expiration != nil && now.After(*k.Expiration) {
			continue
		}
		if len(k.AllowedRoutes) > 0 && !contains(k.AllowedRoutes, routeID) {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(got), []byte(k.Hash)) == 1 {
			identity := k.RateLimitIdentity
			if identity == "" {
				identity = k.ID
			}
			return &Identity{Type: "api_key", Subject: k.ID, KeyID: k.ID, RateLimitIdentity: identity}, nil
		}
	}
	return nil, errors.New("api key invalid")
}

func (m *Manager) jwt(r *http.Request) (*Identity, error) {
	authz := r.Header.Get("Authorization")
	if !strings.HasPrefix(authz, "Bearer ") {
		return nil, errors.New("jwt missing")
	}
	tokenString := strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))
	claims := jwt.MapClaims{}
	parser := jwt.NewParser(jwt.WithValidMethods(m.cfg.JWT.AllowedAlgorithms), jwt.WithLeeway(m.cfg.JWT.ClockSkew), jwt.WithExpirationRequired())
	token, err := parser.ParseWithClaims(tokenString, claims, m.keyFunc)
	if err != nil || !token.Valid {
		return nil, errors.New("jwt invalid")
	}
	if m.cfg.JWT.Issuer != "" && !claimStringEquals(claims["iss"], m.cfg.JWT.Issuer) {
		return nil, errors.New("jwt issuer invalid")
	}
	if len(m.cfg.JWT.Audience) > 0 {
		ok := false
		for _, aud := range m.cfg.JWT.Audience {
			if claimAudienceContains(claims["aud"], aud) {
				ok = true
				break
			}
		}
		if !ok {
			return nil, errors.New("jwt audience invalid")
		}
	}
	sub, _ := claims["sub"].(string)
	id := &Identity{Type: "jwt", Subject: sub, RateLimitIdentity: sub, Claims: map[string]string{}}
	for claim, header := range m.cfg.JWT.ForwardClaims {
		if v, ok := claims[claim].(string); ok {
			id.Claims[header] = v
		}
	}
	return id, nil
}

func (m *Manager) keyFunc(token *jwt.Token) (any, error) {
	alg := token.Method.Alg()
	kid, _ := token.Header["kid"].(string)
	for _, k := range m.cfg.JWT.HMACKeys {
		if k.ID == kid || kid == "" {
			return []byte(k.Secret), nil
		}
	}
	for _, k := range m.cfg.JWT.RSAPublicKeys {
		if k.ID == kid || kid == "" {
			key, err := jwt.ParseRSAPublicKeyFromPEM([]byte(k.PEM))
			if err != nil {
				return nil, err
			}
			return key, nil
		}
	}
	for _, k := range m.cfg.JWT.ECDSAPublicKeys {
		if k.ID == kid || kid == "" {
			key, err := jwt.ParseECPublicKeyFromPEM([]byte(k.PEM))
			if err != nil {
				return nil, err
			}
			return key, nil
		}
	}
	if m.jwks != nil {
		return m.jwks.Key(context.Background(), kid, alg)
	}
	return nil, errors.New("jwt key not found")
}

func ForwardIdentityHeaders(h http.Header, id *Identity, claimHeaders map[string]string) {
	for _, header := range claimHeaders {
		h.Del(header)
	}
	h.Del("X-EdgeFlow-Identity")
	h.Del("X-EdgeFlow-Auth-Type")
	if id == nil {
		return
	}
	h.Set("X-EdgeFlow-Auth-Type", id.Type)
	if id.Subject != "" {
		h.Set("X-EdgeFlow-Identity", id.Subject)
	}
	for header, value := range id.Claims {
		h.Set(header, value)
	}
}

type JWKS struct {
	cfg     config.JWKSConfig
	mu      sync.Mutex
	expires time.Time
	keys    map[string]any
}

func NewJWKS(cfg config.JWKSConfig) (*JWKS, error) {
	return &JWKS{cfg: cfg, keys: map[string]any{}}, nil
}

func (j *JWKS) Key(ctx context.Context, kid, alg string) (any, error) {
	j.mu.Lock()
	if time.Now().Before(j.expires) {
		key := j.keys[kid]
		j.mu.Unlock()
		if key != nil {
			return key, nil
		}
		return nil, errors.New("jwks key not found")
	}
	j.mu.Unlock()
	if err := j.refresh(ctx); err != nil {
		j.mu.Lock()
		key := j.keys[kid]
		j.mu.Unlock()
		if key != nil {
			return key, nil
		}
		return nil, err
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	key := j.keys[kid]
	if key == nil {
		return nil, errors.New("jwks key not found")
	}
	return key, nil
}

func (j *JWKS) refresh(ctx context.Context) error {
	u, err := url.Parse(j.cfg.URL)
	if err != nil {
		return err
	}
	ip, err := resolveSafe(ctx, u.Hostname())
	if err != nil {
		return err
	}
	dialer := &net.Dialer{Timeout: j.cfg.Timeout}
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			port := u.Port()
			if port == "" {
				port = "443"
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		},
		TLSHandshakeTimeout: j.cfg.Timeout,
	}
	client := &http.Client{Transport: tr, Timeout: j.cfg.Timeout}
	if j.cfg.NoRedirect {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, j.cfg.URL, nil)
	if err != nil {
		return err
	}
	req.Host = u.Host
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, j.cfg.ResponseLimit))
	if err != nil {
		return err
	}
	var doc struct {
		Keys []json.RawMessage `json:"keys"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return err
	}
	keys := map[string]any{}
	for _, raw := range doc.Keys {
		var meta struct {
			KID string `json:"kid"`
			KTY string `json:"kty"`
			ALG string `json:"alg"`
		}
		if json.Unmarshal(raw, &meta) != nil || meta.KID == "" {
			continue
		}
		key, err := parseJWK(raw)
		if err == nil {
			keys[meta.KID] = key
		}
	}
	j.mu.Lock()
	j.keys = keys
	j.expires = time.Now().Add(j.cfg.CacheTTL)
	j.mu.Unlock()
	return nil
}

func parseJWK(raw []byte) (any, error) {
	var jwk struct {
		KTY string `json:"kty"`
		N   string `json:"n"`
		E   string `json:"e"`
		X   string `json:"x"`
		Y   string `json:"y"`
		CRV string `json:"crv"`
	}
	if err := json.Unmarshal(raw, &jwk); err != nil {
		return nil, err
	}
	if jwk.KTY == "RSA" {
		n, err := base64.RawURLEncoding.DecodeString(jwk.N)
		if err != nil {
			return nil, err
		}
		e, err := base64.RawURLEncoding.DecodeString(jwk.E)
		if err != nil {
			return nil, err
		}
		exp := 0
		for _, b := range e {
			exp = exp<<8 + int(b)
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: exp}, nil
	}
	if jwk.KTY == "EC" {
		x, err := base64.RawURLEncoding.DecodeString(jwk.X)
		if err != nil {
			return nil, err
		}
		y, err := base64.RawURLEncoding.DecodeString(jwk.Y)
		if err != nil {
			return nil, err
		}
		var curve elliptic.Curve
		switch jwk.CRV {
		case "P-256":
			curve = elliptic.P256()
		case "P-384":
			curve = elliptic.P384()
		case "P-521":
			curve = elliptic.P521()
		default:
			return nil, errors.New("unsupported ec curve")
		}
		return &ecdsa.PublicKey{Curve: curve, X: new(big.Int).SetBytes(x), Y: new(big.Int).SetBytes(y)}, nil
	}
	return nil, errors.New("unsupported jwk")
}

func resolveSafe(ctx context.Context, host string) (net.IP, error) {
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	for _, a := range addrs {
		ip := a.IP
		if ip != nil && !unsafeIP(ip) {
			return ip, nil
		}
	}
	return nil, errors.New("jwks host resolved to unsafe address")
}

func unsafeIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalMulticast() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func claimStringEquals(v any, want string) bool {
	got, ok := v.(string)
	return ok && got == want
}

func claimAudienceContains(v any, want string) bool {
	switch a := v.(type) {
	case string:
		return a == want
	case []any:
		for _, item := range a {
			if s, ok := item.(string); ok && s == want {
				return true
			}
		}
	case []string:
		for _, s := range a {
			if s == want {
				return true
			}
		}
	}
	return false
}
