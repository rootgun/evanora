# Доставка лидов в Telegram: план реализации

> Активный план. Выполнять вехи по порядку, шаги отмечать чекбоксами (`- [ ]`).

**Цель:** парсер v2 работает на VPS, а отдельный Go-нотификатор каждый будний день присылает в личный Telegram 3 карточки лидов и zip с JSON/brief/CSV для ручной сборки лендингов.

**Архитектура:** парсер остаётся без Telegram и только пополняет SQLite. Нотификатор читает БД парсера read-only, держит свою `notifier.db` для дедупа, выбирает 3 лучших неотправленных лида и шлёт их через Telegram Bot API. Парсер запускается systemd-таймером Пн/Ср/Пт, нотификатор — Пн–Пт.

**Стек:** Go 1.27, стандартная библиотека (`net/http`, `archive/zip`, `encoding/json`, `database/sql`), `modernc.org/sqlite`, POSIX sh, systemd, Telegram Bot API. Новых зависимостей нет.

**Спека:** `docs/TELEGRAM-DELIVERY-DESIGN.md`. Прочитать целиком до начала. План уточняет два места спеки: доставка по будням (не каждый день) и отсутствие авто-пополнения на старте.

**Статус плана:** активен с 2026-12-12.

## Как отмечать выполнение

Над каждой вехой стоит строка статуса. После выполнения вехи замени строку:

- было: `***M1 — не закрыт**`
- стало: `***M1 ✅ закрыт 2026-12-12**`

Дата — день, когда веха реально закрыта: тесты/проверки прошли, коммит сделан. Не ставь дату заранее.

## Перед началом

- Прочитай `AGENTS.md`, спеку, этот план и `docs/DECISIONS.md` (правила парсера и формат журнала).
- Рабочее дерево уже содержит чужие изменения: `CONTRACT.md`, `scripts/deploy-demo.sh`, untracked `agents_n8n/`. Не откатывай и не коммить их. В коммит каждой вехи попадают только её файлы.
- Локальные проверки: `cd parser/v2`, затем `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .`.
- VPS: `root@48.103.144.96`. Не трогай `/opt/scraper-acc` и `/opt/scraper-v2`. Рабочая раскладка — `/opt/evanora`.
- Секреты только в `/opt/evanora/.env` с правами 600. Токен не должен попадать в код, логи, ошибки, zip и git.

## Файловая структура

Создать:

- `parser/v2/internal/export/api.go` — экспортируемые обёртки CSV/JSONL/brief для нотификатора.
- `parser/v2/internal/store/notify.go` — read-only открытие БД, выборка кандидатов, счётчик новых лидов.
- `parser/v2/internal/notify/state.go` — `notifier.db`, таблица `sent`.
- `parser/v2/internal/notify/select.go` — фильтрация отправленных, выбор 3 с разнообразием ниш, slug.
- `parser/v2/internal/notify/batch.go` — сборка zip и файлов партии.
- `parser/v2/internal/notify/format.go` — HTML-карточки, дайджест, алерты.
- `parser/v2/internal/notify/telegram.go` — клиент Bot API.
- `parser/v2/internal/notify/run.go` — сценарий одного запуска.
- `parser/v2/cmd/notifier/main.go` — точка входа нотификатора.
- `scripts/parser-run.sh` — выбор ниши/района и запуск парсера.
- `deploy/systemd/parser-run.service`, `.timer`, `notifier.service`, `.timer`.

Изменить:

- `parser/v2/internal/cli/cli.go` — поля `niche`, `district`, флаги и валидация.
- `parser/v2/internal/cli/run.go` — `prepareListJobs` использует нишу и районы из флагов.
- `parser/v2/internal/cli/run_test.go` — тесты флагов.
- `parser/v2/internal/export/csv.go`, `json.go` — писатели принимают `io.Writer`, байты не меняются.
- `parser/v2/internal/store/read.go` — при необходимости вынести общий скан (без изменения поведения).
- `docs/DECISIONS.md`, `AGENTS.md`, `PROJECT.md`, спека — в M7.

Тесты создать:

