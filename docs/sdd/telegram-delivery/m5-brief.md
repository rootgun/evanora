# Бриф M5 — Скрипт запуска парсера, systemd и деплой

Источник: PLAN.md, веха M5. Текст вехи — дословно; «Контекст» — интерфейсы и факты; «Ruling» — решения диспетчера.

## Файлы

- Создать: `scripts/parser-run.sh`
- Создать: `deploy/systemd/parser-run.service`
- Создать: `deploy/systemd/parser-run.timer`
- Создать: `deploy/systemd/notifier.service`
- Создать: `deploy/systemd/notifier.timer`

## Интерфейсы (из плана)

- `parser-run.sh` читает `EVANORA_ROOT` (по умолчанию `/opt/evanora`), `DOW_OVERRIDE`, `WEEK_OVERRIDE`, `DRY_RUN`.
- Пн — «Красота и уход», Ср — «Медицина», Пт — «Ремонт и стройка».
- Район недели: Вахитовский → Приволжский → Советский → Ново-Савиновский → Авиастроительный → Кировский → Московский.
- `notifier.service` запускает `notifier -config /opt/evanora/parser/v2/config.yaml -state /opt/evanora/state/notifier.db -limit 3`.

## Шаги

- [ ] 1. Написать `scripts/parser-run.sh` на POSIX sh: `set -eu`, день недели через `DOW_OVERRIDE` или `date +%u`, ниша по дню, район по номеру недели (`WEEK_OVERRIDE` или `date +%V`), `DRY_RUN=1` печатает команду. В остальных случаях `exec "$ROOT/bin/scraper2" run -config "$ROOT/parser/v2/config.yaml" -niche "$NICHE" -district "$DISTRICT" -max-pages 3`.
- [ ] 2. Проверить `sh -n scripts/parser-run.sh`; `DRY_RUN=1 DOW_OVERRIDE=1 WEEK_OVERRIDE=1 sh scripts/parser-run.sh` печатает «Красота и уход» и Вахитовский. Прогнать DOW 1..7 и WEEK 1..7, проверить ротацию.
- [ ] 3. Написать `parser-run.service`: `Type=oneshot`, `WorkingDirectory=/opt/evanora`, `EnvironmentFile=-/opt/evanora/.env`, `ExecStart=/opt/evanora/scripts/parser-run.sh`, `TimeoutStartSec=2h`.
- [ ] 4. Написать `parser-run.timer`: `OnCalendar=Mon,Wed,Fri *-*-* 01:00:00`, `Persistent=true`, `Unit=parser-run.service`. Проверить, что системный часовой пояс VPS — UTC (`timedatectl`); иначе поправить время.
- [ ] 5. Написать `notifier.service`: `Type=oneshot`, `EnvironmentFile=/opt/evanora/.env`, `ExecStart=/opt/evanora/bin/notifier -config /opt/evanora/parser/v2/config.yaml -state /opt/evanora/state/notifier.db -limit 3`, `TimeoutStartSec=5min`.
- [ ] 6. Написать `notifier.timer`: `OnCalendar=Mon..Fri *-*-* 06:00:00` (09:00 МСК), `Persistent=true`, `Unit=notifier.service`.
- [ ] 7. Подготовить команды первичного деплоя (не выполнять в этой вехе, если нет доступа): `GOOS=linux GOARCH=amd64 go build -o dist/scraper2 ./` и `... -o dist/notifier ./cmd/notifier`; создать `/opt/evanora/{bin,scripts,parser/v2,parser/data,state}`; скопировать бинарники, `score.yaml` в `/opt/evanora/score.yaml`, конфиг в `/opt/evanora/parser/v2/config.yaml`; `.env` 600; `systemctl daemon-reload`, `enable --now`.
- [ ] 8. `systemd-analyze verify deploy/systemd/*.service deploy/systemd/*.timer` (если доступно). Проверить, что юниты не ссылаются на `/opt/scraper-acc` и `/opt/scraper-v2`.
- [ ] 9. Коммит: `feat: systemd-таймеры и parser-run.sh для доставки лидов`.

