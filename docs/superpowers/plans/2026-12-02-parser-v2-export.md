# Ф5 Экспорты v2 — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** runtime-экспорт всех 13 файлов §7 из БД v2 (CSV/JSON/BOM/summary) с единой точкой порога и golden-тестами §12c против эталона прогона 24.

**Architecture:** пакет `internal/export` — оркестратор `WriteAll(dir, Input)` (единая точка `threshold.Pass`, как postproc.WriteAll), под ним три писателя: `csv.go` (7 лидовых CSV + errors/ambiguous с BOM), `json.go` (leads.json/jsonl + site_briefs.jsonl, ключи RECON §9), `summary.go` (summary.json, R7). Данные для экспорта читаются новыми read-API `internal/store/read.go` (leads/errors/ambiguous/orgs-счётчики), CLI-обвязка — Ф6, не здесь.

**Tech Stack:** Go (stdlib: encoding/csv, encoding/json, fmt, os, sort), modernc.org/sqlite через существующий `store`. Новых зависимостей нет.

**Spec:** `docs/V2-SPEC.md` (§5 поля, §7 экспорты, §11 CLI — только контракт `WriteAll` для Ф6, §12c golden) + `docs/RECON.md` §9 (эталонные форматы/шаблон prompt) + `docs/PARITY.md` (реестр).

**BASE:** d57836b (= origin/main). Коммиты в локальный main; push только по явному решению человека.

## Global Constraints

- Язык артефактов и комментариев — русский (AGENTS.md); стиль — как в соседних файлах Ф2–Ф4.
- Каталог экспорта: `storage.export_dir`; `summary.files` — имена файлов относительно каталога, БЕЗ хардкода путей (R7).
- Кодировка UTF-8, LF, разделитель `;`, кавычирование encoding/csv (минимальное), JSON `SetEscapeHTML(false)`.
- Шапка CSV — 24 колонки: 22 v1 (RECON §9 дословно, уже в `export.CSVHeader`) + `last_review_at`, `branch_count` в конец.
- Форматы CSV: rating/score/value/solvency `%.1f`, confidence `%.2f`, site_* `0/1`, categories/socials/bookings — join ", ".
- BOM U+FEFF только в errors.csv и ambiguous.csv.
- JSON ключи по RECON §9 (ключ `2gis_url`); `phones/socials/bookings` omitempty; `sent_to_tg` всегда false (R11); `sent_at` не входит; новые поля `last_review_at`, `branch_count` — в конец (null при NULL).
- `leads.json` — только has_phone; `leads.jsonl` — все passing; `site_briefs.jsonl` — все has_phone; suggested_prompt — шаблон RECON §9 дословно (перенос из postproc).
- Единая точка фильтра порога — в `WriteAll`, до всех файлов; экспорт не дублирует порог в писателях.
- Сортировки: tier_* — score DESC, id ASC; остальные файлы — порядок `LeadsByRun` (id ASC), как эталон.
- Сеть не трогать (`internal/fetch`, `internal/verify`, `internal/sources`); CLI-команды — Ф6; тесты без сети: `go test -count=1`, `gofmt -l`, `go vet` чисто.
- Эталоны `parser/data/export/*` и `parser/data/scraper.db` читать можно, менять нельзя (дифф на них пуст).
- Go: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`; тесты всегда `-count=1`.
- Дифф-пакеты ревью — только `git diff --output=<file>` (Out-File портит кириллицу).
- Эконом-режим: имплементация и ревью — `opencode-go/deepseek-v4.1-flash#high`; один имплементатор на батч, один ревьюер; фикс-раунды — резюмом имплементатора.

## Review Focus

1. **Порог-дрейф:** лид, созданный под старым порогом и не проходящий текущий `Limits`, не должен попасть ни в один файл — тест E (Task 5) гоняет лид ниже порога через WriteAll и требует 0 строк везде + причину в `Report.Excluded`.
2. **Форматы float:** `%.2f` у confidence и `%.1f` у rating/score/value/solvency перепутать легко — Task 2 тест-таблица пинит каждую колонку значением-эталоном (0.93 / 97.8 / 92.0 / 5.0).
3. **Порядок JSON-ключей:** поле-структура — единственный носитель порядка; тест Task 3 сверяет порядок с RECON §9 дословно и хвост (last_review_at, branch_count) в конец.
4. **BOM-двойник:** BOM должен быть ровно в errors.csv/ambiguous.csv и НЕ в остальных CSV — тест Task 2 проверяет первые байты всех 9 CSV.
5. **sent_to_tg/phones-вывод:** JSON sent_to_tg всегда false даже если в fixture true; `phones` выводится сплитом `l.Phone` по ", " и опускается при пустом — тесты Task 3.

