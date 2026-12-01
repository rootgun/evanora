#!/usr/bin/env bash
# Deploy one static demo without touching Caddy.
# Usage: ./deploy-demo.sh /path/to/demo-10 [demo-10]
# Run as root on the VPS. No caddy reload/restart is performed.
set -euo pipefail

SRC=${1:?usage: $0 <source-dir> [demo-name]}
NAME=${2:-$(basename "$SRC")}
# Конфиг деплоя: WEBROOT и STAGING_ROOT берутся из окружения или .env в корне репозитория.
if [ -f .env ]; then
    set -a
    # shellcheck disable=SC1091
    . ./.env
    set +a
fi
WEBROOT="${WEBROOT:-}"
STAGING_ROOT="${STAGING_ROOT:-}"
# Preflight: без конфига не деплоим и ничего не копируем.
if [ -z "$WEBROOT" ] || [ -z "$STAGING_ROOT" ]; then
    echo "заполни WEBROOT/STAGING_ROOT в .env" >&2
    exit 2
fi

[[ "$NAME" =~ ^demo-[A-Za-z0-9._-]+$ ]] || { echo "bad demo name: $NAME" >&2; exit 2; }
[ -f "$SRC/index.html" ] || { echo "missing $SRC/index.html" >&2; exit 2; }
# Catches the classic `scp -r demo-7 .../demo-7` double upload.
if [ -d "$SRC/$NAME" ]; then
    echo "refusing: source contains nested $NAME/ (double upload?)" >&2
    exit 2
fi

install -d -m 0755 "$STAGING_ROOT"
STAGE="$STAGING_ROOT/${NAME}.$$"
OLD="$STAGING_ROOT/${NAME}.old.$$"
cleanup() { rm -rf "$STAGE" "$OLD"; }
trap cleanup EXIT

# Copy to staging first; the live directory is replaced only at the end.
cp -a "$SRC/." "$STAGE/"
find "$STAGE" -type d -exec chmod 0755 {} +
find "$STAGE" -type f -exec chmod 0644 {} +
# Internal docs/lead exports are blocked by Caddy and unreadable for other users.
find "$STAGE" -type f \( -name 'README.md' -o -name 'lead_*.csv' -o -name 'lead_*.json' \) \
    -exec chmod 0600 {} +
chown -R root:caddy "$STAGE"

# Near-atomic swap: only two rename() calls, no partial uploads in the live tree.
if [ -e "$WEBROOT/$NAME" ]; then
    mv "$WEBROOT/$NAME" "$OLD"
fi
mv "$STAGE" "$WEBROOT/$NAME"
rm -rf "$OLD"

# Health check only; does not modify Caddy.
curl -fsSk --resolve rootgun.com:443:127.0.0.1 -o /dev/null "https://rootgun.com/$NAME/"
echo "deployed: https://rootgun.com/$NAME/ (no caddy reload)"
