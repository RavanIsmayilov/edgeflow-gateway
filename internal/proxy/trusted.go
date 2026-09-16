package proxy

import (
	"net"
	"net/http"
	"strings"

	"edgeflow-gateway/internal/config"
)

func ClientIP(r *http.Request, c *config.Compiled) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer := net.ParseIP(host)
	if peer == nil {
		return host
	}
	if !trusted(peer, c) {
		return peer.String()
	}
	if fwd := r.Header.Get("Forwarded"); fwd != "" {
		if ip := rightmostForwarded(fwd, c); ip != "" {
			return ip
		}
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if ip := rightmostXFF(xff, c); ip != "" {
			return ip
		}
	}
	return peer.String()
}

func trusted(ip net.IP, c *config.Compiled) bool {
	if _, ok := c.TrustedIPs[ip.String()]; ok {
		return true
	}
	for _, n := range c.TrustedNetworks {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func rightmostXFF(v string, c *config.Compiled) string {
	parts := strings.Split(v, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		ip := net.ParseIP(strings.TrimSpace(parts[i]))
		if ip != nil && !trusted(ip, c) {
			return ip.String()
		}
	}
	return ""
}

func rightmostForwarded(v string, c *config.Compiled) string {
	parts := strings.Split(v, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		for _, seg := range strings.Split(parts[i], ";") {
			kv := strings.SplitN(strings.TrimSpace(seg), "=", 2)
			if len(kv) != 2 || !strings.EqualFold(kv[0], "for") {
				continue
			}
			raw := strings.Trim(kv[1], "\"[]")
			host, _, err := net.SplitHostPort(raw)
			if err == nil {
				raw = host
			}
			ip := net.ParseIP(raw)
			if ip != nil && !trusted(ip, c) {
				return ip.String()
			}
		}
	}
	return ""
}

func AppendForwarded(r *http.Request, clientIP string) {
	host := r.Host
	proto := "http"
	if r.TLS != nil {
		proto = "https"
	}
	if prior := r.Header.Get("X-Forwarded-For"); prior != "" {
		r.Header.Set("X-Forwarded-For", prior+", "+clientIP)
	} else {
		r.Header.Set("X-Forwarded-For", clientIP)
	}
	r.Header.Set("X-Forwarded-Host", host)
	r.Header.Set("X-Forwarded-Proto", proto)
	r.Header.Set("Forwarded", `for="`+clientIP+`";proto=`+proto+`;host="`+host+`"`)
}