---

### Task 1: store — read-API для экспорта

**Files:**
- Create: `parser/v2/internal/store/read.go`
- Test: `parser/v2/internal/store/read_test.go`

**Interfaces:**
- Consumes: `Store`, `Lead`, schema §8 (`leads`, `errors`, `matches`, `orgs`, `jobs`).
- Produces (для Task 4/5 и Ф6):
  - `func (s *Store) LeadsByRun(runID int64) ([]Lead, error)` — ORDER BY id ASC;
  - `type ErrorRow struct { Stage, Source, Ref, Message string; CreatedAt time.Time }`, `func (s *Store) ErrorsByRun(runID int64) ([]ErrorRow, error)` — ORDER BY id ASC;
  - `type AmbiguousRow struct { YandexName, YandexPhone, YandexURL, TwogisName, TwogisPhone, TwogisURL string; Confidence float64; Method string }`, `func (s *Store) AmbiguousByRun(runID int64) ([]AmbiguousRow, error)` — matches WHERE status='ambiguous' AND run_id=?, JOIN orgs по yandex_org_id/twogis_org_id, ORDER BY matches.id ASC; телефоны оргов — JSON-массив orgs.phones, join ", ";
  - `type OrgCounts struct { Total, Yandex, Twogis, Details int }`, `func (s *Store) OrgCounts(runID int64) (OrgCounts, error)` — orgs WHERE run_id=? (source='yandex'/'2gis'; Details — details_fetched=1).

- [ ] **Step 1: failing-тест** — temp-БД: UpsertOrg×3 (2 яндекс, 1 2gis, у одного details_fetched), UpsertMatch ambiguous + matched, UpsertLead×2, AddError×2; проверить LeadsByRun (порядок id ASC, поля-структуры), ErrorsByRun (2 строки, created_at RFC3339), AmbiguousByRun (только ambiguous, имена/телефоны/URL обеих сторон), OrgCounts (Total=3, Yandex=2, Twogis=1, Details=1).
- [ ] **Step 2: прогнать** — `go test -count=1 ./internal/store/` → FAIL (нет read.go).
- [ ] **Step 3: реализация read.go** — один SELECT на метод, скан как в jobs.go; phones-org → unmarshal JSON → strings.Join(v, ", ").
- [ ] **Step 4: прогнать** — `go test -count=1 ./internal/store/` → PASS.
- [ ] **Step 5: Commit** — `feat(v2): store — read-API LeadsByRun/ErrorsByRun/AmbiguousByRun/OrgCounts (Ф5)`.

### Task 2: export — CSV-писатели (7 лидовых + errors/ambiguous с BOM)

**Files:**
- Create: `parser/v2/internal/export/csv.go`
- Test: `parser/v2/internal/export/csv_test.go`
- Modify: `parser/v2/internal/export/export.go` (комментарий пакета: снять «записи файлов здесь нет»)

**Interfaces:**
- Consumes: `store.Lead`, `store.ErrorRow`, `store.AmbiguousRow` (Task 1), `export.CSVHeader`.
- Produces (для Task 4/5):
  - `func writeLeadsCSV(path string, leads []store.Lead) error` — шапка CSVHeader + 2 колонки в конец; last_review_at — RFC3339 UTC или "", branch_count — число или "";
  - `func writeErrorsCSV(path string, rows []store.ErrorRow) error`, `func writeAmbiguousCSV(path string, rows []store.AmbiguousRow) error` — BOM U+FEFF перед шапкой;
  - `func fmtF1(v float64) string`, `func fmtF2(v float64) string` (strconv.FormatFloat, 'f', 1/2, 64).

- [ ] **Step 1: failing-тест** — таблица значений-эталонов: rating 5.0→"5.0", confidence 0.93→"0.93", score 97.8→"97.8", value 92→"92.0", site bool→"0/1", categories ["a","b"]→"a, b"; last_review_at=nil→"", branch_count=nil→""; тест BOM: первые 3 байта errors/ambiguous = EF BB BF, leads.csv — НЕТ; шапка errors `stage;source;ref;message;created_at`, ambiguous `yandex_name;yandex_phone;yandex_url;2gis_name;2gis_phone;2gis_url;confidence;method`; LF-концы строк.
- [ ] **Step 2: прогнать** — `go test -count=1 ./internal/export/` → FAIL.
- [ ] **Step 3: реализация csv.go** — csv.Writer{Comma:';'} (LF по умолчанию), BOM — `[]byte{0xEF,0xBB,0xBF}` перед шапкой; phones/split не нужен — колонка phone уже строка.
- [ ] **Step 4: прогнать** — PASS; `gofmt -l parser/v2` пусто; `go vet ./internal/export/`.
- [ ] **Step 5: Commit** — `feat(v2): export — CSV-писатели §7 с BOM и форматами %.1f/%.2f`.

