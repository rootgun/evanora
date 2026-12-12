# Бриф M2 — Экспортируемые писатели и read-only выборка

Источник: PLAN.md, веха M2. Текст вехи — дословно; «Контекст» — интерфейсы существующего кода; «Ruling» — решения диспетчера.

## Файлы

- Создать: `parser/v2/internal/export/api.go`
- Изменить: `parser/v2/internal/export/csv.go`, `parser/v2/internal/export/json.go`
- Создать: `parser/v2/internal/store/notify.go`
- Тест: `parser/v2/internal/export/api_test.go`
- Тест: `parser/v2/internal/store/notify_test.go`

## Интерфейсы (из плана, сигнатуры дословно)

```go
func LeadJSON(l store.Lead) JSONLead
func LeadBrief(l store.Lead, city string) Brief
func WriteLeadsCSV(w io.Writer, leads []store.Lead) error
func WriteLeadsJSONL(w io.Writer, leads []store.Lead) error
func WriteBriefsJSONL(w io.Writer, leads []store.Lead, city string) error
func OpenReadOnly(path string) (*Store, error)
func (s *Store) NotifyCandidates(limit int) ([]Lead, error)
func (s *Store) CountLeadsCreatedAfter(t time.Time) (int, error)
```

## Шаги (TDD, порядок не менять)

- [ ] 1. В `export/api_test.go` добавить `TestExportWritersMatchFiles`. Взять полный `store.Lead` из существующей фикстуры `json_test.go`. Записать `WriteLeadsCSV`, `WriteLeadsJSONL`, `WriteBriefsJSONL` в буферы и сравнить побайтово с `writeLeadsCSV`, `writeLeadsJSONL`, `writeBriefs` во временные файлы. Ожидание: байты равны.
- [ ] 2. Прогнать тест. Ожидание: FAIL, функций нет.
- [ ] 3. Вынести тела писателей в экспортируемые функции с `io.Writer`; старые файловые функции оставить тонкими обёртками, чтобы golden-тесты не менялись. `writeJSONEnc` принимает `io.Writer`.
- [ ] 4. Прогнать тест и golden-тесты `go test ./internal/export -count=1`. Ожидание: PASS.
- [ ] 5. В `store/notify_test.go` добавить `TestNotifyCandidates`. Через `store.Open` создать временную БД, вставить 5 лидов: A с телефоном и без сайта, B с телефоном и без сайта, C с телефоном, A с сайтом, B без телефона. Закрыть, открыть `OpenReadOnly`, вызвать `NotifyCandidates(10)`. Ожидание: только A и B без сайта и с телефоном, порядок score DESC.
- [ ] 6. Прогнать тест. Ожидание: FAIL.
- [ ] 7. Реализовать `OpenReadOnly` (DSN с `mode=ro`, без создания схемы) и `NotifyCandidates` через `leadColumns`/`leadScan` с условиями `has_phone=1`, `tier IN ('A','B')`, `site_yandex=0`, `site_2gis=0`, `ORDER BY score DESC, id ASC`, `LIMIT ?`. Добавить `CountLeadsCreatedAfter` запросом `COUNT(*)` с `created_at >= ?`.
- [ ] 8. Прогнать тест. Ожидание: PASS. Отдельно проверить, что `OpenReadOnly` на несущетвующем пути возвращает ошибку.
- [ ] 9. `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .`. Ожидание: 0 FAIL.
- [ ] 10. Коммит: `feat(v2): export api и read-only выборка лидов для нотификатора`.

**Проверка вехи:** golden-тесты экспорта зелёные; `notifier` сможет читать БД, не открывая её на запись.

## Контекст: существующий код

- Писатели (неэкспортированные, файловые): `writeLeadsCSV(path, leads)` — export/csv.go:70; `writeLeadsJSONL(path, leads)` — export/json.go:199; `writeBriefs(path, leads, city)` — export/json.go:214; `writeJSONEnc(w *os.File, v any)` — export/json.go:177 (сменить на `io.Writer`). Тела выносятся в экспортируемые функции с `io.Writer`, файловые — тонкие обёртки (os.Create + вызов), чтобы `WriteAll`/golden-тесты остались байт-в-байт.
- `LeadJSON`/`LeadBrief`: в json.go/csv.go есть внутренние структуры JSONLead/Brief и логика конвертации — найди точные имена и переиспользуй; не создавай дубликатов структур.
- Фикстура `store.Lead` — в export/json_test.go (тот же пакет export).
- `leadColumns` (const SQL-строка) — store/read.go:47; `leadScan(scan func(dest ...any) error) (Lead, error)` — store/read.go:75. NotifyCandidates обязан идти через них, чтобы состав колонок не расходился со `LeadsByRun`.
- `store.Open` — store.go; схема создаётся в Open/migrate. `OpenReadOnly` НЕ должен создавать файл/схему: DSN `file:<path>?mode=ro` (modernc.org/sqlite), ошибка при отсутствии файла. Проверь, как store.Open строит DSN (schema.go/store.go) и не тяни `_pragma`-инициализацию.
- Вставка тестовых лидов — хелперы store_test.go/UpsertLead; поля `has_phone`, `tier`, `site_yandex`, `site_2gis`, `score`, `fingerprint` обязательны (см. schema.go).
- Ruling R3: «C с телефоном» вставляется с `tier='C'` (иначе фильтр `tier IN ('A','B')` неоткуда сработать); «A с сайтом» — `site_yandex=1`; «B без телефона» — `has_phone=0`. Ожидание выборки: ровно [A, B], порядок score DESC.
- Ruling (pre-flight): тест на несуществующий путь для `OpenReadOnly` — добавь как отдельный тест в notify_test.go (имя на твой вкус, например `TestOpenReadOnlyMissing`).

## Ограничения (глобальные, из плана)

- Сторонних зависимостей нет; стандартная библиотека + modernc.org/sqlite (уже есть).
- Комментарии в коде — по-русски, стиль файла соблюдай.
- Байты экспорта байт-в-байт: golden-тесты экспорта не меняются и остаются зелёными.
- `notifier` никогда не пишет в БД парсера — отсюда read-only DSN; никакого write-пути в api.go/notify.go.
- В коммит — только файлы вехи: export/api.go, export/csv.go, export/json.go, export/api_test.go, store/notify.go, store/notify_test.go. Чужие изменения (CONTRACT.md, scripts/deploy-demo.sh, agents_n8n/, .opencode/) не коммитить.
- Коммит один, сообщение из шага 10.
