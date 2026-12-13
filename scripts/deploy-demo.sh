#!/bin/sh
# Деплой одного статического демо за Caddy. Caddy не перезагружается и не правится.
# Скрипт написан под POSIX sh: n8n-деплойер запускает `sh deploydemo.sh <slug>`.
#
# Режимы:
#   ./deploy-demo.sh <slug>                # источник sites/<slug>/ (рабочее место n8n)
#   ./deploy-demo.sh <source-dir> [name]   # явный каталог-источник (локальный режим)
#
# Запуск от root на VPS. Что скрипт удаляет (и только это):
#   - собственные staging-копии в STAGING_ROOT (trap при выходе);
#   - предыдущую live-версию WEBROOT/<slug> после успешного swap.
# Источник sites/<slug>/ не изменяется и не удаляется.
# Сеть: только health-check на SITE_HOST (по умолчанию rootgun.com) через 127.0.0.1.
set -eu

# .env из текущего каталога (рабочее место n8n); значения из .env переопределяют дефолты.
if [ -f .env ]; then
    set -a
    # shellcheck disable=SC1091
    . ./.env
    set +a
fi
SITE_HOST="${SITE_HOST:-rootgun.com}"
WEBROOT="${WEBROOT:-/srv/www}"
STAGING_ROOT="${STAGING_ROOT:-/srv/.deploy/staging}"

die() { printf 'ERROR: %s\n' "$*" >&2; exit 2; }

ARG=${1:?usage: $0 <slug> | <source-dir> [name]}
if [ "$#" -ge 2 ]; then
    SRC=$1
    NAME=$2
    MODE=legacy
elif [ -d "sites/$ARG" ]; then
    SRC="sites/$ARG"
    NAME=$ARG
    MODE=slug
elif [ -d "$ARG" ]; then
    SRC=$ARG
    NAME=$(basename "$ARG")
    MODE=legacy
else
    SRC="sites/$ARG"
    NAME=$ARG
    MODE=slug
fi

if [ "$MODE" = slug ]; then
    printf '%s' "$NAME" | grep -Eq '^[a-z0-9-]{3,40}$' \
        || die "bad slug: $NAME (нужно ^[a-z0-9-]{3,40}$)"
else
    printf '%s' "$NAME" | grep -Eq '^demo-[A-Za-z0-9._-]+$' \
        || die "bad demo name: $NAME"
fi
[ -f "$SRC/index.html" ] || die "missing $SRC/index.html"
# Ловит классическую двойную загрузку `scp -r demo-7 .../demo-7`.
[ ! -d "$SRC/$NAME" ] || die "refusing: source contains nested $NAME/ (double upload?)"

[ -d "$WEBROOT" ] || die "WEBROOT не найден: $WEBROOT"
case "$STAGING_ROOT" in
    "$WEBROOT"|"$WEBROOT"/*) die "STAGING_ROOT должен быть вне WEBROOT" ;;
esac

install -d -m 0755 "$STAGING_ROOT"
STAGE="$STAGING_ROOT/${NAME}.$$"
OLD="$STAGING_ROOT/${NAME}.old.$$"
FAILED="$STAGING_ROOT/${NAME}.failed.$$"
cleanup() { rm -rf "$STAGE" "$FAILED"; }
trap cleanup EXIT

# Копируем в staging; live-каталог заменяется только в самом конце.
cp -a "$SRC/." "$STAGE/"
find "$STAGE" -type d -exec chmod 0755 {} +
find "$STAGE" -type f -exec chmod 0644 {} +
# Внутренние документы и выгрузки лидов Caddy не отдаёт (0600, не читаются caddy).
find "$STAGE" -type f \( -name 'README.md' -o -name 'lead_*.csv' -o -name 'lead_*.json' \) \
    -exec chmod 0600 {} +
chown -R root:root "$STAGE"

# Почти атомарная замена: два rename(), без частично загруженного live-дерева.
if [ -e "$WEBROOT/$NAME" ]; then
    mv "$WEBROOT/$NAME" "$OLD"
fi
mv "$STAGE" "$WEBROOT/$NAME"

# Health check только читает; Caddy не меняется. При провале — откат.
ok=0
for _ in 1 2 3 4 5; do
    code=$(curl -fsSk -o /dev/null -w '%{http_code}' \
        --resolve "$SITE_HOST:443:127.0.0.1" "https://$SITE_HOST/$NAME/" 2>/dev/null || true)
    if [ "$code" = "200" ]; then ok=1; break; fi
    sleep 1
done

if [ "$ok" != "1" ]; then
    mv "$WEBROOT/$NAME" "$FAILED"
    if [ -e "$OLD" ]; then mv "$OLD" "$WEBROOT/$NAME"; fi
    die "health check failed: https://$SITE_HOST/$NAME/ (откат выполнен)"
fi

rm -rf "$OLD"
echo "deployed: https://$SITE_HOST/$NAME/ (no caddy reload)"
