package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	reg              *prometheus.Registry
	Requests         *prometheus.CounterVec
	Responses        *prometheus.CounterVec
	Duration         *prometheus.HistogramVec
	Active           *prometheus.GaugeVec
	UpstreamDuration *prometheus.HistogramVec
	Retries          *prometheus.CounterVec
	RateRejected     *prometheus.CounterVec
	AuthFailures     *prometheus.CounterVec
	TargetHealth     *prometheus.GaugeVec
	CircuitState     *prometheus.GaugeVec
	Reloads          *prometheus.CounterVec
	ProxyErrors      *prometheus.CounterVec
	WebSockets       *prometheus.CounterVec
}

func New() *Metrics {
	m := &Metrics{reg: prometheus.NewRegistry()}
	m.Requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "edgeflow_requests_total", Help: "Gateway requests"}, []string{"route", "method"})
	m.Responses = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "edgeflow_responses_total", Help: "Gateway responses"}, []string{"route", "class"})
	m.Duration = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "edgeflow_request_duration_seconds", Help: "Gateway request duration"}, []string{"route"})
	m.Active = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "edgeflow_active_requests", Help: "Active requests"}, []string{"route"})
	m.UpstreamDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "edgeflow_upstream_duration_seconds", Help: "Upstream duration"}, []string{"route", "target"})
	m.Retries = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "edgeflow_retries_total", Help: "Retries"}, []string{"route"})
	m.RateRejected = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "edgeflow_rate_limit_rejections_total", Help: "Rate limit rejections"}, []string{"policy"})
	m.AuthFailures = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "edgeflow_auth_failures_total", Help: "Authentication failures"}, []string{"route"})
	m.TargetHealth = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "edgeflow_target_health", Help: "Target health"}, []string{"pool", "target"})
	m.CircuitState = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "edgeflow_circuit_state", Help: "Circuit state"}, []string{"circuit", "state"})
	m.Reloads = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "edgeflow_config_reloads_total", Help: "Config reloads"}, []string{"result"})
	m.ProxyErrors = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "edgeflow_proxy_errors_total", Help: "Proxy errors"}, []string{"route", "category"})
	m.WebSockets = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "edgeflow_websocket_upgrades_total", Help: "WebSocket upgrades"}, []string{"route"})
	for _, c := range []prometheus.Collector{m.Requests, m.Responses, m.Duration, m.Active, m.UpstreamDuration, m.Retries, m.RateRejected, m.AuthFailures, m.TargetHealth, m.CircuitState, m.Reloads, m.ProxyErrors, m.WebSockets} {
		m.reg.MustRegister(c)
	}
	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.reg, promhttp.HandlerOpts{})
}

func (m *Metrics) Observe(route, method string, status int, start time.Time) {
	m.Requests.WithLabelValues(route, method).Inc()
	m.Responses.WithLabelValues(route, strconv.Itoa(status/100)+"xx").Inc()
	m.Duration.WithLabelValues(route).Observe(time.Since(start).Seconds())
}
