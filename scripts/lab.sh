#!/usr/bin/env bash
# Run the local lab: scripts/lab.sh up | smoke | down
set -euo pipefail
cd "$(dirname "$0")/.."

host=edgeflow.localhost
certs=deploy/compose/certs

# Create a private CA and sign one certificate for the gateway and one for the backends.
make_certs() {
  if [ -f "$certs/backend.crt" ] && openssl x509 -in "$certs/backend.crt" -noout -checkend 86400 >/dev/null; then
    return
  fi
  mkdir -p "$certs"
  openssl req -x509 -newkey rsa:2048 -nodes -days 365 -subj "/CN=EdgeFlow Lab CA" \
    -addext "keyUsage=critical,keyCertSign,cRLSign" \
    -keyout "$certs/ca.key" -out "$certs/ca.crt" 2>/dev/null
  sign gateway "DNS:$host"
  sign backend "DNS:app-1,DNS:app-2"
  # The containers run as other users. These keys are only for the lab.
  chmod 644 "$certs/gateway.key" "$certs/backend.key"
  echo "created certificates in $certs"
}

sign() {
  local name=$1 san=$2
  openssl req -newkey rsa:2048 -nodes -subj "/CN=$name" \
    -keyout "$certs/$name.key" -out "$certs/$name.csr" 2>/dev/null
  printf 'subjectAltName=%s\nextendedKeyUsage=serverAuth\n' "$san" >"$certs/$name.ext"
  openssl x509 -req -days 90 -in "$certs/$name.csr" -extfile "$certs/$name.ext" \
    -CA "$certs/ca.crt" -CAkey "$certs/ca.key" -CAcreateserial -out "$certs/$name.crt" 2>/dev/null
}

make_token() {
  if [ -f .env ]; then return; fi
  local token hash
  token=$(openssl rand -hex 32)
  hash=$(printf %s "$token" | openssl dgst -sha256 | awk '{print $NF}')
  (umask 077 && printf 'EDGEFLOW_ADMIN_TOKEN=%s\nEDGEFLOW_ADMIN_TOKEN_HASH=%s\n' "$token" "$hash" >.env)
  echo "created .env with an admin token"
}

case "${1:-}" in
  up)
    make_certs
    make_token
    docker compose up --build --detach --wait
    echo "ready: curl --cacert $certs/ca.crt https://$host:8443/"
    echo "console: http://localhost:8090 (the token is in .env)"
    ;;
  smoke) exec scripts/smoke.sh ;;
  down) docker compose down --volumes ;;
  *) echo "usage: $0 up|smoke|down" >&2; exit 2 ;;
esac
