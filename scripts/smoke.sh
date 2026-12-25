#!/usr/bin/env bash
# End-to-end checks against the running lab.
set -euo pipefail
cd "$(dirname "$0")/.."

host=edgeflow.localhost
connect=${GATEWAY_HOST:-127.0.0.1}
ca=deploy/compose/certs/ca.crt
token=$(sed -n 's/^EDGEFLOW_ADMIN_TOKEN=//p' .env)

gw() { curl --silent --max-time 10 --cacert "$ca" --connect-to "$host:8443:$connect:8443" "$@"; }
code() { gw --output /dev/null --write-out '%{http_code}' "https://$host:8443$1"; }
admin() { curl --silent --fail --max-time 5 --header "Authorization: Bearer $token" "$@"; }
pass() { echo "ok    $1"; }
fail() { echo "FAIL  $1" >&2; docker compose logs --tail 20 gateway >&2; exit 1; }

# Repeat a command for up to 30 seconds.
wait_for() {
  local _
  for _ in $(seq 30); do "$@" && return; sleep 1; done
  return 1
}
healthy() { [ "$(admin "http://$connect:9090/targets" | grep -o '"healthy":true' | wc -l)" -eq "$1" ]; }
answering() { [ "$(for _ in 1 2 3 4; do gw "https://$host:8443/"; done | sort -u | wc -l)" -eq "$1" ]; }

wait_for healthy 2 || fail "both backends are healthy"

python3 scripts/netdiag.py "https://$host:8443/" --ca "$ca" --connect "$connect" || fail "network diagnosis"

if curl --silent --max-time 5 --connect-to "$host:8443:$connect:8443" "https://$host:8443/" >/dev/null; then
  fail "a client without the CA was not warned"
fi
pass "clients that do not know the CA refuse the connection"

answering 2 || fail "traffic reaches both backends"
pass "traffic reaches both backends over TLS"

codes=$(for _ in 1 2 3 4 5 6; do code /limited; echo; done | sort | uniq -c | xargs)
[[ $codes == *429* ]] || fail "rate limit: $codes"
pass "rate limit answers 429"

[ "$(curl --silent --output /dev/null --write-out '%{http_code}' "http://$connect:9090/routes")" = 401 ] || fail "admin API is open"
pass "admin API needs the token"

curl --silent --fail --max-time 5 "http://$connect:8090/requests" | grep -q '<div id="root">' || fail "console page"
admin "http://$connect:8090/api/traffic" | grep -q '"routes":\[{' || fail "console cannot reach the admin API"
pass "console serves its pages and reaches the admin API"

docker compose stop --timeout 1 app-1 >/dev/null 2>&1
for _ in $(seq 20); do [ "$(code /)" = 200 ] || fail "a request failed while app-1 was down"; done
wait_for healthy 1 || fail "health check did not exclude app-1"
pass "no failed request while app-1 is down"

docker compose start app-1 >/dev/null 2>&1
wait_for healthy 2 || fail "app-1 did not become healthy"
wait_for answering 2 || fail "app-1 gets no traffic"
pass "app-1 gets traffic again after it recovers"

before=$(admin "http://$connect:9090/config/version")
docker compose kill --signal HUP gateway >/dev/null 2>&1
reloaded() { [ "$(admin "http://$connect:9090/config/version")" != "$before" ]; }
wait_for reloaded || fail "SIGHUP did not reload the config"
[ "$(code /)" = 200 ] || fail "traffic after the reload"
pass "config reload keeps serving traffic"
