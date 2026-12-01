#!/bin/bash
set -euo pipefail
LOG=/var/log/scraper-post-deploy.log
exec >>"$LOG" 2>&1
echo "=== $(date -Is) post-run deploy start ==="
cd /opt/scraper

for i in $(seq 1 480); do
  st=$(/opt/scraper/scraper status -config /opt/scraper/config.yaml -run 10 2>/dev/null | grep '"status"' || true)
  case "$st" in
    *running*) sleep 30 ;;
    *) break ;;
  esac
done

echo "run 10 finished, waiting for auto-notify"
sleep 90

if [ -f scraper.new ]; then
  mv scraper.new scraper
  chown scraper:scraper scraper
  chmod +x scraper
fi

echo "recompute run 10 with categories"
/opt/scraper/scraper recompute -config /opt/scraper/config.yaml -run 10

if [ -f /tmp/scraper-bot.service ]; then
  cp /tmp/scraper-bot.service /etc/systemd/system/scraper-bot.service
  systemctl daemon-reload
  systemctl enable --now scraper-bot
fi

echo "restart worker with the new binary"
systemctl restart scraper

echo "=== $(date -Is) post-run deploy done ==="
systemctl --no-pager --lines=0 status scraper scraper-bot || true