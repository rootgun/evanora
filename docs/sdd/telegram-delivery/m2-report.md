# Отчёт M2 — Экспортируемые писатели и read-only выборка

## Что реализовано

- `export/api.go` — экспортируемый API для нотификатора (сигнатуры дословно по плану):
  - `LeadJSON(l store.Lead) JSONLead` — обёртка над `toJSONLead`;
  - `LeadBrief(l store.Lead, city string) Brief` — обёртка над `toBrief`;
  - `WriteLeadsCSV(w io.Writer, leads []store.Lead) error` — тело CSV-писателя переехало сюда из `writeLeadsCSV`;
  - `WriteLeadsJSONL(w io.Writer, leads []store.Lead) error` — тело из `writeLeadsJSONL`;
  - `WriteBriefsJSONL(w io.Writer, leads []store.Lead, city string) error` — тело из `writeBriefs`.
- `export/csv.go` — `writeLeadsCSV` стал тонкой обёрткой: `os.Create` + `defer Close` + `WriteLeadsCSV(f, leads)`;
  импорт `strings` ушёл вместе с телом.
- `export/json.go` — `writeLeadsJSONL`/`writeBriefs` стали тонкими обёртками над экспортируемыми писателями;
  `writeJSONEnc` принимает `io.Writer` (план, шаг 3); `writeLeadsJSON` (leads.json) не тронут — в интерфейсе вехи его нет.
- `store/notify.go`:
  - `OpenReadOnly(path string) (*Store, error)` — DSN `file:<path>?mode=ro` (`filepath.ToSlash` для Windows),
    `Ping` после `sql.Open` (драйвер ленивый, иначе отсутствие файла всплыло бы на первом запросе); схема не создаётся;
  - `NotifyCandidates(limit int) ([]Lead, error)` — `SELECT leadColumns FROM leads` с условиями
    `has_phone = 1 AND tier IN ('A','B') AND site_yandex = 0 AND site_2gis = 0`,
    `ORDER BY score DESC, id ASC`, `LIMIT ?`; скан — общий `leadScan`;
  - `CountLeadsCreatedAfter(t time.Time) (int, error)` — `SELECT COUNT(*) FROM leads WHERE created_at >= ?`
    (время в формате БД — `formatTime`, RFC3339 UTC).
- Тесты: `export/api_test.go` (`TestExportWritersMatchFiles`), `store/notify_test.go`
  (`TestNotifyCandidates`, `TestOpenReadOnlyMissing`, `TestCountLeadsCreatedAfter`).

## TDD-доказательства

### RED, шаг 1–2: писатели ещё не существуют

```
$ cd parser/v2 && go test ./internal/export -run TestExportWritersMatchFiles -count=1
FAIL	evanora/parser/v2/internal/export [build failed]
# evanora/parser/v2/internal/export [evanora/parser/v2/internal/export.test]
internal\export\api_test.go:32:48: undefined: WriteLeadsCSV
internal\export\api_test.go:38:48: undefined: WriteLeadsJSONL
internal\export\api_test.go:44:48: undefined: WriteBriefsJSONL
```

### GREEN, шаг 4: новый тест и golden-тесты экспорта

```
$ go test ./internal/export -run 'TestGolden|TestExportWritersMatchFiles' -count=1 -v
=== RUN   TestExportWritersMatchFiles
--- PASS: TestExportWritersMatchFiles (0.01s)
=== RUN   TestGoldenStableColumns
--- PASS: TestGoldenStableColumns (2.45s)
=== RUN   TestGoldenSummary
--- PASS: TestGoldenSummary (2.49s)
=== RUN   TestGoldenFormuleExplicit
--- PASS: TestGoldenFormuleExplicit (0.01s)
PASS
ok  	evanora/parser/v2/internal/export	5.689s

$ go test ./internal/export -count=1
ok  	evanora/parser/v2/internal/export	5.614s
```

`TestExportWritersMatchFiles` сравнивает побайтово буферы `WriteLeadsCSV/WriteLeadsJSONL/WriteBriefsJSONL`
для `fullLead` + `minimalLead` с файлами `writeLeadsCSV/writeLeadsJSONL/writeBriefs`; golden-тесты не менялись.

### RED, шаг 5–6: read-only выборки ещё не существуют

```
$ go test ./internal/store -run 'TestNotifyCandidates|TestOpenReadOnlyMissing|TestCountLeadsCreatedAfter' -count=1
FAIL	evanora/parser/v2/internal/store [build failed]
# evanora/parser/v2/internal/store [evanora/parser/v2/internal/store.test]
internal\store\notify_test.go:61:13: undefined: OpenReadOnly
internal\store\notify_test.go:107:13: undefined: OpenReadOnly
internal\store\notify_test.go:143:13: undefined: OpenReadOnly
```

### GREEN, шаг 8: выборка, отсутствующий файл, счётчик

```
$ go test ./internal/store -run 'TestNotifyCandidates|TestOpenReadOnlyMissing|TestCountLeadsCreatedAfter' -count=1 -v
=== RUN   TestNotifyCandidates
--- PASS: TestNotifyCandidates (0.18s)
=== RUN   TestOpenReadOnlyMissing
--- PASS: TestOpenReadOnlyMissing (0.00s)
=== RUN   TestCountLeadsCreatedAfter
--- PASS: TestCountLeadsCreatedAfter (0.23s)
PASS
ok  	evanora/parser/v2/internal/store	1.103s
```

