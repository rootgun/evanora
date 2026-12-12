# Бриф M3 — Нотификатор: очередь, выборка, zip (dry-run)

Источник: PLAN.md, веха M3. Текст вехи — дословно; «Контекст» — интерфейсы от M2 и существующего кода; «Ruling» — решения диспетчера.

## Файлы

- Создать: `parser/v2/internal/notify/state.go`
- Создать: `parser/v2/internal/notify/select.go`
- Создать: `parser/v2/internal/notify/batch.go`
- Создать: `parser/v2/internal/notify/run.go`
- Создать: `parser/v2/cmd/notifier/main.go`
- Тест: `parser/v2/internal/notify/state_test.go`, `select_test.go`, `batch_test.go`, `run_test.go`

## Интерфейсы (из плана, дословно)

```go
type Sent struct { Fingerprint string; LeadID int64; BatchID string; SentAt time.Time; MessageID int64; DocumentID int64 }
func OpenState(path string) (*State, error)
func (s *State) SentSet() (map[string]struct{}, error)
func (s *State) MarkSent(entries []Sent) error
func Pick(candidates []store.Lead, sent map[string]struct{}, limit int) []store.Lead
func Slug(l store.Lead) string
type Batch struct { ID string; ZipPath string; Leads []store.Lead; Slugs map[string]string; Remaining int }
func BuildBatch(outDir string, leads []store.Lead, remaining int, run *store.Run, city string, now time.Time) (*Batch, error)
type Options struct { ConfigPath, StatePath, OutDir string; Limit int; DryRun bool; Now func() time.Time }
func Run(opts Options) error
```

`cmd/notifier/main.go`: флаги `-config`, `-state`, `-out`, `-limit`, `-dry-run`.

## Шаги (TDD, порядок не менять)

- [ ] 1. `state_test.go`: `TestStateMarkSentIdempotent`. Открыть `notifier.db` в `t.TempDir()`, `SentSet` пуст, `MarkSent` двух записей, `SentSet` содержит оба fingerprint, повторный `MarkSent` не падает и не дублирует.
- [ ] 2. Прогнать. Ожидание: FAIL.
- [ ] 3. Реализовать `State` с таблицей `sent` (`fingerprint PRIMARY KEY`, `lead_id`, `batch_id`, `sent_at`, `message_id`, `document_id`), `INSERT ... ON CONFLICT(fingerprint) DO UPDATE`. `MarkSent` в транзакции.
- [ ] 4. `select_test.go`: `TestPickSkipsSentAndDiversifies`. 6 кандидатов: 3 ниши, один уже в `sent`, лимит 3. Ожидание: выбранные не содержат отправленного; сначала по одному из разных ниш, затем добор по score. `TestSlugPattern` проверяет `^[a-z0-9-]{3,40}$`, транслит кириллицы, уникальный суффикс fingerprint.
- [ ] 5. Реализовать `Pick` и `Slug`.
- [ ] 6. `batch_test.go`: `TestBuildBatchZipContents`. Два лида, `BuildBatch` в `t.TempDir()`. Ожидание: zip существует; внутри `summary.json`, `leads.csv`, `leads.jsonl`, `site_briefs.jsonl` и `leads/<slug>.json`; CSV/JSONL/brief побайтово совпадают с `export.Write*`; в `<slug>.json` есть ключи `lead` и `brief`; `summary.json` содержит дату, batch_id, число выбранных и `remaining`.
- [ ] 7. Реализовать `BuildBatch`: временный каталог, файлы через `export.Write*`, zip с прямыми слэшами, удаление временного каталога, zip в `outDir` с именем `leads-YYYY-MM-DD-<batch>.zip`. После успешной сборки удалять zip старше 30 дней в `outDir` (не больше 30 файлов).
- [ ] 8. `run_test.go`: `TestRunDryRunWritesZipNoState`. Временный конфиг и БД, 4 подходящих лида, `Run` с `DryRun: true`, `Limit: 3`. Ожидание: zip создан, `notifier.db` не содержит записей `sent`, повторный dry-run не меняет состояние.
- [ ] 9. Реализовать `Run`: `config.Load`, `store.OpenReadOnly(cfg.Storage.DB)`, `OpenState`, `LastRun`, `NotifyCandidates(500)`, `SentSet`, `Pick`, `BuildBatch(..., cfg.City, ...)`. `-out` по умолчанию `filepath.Join(filepath.Dir(StatePath), "batches")`. При `DryRun` напечатать путь zip и список slug, выйти 0. Без Telegram на этой вехе.
- [ ] 10. Реализовать `cmd/notifier/main.go` с флагами и вызовом `notify.Run`; ошибки в stderr, exit 1.
- [ ] 11. `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .`; `cd parser/v2 && go run ./cmd/notifier -config <временный> -state <временный> -dry-run` на тестовой БД. Ожидание: zip, 0 FAIL.
- [ ] 12. Коммит: `feat(v2): notifier — очередь, выборка и zip (dry-run)`.

