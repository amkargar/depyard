#!/bin/sh
# Compose terminates TLS here so the SPA and registry URLs share the same
# origin. Plain HTTP on the TLS listener redirects to HTTPS.
set -eu
conf=/etc/nginx/includes/listener.conf
cert=${TLS_CERT_FILE:-}
key=${TLS_KEY_FILE:-}
host_dir=${TLS_CERT_DIR:-}
host_dir=${host_dir%/}
mount_dir=/run/depyard/tls
if [ -z "$cert$key" ]; then
    echo 'listen 80 default_server;' > "$conf"
    exit 0
fi
if [ -z "$cert" ] || [ -z "$key" ]; then
    echo 'Set TLS_CERT_FILE and TLS_KEY_FILE together; refusing to start without a complete TLS pair.' >&2
    exit 1
fi

resolve_tls_file() {
    file=$1
    case "$file" in
        ''|*[!a-zA-Z0-9_/.-]*) echo 'Invalid TLS certificate/key path' >&2; exit 1 ;;
    esac
    # Compose mounts TLS_CERT_DIR at a fixed container location. Accept a
    # filename relative to that directory, its host path, or an explicit
    # container path (including custom mounts used by operators).
    case "$file" in
        "$mount_dir"/*) ;;
        *)
            if [ -n "$host_dir" ] && [ "${file#"$host_dir"/}" != "$file" ]; then
                file="$mount_dir/${file#"$host_dir"/}"
            else
                case "$file" in
                    /*) ;;
                    *) file="$mount_dir/${file#./}" ;;
                esac
            fi
            ;;
    esac
    if [ -L "$file" ] && ! [ -e "$file" ]; then
        echo "Broken TLS symlink: $file. Mount the directory containing both the link and its target; for Certbot, mount the whole /etc/letsencrypt tree, not just live/<domain>." >&2
        exit 1
    fi
    if ! [ -f "$file" ] || ! [ -r "$file" ]; then
        echo "Missing or unreadable TLS file: $file (requested: $1). TLS_CERT_DIR on the host must contain this file and is mounted at $mount_dir. Check the mount, filename, permissions and symlink targets." >&2
        exit 1
    fi
    printf '%s\n' "$file"
}
cert=$(resolve_tls_file "$cert")
key=$(resolve_tls_file "$key")
cat > "$conf" <<CONFIG
listen 80 ssl default_server;
ssl_protocols TLSv1.2 TLSv1.3;
ssl_certificate "$cert";
ssl_certificate_key "$key";
# NGINX reports plaintext on an SSL listener as 497. Keep the client-visible
# authority (including custom published ports and IPv6), raw path and query.
# 308 preserves methods and bodies when registry clients follow the redirect.
error_page 497 =308 https://\$http_host\$request_uri;
CONFIG
