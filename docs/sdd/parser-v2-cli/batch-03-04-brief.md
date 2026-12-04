# Бриф батча T3+T4 — Ф6 (фазы list/detail + match/лиды)

Читай: `docs/superpowers/plans/2026-12-03-parser-v2-cli.md` (полностью; твой скоуп — **только Task 3 и Task 4**), `AGENTS.md`, `CONTRACT.md`, `.superpowers/sdd/parser-v2-cli/progress.md` (preflight: интерфейсы и rulings). TDD-цикл каждого шага.

## Состояние

T1+T2 закрыты (HEAD dd6d4f3): cli/common.go (`app{cfg,warns,sc,st}`, `openApp`, `resolveRun`, `exitFail=1`), cli/export.go/status.go готовы; cli.go диспетчеризует export/status, run/recompute — заглушки 3. Команда run в cli.go — ТВОЙ скелет (prepareListJobs + фазы), полное соединение — Task 5 (НЕ твой скоуп; cmdRun не пишешь).

## Что делаешь — Task 3 (list/detail)

Файлы: `parser/v2/internal/cli/run.go`, `list.go`, `detail.go` (+ тесты `list_test.go`, `detail_test.go`).

**Типы/сигнатуры (план Task 3 — разделы Interfaces и Merge-правило, дословно):**
- `type pageFetcher func(ctx context.Context, url string, handle func(body string) error) error`; прод-реализация: `fetch.Client.Fetch(ctx, url, handle)` — сообщение об ошибке = `err.Error()` (формат Ф4 сохраняется автоматически).
- `type pipeline struct` — держи минимальным: st, cfg (и minReviews/minRating, вычисленные из flags vs config), память `rubricRuns map[string][]string` по ключу `<source>/<source_id>` (payload-рубрики list-джобов, находивших org, порядок первого вхождения). Конструктор `newPipeline(a *app, opts *options)` — триаж принял writer-сигнатуры cmd*; сюда не входит.
- `prepareListJobs(runID, opts)` — R6: Яндекс базовые (`yandex.ListJobRef(rubric, "", page)`) + районные (`ListJobRef(rubric, query, page)`, query=rubric+" "+district, по cfg.Districts); 2ГИС ref `rubric#<page>`; page ≤ maxPages (флаг -max-pages>0 → он, иначе cfg.Filters.MaxPages); рубрики: cfg.Niches (все ниши), при непустом флаге -rubric — только флаги (без сплита по запятой, PARITY §7); флаг -source фильтрует источники; minReviews = флаг -min-reviews>0 → он, иначе cfg.Filters.MinReviews; payload джобы — `{"rubric":"..."}`.
- `runListPhase(ctx, fetchPage, runID)` — цикл ClaimNextJob по list-джобам (kind=KindList); URL: Яндекс `yandex.ListURL(region, citySlug, query, page)` — query из ref-части после `@`; 2ГИС `twogis.ListURL(citySlug, rubric, page)`; fetchPage → ParseList; порог (а) `threshold.Pass(item.Reviews, item.Rating, minReviews, minRating)` → EnqueueJobs detail-джобы ref=item.SourceID, payload с rubric; UpsertOrg (сниппет-поля: Яндекс — lat/lon из data-coordinates, CardURL полный из ListItem, Rubrics; 2ГИС — name/rating/reviews/branch_count, CardURL = `twogis.DetailURL(citySlug, sourceID)`); ошибка фазы/джобы → `AddError("list", source, ref, err.Error())` + FailJob + continue; успех → FinishJob.
- **Сигнал 0 организаций** (ruling): только 2ГИС-страница, распарсившаяся в 0 items → строка в stderr (например `list <url>: 0 организаций`); НЕ в errors, не влияет на exit; у Яндекса сигнала нет.
- `runDetailPhase(ctx, fetchPage, runID)` — цикл по detail-джобам; URL = orgs.card_url (ЕДИНОЕ правило для обоих источников); org по (source, sourceID) — **нужен store-API `OrgBySourceID(source, sourceID string) (*store.Org, bool, error)`** — добавь в parser/v2/internal/store/cli.go с тестом (это в твоём скоупе, расширение Task 1-контракта); ParseDetail → merge → UpsertOrg(details_fetched=true).
- Merge-правило (план, дословно): detail-значение перезаписывает, если ненулевое: Address≠"", Rating≠0, Reviews≠0; Phones/Socials/Bookings — non-empty slice перезаписывает, empty сохраняет; Lat/Lon: Яндекс — никогда (детали координат не несут), 2ГИС — при (lat,lon)≠(0,0); LastReviewAt/BranchCount — nil сохраняет; name/name_norm/card_url/fetched_at — от list; phones в БД — нормализованные (`normalize.Phones` → `normalize.Unique`).
- `classifyDetail(urls)` — единый источник orgs.site_url: `normalize.ClassifyURLs`; при `cfg.Filters.IgnoreBookingSites=false` booking-список не передаётся (booking = свой сайт; ignore_site остаётся всегда). `yandex.Detail.SiteURL` НЕ используется (Review Focus №3).

