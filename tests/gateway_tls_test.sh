#!/bin/sh
# Exercise the actual entrypoint without needing a Docker daemon. Only its fixed
# container filesystem locations are redirected into an isolated test directory.
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT HUP INT TERM
mount="$work/container/tls"
mkdir -p "$mount" "$work/custom"
printf 'certificate fixture\n' > "$mount/fullchain.pem"
printf 'key fixture\n' > "$mount/privkey.pem"
cp "$mount/fullchain.pem" "$work/custom/cert.pem"
cp "$mount/privkey.pem" "$work/custom/key.pem"
sed -e "s|^conf=.*|conf=$work/listener.conf|" \
    -e "s|^mount_dir=.*|mount_dir=$mount|" \
    "$root/nginx/15-configure-listener.sh" > "$work/entrypoint.sh"

gateway() {
    TLS_CERT_DIR=${TLS_CERT_DIR:-} TLS_CERT_FILE=${TLS_CERT_FILE:-} TLS_KEY_FILE=${TLS_KEY_FILE:-} \
      sh "$work/entrypoint.sh"
}
gateway
grep -Fxq 'listen 80 default_server;' "$work/listener.conf"
! grep -q 'error_page 497' "$work/listener.conf"

TLS_CERT_FILE=fullchain.pem TLS_KEY_FILE=privkey.pem gateway
grep -Fxq "ssl_certificate \"$mount/fullchain.pem\";" "$work/listener.conf"
grep -Fxq 'listen 80 ssl default_server;' "$work/listener.conf"
grep -Fxq 'error_page 497 =308 https://$http_host$request_uri;' "$work/listener.conf"

TLS_CERT_DIR=/srv/certs TLS_CERT_FILE=/srv/certs/fullchain.pem TLS_KEY_FILE=/srv/certs/privkey.pem gateway
grep -Fxq "ssl_certificate_key \"$mount/privkey.pem\";" "$work/listener.conf"

TLS_CERT_DIR=./certs TLS_CERT_FILE=./certs/fullchain.pem TLS_KEY_FILE=./certs/privkey.pem gateway
grep -Fxq "ssl_certificate \"$mount/fullchain.pem\";" "$work/listener.conf"

TLS_CERT_FILE="$work/custom/cert.pem" TLS_KEY_FILE="$work/custom/key.pem" gateway
grep -Fxq "ssl_certificate \"$work/custom/cert.pem\";" "$work/listener.conf"

if TLS_CERT_FILE=fullchain.pem TLS_KEY_FILE='' gateway >"$work/partial.out" 2>&1; then
    echo 'Incomplete TLS pair accepted' >&2; exit 1
fi
grep -Fq 'Set TLS_CERT_FILE and TLS_KEY_FILE together' "$work/partial.out"
if TLS_CERT_FILE=missing.pem TLS_KEY_FILE=privkey.pem gateway >"$work/missing.out" 2>&1; then
    echo 'Missing TLS file accepted' >&2; exit 1
fi
grep -Fq "Missing or unreadable TLS file: $mount/missing.pem" "$work/missing.out"

# The common Certbot mistake: only live/domain was mounted, leaving archive out.
ln -s ../../archive/fullchain.pem "$mount/broken.pem"
if TLS_CERT_FILE=broken.pem TLS_KEY_FILE=privkey.pem gateway >"$work/broken.out" 2>&1; then
    echo 'Broken TLS symlink accepted' >&2; exit 1
fi
grep -Fq 'Broken TLS symlink:' "$work/broken.out"
grep -Fq 'whole /etc/letsencrypt tree' "$work/broken.out"

# Keeping both live and archive within the mount preserves relative symlinks.
mkdir -p "$mount/live/example.org" "$mount/archive/example.org"
cp "$mount/fullchain.pem" "$mount/archive/example.org/fullchain1.pem"
ln -s ../../archive/example.org/fullchain1.pem "$mount/live/example.org/fullchain.pem"
TLS_CERT_FILE=live/example.org/fullchain.pem TLS_KEY_FILE=privkey.pem gateway
grep -Fq "$mount/live/example.org/fullchain.pem" "$work/listener.conf"
printf 'Gateway TLS path tests passed.\n'