- `parser/v2/internal/export/api_test.go`
- `parser/v2/internal/store/notify_test.go`
- `parser/v2/internal/notify/state_test.go`, `select_test.go`, `batch_test.go`, `telegram_test.go`, `format_test.go`, `run_test.go`

## Глобальные ограничения

- Парсер не получает Telegram. `strings scraper2 | grep -i "api.telegram.org"` пусто. Telegram живёт в отдельном бинаре `notifier`.
- `notifier` открывает БД парсера только read-only и никогда не пишет в `leads`, `runs`, `jobs`, `errors`. Состояние — только в `notifier.db`.
- Экспорты парсера остаются байт-в-байт: golden-тесты §12c зелёные, `go test -count=1 ./...` без FAIL.
- Сторонние зависимости не добавляются.
- Никаких авто-отправок клиентам, цен, сроков, скидок и договоров. Бот шлёт только владельцу.
- Массовые рассылки не делаются.
- VPS: `Persistent=true` у таймеров, но без досылки нескольких дней пачкой.
- Язык карточек, алертов и документации — русский. Комментарии в коде — как в репозитории, русские.
- Коммиты небольшие, по вехам: `feat(v2): ...`, `fix(v2): ...`, `docs: ...`.

## Review Focus

1. **Дедуп между прогонами.** Лид, отправленный один раз, не появляется снова, даже если парсер нашёл его в новом прогоне и обновил `run_id`. Проверка: повторный `notifier` на той же БД не выбирает тот же fingerprint.
2. **Частичная отправка.** Если документ ушёл, а сообщение упало, лид не помечается отправленным. Следующий запуск повторяет; потеря лида недопустима.
3. **Фильтры выборки.** В карточки не попадают лиды без телефона, tier C или с сайтом (`site_yandex`/`site_2gis`). Проверка: по одному лиду каждого вида.
4. **Секреты.** Токен и chat_id не попадают в ошибки, логи, zip, git и сообщения. Отправка только в `TELEGRAM_CHAT_ID`.
5. **Байты экспорта.** Рефакторинг писателей на `io.Writer` не меняет CSV/JSONL/brief: сравнение с текущими файлами побайтово, golden-тесты зелёные.

---

***M1 ✅ закрыт 2026-12-12**

### M1. Флаги парсера `-niche` и `-district`

**Файлы:**
- Изменить: `parser/v2/internal/cli/cli.go`
- Изменить: `parser/v2/internal/cli/run.go`
- Тест: `parser/v2/internal/cli/run_test.go`

**Интерфейсы:**
- В `options` добавить `niche string` и `district stringList`.
- `newFlagSet` регистрирует `-niche` (строка) и `-district` (повторяемый).
- `prepareListJobs(runID int64, opts *options) (int, error)` использует `opts.niche` и `opts.district`.
- `run(args []string, stdout, stderr io.Writer) int` возвращает `exitUsage` (2) при конфликте `-niche`/`-rubric` и при неизвестной нише/районе.

**Шаги:**

- [x] 1. В `run_test.go` добавить тест `TestPrepareListJobsNicheAndDistrict`. Во временном конфиге две ниши (`Кофейни` с рубрикой `кофе`, `Медицина` с `клиника` и `узи`) и два района (`Район`, `Второй`). Собрать `options{niche: "Медицина", district: stringList{"Второй"}, source: "yandex", maxPages: 1}`. Ожидание: 4 list-джоба (2 рубрики × (1 базовая + 1 районная)); среди ref есть `клиника@клиника Второй#1` и `узи@узи Второй#1`; района `Район` нет.
- [x] 2. Прогнать `go test ./internal/cli -run TestPrepareListJobsNicheAndDistrict -count=1`. Ожидание: FAIL, поля/флаги ещё не существуют.
- [x] 3. Добавить поля и флаги в `cli.go`. Валидацию сделать после `openApp` и только для команды `run`: `-niche` вместе с `-rubric` → сообщение «нельзя одновременно -niche и -rubric» и exit 2; неизвестная ниша → «неизвестная ниша»; неизвестный район → «неизвестный район». Значения ниши брать из `cfg.Niches`, районов из `cfg.Districts`.
- [x] 4. В `prepareListJobs` заменить источник рубрик: при непустом `opts.niche` брать `cfg.Niches[opts.niche]`, иначе прежняя логика (`-rubric`, затем все ниши). Районы: при непустом `opts.district` брать его, иначе `cfg.Districts`.
- [x] 5. Прогнать тест из шага 1. Ожидание: PASS.
- [x] 6. Добавить тесты `TestRunRejectsNicheWithRubric`, `TestRunRejectsUnknownNiche`, `TestRunRejectsUnknownDistrict`: вызов `run` с валидным временным конфигом, ожидание кода 2 и текста ошибки в stderr.
- [x] 7. Прогнать `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .`. Ожидание: 0 FAIL, пусто.
- [x] 8. Коммит: `feat(v2): cli — флаги -niche и -district для слайса прогона`.