## Что делаешь — Task 4 (match/лиды)

Файл: `parser/v2/internal/cli/leads.go` (+ `leads_test.go`).

- `runMatchPhase(runID)` — по детализированным orgs прогона (details_fetched=1): полный pairwise yandex×2gis с дешёвым префильтром ДО Score: пересечение множеств нормализованных телефонов ИЛИ (валидные координаты обеих И дистанция ≤ match.NearMeters) ИЛИ равенство нормализованных адресов — надмножество всех веток Score; нормализованные строки/множества каждого org вычислить ОДИН раз; Result.Status != "" → `UpsertMatch{YandexOrgID, TwogisOrgID, Confidence, Method, Status, RunID}`.
  - Чтение orgs прогона: если нужен селект по (run_id, details_fetched, source) — добавь store-API `OrgsByRun(runID int64) ([]store.Org, error)` в store/cli.go с тестом (расширение контракта, как OrgBySourceID).
- `buildLeads(runID, minReviews, minRating)` — по плану Task 4 дословно:
  - both: пары status=matched; поля от ЯНДЕКС-стороны (name, address, rating, reviews, categories, niche, district=""); **reviews/rating лида = max(y,t)** (факт эталона 1133/1133); phone = телефоны Яндекса + новые телефоны 2ГИС (union, порядок y, затем t, нормализованные, через ", "); socials/bookings = union (y, затем t, уникализация); site_yandex/site_2gis, yandex_url/twogis_url — по сторонам (card_url); confidence/method из match; порог (б) `threshold.Pass` по полям собранного лида; дедуп: y-org и t-org максимум в одном both-лиде (первая пара по id matches ASC; остальные пары остаются в matches);
  - single: детализированные orgs, не участвующие в matched-парных лидах, Pass по своим полям → kind=single, confidence=0;
  - fingerprint = `normalize.Fingerprint(name, address, phones)` от собранных полей;
  - niche: первая payload-рубрика орга (память rubricRuns, порядок джобов), принадлежащая нише cfg.Niches → имя ниши; иначе `"Прочее"` (ruling);
  - categories: payload-рубрики прогона, находившие org (порядок первого вхождения) ∪ org.rubrics; для both — union (y, затем t);
  - UpsertLead: SentToTg=false, District="", CreatedAt=now, Solvency=0, SolvencyWhy="" (R14: пересчёт позже, verify/solvency — Task 5, НЕ твой скоуп);
  - идемпотентность: повторный вызов — 0 новых лидов (UNIQUE(fingerprint) — upsert).

## Тесты (минимум по плану)

list_test.go: prepareListJobs создаёт базовые+районные яндекс (ref-форматы) и 2ГИС-джобы; runListPhase на стабе fetchPage (фикстурные страницы — реали, можно взять из существующих _test.go Ф3: sources/yandex/parse_test.go, sources/twogis/parse_test.go) — orgs вставлены, detail-джобы ТОЛЬКО выше порога; ошибка стаба → errors+failed, продолжение; 0 организаций 2ГИС → сигнал stderr (не errors), Яндекс 0 — нет сигнала.
detail_test.go: Review Focus №3 (поле `"url"` = домен ignore_site, живой сайт — другой URL из urls → site_url = живой, НЕ yandex.Detail.SiteURL); merge-правило (Яндекс coords сохраняются, 2ГИС перезаписывают при ≠(0,0); address при непустом; phones нормализованы+unique; details_fetched=1); ошибка стаба → errors+failed.
leads_test.go: кейсы а–д плана (phone-пара с union "7901, 7902"; y ниже порога/t выше, max проходит → лид создаётся, поля от y; max не проходит → лида нет; single без пары; single без телефона; fp перестановка-инвариант; niche «Прочее»; дедуп y-org в 2 парах → один лид; повторный вызов — 0 новых).

## Границы и запреты

- Сеть/fetch/verify/sources не трогать; новых зависимостей нет; русский язык; git недоступен (коммиты/полный ./... — диспетчер).
- Тесты без сети: стаб pageFetcher + temp-БД; тесты store-расширений — как cli_test.go Task 1.
- НЕ трогать: cli/export.go, cli/status.go, cli/common.go (кроме newPipeline в новом файле), парсер-пакеты.
- Отчёт по CONTRACT.md + блок «открытые выборы».