**Проверка вехи:** скрипт детерминированно выбирает нишу/район; таймеры описывают Пн/Ср/Пт и Пн–Пт; пути только `/opt/evanora`.

## Контекст: факты и интерфейсы

- Спека §5/§7.5: рабочая раскладка `/opt/evanora/{bin,score.yaml,parser/v2/config.yaml,parser/data,state}`; VPS в UTC; 09:00 МСК = 06:00 UTC, 04:00 МСК = 01:00 UTC. Логи — journald; `notifier.db` — `/opt/evanora/state`; `.env` 600.
- Спека §7.1: «Определяет день недели; если не Пн/Ср/Пт — выходит 0». Район недели стартует с Вахитовского (неделя 1).
- `scraper2 run` флаги (M1): `-niche <имя>` (ровно одна), `-district <имя>` (повторяемый; M5 использует один район недели), `-max-pages 3`. `notifier` флаги (M3/M4): `-config`, `-state`, `-out`, `-limit`, `-dry-run`.
- Пункты таймеров: парсер Пн/Ср/Пт 01:00 UTC; нотификатор Пн–Пт 06:00 UTC. Оба `Persistent=true`; нотификатор не досылает несколько дней пачкой (один запуск = один дайджест).
- Шаг 7 — только подготовить скрипт/список команд деплоя в отчёте; сами команды НЕ выполнять (VPS-доступ — M6). Хранить команды в тексте отчёта m5-report.md, не в файле в репо.
- Шаг 4 «проверить timedatectl» и шаг 8 `systemd-analyze verify` — локально недоступны (Windows): выполнить статическую проверку текстов юнитов (grep на /opt/scraper-acc, /opt/scraper-v2 — ноль) и пометить в отчёте, что timedatectl/systemd-analyze остаются на M6 (VPS).

## Rulings

- R2 (2026-12-12): при DOW не из {1,3,5} скрипт печатает причину и выходит 0 (не exec парсер). Таймер стреляет только Пн/Ср/Пт — скрипт вторая линия защиты.
- R12 (2026-12-12): район недели = `WEEK % 7` от номера ISO-недели, индекс 0..6 по списку из плана (Вахитовский=0). `WEEK_OVERRIDE=1` → Вахитовский (шаг 2), WEEK 1..7 → полный круг (шаг 2). `date +%V` POSIX-корректен.
- R13 (2026-12-12): `DRY_RUN=1` печатает команду (exec-строку) в stdout и выходит 0; реальный exec — только иначе.
- R14 (2026-12-12): POSIX sh в среде недоступен на PATH, но есть в Git for Windows: `"C:\Program Files\Git\bin\sh.exe"`. Вызывать по полному пути (`& 'C:\Program Files\Git\bin\sh.exe' -n scripts/parser-run.sh`). `sh -n` + прогоны DRY_RUN — обязательная проверка шага 2.
- R15 (2026-12-12): `EnvironmentFile=-/opt/evanora/.env` у parser-run.service — с `-` (env может не существовать: скрипту нужны только overrides/DRY_RUN); у notifier.service — без `-` (без токена нотификатор обязан упасть). Дословно из плана.

## Ограничения (глобальные, из плана)

- VPS: `Persistent=true` у таймеров, но без досылки нескольких дней пачкой.
- Юниты и скрипт ссылаются только на `/opt/evanora` — ноль упоминаний `/opt/scraper-acc` и `/opt/scraper-v2`.
- Секреты не попадают в файлы вехи (`.env` только на VPS).
- В коммит — только файлы вехи: scripts/parser-run.sh + 4 юнита. Чужие изменения (CONTRACT.md, scripts/deploy-demo.sh, agents_n8n/, .opencode/) не коммитить.
- Коммит один, сообщение из шага 9.