### Task 3: export — JSON-писатели (leads.json/jsonl, site_briefs.jsonl)

**Files:**
- Create: `parser/v2/internal/export/json.go`
- Test: `parser/v2/internal/export/json_test.go`

**Interfaces:**
- Consumes: `store.Lead`.
- Produces (для Task 4/5):
  - `type jsonLead struct` — ключи по RECON §9 дословно: id, run_id, kind, name, niche, categories, address, district, phone, phones(omitempty), socials(omitempty), bookings(omitempty), rating, reviews, site_yandex, site_2gis, yandex_url, `2gis_url`, confidence, score, value, tier, why, has_phone, fingerprint, sent_to_tg, created_at, solvency, solvency_why, **last_review_at(*string), branch_count(*int)** в конец; SentToTg — всегда false при сборке (R11); created_at — RFC3339-строка; phones — strings.Split(l.Phone, ", ") при непустом phone;
  - `type brief struct` — ключи RECON §9: name, niche, categories, city, language("ru"), address, district, phones/socials/bookings(omitempty), rating, reviews, value, tier, why, has_website, sources, source_urls, suggested_prompt, solvency, solvency_why + last_review_at/branch_count в конец; sources/source_urls — по непустым URL: "yandex", "2gis";
  - `func suggestedPrompt(l store.Lead, city string) string` — перенос шаблона из `parser/postproc/internal/export/export.go:299-319` ДОСЛОВНО (адрес пуст → "не указан"; телефон-часть при len(phones)>0 — join ", "; «Своего сайта у бизнеса нет.» при site_yandex==0 && site_2gis==0, иначе «У бизнеса есть сайт.»; шаблон сверен по 561 строке эталона — не переписывать по RECON-нотации);
  - `func writeLeadsJSON(path string, leads []store.Lead) error` (массив, одна строка), `func writeLeadsJSONL(path string, leads []store.Lead) error`, `func writeBriefs(path string, leads []store.Lead, city string) error` — Encoder SetEscapeHTML(false); Categories nil→[].

- [ ] **Step 1: failing-тест** — (а) порядок ключей: json.Marshal→рефлексия по struct-тегам сверяется со списком RECON §9 + 2 хвостовых; (б) fixture-лид с телефонами "7901, 7902", socials/bookings, проверка полей JSON (phones-массив, sent_to_tg=false, "2gis_url"); (в) omitempty: лид без phone/socials/bookings — ключей нет; (г) suggestedPrompt: 3 строки-кейса (адрес пуст/есть, сайты нет/есть, телефона нет) — точные строки; (д) nil last_review_at/branch_count → null в конце объекта.
- [ ] **Step 2: прогнать** — FAIL.
- [ ] **Step 3: реализация json.go** — структуры-поля единственный носитель порядка; json.Encoder в файл (Encode даёт \n — как эталон).
- [ ] **Step 4: прогнать** — PASS; gofmt/vet чисто.
- [ ] **Step 5: Commit** — `feat(v2): export — JSON-писатели §7 (ключи RECON §9, prompt-шаблон, R11)`.

### Task 4: export — summary.json + WriteAll (единая точка порога)

**Files:**
- Create: `parser/v2/internal/export/writeall.go`
- Create: `parser/v2/internal/export/summary.go`
- Test: `parser/v2/internal/export/writeall_test.go`

**Interfaces:**
- Consumes: Tasks 1–3; `threshold.Pass` (существующий), `store.Run`, `store.ErrorRow`, `store.AmbiguousRow`, `store.OrgCounts`.
- Produces (для Ф6 и Task 5):
  - `type Limits struct { MinReviews int; MinRating float64 }`;
  - `type Input struct { Run store.Run; Limits Limits; Leads []store.Lead; Errors []store.ErrorRow; Ambiguous []store.AmbiguousRow; Orgs store.OrgCounts; PendingJobs, FailedJobs int }`;
  - `type Report struct { Files map[string]int; Excluded map[string]int }` — как postproc;
  - `func WriteAll(dir string, in Input) (*Report, error)` — os.MkdirAll; ЕДИНАЯ точка: passing = threshold.Pass(reviews, rating, MinReviews, MinRating); наборы как postproc.WriteAll (tier-сортировка score DESC, id ASC; leads.csv=has_phone; single=has_phone&&kind=single; incomplete=passing без телефона; all_leads=passing; leads.json=has_phone; jsonl=passing; briefs=has_phone); пишет 12 файлов + summary.json; `Report.Files` — строк на файл.

