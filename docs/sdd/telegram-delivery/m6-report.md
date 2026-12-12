# M6 — отчёт, день 0: деплой на VPS и приёмка (шаги 1–7)

Статус: шаги 1–7 закрыты 2026-12-12 (UTC) / 2026-12-13 (MSK). Шаг 8 (5 будних дней) стартует Пн 2026-12-14, шаг 10 (закрывающий коммит) — после накопления журнала. Ведение M6 — контролёр по ssh (решение человека в леджере).

Среда: Debian 13 (trixie), x86_64, systemd 257.13, TZ=Etc/UTC, python3/sha256sum/systemd-analyze/curl есть (sqlite3/jq/unzip нет — проверки через python3). Доступ: ssh root@48.103.144.96, ключ id_ed25519 (passphrase от человека; askpass через SSH_ASKPASS_REQUIRE=force, хелпер во временной зоне; vm_debian_key не авторизован).

## Деплой (шаги 1–2)

- Сборка linux/amd64 CGO_ENABLED=0 из parser/v2 во временную зону (parser/v2/dist не gitignored — не использован, дерево чистое).
- Раскладка по m5-report: `/opt/evanora/{bin,scripts,parser/v2,parser/data,state}`, юниты в /etc/systemd/system, `.env` → /opt/evanora/.env (600).
- SHA256 всех 10 файлов байт-в-байт = локальным (scraper2 c3f00145…, notifier eba4d26b… → переподнят до b07f7520… после фиксов; score.yaml, config.yaml, parser-run.sh, 4 юнита, .env).
- Права: `.env` 600, бинари и parser-run.sh 755, юниты и конфиги 644. `/opt/scraper-acc` и `/opt/scraper-v2` не тронуты.
- Конфиг: полный config.yaml (7 district-строк, 0 секретов), score_path ../../score.yaml → /opt/evanora/score.yaml. systemd-analyze verify 4 юнитов — OK. R22 подтверждён: CR=0 во всех файлах (и после scp).

## Прогон слайса (шаг 3)

- DRY_RUN без override (сервер — суббота, DOW=6): «не Пн/Ср/Пт», exit 0 — R2-гейт живо.
- DRY_RUN DOW_OVERRIDE=1: exec-строка байт-проверена (`scraper2 run -config … -niche «Красота и уход» -district «Вахитовский» -max-pages 3`, CR=0).
- Реальный прогон (ручной DOW_OVERRIDE=1; ISO-неделя 50 → Вахитовский = стартовый район §10): run 1 `finished` 21:23:40Z→21:44:57Z (~21 мин), orgs 515 (яндекс 285, 2ГИС 230, details 394), лидов 340 (339 с телефоном; A 118 / B 219 / C 3), джобы 502 done / 0 failed, errors 0, score 42.8–74.8 (avg 57.4), runs.error пуст.

## Notifier (шаги 4–7)

- Dry-run (шаг 4): RC=0, zip `leads-2026-12-12-20261212-214557-8680.zip` — summary.json (selected 3, remaining 190), leads.csv (24 колонки, `;`), leads.jsonl, site_briefs.jsonl, leads/<slug>.json ×3 (ключи lead+brief). Имя файла в карточке — юнит-тест M4 + живой дайджест.
- Реальная отправка (шаг 5): после устранения двух неудачных стартов (см. «Находки») — RC=0, sent=3 (batch 20261212-215439-ed58, message_id=4, document_id=3): дайджест с 3 карточками + zip в группе у человека.
- Дедуп (шаг 6): повторный прогон → sent 3→6, все fingerprint различны, ушли лиды 316/52/161 (batch 20261212-215501-720a) — дублей 0.
- Алерты (шаг 7): временная БД (прогон finished с error, 0 лидов) → dry-run напечатал ТОЛЬКО zip-строку → fix 6457937 (R21/R25) → re-test: «dry-run: алерт (не отправлен): ⚠️ последний прогон упал: …», RC=0, sent пуст.

## Находки приёмки и фиксы

1. **Утечка токена в ошибке (критично) → fix(v2) f46c4fd.** Причина падения №1: токен в `.env` содержал `\r` (CRLF Windows-файла) → `url.Parse` «invalid control character». Одновременно дефект M4: URL с токеном попадал в текст ошибки (ветка конструирования запроса не покрывалась редакцией; `url.Error` печатает адрес через `%q` — escape-форма не матчилась простой заменой). Фикс: redact всех форм записи токена в единой воронке ошибок `do` (raw/TrimSpace/Quote/QuoteToASCII/QueryEscape/PathEscape); TestTelegramParseErrorNoToken RED→GREEN. Reviewer: Spec ✅ / Approved (2 Minor — верхний/нижний регистр hex в экзотических формах, читаемость при whitespace-only токене; паркованы в леджер). `.env` почищен от CR локально (2→0) и на сервере (600, ключи на месте). journald токена не содержит (0 вхождений; обе неудачи — ручные ssh-прогоны).
2. **Нет `/start` у бота.** Причина падения №2: `HTTP 400: chat not found` — getUpdates 0 чатов. Человек отправил `/start`; также добавил бота в группу: chat_id из `.env` = группа, getChat ok. Адресат доставки — группа (решение человека).
3. **Dry-run не печатал алерт → fix(v2) 6457937** (R21). queueAlert вынесен (R8 «не запускался», упавший прогон, «не дал новых лидов», пустая очередь); dry-run печатает тот же текст, Sender не вызывается, sent пуст, контракт M3 сохранён. Reviewer: Spec ✅ / Approved (2 Minor; паркованы).

Инвариант «частичная отправка не помечает лид» подтверждён обоими неудачными прогонами (sent пуст, zip оставался, следующий прогон повторил отправку).

## Таймеры и journald

- parser-run.timer: enabled+active, Next Пн 2026-12-14 01:00 UTC; notifier.timer: enabled+active, Next Пн 06:00 UTC (=09:00 МСК). Persistent=true у обоих.
- R24 (живое наблюдение): systemd 257 при ПЕРВОЙ активации Persistent-таймера не делает catch-up — stamp создаётся при активации, сервис не запускается. Следствие: ручные шаги 5–7 без сюрпризов от таймеров.
- journald по parser-run.service/notifier.service пуст; 6 err-строк за окно — шум systemd-ssh-generator (AF_VSOCK CID), вне нашей зоны. Токена в journald нет.

## Состояние

- sent=6 (2 партии), дублей 0; очередь: ~184 неотправленных кандидатов; batches: 5 zip (2 — от неудачных стартов, sent по ним пуст).
- Чужие изменения дерева (CONTRACT.md, scripts/deploy-demo.sh, agents_n8n/, .opencode/) не тронуты и не коммитились.
- Рекомендация человеку (не блокер): ротация токена у @BotFather после стабилизации M6 (токен попадал в вывод ошибки сессии контролёра до f46c4fd).

## Дальше (шаги 8–10)

- Пн 2026-12-14, 01:00 UTC: первый плановый слайс (ISO-неделя 51 → Приволжский), 06:00 UTC: первая плановая доставка (09:00 МСК).
- Шаг 8: 5 будних дней подряд — по 3 карточки, 0 дублей, zip открывается, journald без ошибок; журнал в PLAN.md (день 0 записан) и в DECISIONS.md.
- Шаг 10: закрывающий коммит «docs: приёмка доставки лидов в Telegram» — после накопления журнала; промежуточный док-коммит дня 0 сделан отдельно.
