# Troubleshooting

Work from the client towards the backend and stop at the first layer that fails.

```bash
scripts/netdiag.py https://edgeflow.localhost:8443/ --ca deploy/compose/certs/ca.crt
```

The script checks DNS, TCP, TLS and HTTP in that order. Its exit code names the layer (1 to 4).

## What each failure means

| Output | Usual cause | Next step |
| --- | --- | --- |
| `FAIL DNS` | Wrong name, missing record, wrong resolver | `dig NAME`, then `dig @1.1.1.1 NAME` to compare resolvers |
| `FAIL TCP ... refused` | The gateway is down or listens on another port | `docker compose ps`, `docker compose port gateway 8443` |
| `FAIL TCP ... timed out` | A firewall or a route drops the packets | `traceroute HOST`, then the firewall rules |
| `FAIL TLS certificate rejected` | Expired, wrong host name, or unknown CA | `openssl s_client -connect HOST:PORT -servername NAME` |
| `FAIL HTTP 429` | The client is over the route's rate limit | `rate_limits` in the config |
| `FAIL HTTP 502` | No backend answered | [Backends](#backends) |
| `FAIL HTTP 503` | The circuit is open, or the backend itself returned 503 | `/circuits` in the admin API |

## Backends

```bash
source .env
alias admin='curl -s -H "Authorization: Bearer $EDGEFLOW_ADMIN_TOKEN"'
admin http://127.0.0.1:9090/targets    # healthy, draining, last_health_check
admin http://127.0.0.1:9090/circuits   # closed, open, half_open
docker compose logs gateway | grep '"level":"WARN"'
```

`transport failed` in `last_health_check` means DNS, TCP or TLS between the gateway and the backend.
`unexpected response` means the backend answered with a status that is not in `expected_statuses`.

Follow one request through the logs with its ID:

```bash
curl --cacert deploy/compose/certs/ca.crt -H 'X-Request-ID: test-1' https://edgeflow.localhost:8443/
docker compose logs gateway | grep test-1
```

## Take a backend out for maintenance

```bash
admin -X POST http://127.0.0.1:9090/drain/app/app-1
admin http://127.0.0.1:9090/targets         # wait until active_requests is 0
# do the work, then:
admin -X POST http://127.0.0.1:9090/reactivate/app/app-1
```

A config reload clears the drain, because it builds the pools again.

## Change the config without a restart

```bash
docker compose exec gateway edgeflowctl validate --config /etc/edgeflow/edgeflow.yaml
docker compose kill -s HUP gateway
admin http://127.0.0.1:9090/config/version  # the version goes up by one
```

An invalid config is rejected and the gateway keeps the old one. Listener addresses, timeouts and
certificates are read only at start, so those need `docker compose restart gateway`.