- [ ] **Step 1: failing-тест writeall_test.go** — temp-БД с 4 лидами (A-тир с телефоном ×2 с равным score для сортировки, B с телефоном, single без телефона, лид ниже порога) + 1 error + 1 ambiguous; Input собирается вручную (Run{City:"Казань", Status:"finished"}, Limits{50,4.0}); проверки: все 13 файлов существуют; tier_a — 2 строки, score DESC; leads.csv — 3 строки; single_source — 2 (kind=single с телефоном); incomplete — 1; jsonl — 4; Excluded[причина]=1; summary.json: порядок ключей city,status,started_at,finished_at,stats,files; stats порядок §7; sent_tg=0; counts (leads=4−1 excluded… конкретно по fixture); files — 12 относительных имён в эталонном порядке: leads.csv, tier_a, tier_b, tier_c, single_source, incomplete, all_leads, leads.jsonl, leads.json, site_briefs.jsonl, errors.csv, ambiguous.csv.
- [ ] **Step 2: прогнать** — FAIL.
- [ ] **Step 3: реализация writeall.go + summary.go** — summary-статс отдельная структура (без site_checks/social_checks): orgs/orgs_yandex/orgs_2gis/details из in.Orgs, leads=incomplete/single/tier_* — из passing-набора, sent_tg=0, pending/failed из in; started_at/finished_at — RFC3339 из Run.
- [ ] **Step 4: прогнать** — PASS; gofmt/vet чисто; `go test -count=1 ./...` (16 пакетов ok).
- [ ] **Step 5: Commit** — `feat(v2): export — WriteAll с единой точкой порога + summary.json (R7)`.

### Task 5: golden-тесты §12c против эталона прогона 24

**Files:**
- Test: `parser/v2/internal/export/golden_test.go`
- Эталоны (только чтение): `parser/data/export/*` — путь из пакета `filepath.Join("..","..","..","..","parser","data","export")` (как loadReal в solvency_test).

**Interfaces:**
- Consumes: WriteAll (Task 4), store Upsert-ы (Task 1), эталонные leads.jsonl/all_leads.csv/leads.csv/tier_*.csv/single_source.csv/incomplete.csv/site_briefs.jsonl/leads.json/errors.csv/ambiguous.csv/summary.json.
- Produces: доказательства §12c; приёмка Ф7 опирается на эти тесты.

- [ ] **Step 1: helper импорта эталона** — читает эталон leads.jsonl (568 объектов) в []store.Lead: last_review_at/branch_count → nil, created_at из строки; вставляет по порядку в temp-БД; возвращает LeadsByRun. Плюс парсер эталонных CSV-строк (split ';' БЕЗ учёта кавычек запрещён — использовать encoding/csv Reader с Comma=';').
- [ ] **Step 2: TestGoldenStableColumns** — WriteAll на 568 эталонных лидах (Limits{50,4.0}, Run{City:"Казань"}); по каждому CSV: строка i+1 == эталонная строка i+1 + `;;` (хвост 2 пустых колонок) — байт-в-байт для СТАБИЛЬНЫХ колонок (в fixture вставлены эталонные значения, формульные колонки тождественны вставленному); leads.jsonl: строка i + срез суффикса `,"last_review_at":null,"branch_count":null}` == эталонная строка i, при этом в эталонной строке `"sent_to_tg":true` заменяется на false перед сравнением (4 строки run 24 — задокументированное отклонение R11, не считается расхождением); leads.json — то же для одной строки массива; site_briefs.jsonl — построчно: срез хвостовых ключей → byte-eq эталону (prompt — дословный шаблон); errors.csv/ambiguous.csv — byte-eq целиком (ambiguous: fixture orgs chio chio + match name+near 0.72).
- [ ] **Step 3: TestGoldenSummary** — summary.json: stats.leads=568, incomplete=7, single=517, tier_a=136, tier_b=425, tier_c=0, sent_tg=0; files — 12 относительных имён в эталонном порядке; структура ключей совпадает с эталонной (разбор и сравнение последовательности ключей).
- [ ] **Step 4: TestGoldenFormuleExplicit** — 3 fixture-лида, посчитанные solvency.Compute на реальном score.yaml: формульные колонки CSV (tier/why/score/value/solvency/solvency_why) и JSON-поля == явные ожидаемые значения теста (компьютинг до WriteAll, значения в fixture); sent_to_tg=false; solvency формат %.1f.
- [ ] **Step 5: TestThresholdSinglePoint + TestTierSort** — лид ниже порога: 0 строк во всех файлах, Excluded непуст; тир-сортировка: равные score → id ASC.
- [ ] **Step 6: прогнать** — `go test -count=1 ./internal/export/ -run Golden -v` → PASS; полный `go test -count=1 ./...` ok.
- [ ] **Step 7: Commit** — `test(v2): golden §12c — эталон run 24, стабильные колонки байт-в-байт, формульные явно`.

