# EdgeFlow Gateway

EdgeFlow Gateway is a configurable reverse proxy and API gateway written in Go. It provides a single entry point for backend services and keeps routing, traffic control, authentication, resilience, and observability concerns outside application code.

The gateway uses Go's standard `net/http` stack and `httputil.ReverseProxy`. Runtime behavior is defined in YAML, while a separate command-line client handles validation and administrative operations.

## Features

- Route matching by host, path, method, header, query parameter, and priority
- Round-robin, weighted round-robin, least-active, and consistent-hash load balancing
- Active backend health checks with automatic target exclusion
- API key and JWT authentication with local keys or remote JWKS
- Per-client, per-route, and global rate limiting
- Retry policies with exponential backoff and jitter
- Circuit breakers with closed, open, and half-open states
- Request timeouts and request/response size limits
- CORS and request/response header policies
- Trusted-proxy-aware client IP resolution
- Hot configuration reload through signals or the admin API
- Prometheus metrics and structured JSON logs
- Graceful shutdown and separate public/admin listeners

## Request Flow

```text
Client
  -> route matching
  -> authentication
  -> rate limiting
  -> circuit breaker
  -> backend selection
  -> reverse proxy
  -> retry policy
  -> response
```

Only healthy and active targets participate in load balancing. A failing target can be excluded by health checks, temporarily blocked by a circuit breaker, or manually drained through the admin API.

## Requirements

- Go 1.23 or later
- One or more HTTP/HTTPS backend services

## Getting Started

Download dependencies and build both commands:

```bash
go mod download
mkdir -p bin
go build -o bin/edgeflow ./cmd/edgeflow
go build -o bin/edgeflowctl ./cmd/edgeflowctl
```

Create an admin token and expose only its SHA-256 hash to the configuration:

```bash
export EDGEFLOW_ADMIN_TOKEN="$(openssl rand -hex 32)"
export EDGEFLOW_ADMIN_TOKEN_HASH="$(./bin/edgeflowctl keyhash "$EDGEFLOW_ADMIN_TOKEN")"
```

Validate the configuration and inspect the compiled route order:

```bash
./bin/edgeflowctl validate --config edgeflow.yaml
./bin/edgeflowctl routes --config edgeflow.yaml
```

Start the gateway:

```bash
./bin/edgeflow --config edgeflow.yaml
```

The default configuration exposes public traffic on `:8080`, the admin API on `127.0.0.1:9090`, and forwards `/api/*` requests to a backend at `127.0.0.1:3000` after removing the `/api` prefix.

```bash
curl http://localhost:8080/api/health
```

## Console

The console shows the traffic flowing from visitors to servers, every step of a request, server health and the active limits. It reads the admin API and asks for the admin token.