**Проверка вехи:** все тесты зелёные; `-niche` без флага не меняет прежнее поведение; экспорт не тронут.

---

***M2 ✅ закрыт 2026-12-12**

### M2. Экспортируемые писатели и read-only выборка

**Файлы:**
- Создать: `parser/v2/internal/export/api.go`
- Изменить: `parser/v2/internal/export/csv.go`, `parser/v2/internal/export/json.go`
- Создать: `parser/v2/internal/store/notify.go`
- Тест: `parser/v2/internal/export/api_test.go`
- Тест: `parser/v2/internal/store/notify_test.go`

**Интерфейсы:**
- `func LeadJSON(l store.Lead) JSONLead`
- `func LeadBrief(l store.Lead, city string) Brief`
- `func WriteLeadsCSV(w io.Writer, leads []store.Lead) error`
- `func WriteLeadsJSONL(w io.Writer, leads []store.Lead) error`
- `func WriteBriefsJSONL(w io.Writer, leads []store.Lead, city string) error`
- `func OpenReadOnly(path string) (*Store, error)`
- `func (s *Store) NotifyCandidates(limit int) ([]Lead, error)`
- `func (s *Store) CountLeadsCreatedAfter(t time.Time) (int, error)`

**Шаги:**

- [x] 1. В `export/api_test.go` добавить `TestExportWritersMatchFiles`. Взять полный `store.Lead` из существующей фикстуры `json_test.go`. Записать `WriteLeadsCSV`, `WriteLeadsJSONL`, `WriteBriefsJSONL` в буферы и сравнить побайтово с `writeLeadsCSV`, `writeLeadsJSONL`, `writeBriefs` во временные файлы. Ожидание: байты равны.
- [x] 2. Прогнать тест. Ожидание: FAIL, функций нет.
- [x] 3. Вынести тела писателей в экспортируемые функции с `io.Writer`; старые файловые функции оставить тонкими обёртками, чтобы golden-тесты не менялись. `writeJSONEnc` принимает `io.Writer`.
- [x] 4. Прогнать тест и golden-тесты `go test ./internal/export -count=1`. Ожидание: PASS.
- [x] 5. В `store/notify_test.go` добавить `TestNotifyCandidates`. Через `store.Open` создать временную БД, вставить 5 лидов: A с телефоном и без сайта, B с телефоном и без сайта, C с телефоном, A с сайтом, B без телефона. Закрыть, открыть `OpenReadOnly`, вызвать `NotifyCandidates(10)`. Ожидание: только A и B без сайта и с телефоном, порядок score DESC.
- [x] 6. Прогнать тест. Ожидание: FAIL.
- [x] 7. Реализовать `OpenReadOnly` (DSN с `mode=ro`, без создания схемы) и `NotifyCandidates` через `leadColumns`/`leadScan` с условиями `has_phone=1`, `tier IN ('A','B')`, `site_yandex=0`, `site_2gis=0`, `ORDER BY score DESC, id ASC`, `LIMIT ?`. Добавить `CountLeadsCreatedAfter` запросом `COUNT(*)` с `created_at >= ?`.
- [x] 8. Прогнать тест. Ожидание: PASS. Отдельно проверить, что `OpenReadOnly` на несуществующем пути возвращает ошибку.
- [x] 9. `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .`. Ожидание: 0 FAIL.

