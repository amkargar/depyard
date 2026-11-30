#!/bin/sh
# Run against the built gateway image: sh tests/gateway_redirect_test.sh [image]
set -eu
image=${1:-depyard-gateway:test}
work=$(mktemp -d)
container=''
cleanup() {
    [ -z "$container" ] || docker rm -f "$container" >/dev/null
    rm -rf "$work"
}
trap cleanup EXIT HUP INT TERM
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=localhost \
    -keyout "$work/key.pem" -out "$work/cert.pem" >/dev/null 2>&1
start() {
    container=$(docker run -d --rm -p 127.0.0.1::80 \
        -e BACKEND_UPSTREAM=127.0.0.1:8080 -v "$work:/tls:ro" "$@" "$image")
    port=$(docker port "$container" 80/tcp | sed 's/.*://')
}
start -e TLS_CERT_FILE=/tls/cert.pem -e TLS_KEY_FILE=/tls/key.pem
url="http://127.0.0.1:$port/r/npm/@scope%2Fpkg?tag=latest&x=1"
curl --retry 20 --retry-connrefused --retry-delay 1 -sS -D "$work/headers" \
    -o /dev/null "$url"
grep -q '^HTTP/1.1 308 ' "$work/headers"
grep -Fq "Location: https://127.0.0.1:$port/r/npm/@scope%2Fpkg?tag=latest&x=1" "$work/headers"
# POST requests and IPv6 authorities must receive the same permanent redirect.
curl -sS -D "$work/headers" -o /dev/null -d 'package=fixture' \
    -H 'Host: [::1]:8443' "$url"
grep -q '^HTTP/1.1 308 ' "$work/headers"
grep -Fq 'Location: https://[::1]:8443/r/npm/@scope%2Fpkg?tag=latest&x=1' "$work/headers"
# A real TLS request is served, with no redirect loop.
code=$(curl -ksS -o /dev/null -w '%{http_code}' "https://127.0.0.1:$port/")
[ "$code" = 200 ]
docker rm -f "$container" >/dev/null
container=''
start
code=$(curl --retry 20 --retry-connrefused --retry-delay 1 -sS -o /dev/null \
    -w '%{http_code}' "http://127.0.0.1:$port/")
[ "$code" = 200 ]
printf 'Gateway HTTP to HTTPS redirect tests passed.\n'