A demo with simulated traffic runs at [edgeflow-gateway.vercel.app](https://edgeflow-gateway.vercel.app).

To see it with a real gateway, start the example shop. It runs 11 small servers, sends traffic to them and breaks one from time to time:

```bash
export EDGEFLOW_ADMIN_TOKEN_HASH="$(go run ./cmd/edgeflowctl keyhash demo-token)"
go run ./examples/shop &
go run ./cmd/edgeflow --config examples/shop/edgeflow.yaml &
cd frontend && npm ci && npm run dev
```

Open http://localhost:5173 and sign in with `demo-token`. The console is built with React, TypeScript, Vite, Tailwind CSS and TanStack Query and Router.

## Local Lab

The lab runs the gateway with TLS in front of two TLS backends. It needs Docker, OpenSSL and Python 3.

```bash
scripts/lab.sh up      # create a private CA, certificates and an admin token, then start
scripts/lab.sh smoke   # TLS, load balancing, failover, rate limit and reload checks
scripts/lab.sh down
```

```text
client --TLS--> gateway :8443 --TLS--> app-1, app-2   (internal network, Docker DNS)
                gateway :9090 = admin API and metrics (token)
browser --HTTP--> console :8090 --> gateway :9090
```

When a request fails, `scripts/netdiag.py URL` tells whether DNS, TCP, TLS or HTTP is broken.
The [troubleshooting guide](docs/troubleshooting.md) covers the next steps.

GitHub Actions and [GitLab CI](.gitlab-ci.yml) run the tests, the vulnerability checks and the same smoke test.

## Configuration

The root [edgeflow.yaml](edgeflow.yaml) is a runnable development configuration. A second example is available at [examples/edgeflow.yaml](examples/edgeflow.yaml).

Configuration is split into the following sections:

- `public` and `admin` define the two HTTP servers
- `backend_pools` define upstream targets, balancing, transport settings, and health checks
- `routes` define matching rules and attach policies to traffic
- `rate_limits`, `retry_policies`, and `circuit_breakers` define reusable traffic policies
- `auth` defines API keys, JWT validation, and JWKS access
- `trusted_proxies` controls which peers may supply forwarded client information

Environment variables can be referenced with `${VARIABLE_NAME}`. Secrets should be injected through the environment and should not be committed in configuration files.

## Command-Line Tools

Run the gateway:

```bash
edgeflow --config edgeflow.yaml
```

Validate configuration or display route precedence:

```bash
edgeflowctl validate --config edgeflow.yaml
edgeflowctl routes --config edgeflow.yaml
```

Query the running process or reload its configuration:

```bash
edgeflowctl status --admin http://127.0.0.1:9090 --token "$EDGEFLOW_ADMIN_TOKEN"
edgeflowctl reload --admin http://127.0.0.1:9090 --token "$EDGEFLOW_ADMIN_TOKEN"
```

Generate an API key or hash an existing secret:

```bash
edgeflowctl keygen
edgeflowctl keyhash "your-secret"
```

## Admin API

The admin listener is independent from public traffic and requires a bearer token or `X-EdgeFlow-Admin-Token` header. Only `GET /health` and `GET /ready` work without a token, so that probes can use them.

Traffic numbers cover up to the last 15 minutes, and the gateway keeps the last 500 requests, the last 200 that failed or were retried, and the last 200 events. They live in memory, survive a reload and are lost on a restart. Query strings are never stored.

| Method | Endpoint | Purpose |
| --- | --- | --- |
| `GET` | `/health` | Admin server health |
| `GET` | `/ready` | Readiness and configuration version |
| `GET` | `/status` | Gateway runtime summary |
| `GET` | `/config/version` | Active configuration version |
| `GET` | `/routes` | Compiled routes |
| `GET` | `/pools` | Backend pool state |
| `GET` | `/targets` | Individual target state |
| `GET` | `/circuits` | Circuit breaker state per route |
| `GET` | `/policies` | Rate limit, retry and circuit breaker settings |
| `GET` | `/traffic?window=60` | Request rate, errors and latency per route and target |
| `GET` | `/traffic/series?window=900&step=10` | The same numbers over time |
| `GET` | `/requests?route=&problems=&slower_than=&after=&limit=` | Recent requests, newest first |
| `GET` | `/requests/{id}` | One request with every step it went through |
| `GET` | `/events` | Target, circuit, rate limit and reload events |
| `GET` | `/rate-limits` | Rate limiter state |
| `GET` | `/metrics-summary` | Metrics endpoint information |
| `GET` | `/metrics` | Prometheus metrics |
| `POST` | `/reload` | Reload configuration |
| `POST` | `/drain/{pool}/{target}` | Remove a target from selection |
| `POST` | `/reactivate/{pool}/{target}` | Return a target to selection |

## Project Layout

```text
cmd/edgeflow        Gateway executable
cmd/edgeflowctl     Administration CLI
internal/auth       API key, JWT, and JWKS validation
internal/config     YAML loading and validation
internal/gateway    Runtime lifecycle and hot reload
internal/health     Active health checks
internal/lb         Backend pools and load balancing
internal/limit      In-memory rate limiting
internal/metrics    Prometheus instrumentation
internal/proxy      Routing and reverse proxy behavior
internal/state      Circuit breaker state machine
internal/traffic    Live traffic numbers, request traces and events
frontend            Console
deploy/compose      Local lab configuration
scripts             Lab, smoke test and network diagnosis
examples            Example configuration and a demo shop
```

## Runtime State

Rate-limit counters, circuit-breaker state, backend draining flags, target health, and consistent-hash rings are stored in process memory. This keeps deployment simple and avoids a required database or cache.

Each gateway replica therefore maintains independent state. For example, a `100 req/s` limit applies per replica, and a circuit opens only from failures observed by that replica. Deployments that require globally shared limits or circuit state need an external coordination layer.

## Security Notes

Upstream TLS verification is enabled by default. Plain HTTP upstreams are accepted only in development mode. API keys are stored as SHA-256 hashes and compared in constant time. JWT algorithms must be explicitly allowed. Remote JWKS access requires HTTPS, an allowed hostname, bounded response sizes, and pinned validated DNS results.