- [x] 10. Коммит: `feat(v2): export api и read-only выборка лидов для нотификатора`.

**Проверка вехи:** golden-тесты экспорта зелёные; `notifier` сможет читать БД, не открывая её на запись.

---

***M3 ✅ закрыт 2026-12-12**

### M3. Нотификатор: очередь, выборка, zip (dry-run)

**Файлы:**
- Создать: `parser/v2/internal/notify/state.go`
- Создать: `parser/v2/internal/notify/select.go`
- Создать: `parser/v2/internal/notify/batch.go`
- Создать: `parser/v2/internal/notify/run.go`
- Создать: `parser/v2/cmd/notifier/main.go`
- Тест: `parser/v2/internal/notify/state_test.go`, `select_test.go`, `batch_test.go`, `run_test.go`

**Интерфейсы:**
- `type Sent struct { Fingerprint string; LeadID int64; BatchID string; SentAt time.Time; MessageID int64; DocumentID int64 }`
- `func OpenState(path string) (*State, error)`
- `func (s *State) SentSet() (map[string]struct{}, error)`
- `func (s *State) MarkSent(entries []Sent) error`
- `func Pick(candidates []store.Lead, sent map[string]struct{}, limit int) []store.Lead`
- `func Slug(l store.Lead) string`
- `type Batch struct { ID string; ZipPath string; Leads []store.Lead; Slugs map[string]string; Remaining int }`
- `func BuildBatch(outDir string, leads []store.Lead, remaining int, run *store.Run, city string, now time.Time) (*Batch, error)`
- `type Options struct { ConfigPath, StatePath, OutDir string; Limit int; DryRun bool; Now func() time.Time }`
- `func Run(opts Options) error`
- `cmd/notifier/main.go`: флаги `-config`, `-state`, `-out`, `-limit`, `-dry-run`.

**Шаги:**

- [x] 1. `state_test.go`: `TestStateMarkSentIdempotent`. Открыть `notifier.db` в `t.TempDir()`, `SentSet` пуст, `MarkSent` двух записей, `SentSet` содержит оба fingerprint, повторный `MarkSent` не падает и не дублирует.
- [x] 2. Прогнать. Ожидание: FAIL.

- [x] 3. Реализовать `State` с таблицей `sent` (`fingerprint PRIMARY KEY`, `lead_id`, `batch_id`, `sent_at`, `message_id`, `document_id`), `INSERT ... ON CONFLICT(fingerprint) DO UPDATE`. `MarkSent` в транзакции.
- [x] 4. `select_test.go`: `TestPickSkipsSentAndDiversifies`. 6 кандидатов: 3 ниши, один уже в `sent`, лимит 3. Ожидание: выбранные не содержат отправленного; сначала по одному из разных ниш, затем добор по score. `TestSlugPattern` проверяет `^[a-z0-9-]{3,40}$`, транслит кириллицы, уникальный суффикс fingerprint.
- [x] 5. Реализовать `Pick` и `Slug`.
- [x] 6. `batch_test.go`: `TestBuildBatchZipContents`. Два лида, `BuildBatch` в `t.TempDir()`. Ожидание: zip существует; внутри `summary.json`, `leads.csv`, `leads.jsonl`, `site_briefs.jsonl` и `leads/<slug>.json`; CSV/JSONL/brief побайтово совпадают с `export.Write*`; в `<slug>.json` есть ключи `lead` и `brief`; `summary.json` содержит дату, batch_id, число выбранных и `remaining`.
- [x] 7. Реализовать `BuildBatch`: временный каталог, файлы через `export.Write*`, zip с прямыми слэшами, удаление временного каталога, zip в `outDir` с именем `leads-YYYY-MM-DD-<batch>.zip`. После успешной сборки удалять zip старше 30 дней в `outDir` (не больше 30 файлов).
- [x] 8. `run_test.go`: `TestRunDryRunWritesZipNoState`. Временный конфиг и БД, 4 подходящих лида, `Run` с `DryRun: true`, `Limit: 3`. Ожидание: zip создан, `notifier.db` не содержит записей `sent`, повторный dry-run не меняет состояние.
- [x] 9. Реализовать `Run`: `config.Load`, `store.OpenReadOnly(cfg.Storage.DB)`, `OpenState`, `LastRun`, `NotifyCandidates(500)`, `SentSet`, `Pick`, `BuildBatch(..., cfg.City, ...)`. `-out` по умолчанию `filepath.Join(filepath.Dir(StatePath), "batches")`. При `DryRun` напечатать путь zip и список slug, выйти 0. Без Telegram на этой вехе.
- [x] 10. Реализовать `cmd/notifier/main.go` с флагами и вызовом `notify.Run`; ошибки в stderr, exit 1.
- [x] 11. `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .`; `cd parser/v2 && go run ./cmd/notifier -config <временный> -state <временный> -dry-run` на тестовой БД. Ожидание: zip, 0 FAIL.
- [x] 12. Коммит: `feat(v2): notifier — очередь, выборка и zip (dry-run)`.

