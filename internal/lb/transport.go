package lb

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"os"

	"edgeflow-gateway/internal/config"
)

// newTransport builds the connection pool shared by every request to a backend pool.
func newTransport(p config.BackendPoolConfig) (*http.Transport, error) {
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: p.TLS.ServerName}
	if p.TLS.CustomCAFile != "" {
		pem, err := os.ReadFile(p.TLS.CustomCAFile)
		if err != nil {
			return nil, fmt.Errorf("backend pool %s: %w", p.ID, err)
		}
		tlsCfg.RootCAs = x509.NewCertPool()
		if !tlsCfg.RootCAs.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("backend pool %s: no certificates in %s", p.ID, p.TLS.CustomCAFile)
		}
	}
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: p.DialTimeout}).DialContext,
		MaxIdleConns:          p.MaxIdleConnections,
		MaxIdleConnsPerHost:   p.MaxIdleConnections,
		MaxConnsPerHost:       p.MaxConnectionsPerHost,
		IdleConnTimeout:       p.IdleConnectionTimeout,
		TLSHandshakeTimeout:   p.TLSHandshakeTimeout,
		ResponseHeaderTimeout: p.ResponseHeaderTimeout,
		TLSClientConfig:       tlsCfg,
	}, nil
}
