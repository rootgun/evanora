# Бриф — Ф5, батч 3 (Task 5 golden + Task 6 PARITY-правки)

Ты — имплементатор SDD-батча. План: `docs/superpowers/plans/2026-12-02-parser-v2-export.md` (прочитай Tasks 5–6 и Global Constraints/Review Focus). Спека: `docs/V2-SPEC.md` §12c. Правила: `AGENTS.md`, отчёт — `CONTRACT.md`.

## Контекст

- Твой shell ограничен (go test/vet/build/gofmt); git и прочее — диспетчер. В отчёте укажи свои go-прогоны.
- Готово (Task 1–4, отревьюено): `store.read.go` (LeadsByRun/ErrorsByRun/AmbiguousByRun/OrgCounts; ErrorRow/AmbiguousRow/OrgCounts), `export.csv.go` (writeLeadsCSV/writeErrorsCSV/writeAmbiguousCSV/fmtF1/fmtF2, BOM), `export.json.go` (JSONLead/Brief, writeLeadsJSON/writeLeadsJSONL/writeBriefs/suggestedPrompt), `export.writeall.go` (Limits/Input/Report/WriteAll), `export.summary.go` (Summary/SummaryStats). Читай их ДО теста — сигнатуры точные.
- Эталонные файлы: `parser/data/export/*` — READ-ONLY, не изменять. Из пакета `parser/v2/internal/export` путь: `filepath.Join("..","..","..","..","parser","data","export")` (как loadReal в solvency_test.go).
- Эталон summary.json: city=«Казань», статус finished, started_at 2026-11-15T07:22:57Z, finished_at 2026-11-15T09:18:51Z; stats: orgs 10995, orgs_yandex 5132, orgs_2gis 5863, details 2519, leads 568, incomplete 7, single 517, tier_a 136, tier_b 425, tier_c 0, sent_tg 0, pending_jobs 0, failed_jobs 0; files — 12 имён в порядке: leads.csv, tier_a.csv, tier_b.csv, tier_c.csv, single_source.csv, incomplete.csv, all_leads.csv, leads.jsonl, leads.json, site_briefs.jsonl, errors.csv, ambiguous.csv.
- Эталон errors.csv — только BOM+шапка `stage;source;ref;message;created_at`; эталон ambiguous.csv — BOM+шапка+1 строка: `Чио Чио;79503263053;https://yandex.ru/maps/org/chio_chio/90397215554/;Чио Чио;79311780688;https://2gis.ru/kazan/firm/70000001029811953;0.72;name+near` (сверь точную строку из файла сам).
- Суффикс-хвост JSONLead/Brief при NULL: `,"last_review_at":null,"branch_count":null}` — так marshalится JSONLead/Brief из Task 3 (проверь фактически в своём тесте, не доверяй брифу).
- В эталоне leads.jsonl/run 24 — 4 строки с `"sent_to_tg":true` (R11: v2 всегда false; ПЕРЕД сравнением нормализуй эталон `"sent_to_tg":true` → `false`; отклонение задокументировано в PARITY §2 R11).
- Рабочее дерево: чужие изменения (.opencode/*, archive/, .superpowers/, docs/superpowers/) не трогать. Из docs/ тебе разрешены ТОЛЬКО docs/PARITY.md (Task 6 Step 1–3 ниже).

## Task 5: golden-тесты §12c — `parser/v2/internal/export/golden_test.go`

Только один файл тестов. Тесты без сети. Порядок ключей в fixture — не важен (структуры).

**Шаг 1 — helper импорта эталона:**
- Читает эталон `leads.jsonl` (568 строк), для каждой строки json.Unmarshal в промежуточную структуру (поля по ключам эталона) и маппит в `store.Lead`: Categories/Socials/Bookings — массивы (nil→[] не обязательно), Rating/Reviews/SiteYandex/Site2gis/YandexURL/TwogisURL(из `2gis_url`)/Confidence/Score/Value/Tier/Why/HasPhone/Fingerprint/Solvency/SolvencyWhy; Kind из kind; Phone из phone; CreatedAt — time.Parse(time.RFC3339); LastReviewAt/BranchCount — nil; SentToTg — false.
- Вставляет по порядку через `store.UpsertLead` в temp-БД (t.TempDir()+Open), возвращает `LeadsByRun(1)` (id ASC). Проверь len==568.
- Парсер эталонных CSV: `encoding/csv` Reader с Comma=';' (ручной split строк запрещён — кавычки).

**Шаг 2 — TestGoldenStableColumns:**
- `WriteAll(dir, Input{Run: {City:"Казань", Status:"finished", StartedAt: 2026-11-15T07:22:57Z, FinishedAt: 09:18:51Z}, Limits{50, 4.0}, Leads: LeadsByRun, Errors: nil, Ambiguous: fixture-чиоЧио, Orgs: OrgCounts{10995, 5132, 5863, 2519}, PendingJobs: 0, FailedJobs: 0})`.
- Ambiguous fixture: UpsertOrg×2 (yandex: name «Чио Чио», phones `["79503263053"]`, card_url эталонный; 2gis: name «Чио Чио», phones `["79311780688"]`, card_url эталонный), UpsertMatch{status:"ambiguous", Confidence:0.72, Method:"name+near"}, затем `AmbiguousByRun`. Сверь с эталонной строкой ФАКТИЧЕСКИ перед вставкой.
- Проверки байт-в-байт (os.ReadFile обеих сторон, построчно):
  - `all_leads.csv`, `leads.csv`, `single_source.csv`, `incomplete.csv`, `tier_a.csv`, `tier_b.csv`, `tier_c.csv`: строка i+1 у v2 == эталонная строка i+1 + `;;` (2 пустые колонки в конец; если эталонная строка завершается кавычкой — сверяй точно как есть, добавляется ровно `;;`).
  - `leads.jsonl`: строка i у v2 с срезанным суффиксом `,"last_review_at":null,"branch_count":null` + `}` == эталонной строке i, где `"sent_to_tg":true` заменено на `"sent_to_tg":false`.
  - `leads.json`: v2-файл после замен: `,"last_review_at":null,"branch_count":null}` → `}` и `"sent_to_tg":true` → `"sent_to_tg":false` == эталон-файл байт-в-байт.
  - `site_briefs.jsonl`: построчно аналогично jsonl (тот же суффикс-хвост у Brief).
  - `errors.csv`, `ambiguous.csv`: v2 == эталон байт-в-байт целиком (включая BOM).
  - Если фактический суффикс хвоста у JSONLead/Brief другой (иное число полей, non-null) — правь ОЖИДАНИЕ по фактическому marshal своей структуры, но НЕ правь Task 1–4 код без необходимости; если без правки кода byte-eq недостижим — СТОП, отчёт blocked с точным диффом первой расходящейся строки.

**Шаг 3 — TestGoldenSummary:** разобрать v2 summary.json (encoding/json в map/struct или позиционная проверка): все 13 ключей в эталонном порядке; stats значения == эталон (включая round-trip orgs 10995/5132/5863/2519); files == 12 имён в эталонном порядке; sent_tg 0.

**Шаг 4 — TestGoldenFormuleExplicit:** 3 fixture-лида; для каждого заранее в тесте посчитай `solvency.Compute` на реальном score.yaml (`filepath.Join("..","..","..","..","score.yaml")`, `score.Load`, fixtureTime как в solvency_test.go) и вставь лид со Score/Value=Result.Value, Tier=Result.Tier, Why — построй `why` лида из эталонного стиля (реалистичная строка не важна — главное СОХРАНЁННОЕ значение), Solvency=Result.Value, SolvencyWhy=Result.Why; прогони через WriteAll и сравни: CSV колонки tier/why/score/value/solvency/solvency_why == явные ожидания теста (fmtF1 для score/value/solvency); JSON поля score/value/tier/why/solvency/solvency_why == ожиданиям; sent_to_tg false. Expectations — литеральные строки/числа в тесте, НЕ вызовы solvency.

**Шаг 5 — TestThresholdSinglePoint + TestTierSort:**
- Лид ниже порога (reviews 10, rating 3.0) в fixture с одним проходящим: во всех 13 файлах 0 строк данных; `Report.Excluded` содержит РОВНО литеральную строку `threshold.RejectReason(10, 3.0, 50, 4.0)` — вычисли её ОДИН раз в тесте, но также захардкодь ЛИТЕРАЛ ожидаемой строки рядом (двойная проверка: вычисленная == литерал; так закрыт minor ревью батча 2 про слепоту к смене формулировки).
- Сортировка: 2 лида tier A с одинаковым score — id ASC в tier_a.csv; score DESC между разными.

**Шаг 6:** `go test -count=1 ./internal/export/ -run 'Golden|Threshold|TierSort' -v` → PASS; `go test -count=1 ./...` нельзя (это диспетчер) — прогони хотя бы `go test -count=1 ./internal/export/ ./internal/store/`; `go vet ./...`; `gofmt -l .`.

**Commit (диспетчер):** `test(v2): golden §12c — эталон run 24, стабильные колонки байт-в-байт, формульные явно`.

## Task 6 (Steps 1–3): docs/PARITY.md

- **Step 1 (M9):** в §5 запись leads_quarantine — заменить «Закрывается: решением Ф5» на «Закрыто решением Ф5 (2026-12-02): оставлена UNIQUE(fingerprint) — схема = leads, идемпотентность (повторное карантинирование обновляет строку, дублей нет, AGENTS); „без ограничений“ RECON §1 не переносится».
- **Step 2 (§8 п.7):** формулировку «кэш не читается и не экономит ни одной сетевой проверки» заменить на «запись кэша читается из БД, но short-circuit fresh() при cache_days≤0 отменяет хит — сетевых проверок не экономит» (одна строка, суть не меняется).
- **Step 3 (новые пункты Ф5 в §2 Поля/экспорты):** (а) телефоны в ambiguous.csv — join ", " по JSON-массиву orgs.phones (семантика leads.phone; эталон различий не показывает — одиночные телефоны); причина «выбор v2»; закрытие — Ф7; (б) хвост 2 новых колонок CSV (last_review_at/branch_count) — пустые при NULL; причина «выбор v2 по §5»; закрытие — Ф7; (в) summary.files — 12 относительных имён (R7), summary.json сам в список не входит (как эталон run 24); причина «как v1»; закрытие — не требуется. Стиль записей — как существующие пункты реестра.
- НЕ трогай DECISIONS.md (её пишу я после финального ревью ветки).

## Отчёт

По CONTRACT.md: СТАТУС/СДЕЛАНО/ФАЙЛЫ/ПРОВЕРКА (свои прогоны с выводом)/НЕ УДАЛОСЬ/РИСКИ + «Открытые выборы». Если byte-eq недостижим — СТАТУС blocked и точное место первого расхождения (файл, строка, обе версии строки) — не додумывай.