**Проверка вехи:** dry-run создаёт zip с нужными файлами; состояние `sent` пустое; реальная отправка ещё не включена.

---

***M4 ✅ закрыт 2026-12-12**

### M4. Telegram, карточки и алерты

**Файлы:**
- Создать: `parser/v2/internal/notify/telegram.go`
- Создать: `parser/v2/internal/notify/format.go`
- Изменить: `parser/v2/internal/notify/run.go`
- Изменить: `parser/v2/cmd/notifier/main.go`
- Тест: `parser/v2/internal/notify/telegram_test.go`, `format_test.go`, `run_test.go`

**Интерфейсы:**
- `type Sender interface { SendMessage(ctx context.Context, text string) (int64, error); SendDocument(ctx context.Context, path, caption string) (int64, error) }`
- `type Telegram struct { BaseURL, Token, ChatID string; HTTP *http.Client; Sleep func(time.Duration) }`
- `func NewTelegram(token, chatID string) *Telegram`
- `func EscapeHTML(s string) string`
- `func Card(l store.Lead, slug string) string`
- `func Digest(leads []store.Lead, slugs map[string]string, remaining int, run *store.Run) string`
- `func Alert(text string) string`
- `Options` получает `Sender Sender`.

**Шаги:**

- [x] 1. `telegram_test.go`: `TestTelegramSendMessage`. `httptest.Server` проверяет путь `/bot<token>/sendMessage`, поля `chat_id`, `text`, `parse_mode=HTML`. Ожидание: PASS после реализации.
- [x] 2. `TestTelegramSendDocument`: multipart содержит `chat_id`, `caption`, файл с байтами zip; ответ `{"ok":true,"result":{"message_id":42}}`.
- [x] 3. `TestTelegramRetry429`: первый ответ 429 с `retry_after`, второй 200; `Sleep` подменён, проверено 2 запроса. `TestTelegramNoRetry400`: 400 → одна попытка, ошибка содержит `description`, но не токен.
- [x] 4. Реализовать `Telegram`: POST form/multipart, таймаут 30 с, 3 попытки на 429/5xx/сетевые ошибки с паузами 1/3/9 с, 4xx кроме 429 без повтора. В ошибках не печатать URL с токеном.
- [x] 5. `format_test.go`: `TestCardEscapesHTML` (имя с `<`, `&`), карточка содержит `leads/<slug>.json`, телефон, рейтинг, отзывы, ссылки; `TestDigestRemaining` содержит «осталось N»; `TestAlert` не пустой.
- [x] 6. Реализовать `format.go`: HTML-экранирование, карточка по образцу спеки, ссылки «Яндекс»/«2ГИС» только при непустом URL, `parse_mode=HTML`.
- [x] 7. `run_test.go`: `TestRunMarksSentOnlyAfterBoth` с фейковым `Sender`, который считает вызовы; `TestRunPartialSendDoesNotMark` (документ ок, сообщение ошибка) — `sent` пуст; `TestRunEmptyQueueSendsAlert` — 0 кандидатов, отправлен только алерт, `sent` пуст. `TestRunLowQueueAddsLine` — 1–2 лида, дайджест и «осталось N».
- [x] 8. Дописать `Run`: собрать batch, отправить документ, отправить сообщение, только после обоих `MarkSent`. Если выбрано 0 — алерт. Если последний прогон упал или новых лидов 0 (считать `CountLeadsCreatedAfter(lastRun.StartedAt)`) — строка в дайджесте. Если очередь меньше 3 после отправки — строка, без второго алерта. При ошибке отправки — exit 1 и запись в stderr; повтор на следующем запуске.
- [x] 9. `cmd/notifier/main.go`: без `-dry-run` читать `TELEGRAM_BOT_TOKEN` и `TELEGRAM_CHAT_ID`; если пусто — ошибка. `-dry-run` работает без них.
- [x] 10. `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .`; проверка, что в логах/ошибках нет токена (grep по тестовым строкам).
- [x] 11. Коммит: `feat(v2): notifier — Telegram, карточки и алерты`.

