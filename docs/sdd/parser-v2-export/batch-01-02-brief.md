# Бриф — Ф5, батч 1 (Task 1 + Task 2)

Ты — имплементатор SDD-батча. План: `docs/superpowers/plans/2026-12-02-parser-v2-export.md` (прочитай Tasks 1–2 и Global Constraints/Review Focus полностью). Спека: `docs/V2-SPEC.md` §5/§7. Правила репозитория: `AGENTS.md`, отчёт — по `CONTRACT.md`.

## Контекст (без чтения лишнего)

- Модуль: `parser/v2` (module evanora/parser/v2, go 1.27). Существующие пакеты зелёные; ничего вне parser/v2/internal/** не меняешь.
- `store.Lead` (parser/v2/internal/store/store.go:52-85) уже содержит ВСЕ нужные поля: Categories/Socials/Bookings []string, Phone string, Rating float64, Reviews int, SiteYandex/Site2gis bool, YandexURL/TwogisURL string, Confidence/Score/Value/Solvency float64, Tier/Why/SolvencyWhy string, HasPhone bool, SentToTg bool, Fingerprint string, CreatedAt time.Time, LastReviewAt *time.Time, BranchCount *int. Расширять структуру НЕ нужно.
- `threshold.Pass(reviews int, rating float64, minReviews int, minRating float64) bool` — не трогать.
- `export.CSVHeader` (24 колонки: 22 v1 + last_review_at, branch_count) — уже есть, не менять.
- Стиль: комментарии на русском, как в соседних файлах; nil-указатели → SQL NULL (см. `timeOrNull`/`intOrNull` в store.go — они НЕ экспортированы, свои локальные аналоги в read.go).
- Рабочее дерево: в git status есть ЧУЖИЕ изменения (.opencode/agent/*, .opencode/agents/, archive/, .superpowers/) — НЕ трогать и НЕ добавлять в коммиты. `git add` — только свои файлы поимённо.

## Task 1: store — read-API для экспорта

**Files:** Create `parser/v2/internal/store/read.go`; Test `parser/v2/internal/store/read_test.go`.

Контракты (точно, для последующих задач):
```go
type ErrorRow struct {
    Stage, Source, Ref, Message string
    CreatedAt time.Time
}
func (s *Store) LeadsByRun(runID int64) ([]Lead, error)      // SELECT * FROM leads WHERE run_id=? ORDER BY id ASC
func (s *Store) ErrorsByRun(runID int64) ([]ErrorRow, error) // WHERE run_id=? ORDER BY id ASC
type AmbiguousRow struct {
    YandexName, YandexPhone, YandexURL string
    TwogisName, TwogisPhone, TwogisURL string
    Confidence float64
    Method string
}
func (s *Store) AmbiguousByRun(runID int64) ([]AmbiguousRow, error)
// matches WHERE status='ambiguous' AND run_id=?, JOIN orgs y (yandex_org_id) и t (twogis_org_id),
// ORDER BY matches.id ASC; телефоны: unmarshal orgs.phones (JSON-массив TEXT) → strings.Join(v, ", ")
type OrgCounts struct{ Total, Yandex, Twogis, Details int }
func (s *Store) OrgCounts(runID int64) (OrgCounts, error)
// orgs WHERE run_id=?; Total — все, Yandex — source='yandex', Twogis — source='2gis',
// Details — details_fetched=1 (в пределах run_id)
```
Комментарий пакета read.go — как в store.go: read-слой для экспорта (Ф5), время RFC3339 UTC.
Lead-скан: тот же набор колонок, что в UpsertLead (порядок см. INSERT), включая district/sent_to_tg/sent_at/solvency/solvency_why/socials_live/socials_checked; district в структуру читается как есть (в БД всегда ''), sent_to_tg — bool, solvency — float64.

TDD-шаги плана: тест сначала (temp-БД в t.TempDir(), Open, UpsertOrg×3 (2 yandex/1 2gis, один details_fetched), UpsertMatch ambiguous + matched, UpsertLead×2, AddError×2 → проверка порядков и содержимого), прогон FAIL, реализация, прогон PASS.

## Task 2: export — CSV-писатели

**Files:** Create `parser/v2/internal/export/csv.go`; Test `parser/v2/internal/export/csv_test.go`; Modify `parser/v2/internal/export/export.go` — только комментарий пакета (снять фразу «записи файлов (Ф2) … здесь нет», заменить на «писатели CSV в csv.go, JSON в json.go (Task 3), оркестрация в writeall.go»).

Контракты:
```go
func writeLeadsCSV(path string, leads []store.Lead) error
func writeErrorsCSV(path string, rows []store.ErrorRow) error
func writeAmbiguousCSV(path string, rows []store.AmbiguousRow) error
func fmtF1(v float64) string // strconv.FormatFloat(v, 'f', 1, 64)
func fmtF2(v float64) string // strconv.FormatFloat(v, 'f', 2, 64)
```
Правила (V2-SPEC §7, RECON §9 — точно):
- csv.Writer{Comma: ';'}, UseCRLF=false (LF); os.Create; flush+Error.
- writeLeadsCSV: шапка = CSVHeader (24); строка: Name, Niche, join(categories, ", "), Address, District, Phone, join(socials, ", "), join(bookings, ", "), fmtF1(Rating), strconv.Itoa(Reviews), Tier, Why, "1"/"0" (SiteYandex), "1"/"0" (Site2gis), YandexURL, TwogisURL, fmtF2(Confidence), fmtF1(Score), fmtF1(Value), Kind, fmtF1(Solvency), SolvencyWhy, last_review_at-строка, branch_count-строка.
- last_review_at: nil → "", иначе `t.UTC().Format(time.RFC3339)`; branch_count: nil → "", иначе strconv.Itoa.
- writeErrorsCSV: BOM U+FEFF ([]byte{0xEF,0xBB,0xBF}) затем шапка `stage;source;ref;message;created_at`; строка: Stage, Source, Ref, Message, CreatedAt RFC3339.
- writeAmbiguousCSV: BOM + шапка `yandex_name;yandex_phone;yandex_url;2gis_name;2gis_phone;2gis_url;confidence;method`; confidence — fmtF2.
- Кавычирование — только encoding/csv (минимальное), никаких ручных кавычек.

TDD-шаги плана: тест-таблица значений (rating 5.0→"5.0", confidence 0.93→"0.93", score 97.8→"97.8", value 92→"92.0", site bool→"0"/"1", ["a","b"]→"a, b", nil-хвост→""/""); BOM-тест: первые 3 байта errors.csv/ambiguous.csv = EF BB BF, у leads.csv их НЕТ; шапки errors/ambiguous дословно; LF-концы. Прогон FAIL → реализация → PASS.

## Верификация (обязательна, вставь в отчёт)

```
& "$env:LOCALAPPDATA\Programs\go\bin\go.exe" test -count=1 ./internal/store/ ./internal/export/
& "$env:LOCALAPPDATA\Programs\go\bin\go.exe" test -count=1 ./...
& "$env:LOCALAPPDATA\Programs\go\bin\go.exe" vet ./...
& "gofmt" -l parser/v2  →  (команда: gofmt -l parser/v2 — пустой вывод)
```
(все прогоны из каталога parser/v2; gofmt — `gofmt.exe` из того же каталога bin, `gofmt -l parser/v2` из корня parser/v2)

## Коммиты (только локальный main, без push)

1. `feat(v2): store — read-API LeadsByRun/ErrorsByRun/AmbiguousByRun/OrgCounts (Ф5)` — read.go, read_test.go
2. `feat(v2): export — CSV-писатели §7 с BOM и форматами %.1f/%.2f` — csv.go, csv_test.go, export.go (комментарий)

## Отчёт

По CONTRACT.md: СТАТУС / СДЕЛАНО / ФАЙЛЫ / ПРОВЕРКА (команды + фактический вывод: сколько пакетов ok, vet/gofmt) / НЕ УДАЛОСЬ / РИСКИ. Плюс отдельной строкой «Открытые выборы» — все решения сверх брифа (для ревьюера).