**Проверка вехи:** dry-run создаёт zip с нужными файлами; состояние `sent` пустое; реальная отправка ещё не включена.

## Контекст: интерфейсы от M2 (уже в коде после M2)

- `export.WriteLeadsCSV(w io.Writer, leads []store.Lead) error`, `export.WriteLeadsJSONL(w io.Writer, leads []store.Lead) error`, `export.WriteBriefsJSONL(w io.Writer, leads []store.Lead, city string) error` — писатели партий zip.
- `export.LeadJSON(l store.Lead) JSONLead`, `export.LeadBrief(l store.Lead, city string) Brief` — для `leads/<slug>.json` (ключи `lead` и `brief`; структура exported — маршаль напрямую).
- `store.OpenReadOnly(path string) (*Store, error)`, `(*store.Store).NotifyCandidates(limit int) ([]store.Lead, error)`, `(*store.Store).CountLeadsCreatedAfter(t time.Time) (int, error)`.
- `store.LastRun(city?)` — см. jobs.go сигнатуру; возвращает `*store.Run`. Поля Run: ID, StartedAt, Status, Error и др. (schema.go).

## Контекст: существующий код

- `config.Load(path)` → `*Config`: `cfg.Storage.DB`, `cfg.Storage.ExportDir`, `cfg.City`. Конфиг для тестов — временный yaml (паттерн cli-тестов: config_test.go).
- notifier.db — отдельный SQLite-файл (modernc.org/sqlite, уже в go.mod); открытие на запись — только это соединение, БД парсера — read-only (глобальное ограничение плана).
- Никакого Telegram в M3: `internal/notify` не импортирует `net/http` (проверка РЕВЬЮ-ФОКУС №1 плана: `strings scraper2 | grep -i "api.telegram.org"` пусто — и в notifier до M4 тоже).

## Rulings

- R5 (2026-12-12): batch id — на усмотрение dev (спека §9): достаточно уникальности в пределах запусков; рекомендация — `now.Format("20060102-150405")` + короткий случайный суффикс, тесты принимают любой непустой. Число «оставшихся» (`remaining`) в карточках M4.
- R6 (2026-12-12): транслит кириллицы — маленькая своя таблица (существующих транслит-зависимостей в go.mod нет, добавлять запрещено). Незнакомый символ → `-`; сжатие повторных `-`; обрезка до 40; суффикс — первые 8 hex-символов fingerprint.
- R7 (2026-12-12): `remaining` в `BuildBatch` — число неотправленных кандидатов после выбранных (len(candidates) - len(leads)); Run считает его из NotifyCandidates(500) минус выбранные. Для M3-тестов — параметр, значение проверяется только в summary.json.

## Ограничения (глобальные, из плана)

- notifier открывает БД парсера только read-only и никогда не пишет в `leads`, `runs`, `jobs`, `errors`. Состояние — только в `notifier.db`.
- Сторонних зависимостей нет (net/http, archive/zip, encoding/json, modernc.org/sqlite уже есть).
- Комментарии в коде — по-русски, стиль репо.
- Токен/chat_id в M3 не существуют (M4) — не оставляй заглушек под них в Options.
- В коммит — только файлы вехи: internal/notify/{state,select,batch,run}.go + их тесты + cmd/notifier/main.go. Чужие изменения (CONTRACT.md, scripts/deploy-demo.sh, agents_n8n/, .opencode/) не коммитить.
- Коммит один, сообщение из шага 12.