### Task 6: PARITY/DECISIONS (M9, §8 п.7) + финальные гейты

**Files:**
- Modify: `docs/PARITY.md` (§5 п. leads_quarantine; §8 п.7)
- Modify: `docs/DECISIONS.md` (запись «Ф5 закрыт» — в конце работы, по итогам ревью)
- Create: `.superpowers/sdd/parser-v2-export/progress.md` (леджер; identity + preflight-таблица при старте фазы)

**Interfaces:**
- Consumes: итоги Tasks 1–5, ревью ветки.
- Produces: реестр и леджер для Ф6/Ф7.

- [ ] **Step 1: PARITY §5, M9 (решение диспетчера):** оставить `leads_quarantine UNIQUE(fingerprint)` (схема = leads, идемпотентность: повторное карантинирование обновляет строку, а не плодит дубли; AGENTS: «повторный прогон не создаёт дублей»). Правка: «Закрывается: решением Ф5 — выбрана UNIQUE(fingerprint) (идемпотентность карантинa); RECON „без ограничений“ не переносится».
- [ ] **Step 2: PARITY §8 п.7 одной строкой:** «кэш не читается и не экономит ни одной сетевой проверки» → «запись кэша читается из БД, но short-circuit fresh() при cache_days≤0 отменяет хит — сетевых проверок не экономит».
- [ ] **Step 3: PARITY новые пункты Ф5** (если emerged при ревью): формат телефонов ambiguous-строк (join ", ", решение v2), последние-2-колонки CSV пустые при NULL, summary без summary.json в files.
- [ ] **Step 4: финальные гейты:** `go build ./...`; `go vet ./...`; `gofmt -l parser/v2` пусто; `go test -count=1 ./...` — все пакеты ok, 0 FAIL; `git grep -n "net/http" parser/v2/internal/export parser/v2/internal/store` пусто; `git diff d57836b..HEAD -- parser/data docs/RECON.md` пуст (эталоны не тронуты); `git diff --output=export-review-diff.txt d57836b..HEAD` для ревьюера.
- [ ] **Step 5: DECISIONS «Ф5 закрыт»** — счётчики, коммиты, rulings, передачи в Ф6/Ф7 (аналог записей Ф3/Ф4). Commit — `docs: DECISIONS — Ф5 закрыт (запись диспетчера SDD)`.

## Самопроверка (self-review)

1. **Покрытие спеки:** 13 файлов §7 — T2 (9 CSV), T3 (3 JSON), T4 (summary); §5 новые поля в конец — T2/T3; §12c — T5; M9 и §8 п.7 PARITY — T6; единая точка порога — T4 (шаг WriteAll) и Review Focus №1. CLI run/export/status (§11) — Ф6, в плане отсутствует сознательно.
2. **Шаги по одному действию:** каждый шаг — тест с фиксированными значениями / реализация с точной сигнатурой / прогон / коммит; тел функций нет — только контракты и дословные строки (шапка, prompt, порядок ключей).
3. **Типы согласованы:** `Limits{MinReviews int; MinRating float64}` → `threshold.Pass(reviews, rating, minReviews, minRating)` — совпадает по арности; `store.ErrorRow`/`AmbiguousRow`/`OrgCounts` — определяются в T1, потребляются в T4/T5 без переименований; `writeBriefs(path, leads, city)` принимает city строкой (брать из in.Run.City).
4. **Review Focus:** №1 → TestThresholdSinglePoint (T5); №2 → csv_test таблица (T2); №3 → json_test порядок ключей (T3); №4 → BOM-тест по первым байтам (T2); №5 → json_test sent_to_tg/phones (T3).
5. **Пропорция:** план ~ короче спеки-§7; блоки кода — только дословные строки эталона (шаблон prompt — ссылкой на postproc:source, не транскрипт).
