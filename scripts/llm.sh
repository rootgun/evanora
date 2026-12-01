#!/usr/bin/env bash
# scripts/llm.sh — обёртка вызова LLM для моделей, которых нет в opencode напрямую.
# DeepSeek V4.1 Flash 1017 и Hy4 сейчас есть в opencode (opencode-go/...), поэтому
# основная дорога — поле model в frontmatter агента. Эта обёртка — запасной путь,
# если провайдера в opencode не окажется.
#
# Ключи — только в .env корня репозитория (в репозиторий не попадают):
#   LLM_BASE_URL=https://api.deepseek.com/v1   # базовый URL OpenAI-совместимого API
#   LLM_API_KEY=sk-...
#
# Вызов:
#   echo "промпт" | scripts/llm.sh <model>
#   scripts/llm.sh <model> prompt.txt
# Ответ модели — в stdout; диагностика — в stderr.
# Если у модели не OpenAI-совместимый API — не выдумывать: проверить в доке
# провайдера и дописать здесь.

set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

if [ ! -f .env ]; then
  echo "нет .env в корне репозитория" >&2
  exit 1
fi
set -a
# shellcheck disable=SC1091
. ./.env
set +a

: "${LLM_BASE_URL:?LLM_BASE_URL не задан в .env}"
: "${LLM_API_KEY:?LLM_API_KEY не задан в .env}"

model="${1:?usage: scripts/llm.sh <model> [файл-промпта]; без файла промпт читается из stdin}"

if [ $# -ge 2 ]; then
  prompt="$(cat "$2")"
else
  prompt="$(cat)"
fi

command -v jq >/dev/null || { echo "нужен jq (apt install jq)" >&2; exit 1; }

body="$(jq -n --arg m "$model" --arg p "$prompt" \
  '{model: $m, messages: [{role: "user", content: $p}]}')"

resp="$(curl -sS --max-time 120 --retry 2 --retry-delay 2 \
  -w '\n%{http_code}' \
  "${LLM_BASE_URL%/}/chat/completions" \
  -H "Authorization: Bearer ${LLM_API_KEY}" \
  -H "Content-Type: application/json" \
  -d "$body")" || { echo "curl: не достучался до ${LLM_BASE_URL}" >&2; exit 1; }

http="$(tail -n 1 <<<"$resp")"
payload="$(sed '$d' <<<"$resp")"

if [ "$http" != "200" ]; then
  echo "HTTP $http от LLM API" >&2
  printf '%s\n' "$payload" >&2
  exit 1
fi

jq -r '.choices[0].message.content // empty' <<<"$payload"