**Проверка вехи:** unit-тесты Telegram зелёные; частичная отправка не помечает лид; карточка содержит имя файла; токен не утекает.

---

***M5 ✅ закрыт 2026-12-12**

### M5. Скрипт запуска парсера, systemd и деплой

**Файлы:**
- Создать: `scripts/parser-run.sh`
- Создать: `deploy/systemd/parser-run.service`
- Создать: `deploy/systemd/parser-run.timer`
- Создать: `deploy/systemd/notifier.service`
- Создать: `deploy/systemd/notifier.timer`

**Интерфейсы:**
- `parser-run.sh` читает `EVANORA_ROOT` (по умолчанию `/opt/evanora`), `DOW_OVERRIDE`, `WEEK_OVERRIDE`, `DRY_RUN`.
- Пн — «Красота и уход», Ср — «Медицина», Пт — «Ремонт и стройка».
- Район недели: Вахитовский → Приволжский → Советский → Ново-Савиновский → Авиастроительный → Кировский → Московский.
- `notifier.service` запускает `notifier -config /opt/evanora/parser/v2/config.yaml -state /opt/evanora/state/notifier.db -limit 3`.

**Шаги:**

- [x] 1. Написать `scripts/parser-run.sh` на POSIX sh: `set -eu`, день недели через `DOW_OVERRIDE` или `date +%u`, ниша по дню, район по номеру недели (`WEEK_OVERRIDE` или `date +%V`), `DRY_RUN=1` печатает команду. В остальных случаях `exec "$ROOT/bin/scraper2" run -config "$ROOT/parser/v2/config.yaml" -niche "$NICHE" -district "$DISTRICT" -max-pages 3`.
- [x] 2. Проверить `sh -n scripts/parser-run.sh`; `DRY_RUN=1 DOW_OVERRIDE=1 WEEK_OVERRIDE=1 sh scripts/parser-run.sh` печатает «Красота и уход» и Вахитовский. Прогнать DOW 1..7 и WEEK 1..7, проверить ротацию.
- [x] 3. Написать `parser-run.service`: `Type=oneshot`, `WorkingDirectory=/opt/evanora`, `EnvironmentFile=-/opt/evanora/.env`, `ExecStart=/opt/evanora/scripts/parser-run.sh`, `TimeoutStartSec=2h`.
- [x] 4. Написать `parser-run.timer`: `OnCalendar=Mon,Wed,Fri *-*-* 01:00:00`, `Persistent=true`, `Unit=parser-run.service`. Проверить, что системный часовой пояс VPS — UTC (`timedatectl`); иначе поправить время.
- [x] 5. Написать `notifier.service`: `Type=oneshot`, `EnvironmentFile=/opt/evanora/.env`, `ExecStart=/opt/evanora/bin/notifier -config /opt/evanora/parser/v2/config.yaml -state /opt/evanora/state/notifier.db -limit 3`, `TimeoutStartSec=5min`.
- [x] 6. Написать `notifier.timer`: `OnCalendar=Mon..Fri *-*-* 06:00:00` (09:00 МСК), `Persistent=true`, `Unit=notifier.service`.
- [x] 7. Подготовить команды первичного деплоя (не выполнять в этой вехе, если нет доступа): `GOOS=linux GOARCH=amd64 go build -o dist/scraper2 ./` и `... -o dist/notifier ./cmd/notifier`; создать `/opt/evanora/{bin,scripts,parser/v2,parser/data,state}`; скопировать бинарники, `score.yaml` в `/opt/evanora/score.yaml`, конфиг в `/opt/evanora/parser/v2/config.yaml`; `.env` 600; `systemctl daemon-reload`, `enable --now`.
- [x] 8. `systemd-analyze verify deploy/systemd/*.service deploy/systemd/*.timer` (если доступно). Проверить, что юниты не ссылаются на `/opt/scraper-acc` и `/opt/scraper-v2`.
- [x] 9. Коммит: `feat: systemd-таймеры и parser-run.sh для доставки лидов`.

