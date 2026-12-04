# Бриф — Ф5, батч 2 (Task 3 + Task 4)

Ты — имплементатор SDD-батча. План: `docs/superpowers/plans/2026-12-02-parser-v2-export.md` (прочитай Tasks 3–4 и Global Constraints/Review Focus полностью; Task 1–2 уже выполнены и отревьюены). Спека: `docs/V2-SPEC.md` §7. Правила репозитория: `AGENTS.md`, отчёт — по `CONTRACT.md`.

## Контекст (без чтения лишнего)

- Твой shell ограничен политикой агента (go test/vet/build/gofmt) — git и любые другие команды НЕ вызывай. Код + go-прогоны на тебе; верификацию `go test -count=1 ./...` и коммиты делает диспетчер. В отчёте укажи, какие go-прогоны ты выполнил (failing/PASS по каждой задаче).
- Прогоны go: `go test -count=1 ./internal/export/` (из каталога parser/v2). ВАЖНО: если go-вызов этой политикой не пройдёт — не повторяй через `& "$env..."`, сообщи в отчёте «прогоны не выполнены», это нормально.
- Уже есть (Task 1–2): `store.Lead`/`ErrorRow`/`AmbiguousRow`/`OrgCounts`, `LeadsByRun/ErrorsByRun/AmbiguousByRun/OrgCounts` (read.go); в export: `csv.go` (writeLeadsCSV/writeErrorsCSV/writeAmbiguousCSV/fmtF1/fmtF2), `CSVHeader`, `FileNames`, `Status`/`Stats`, тест-хелперы csv_test.go: `readRaw`, `readCSVRowsBOM`, `wantBOM` — НЕ переименовывай их, в json_test/writeall_test используй СВОИ имена или переиспользуй эти (они в том же пакете, конфликтов имён избегать).
- Рабочее дерево: чужие изменения (.opencode/*, archive/, .superpowers/, docs/superpowers/plans/*) — НЕ трогать, не добавлять никуда.
- Стиль: комментарии на русском, как в соседних файлах; json.Encoder с SetEscapeHTML(false) (как postproc).

## Task 3: export — JSON-писатели

**Files:** Create `parser/v2/internal/export/json.go`; Test `parser/v2/internal/export/json_test.go`.

Контракты (точно — потребители Task 4/5):
```go
type jsonLead struct { ... } // ключи по RECON §9 ДОСЛОВНО, порядок = порядок полей:
// id, run_id, kind, name, niche, categories, address, district, phone,
// phones(omitempty), socials(omitempty), bookings(omitempty), rating, reviews,
// site_yandex, site_2gis, yandex_url, "2gis_url", confidence, score, value,
// tier, why, has_phone, fingerprint, sent_to_tg, created_at, solvency, solvency_why,
// last_review_at(*string, json:"last_review_at"), branch_count(*int, json:"branch_count")
type brief struct { ... } // ключи RECON §9: name, niche, categories, city, language("ru"),
// address, district, phones/socials/bookings(omitempty), rating, reviews, value, tier, why,
// has_website, sources, source_urls, suggested_prompt, solvency, solvency_why
// + last_review_at(*string), branch_count(*int) в конец
func writeLeadsJSON(path string, leads []store.Lead) error  // ОДИН массив одной строкой
func writeLeadsJSONL(path string, leads []store.Lead) error // объект на строку
func writeBriefs(path string, leads []store.Lead, city string) error
func suggestedPrompt(l store.Lead, city string) string
```
Правила (точно):
- `phones` — `strings.Split(l.Phone, ", ")` при непустом phone; omitempty: пустой phone/socials/bookings — ключа НЕТ. categories nil → `[]` (всегда присутствует). sources/source_urls — по непустым URL: "yandex", "2gis" (порядок: yandex потом 2gis; source_urls — map[string]string, порядок ключей даёт json.Marshal — лексикографический, как в эталоне).
- `sent_to_tg` — ВСЕГДА false (R11), поле в jsonLead без omitempty, значение игнорирует l.SentToTg.
- created_at — RFC3339 UTC строка; last_review_at nil→null / иначе RFC3339; branch_count nil→null.
- rating/score/value/confidence/solvency — float64 (маршалится как эталон: 5 → `5`, 92 → `92`); НЕ форматируй строки в JSON.
- suggestedPrompt — перенос из `parser/postproc/internal/export/export.go:299-319` ДОСЛОВНО: адрес пуст → «не указан»; телефон-часть при len(phones)>0 — ` Телефон: %s.` join ", "; ` Рейтинг %.1f, отзывов: %d.`; « Своего сайта у бизнеса нет.» при site_yandex==0 && site_2gis==0, иначе « У бизнеса есть сайт.»; финал ` Собери структуру под нишу: первый экран с оффером, услуги, преимущества, отзывы, контакты и кнопку связи. Не придумывай факты, которых нет в данных.` Шаблон сверен по 561 строке эталона — НЕ переписывай по RECON-нотации, копируй из postproc.
- Encoder: `json.NewEncoder(w)` + `SetEscapeHTML(false)`; Encode даёт `\n` после каждого объекта/массива — как в эталоне.
- writeLeadsJSON: массив собирать `arr := make([]jsonLead, 0, len(leads))` — НЕ nil, чтобы пустой прогон давал `[]` (minor ревью батча 1); тест на пустом прогоне обязателен: `"[]"`.
- Экспортируй ТОЛЬКО writeLeadsJSON/writeLeadsJSONL/writeBriefs/suggestedPrompt; структуры jsonLead/brief — тоже экспортируй (нужны тестам Task 5); хелперы (toJSONLead, toBrief) — внутренние.

TDD-шаги плана (Step 1 тест: порядок ключей через рефлексию struct-тегов vs список §9 + 2 хвостовых; fixture-лид с 2 телефонами/socials/bookings — полный набор ключей и значений; omitempty-кейс; suggestedPrompt 3 кейса дословно; null-хвост; «[]» на пустом прогоне) → прогон FAIL → реализация → PASS.

## Task 4: export — summary.json + WriteAll (единая точка порога)

**Files:** Create `parser/v2/internal/export/writeall.go` + `parser/v2/internal/export/summary.go`; Test `parser/v2/internal/export/writeall_test.go`.

Контракты (точно — потребители Task 5 и Ф6):
```go
type Limits struct{ MinReviews int; MinRating float64 }
type Input struct {
    Run       store.Run
    Limits    Limits
    Leads     []store.Lead
    Errors    []store.ErrorRow
    Ambiguous []store.AmbiguousRow
    Orgs      store.OrgCounts
    PendingJobs, FailedJobs int
}
type Report struct {
    Files    map[string]int // файл → строк данных (без шапки)
    Excluded map[string]int // причина отсева порога → число
}
func WriteAll(dir string, in Input) (*Report, error)
```
Правила WriteAll (V2-SPEC §7, как postproc.WriteAll — `parser/postproc/internal/export/export.go:54-117`):
1. os.MkdirAll(dir, 0o755).
2. ЕДИНАЯ точка порога: passing = `threshold.Pass(l.Reviews, l.Rating, in.Limits.MinReviews, in.Limits.MinRating)`; не прошедшие → `Excluded[threshold.RejectReason(...)]++`. Больше НИГДЕ порога нет.
3. Наборы (порядок — как во входном []Lead, id ASC): withPhone=has_phone; tier-файлы: has_phone && tier=X, сортировка score DESC, id ASC (float-сравнение как postproc: exact !=); all_leads=passing; single_source=has_phone && kind=="single"; incomplete=passing && !has_phone; leads.csv=withPhone; leads.json=withPhone; leads.jsonl=passing; site_briefs=withPhone; errors.csv/ambiguous.csv — как во входе (без порога).
4. Пишет 12 файлов + summary.json (13-й последним). Report.Files — строки данных каждого файла.
5. summary (summary.go): структура с ключами в порядке city, status, started_at, finished_at, stats{orgs, orgs_yandex, orgs_2gis, details, leads, incomplete, single, tier_a, tier_b, tier_c, sent_tg, pending_jobs, failed_jobs}, files. Отдельная структура SummaryStats (НЕ export.Stats — без site_checks/social_checks).
   - counts: orgs/orgs_yandex/orgs_2gis/details из in.Orgs; leads=len(passing); incomplete=len(incomplete-набора); single=len(has_phone&&single... ВНИМАНИЕ: в эталоне stats.single=517 — это ВСЕ passing kind=single (вкл. без телефона, 7 штук), не только has_phone; tier_a/b/c = len(tier-наборов, has_phone); sent_tg=0; pending/failed из in.
   - files: 12 относительных имён в ЭТАЛОННОМ порядке: `leads.csv, tier_a.csv, tier_b.csv, tier_c.csv, single_source.csv, incomplete.csv, all_leads.csv, leads.jsonl, leads.json, site_briefs.jsonl, errors.csv, ambiguous.csv` (без summary.json; R7 — имена, не пути).
   - started_at/finished_at — RFC3339 из in.Run.StartedAt/FinishedAt (*time.Time); city/status из Run.
   - Формат файла: MarshalIndent-стиль с 2 пробелами (`json.Encoder` + SetIndent("", "  ") + SetEscapeHTML(false)) — как эталон.
6. Экспортируй WriteAll/Input/Report/Limits + структуру summary (нужна тестам); остальное — внутреннее.

TDD-шаги плана (Step 1 тест: temp-БД НЕ обязателен — Input собирается вручную из store.Lead-литералов; fixture: 2 лида A-тир с ОДИНАКОВЫМ score для проверки сортировки id ASC, 1 B с телефоном, 1 single без телефона, 1 ниже порога; 1 error; 1 ambiguous): все 13 файлов существуют; tier_a — 2 строки в правильном порядке; leads.csv — 3; single_source — только kind=single С телефоном; incomplete — 1; jsonl — все passing (4−1 excluded); Excluded[причина]=1; summary.json: порядок ключей (разбор JSON или позиционные проверки), files — 12 имён в эталонном порядке, sent_tg=0, counts сходятся; пустой прогон: все файлы создаются (leads.json = `[]`, CSV — только шапка, errors/ambiguous — BOM+шапка, summary — нули). Прогон FAIL → реализация → PASS.

## Верификация (что доступно тебе)

```
go test -count=1 ./internal/export/          (из parser/v2)
go vet ./...
gofmt -l .     (ожидается пусто; если что-то вылезет — gofmt -w)
```
Полный `go test -count=1 ./...` и коммиты — диспетчер, укажи это в отчёте.

## Отчёт

По CONTRACT.md: СТАТУС / СДЕЛАНО / ФАЙЛЫ / ПРОВЕРКА (какие прогоны ты выполнил, фактический вывод) / НЕ УДАЛОСЬ / РИСКИ + строка «Открытые выборы» (решения сверх брифа — для ревьюера). По-русски, без воды.