`TestNotifyCandidates` — 5 лидов из шага 5 (R3: C с `tier='C'`, «A с сайтом» — `site_yandex=1`,
«B без телефона» — `has_phone=0`); проходят ровно `[A, B]` (score 95 и 90, порядок DESC).
Дополнительно тест проверяет `LIMIT` (`NotifyCandidates(1)` → один A), отсутствие сайта/наличие телефона
у выданных строк и падение записи через read-only store (`UpsertLead` → ошибка). Файл БД в тесте назван
`parser db.db` — заодно проверяется DSN `mode=ro` на пути с пробелом.

`TestOpenReadOnlyMissing` — несуществующий путь: ошибка, store `nil`, файл не создан (`os.Stat` → `IsNotExist`).

### Шаг 9 — полный suite (из parser/v2)

```
$ go test -count=1 ./...
?   	evanora/parser/v2	[no test files]
ok  	evanora/parser/v2/internal/cli	6.624s
ok  	evanora/parser/v2/internal/config	0.882s
ok  	evanora/parser/v2/internal/dedup	0.694s
ok  	evanora/parser/v2/internal/export	7.879s
ok  	evanora/parser/v2/internal/fetch	1.012s
ok  	evanora/parser/v2/internal/match	0.989s
ok  	evanora/parser/v2/internal/normalize	0.914s
ok  	evanora/parser/v2/internal/score	0.589s
ok  	evanora/parser/v2/internal/solvency	0.621s
?   	evanora/parser/v2/internal/sources	[no test files]
ok  	evanora/parser/v2/internal/sources/cardjson	0.522s
ok  	evanora/parser/v2/internal/sources/dom	0.675s
ok  	evanora/parser/v2/internal/sources/twogis	0.665s
ok  	evanora/parser/v2/internal/sources/yandex	0.504s
ok  	evanora/parser/v2/internal/store	4.064s
ok  	evanora/parser/v2/internal/threshold	0.450s
ok  	evanora/parser/v2/internal/verify	1.954s

$ go vet ./...        # пусто
$ gofmt -l .          # пусто
```

## Изменённые файлы

- `parser/v2/internal/export/api.go` (новый)
- `parser/v2/internal/export/api_test.go` (новый)
- `parser/v2/internal/export/csv.go`
- `parser/v2/internal/export/json.go`
- `parser/v2/internal/store/notify.go` (новый)
- `parser/v2/internal/store/notify_test.go` (новый)

Коммит: `c0cea12 feat(v2): export api и read-only выборка лидов для нотификатора` (только 6 файлов вехи;
чужие изменения дерева — CONTRACT.md, scripts/deploy-demo.sh, agents_n8n/, .opencode/, m4-brief.md — не тронуты).

## Само-ревью

- **Полнота.** Все 8 сигнатур — дословно из плана. Тела писателей вынесены, файловые функции — обёртки
  (`os.Create` + `defer Close` + вызов), поэтому `WriteAll` и golden-тесты остались байт-в-байт:
  подтверждено `TestExportWritersMatchFiles` и тремя golden-тестами. `notifier` получает только чтение:
  `mode=ro` проверен поведенчески (запись через такой store падает), файл при отсутствии не создаётся.
- **Качество.** Экспортируемые писатели собраны в `api.go` (публичная поверхность по списку интерфейсов вехи),
  сериализация и хелперы форматов остались в `csv.go`/`json.go`; дублей структур нет — `LeadJSON`/`LeadBrief`
  переиспользуют `toJSONLead`/`toBrief`. Комментарии по-русски в стиле файлов (шапка файла, доки у функций,
  пояснение «тело — в api.go» у обёрток). Импорты вычищены (`strings` из csv.go, `io` добавлен в json.go).
- **Дисциплина.** Ничего сверх вехи: `WriteLeadsJSON` (leads.json) не экспортировался — в интерфейсе M2 его нет;
  в `internal/cli` не заходил; `_pragma=busy_timeout` в read-only DSN не тянул (бриф: без `_pragma`-инициализации);
  новых зависимостей нет. В тестах — только `t.TempDir()`, временных файлов вне TempDir не создаётся.
- **Тесты.** Проверяют поведение (байты, состав/порядок очереди, лимит, ошибка на отсутствующем файле,
  отказ записи, граница `created_at >= t`), а не реализацию; вывод чистый, без лишних логов.

## Сомнения

- `OpenReadOnly` строит DSN как `file:` + `filepath.ToSlash(path)` + `?mode=ro`: путь с `?` в имени сломает DSN
  (в реальных путях конфига не встречается). Пробел в пути проверен тестом.
- `mode=ro` в modernc.org/sqlite работает поверх открытия с флагами `READWRITE|CREATE` через `SQLITE_OPEN_URI`
  (URI-параметр перекрывает флаги); проверено поведением — запись падает, файл не создаётся. При обновлении
  драйвера это стоит перепроверить тем же тестом.
- `CountLeadsCreatedAfter` тестом не требовался шагами вехи (только реализация), но добавлен тест
  `TestCountLeadsCreatedAfter` — M3 опирается на него для строки дайджеста (спека §7.6); поведение
  границы включительной зафиксировано.
- Сравнение буфер/файл в `TestExportWritersMatchFiles` покрывает `fullLead` и `minimalLead`; прочие
  комбинации значений закрывают golden-тесты `WriteAll`, которые остались неизменными.