**Проверка вехи:** скрипт детерминированно выбирает нишу/район; таймеры описывают Пн/Ср/Пт и Пн–Пт; пути только `/opt/evanora`.

---

***M6 — не закрыт**

### M6. Живая приёмка на VPS

**Файлы:**
- Изменить: `docs/DECISIONS.md` (запись о приёмке и решениях)
- При необходимости: файлы M1–M5 по результатам приёмки

**Предусловия (человек):**
- Создан бот у @BotFather.
- `TELEGRAM_BOT_TOKEN` и `TELEGRAM_CHAT_ID` лежат в `/opt/evanora/.env` с правами 600.
- Есть доступ к VPS и право запускать systemd.

**Шаги:**

- [x] 1. Собрать linux/amd64 `scraper2` и `notifier`, разложить в `/opt/evanora` по M5. Не трогать `/opt/scraper-acc` и `/opt/scraper-v2`. (2026-12-12: SHA256 байт-в-байт, права 600/755/644; notifier переподнимался после fix f46c4fd и 6457937)
- [x] 2. Проверить конфиг: полный `parser/v2/config.yaml` с 7 районами, не `config.acceptance.yaml`. `score_path` резолвится в `/opt/evanora/score.yaml`. (2026-12-12: 7 district-строк, SHA = локальному, systemd-analyze verify OK, TZ=Etc/UTC)
- [x] 3. `DRY_RUN=1 /opt/evanora/scripts/parser-run.sh`; затем реальный прогон одного слайса (Пн/Ср/Пт по расписанию или вручную). Проверить `runs.status=finished`, `runs.error` пуст, новые лиды в БД. (2026-12-12: суббота → отказ exit 0; ручной DOW_OVERRIDE=1, ISO-неделя 50 → Вахитовский: run 1 finished за ~21 мин, 340 лидов, 0 failed/0 errors)
- [x] 4. `/opt/evanora/bin/notifier ... -dry-run`; открыть zip, проверить `summary.json`, `leads.csv`, `leads.jsonl`, `site_briefs.jsonl`, `leads/<slug>.json`. Убедиться, что в карточках есть имя файла. (2026-12-12: все файлы на месте, selected 3 / remaining 190; имя файла — юнит-тест M4 + живой дайджест)
- [x] 5. Реальный запуск `notifier`; проверить, что пришли 3 карточки и zip, в `notifier.db` появились 3 записи `sent`. (2026-12-12: 2 неудачных старта устранены (CR в `.env` → fix f46c4fd; нет `/start` → человек стартовал), затем sent=3, batch 20261212-215439-ed58, дайджест с 3 карточками + zip в группе)
- [x] 6. Повторный запуск `notifier`; проверить, что те же лиды не пришли, отправились следующие или алерт. (2026-12-12: sent 3→6, все fingerprint различны, ушли лиды 316/52/161 — дублей 0)
- [x] 7. Проверить алерты: временная БД с прогоном `status=finished`, `error=...` и 0 лидов; `-dry-run` печатает алерт. Unit-тесты M4 остаются основным доказательством. (2026-12-12: живой тест показал отсутствие алерта → fix 6457937 (R21/R25); re-test: «dry-run: алерт (не отправлен): ⚠️ последний прогон упал…», RC=0)
- [ ] 8. Пять будних дней подряд: по 3 карточки, 0 дублей, zip открывается, ошибок в journald нет. Заполнить журнал ниже.
- [x] 9. Записать в `docs/DECISIONS.md`: вариант B, `/opt/evanora`, чистая БД, Пн/Ср/Пт и Пн–Пт, отсутствие авто-пополнения, ограничение 2ГИС `site_url`, результаты приёмки. (2026-12-13: запись «M6, день 0»)
- [ ] 10. Коммит: `docs: приёмка доставки лидов в Telegram`.

**Журнал приёмки:**

| Дата | Карточек | Дублей | Ошибок | Заметки |
|---|---|---|---|---|
| 2026-12-12 (UTC; день 0 — приёмо-ные ручные прогоны, вне расписания) | 6 (3+3) | 0 | 2 неудачных старта (устранены: CR в `.env` → fix f46c4fd; не было `/start`) | деплой по m5-report; слайс «Красота и уход»/Вахитовский: 340 лидов; дедуп 0 повторов; fix(v2) f46c4fd + 6457937; таймеры enabled, первые плановые Пн 2026-12-14 |
|  |  |  |  |  |

**Проверка вехи:** 5 будних дней без дублей и потерь; алерты приходят; токен не в логах.

---

***M7 — не закрыт**

### M7. Документация и ручной конвейер

**Файлы:**
- Изменить: `AGENTS.md`
- Изменить: `PROJECT.md`
- Изменить: `docs/TELEGRAM-DELIVERY-DESIGN.md`
- Изменить: `docs/DECISIONS.md`

**Шаги:**

- [ ] 1. В `AGENTS.md` заменить конвейер: партия → парсер v2 → нотификатор → ручная сборка лендинга → ручной деплой → ручное сообщение сервису. Убрать builder/critic/deployer из активного конвейера; пометить их как неактуальные, не удаляя чужие файлы без решения человека.
- [ ] 2. В `PROJECT.md` обновить стек и среду: парсер v2 принят, нотификатор в `parser/v2/cmd/notifier`, Telegram Bot API, systemd-таймеры, `/opt/evanora`. Убрать «v2 в разработке», если это уже неверно.
- [ ] 3. В спеке исправить «каждый день» на «Пн–Пт» (3 карточки × 5 = 15 в неделю), добавить решения из builder check: алерты из `runs`, отсутствие авто-пополнения, чистую БД, имя файла в карточке, `Persistent=true`. Статус спеки — «утверждён».
- [ ] 4. В `docs/DECISIONS.md` дописать решения и ссылки на спеку/план, не переписывая журнал (append-only).
- [ ] 5. Проверить, что `agents_n8n/` не попал в коммит; `CONTRACT.md` и `scripts/deploy-demo.sh` не тронуты.
- [ ] 6. Коммит: `docs: ручные лендинги и доставка лидов в Telegram`.

**Проверка вехи:** новый человек по `AGENTS.md` понимает, что бот доставляет лидов, а лендинг и сообщение делает человек; спека и журнал не противоречат плану.

---

## Что не делать

- Не добавлять Telegram в `scraper2` и не менять его экспорты/score/пороги.
- Не писать в БД парсера из нотификатора.
- Не делать авто-отправку клиентам, массовые рассылки, CRM.
- Не трогать `/opt/scraper-acc` и `/opt/scraper-v2`.
- Не коммитить `.env`, токены, chat_id, чужие изменения рабочего дерева.
- Не запускать `caddy reload`; деплой демо — только `scripts/deploy-demo.sh`.
- Не тянуть Playwright и браузер.

## Handoff

После M1–M5 план готов к живой приёмке. Начинать новую сессию с чтения спеки и этого файла, затем M1. Если при выполнении выяснится, что спека и план расходятся, приоритет у спеки, а расхождение фиксируется в `docs/DECISIONS.md`.
