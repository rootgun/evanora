# Ф6 CLI и пайплайн §3 — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** реальные команды `scraper2 run/status/recompute/export` по §11 и пайплайн §3 (list→detail→match→лиды→verify→solvency→export→summary) поверх пакетов Ф2–Ф5, без сети вне фаз и без новых зависимостей.

**Architecture:** пайплайн живёт в `internal/cli` как набор фаз-функций над `store.Store` + `fetch.Client`. Сетевые фазы (list/detail) получают сеть через инъекцию `pageFetcher` (прод: `fetch.Client.Fetch`, тесты: стаб без сети) — контракт ошибок Ф4 сохраняется автоматически, т.к. сообщение = `err.Error()`. Команды `export/status/recompute` — чистые чтения БД + уже готовый `export.WriteAll`. `run` — один процесс, `ClaimNextJob`-циклы по фазам, cancellable ctx, порог R5 в двух точках, verify строго `RunSiteChecks` → `RunSocials` на одном `verify.Runner` (общий бюджет), solvency один раз после verify (R14).

**Tech Stack:** Go stdlib (context/signal, encoding/json, flag), готовые пакеты: config, score, store, sources (yandex/twogis), normalize, match, dedup, threshold, verify, export, fetch. Новых зависимостей нет.

**Spec:** `docs/V2-SPEC.md` §3 (пайплайн), §11 (CLI), §11a (verify), §12 (тесты), §13 (приёмка) + `docs/PARITY.md` (реестр; новые пункты Ф6 вносятся Task 6) + `docs/RECON.md` §1/§4/§9 (эталонные факты) + решения R1–R14.

**BASE:** 0d96da3 (= origin/main; 18ca20b + план Ф5). 18 пакетов зелёные (-count=1). Коммиты в локальный main; push только по явному решению человека.

## Global Constraints

- Язык артефактов и комментариев — русский (AGENTS.md); стиль — как в соседних файлах Ф2–Ф5.
- Сеть не менять: `internal/fetch`, `internal/verify`, `internal/sources` не правятся (допустимо только добавление экспортируемых констант, если план явно требует — таких нет: `match.NearMeters` уже экспортирован).
- Live-прогоны и живая сеть — Ф7. Тесты Ф6 — temp-БД + стабы/httptest не нужны: сеть инжектируется через `pageFetcher`.
- Порог R5 ровно в двух точках: (а) при постановке detail в очередь (по сниппету), (б) при создании лида (по полям собранного лида; для both — max(y,t) по reviews/rating). Экспорт не дублирует: `WriteAll` фильтрует сам.
- R14: solvency/tier/why считаются ОДИН раз, после verify. `recompute` — отдельная команда, не второй проход run.
- Идемпотентность: `leads` UNIQUE(fingerprint), `orgs` UNIQUE(source, source_id), `matches` UNIQUE(yandex_org_id, twogis_org_id) — повторный прогон обновляет строки, дублей нет.
- Ошибки fetch после retries → `store.AddError(stage, source, ref, err.Error())` + `FailJob`; прогон продолжает остальные джобы. Стадии `list`/`detail`. Сообщения — как вернул `fetch` (формат Ф4: `fetch %s: %w`, исчерпание — `fetch %s after retries: %v`).
- JSON ключи статуса — §11 порядок: city, status, started_at, finished_at, stats; внутри stats — §11 дословно; `finished_at` = null, пока прогон не закрыт; `sent_tg` всегда 0.
- Эталоны `parser/data/*` читать можно, менять нельзя. Секреты — только `.env`. Telegram нет.
- Go: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`; тесты всегда `-count=1`; гейты каждой задачи: `go vet ./internal/cli/...`, `gofmt -l parser/v2` пусто; полный `go test -count=1 ./...` — 18 ok / 0 FAIL (диспетчер).
- Дифф-пакеты ревью — только `git diff --output=<file>` (Out-File портит кириллицу).
- Эконом-режим: имплементация — builder (glm-5.3-flash#high, модель в конфиге агента), ревью — critic (hy4-flash#high); один имплементатор на батч, один ревьюер, фикс-раунды — резюмом того же; прогоны верификации и коммиты делает диспетчер (shell-политика билдера: только go test/vet/build/gofmt).
- Чужие правки `.opencode/*`, `archive/`, `.superpowers/` не трогать; имплементатору запрещён `git add` чего-либо вне своих файлов.

## Review Focus

1. **Порог-дрейф (R5):** org, прошедший сниппет, но упавший ниже порога в карточке, не должен стать лидом, и наоборот: пара, где одна сторона ниже порога, может создать лида, если max по обеим сторонам проходит. Тест Task 4 пинит оба случая.
2. **Двойной solvency/verify (R14):** повторный `UpsertLead` после verify не должен пересчитать или перетереть результаты; verify не должен читаться `recompute`-ом из кэша `social_checks`. Тесты Task 5/6.
3. **Единый источник orgs.site_url:** только `normalize.ClassifyURLs` по карточке, для ОБОИХ источников; `yandex.Detail.SiteURL` не используется. Тест Task 3 (Яндекс-карточка, где поле `"url"` даёт агрегатор из `ignore_site`, а живой сайт — другой URL из `urls`).
4. **Молчаливый обвал 2ГИС (передача Ф3):** страница списка, распарсившаяся в 0 организаций, обязана дать сигнал в stderr; он не должен замолчать при смене вёрстки. Тест Task 3.
5. **Отмена и счётчики статуса:** Ctrl-C закрывает прогон корректно (джоб failed, errors запись, FinishRun с error, exit 1); статус пост-фактум выводит `site_checks.skipped` по детерминированной формуле из БД, даже если run прервался. Тесты Task 5 (отмена) и Task 2 (формула skipped).

---

### Task 1: store — read-API Ф6 (счётчики кэшей, обновление socials)

**Files:**
- Create: `parser/v2/internal/store/cli.go`
- Test: `parser/v2/internal/store/cli_test.go`

**Interfaces:**
- Consumes: `Store`, schema §8 (`site_checks`, `social_checks`, `leads`).
- Produces (для Task 2/5/6):
  - `func (s *Store) SiteCheckCounts() (map[string]int, error)` — глобальный COUNT(*) по `status` в site_checks (ключи found|not_found|inconclusive; отсутствующие статусы — отсутствие ключа в map, не 0);
  - `func (s *Store) SocialCheckCounts() (map[string]int, error)` — то же по social_checks (alive|dead|unchecked);
  - `func (s *Store) UpdateLeadSocials(leadID int64, live, checked int) error` — UPDATE leads SET socials_live, socials_checked WHERE id=?.

- [ ] **Step 1: failing-тест** — temp-БД: PutSiteCheck×3 (found/not_found/inconclusive), PutSocialCheck×2 (alive/dead), UpsertLead×1 → SiteCheckCounts/SocialCheckCounts дают точные map; UpdateLeadSocials(id, 1, 2) → LeadsByRun отдаёт SocialsLive=1, SocialsChecked=2.
- [ ] **Step 2: прогнать** — `go test -count=1 ./internal/store/` → FAIL.
- [ ] **Step 3: реализация cli.go** — один SELECT GROUP BY на метод (скан как в read.go); UPDATE отдельным методом.
- [ ] **Step 4: прогнать** — PASS; `go vet ./internal/store/`, `gofmt -l parser/v2` пусто.
- [ ] **Step 5: Commit** — `feat(v2): store — счётчики кэшей check'ов и UpdateLeadSocials (Ф6)`.

### Task 2: cli — инфраструктура + команды export и status

**Files:**
- Modify: `parser/v2/internal/cli/cli.go` (снять exitStub-заглушку для реализованных команд; оставить каркас флагов и usage)
- Create: `parser/v2/internal/cli/common.go`
- Create: `parser/v2/internal/cli/export.go`
- Create: `parser/v2/internal/cli/status.go`
- Test: `parser/v2/internal/cli/common_test.go`, `parser/v2/internal/cli/export_test.go`, `parser/v2/internal/cli/status_test.go` (cli_test.go обновить: заглушки run/recompute ещё возвращают exitStub 3, export/status — реальные коды)

**Interfaces:**
- Consumes: `config.Load` (→ `*Config, []string warnings`), `score.Load`, `store.Open/Close`, `store.LastRun/Run`, `store.LeadsByRun/ErrorsByRun/AmbiguousByRun/OrgCounts/CountJobs/SiteCheckCounts/SocialCheckCounts`, `export.WriteAll(Input)`, `threshold.Pass`, `verify.Query/Key`.
- Produces (для Task 3–6):
  - `type app struct { cfg *config.Config; warns []string; sc *score.Spec; st *store.Store }`, `func openApp(configPath string) (*app, error)` — config.Load, предупреждения конфига → stderr, score.Load по пути config dir (config.ScorePath уже разрешён относительно каталога конфига), store.Open(cfg.Storage.DB); все ошибки — `fmt.Errorf(...): %w`, код выхода 1;
  - `func resolveRun(a *app, flagRunID int) (*store.Run, error)` — flagRunID>0 → `Run(id)`; иначе `LastRun`; прогона нет → ошибка «прогонов нет»;
  - `func cmdExport(a *app, opts *options) int` — resolveRun → LeadsByRun/ErrorsByRun/AmbiguousByRun/OrgCounts/CountJobs(runID,"pending"/"failed") → `export.WriteAll(cfg.Storage.ExportDir, Input{...})` → краткая сводка Report в stderr (по одному «файл N» строкой — формат свободный, не контракт);
  - `func cmdStatus(a *app, opts *options) int` — JSON §11 в stdout.
  - Коды выхода: usage 2 (существующий), успех 0, ошибка 1 (константа `exitFail`), заглушки run/recompute — 3 (до Tasks 5/6).

- [ ] **Step 1: failing-тест common_test.go** — temp-БД + конфиг-фикстура (минимальный yaml в t.TempDir, db → temp, export_dir → temp): openApp возвращает валидные cfg/sc; resolveRun: без прогонов — ошибка; с CreateRun без флага — последний; с flag=ID — тот.
- [ ] **Step 2: прогнать** — FAIL.
- [ ] **Step 3: реализация common.go** — как в Interfaces; предупреждения warning'ов конфига печатаются один раз при openApp.
- [ ] **Step 4: прогнать** — PASS.
- [ ] **Step 5: failing-тест export_test.go** — temp-БД: CreateRun, UpsertLead×2 (один passing, один ниже порога), AddError, UpsertMatch ambiguous, OrgCounts-данные; cmdExport → WriteAll создал 13 файлов в export_dir temp; Report в stderr; второй вызов — идемпотентен (файлы перезаписаны, дублей нет).
- [ ] **Step 6: прогнать** — FAIL.
- [ ] **Step 7: реализация export.go** — как в Interfaces.
- [ ] **Step 8: прогнать** — PASS.
- [ ] **Step 9: failing-тест status_test.go** — temp-БД: CreateRun (running), лида passing A-тира с телефоном, single без телефона, лида ниже порога, CountJobs pending=2/failed=1, SiteCheck found+inconclusive, SocialCheck alive; фиксируем JSON: ключи top-level ровно city,status,started_at,finished_at,stats; finished_at==null; stats порядок §11 (orgs, orgs_yandex, orgs_2gis, details, leads, incomplete, single, tier_a, tier_b, tier_c, sent_tg, pending_jobs, failed_jobs, site_checks, social_checks); counts: leads=2 (passing), incomplete=1, single=1, tier_a=1, tier_c=0, sent_tg=0, pending_jobs=2, failed_jobs=1; site_checks {found:1, not_found:0, inconclusive:1, skipped:1} — skipped: passing-лид без сайта (site_yandex=0 && site_2gis=0), ключ verify.Key(verify.Query(name, phones)) которого отсутствует в site_checks; social_checks {alive:1, dead:0, unchecked:0}. После FinishRun — finished_at не null.
- [ ] **Step 10: прогнать** — FAIL.
- [ ] **Step 11: реализация status.go** — сборка stats из OrgCounts/LeadsByRun+threshold (passing-набор: leads=все passing, incomplete=passing без телефона, single=passing kind=single, tier_a/b/c=passing по tier)/CountJobs/SiteCheckCounts/SocialCheckCounts; skipped — по формуле выше; marshal с SetEscapeHTML(false), stdout.
- [ ] **Step 12: прогнать** — PASS; полный `go test -count=1 ./internal/cli/`, vet, gofmt.
- [ ] **Step 13: Commit** — `feat(v2): cli — инфраструктура, команды export и status (R8, §11)`.

### Task 3: cli — фазы list/detail (fetch-инъекция, порог (а), site_url, сигнал 0 организаций)

**Files:**
- Create: `parser/v2/internal/cli/run.go` (cmdRun-каркас + prepareListJobs + циклы по джобам — завершается в Task 5; здесь: фазы)
- Create: `parser/v2/internal/cli/list.go`
- Create: `parser/v2/internal/cli/detail.go`
- Test: `parser/v2/internal/cli/list_test.go`, `parser/v2/internal/cli/detail_test.go`

**Interfaces:**
- Consumes: `app`, `store.CreateRun/EnqueueJobs/ClaimNextJob/FinishJob/FailJob/AddError/UpsertOrg/OrgBySourceID/MarkDetailsPrepared`, `sources.yandex.ListJobRef/ListURL/ParseList`, `sources.twogis.ListURL/ParseList/DetailURL`, `sources.yandex.ParseDetail`, `sources.twogis.ParseDetail`, `normalize.Name/Address/Phones/Unique/LinkKind/ClassifyURLs/HostOf`, `threshold.Pass`, `store.Job`.
- Produces (для Task 4/5):
  - `type pageFetcher func(ctx context.Context, url string, handle func(body string) error) error` — единственная точка сети фаз list/detail; прод-реализация: `client.Fetch(ctx, url, handle)` (сообщение об ошибке = `err.Error()` — формат Ф4 сохраняется);
  - `func (p *pipeline) prepareListJobs(runID int64, opts *options) (int, error)` — R6: Яндекс — базовые (`ListJobRef(rubric, "", page)`) + районные (`ListJobRef(rubric, query, page)`, query=rubric+" "+district) по cfg.Districts; 2ГИС — `rubric#<page>`; page ≤ maxPages (flag -max-pages > 0 → он, иначе cfg.Filters.MaxPages); rubrics — cfg.Niches, при непустом флаге -rubric — только флаги (без сплита по запятой, PARITY §7); флаг -source фильтрует источники; payload каждой джобы — `{"rubric":"..."}`; minReviews = flag -min-reviews > 0 → он, иначе cfg.Filters.MinReviews (возвращается в pipeline-состоянии, не глобал);
  - `func (p *pipeline) runListPhase(ctx context.Context, fetchPage pageFetcher, runID int64) error` — цикл `ClaimNextJob` по list-джобам; для каждой: URL (`yandex.ListURL(region, citySlug, query, page)`; query из ref-части `@`; `twogis.ListURL(citySlug, rubric, page)`); fetchPage → `yandex.ParseList`/`twogis.ParseList`; порог (а): `threshold.Pass(item.Reviews, item.Rating, minReviews, minRating)` → EnqueueJobs detail-джоба `ref=item.SourceID`, payload `{"rubric":...}`; UpsertOrg (поля сниппета; для Яндекса lat/lon из data-coordinates, CardURL — полный URL из ListItem; для 2ГИС CardURL = `twogis.DetailURL(citySlug, sourceID)`); ошибка → AddError("list", source, ref, err.Error()) + FailJob + continue; завершение джоба → FinishJob;
  - `func (p *pipeline) runDetailPhase(ctx context.Context, fetchPage pageFetcher, runID int64) error` — цикл по detail-джобам; URL = `orgs.card_url` (единое правило для обоих источников; 2ГИС card_url построен при list шаблоном DetailURL — зафиксировать формулировкой в PARITY §6 «полный URL карточки»); `ParseDetail` → merge с существующим org → UpsertOrg(details_fetched=true);
  - `func (p *pipeline) classifyDetail(urls []string) (siteURL string, socials, bookings []string)` — единый источник orgs.site_url: `normalize.ClassifyURLs`; при `cfg.Filters.IgnoreBookingSites=false` booking-список в классификацию не передаётся (booking-домен считается своим сайтом; домены из `ignore_site` остаются ignore в любом случае);
  - память конвейера (в процессе run): `rubricRuns map[string][]string` по ключу `<source>/<source_id>` — payload-рубрики list-джобов, находивших org, в порядке первого вхождения; потребители Task 4 (niche/categories).
- Merge-правило detail (зафиксировать в PARITY §6 как выбор v2 — v1-merge не восстановлен, finalizeRun не дизассемблирован): detail-значение перезаписывает, если ненулевое: Address≠"", Rating≠0, Reviews≠0, Phones/Socials/Bookings — non-empty slice перезаписывает, empty сохраняет list-значение (у сниппетов телефонов/ссылок нет — фактически только детальные); Lat/Lon: Яндекс detail координат не несёт — сохраняются list-значения; 2ГИС — перезапись при (lat,lon)≠(0,0); LastReviewAt/BranchCount — nil сохраняет; name/name_norm/card_url/fetched_at — от list, не трогаются detail'ом; phones в БД — нормализованные (`normalize.Phones` → `normalize.Unique`).

- [ ] **Step 1: failing-тест list_test.go** — temp-БД + app с конфиг-фикстурой (2 ниши × 1 рубрика, districts=["район"], max_pages=2, min_reviews=1, min_rating=1.0); стаб fetchPage отдаёт фикстурные list-страницы Яндекс/2ГИС (с 2 org: одна выше порога, одна ниже) по URL (имя хоста/страница в URL — ключ стаба): prepareListJobs создаёт 2 базовых + 1 районную яндекс-джобу (ref-формат `rubric#page`/`rubric@query#page`) и 1×2 2ГИС-джобу; runListPhase: orgs вставлены с RunID/сниппет-полями/card_url (Яндекс — полный CardURL, 2ГИС — DetailURL-шаблон), detail-джобы энквеются ТОЛЬКО выше порога, ниже порога — нет; джобы done; джоба с ошибкой стаба → errors запись (stage=list, message=err.Error()) + state=failed, прогон продолжается; 2ГИС-страница с 0 org → сигнал в stderr («0 организаций»), не errors-запись; Яндекс 0 org — сигнала нет.
- [ ] **Step 2: прогнать** — FAIL.
- [ ] **Step 3: реализация run.go/list.go** — как в Interfaces.
- [ ] **Step 4: прогнать** — PASS.
- [ ] **Step 5: failing-тест detail_test.go** — Review Focus №3 и №5: Яндекс-карточка, где поле `"url"` — домен из ignore_site, а живой сайт — другой URL из `urls` массива → site_url = живой сайт (ClassifyURLs, НЕ yandex.Detail.SiteURL; тест-комментарий со ссылкой на ruling); карточка с socials/bookings-URL → arrays классифицированы; merge-правило: существующий org со сниппет-lat/lon/addr не теряет их при пустых деталях (Яндекс) и перезаписывает адрес при непустом (2ГИС); (lat,lon)≠(0,0) 2ГИС перезаписывает; phones нормализованы и unique; details_fetched=1; ошибка стаба → errors (stage=detail) + failed.
- [ ] **Step 6: прогнать** — FAIL.
- [ ] **Step 7: реализация detail.go** — как в Interfaces.
- [ ] **Step 8: прогнать** — PASS; vet/gofmt.
- [ ] **Step 9: Commit** — `feat(v2): cli — фазы list/detail: очередь §3, порог (а), site_url = ClassifyURLs, сигнал 0 организаций (Ф6)`.

### Task 4: cli — match/лиды (кандидаты, сборка single/both, порог (б), fingerprint)

**Files:**
- Create: `parser/v2/internal/cli/leads.go`
- Test: `parser/v2/internal/cli/leads_test.go`

**Interfaces:**
- Consumes: `store.UpsertMatch/UpsertLead/LeadsByRun`, `match.Score`, `match.NearMeters`, `normalize.Name/Address/Phones/Unique/Fingerprint/Similarity/DistanceMeters`, `threshold.Pass`, память `rubricRuns` (Task 3).
- Produces (для Task 5):
  - `func (p *pipeline) runMatchPhase(runID int64) error` — по детализированным orgs прогона (`details_fetched=1`): полный pairwise yandex×2gis с дешёвым префильтром-кандидатом ДО Score: пересечение множеств нормализованных телефонов ИЛИ (валидные координаты обеих сторон И дистанция ≤ match.NearMeters) ИЛИ равенство нормализованных адресов — надмножество всех веток Score (phone, coords±name, address+name, name+near); нормализованные строки каждого org вычисляются один раз; для каждой пары-кандидата `Score` → Result.Status != "" → `UpsertMatch{YandexOrgID, TwogisOrgID, Confidence, Method, Status, RunID}`;
  - `func (p *pipeline) buildLeads(runID int64, minReviews int, minRating float64) error`:
    - **both** (Review Focus №1): пары со статусом matched; сущность = пара; поля от ЯНДЕКС-стороны: name, address, rating, reviews, categories, niche, district=""; phone = телефоны Яндекса + новые телефоны 2ГИС (union, порядок y, затем t, через ", ", нормализованные); socials/bookings = union (y, затем t, уникализация в порядке первого вхождения); site_yandex/site_2gis, yandex_url/twogis_url — по сторонам (card_url); confidence/method — из match; **reviews/rating лида = max(y,t)** (факт эталона: 1133/1133 leads.reviews = max сторон; rating — то же); порог (б): `threshold.Pass(lead.Reviews, lead.Rating, ...)` по полям собранного лида — иначе лид не создаётся; дедуп: один y-org и один t-org участвуют максимум в одном both-лиде (первая пара по id matches ASC; остальные пары остаются в matches без лида);
    - **single**: детализированные orgs прогона, не участвующие ни в одном matched-парном лиде (y или t), проходящие порог (б) по своим полям → kind=single, confidence=0;
    - fingerprint = `normalize.Fingerprint(name, address, phones)` (R4: sortedPhones[0] внутри) — от собранных полей лида;
    - niche: первая payload-рубрика орга (память `rubricRuns`, порядок джобов), принадлежащая нише cfg.Niches → имя ниши; ни одной известной (в т.ч. -rubric-джобы) → `"Прочее"` (факт эталона: 262 «Прочее» в старых прогонах, 0 в run 24);
    - categories: payload-рубрики прогона, находившие org (порядок первого вхождения) ∪ org.rubrics — для both union (y, затем t); `UpsertLead` (SentToTg=false, District="", CreatedAt=now, Solvency=0/Why="" — R14, пересчёт позже);
    - идемпотентность: повторный вызов не плодит дублей (UNIQUE(fingerprint)/UNIQUE(source,source_id) — upsert обновляет).
- [ ] **Step 1: failing-тест leads_test.go** — temp-БД + app: 4 яндекс-org + 4 2ГИС-org (детализированы, fields с phones/urls/coords), rubricRuns заполнены вручную: (а) пара по телефону с y-phones=["7901"], t-phones=["7902"] → both, phone="7901, 7902" (порядок y, потом t), reviews=max; (б) пара, где y ниже порога, t выше, max проходит → лид создаётся, поля от y; (в) пара с t ниже порога и max не проходит → лида нет; (г) passing-org без пары → single, confidence=0; (д) org без телефона → single без телефона; fingerprint от собранных полей (перестановка телефонов в fixtures не меняет fp — R4-тест на уровне сборки); niche: rubric вне cfg.Niches → «Прочее», известная → имя ниши; дедуп: y-org в двух matched-парах → один both-лид, вторая пара остаётся в matches; повторный вызов buildLeads — 0 новых лидов.
- [ ] **Step 2: прогнать** — FAIL.
- [ ] **Step 3: реализация leads.go** — как в Interfaces.
- [ ] **Step 4: прогнать** — PASS; vet/gofmt; полный `go test -count=1 ./...` (диспетчер).
- [ ] **Step 5: Commit** — `feat(v2): cli — match/лиды: пары-кандидаты, both/single, порог (б), fingerprint (Ф6)`.

### Task 5: cli — verify + solvency + полный run (R14, отмена, команда run)

**Files:**
- Modify: `parser/v2/internal/cli/run.go` (cmdRun целиком)
- Create: `parser/v2/internal/cli/verify.go` (verify-фаза + solvency-фаза; общая функция пересчёта — потребуется recompute)
- Test: `parser/v2/internal/cli/run_test.go`, `parser/v2/internal/cli/verify_test.go`

**Interfaces:**
- Consumes: Tasks 3–4 фазы; `verify.NewRunner(...)/RunSiteChecks/RunSocials/LeadRef/SiteStats/SocialStats/SocialLeadResult`, `store.UpdateLeadSocials` (Task 1), `solvency.Compute/Input/Result`, `export.WriteAll`, `store.FinishRun`, `signal.NotifyContext`.
- Produces:
  - `type solvencyInput struct` — сборка `solvency.Input` из store.Lead: Reviews/Rating, LastReviewAt, Niche, BranchCount, HasPhone=(Phone!=""), HasMessenger — есть ссылка лида с хостом из мессенджер-подмножества (константа: wa.me, whatsapp.com, t.me, telegram.me, max.ru — выбор v2, PARITY; точное подмножество v1 не восстановлено), SocialsTotal=len(Socials), SocialsLive/SocialsChecked — из полей лида, SiteYandex/Site2gis — флаги лида;
  - `func (p *pipeline) runVerifyPhase(ctx context.Context, runID int64) (siteStats verify.SiteStats, socialStats verify.SocialStats, err error)` — LeadsByRun → passing → siteLeads (без сайта: site_yandex=0 && site_2gis=0) и socialLeads (непустые socials), оба отсортированы id ASC (LeadsByRun порядок) → LeadRef{ID, Name, Phones=split(Phone, ", "), Socials}; ОДИН Runner = общий бюджет; **RunSiteChecks строго до RunSocials**; результаты RunSocials → `UpdateLeadSocials(leadID, live, checked)` по индексам (results[i] ↔ socialLeads[i]);
  - `func (p *pipeline) runSolvencyPhase(runID int64) error` — LeadsByRun (уже с socials_live/checked) → solvency.Compute → UpsertLead с Score=Value=Solvency, Tier, Why, SolvencyWhy (R14: ОДИН раз; остальных полей upsert не трогает — они уже в строке);
  - `func cmdRun(a *app, opts *options, stderr io.Writer) int` — полный пайплайн §3: ctx = signal.NotifyContext(context.Background(), os.Interrupt), defer stop; CreateRun(cfg.City) → prepareListJobs → runListPhase → MarkDetailsPrepared → runDetailPhase → runMatchPhase → buildLeads → runVerifyPhase → runSolvencyPhase → WriteAll(Input с LeadsByRun/Errors/Ambiguous/OrgCounts/CountJobs) → FinishRun(runID, ""); сводка фаз (счётчики orgs/лидов/verify-статов) в stderr (инъекция — ruling консистентности с cmdExport/cmdStatus, принято при ревью T2); ЛЮБАЯ ошибка (в т.ч. отмена ctx): текущий джоб — FailJob(err.Error()), AddError(stage, source, ref, err.Error()) уже сделан фазой; FinishRun(runID, errText); exit 1; отмена не кэширует незавершённые вердикты (контракт Ф4 в Runner — не дублируется);
  - exitStub 3 для run снимается (recompute — в Task 6).
- [ ] **Step 1: failing-тест verify_test.go** — temp-БД + app: лиды passing без сайта (с телефоном и без) и с socials; runner с инъекциями как в verify-тестах Ф4 (Now/Sleep/HTTP через verify.Runner поля — HTTP-стаб на httptest ДДГ/social-сервер); порядок: site-стаб получает запросы ДО social-стаба (строгая последовательность вызовов через общий счётчик); результаты: leads.socials_live/socials_checked обновлены (checked=alive+dead); SiteStats/SocialStats возвращены; verify.enabled=false → все skipped/unchecked, UpdateLeadSocials нулями; solvency-фаза: solvency/tier/why записаны по score.yaml (файл-фикстура реального score.yaml), why содержит «solvency X/{max}» (R13),HasMessenger: лид с wa.me и телефоном → reachability 1.0 («телефон и мессенджер»), только телефон → 0.6.
- [ ] **Step 2: прогнать** — FAIL.
- [ ] **Step 3: реализация verify.go** — как в Interfaces.
- [ ] **Step 4: прогнать** — PASS.
- [ ] **Step 5: failing-тест run_test.go** — полный run на стабе pageFetcher: минимальный конфиг (1 рубрика, max_pages=1, источники оба), list-страницы с 1 org/источник (выше порога), detail-карточки (телефоны совпадают → метод phone), итог: 13 файлов в export_dir, summary.json stats согласованы (orgs=2, leads=1, tier/счётчики), runs.status=finished, finished_at не null; джоба с fetch-ошибкой → errors+failed, прогон завершается ( FinishRun, exit 1, остальные джобы done); отмена ctx (fetchPage-стаб, блокирующийся до ctx.Done; горутина отправляет os.Interrupt-сигнал... проще: стаб возвращает context.Canceled после N вызовов) → errors запись с текстом отмены, FinishRun с error, exit 1, кэш НЕ содержит вердикт незавершённой проверки; повторный run → новый прогон, дублей orgs/лидов нет.
- [ ] **Step 6: прогнать** — FAIL.
- [ ] **Step 7: реализация run.go/cmdRun** — как в Interfaces.
- [ ] **Step 8: прогнать** — PASS; vet/gofmt; полный `go test -count=1 ./...` (диспетчер).
- [ ] **Step 9: Commit** — `feat(v2): cli — команда run: пайплайн §3, verify (R14), отмена ctx, экспорт (Ф6)`.

### Task 6: cli — recompute + PARITY/DECISIONS + финальные гейты

**Files:**
- Create: `parser/v2/internal/cli/recompute.go`
- Test: `parser/v2/internal/cli/recompute_test.go`
- Modify: `docs/PARITY.md` (новый §9 «CLI (Ф6)» + формулировки-дополнения к §6)
- Modify: `docs/DECISIONS.md` (запись «Ф6 закрыт» — в конце работы, по итогам ревью; текст готовит диспетчер)
- Create: `.superpowers/sdd/parser-v2-cli/progress.md` (леджер Ф6 — ведёт диспетчер, не имплементатор)

**Interfaces:**
- Consumes: `solvency.Input` через общую функцию Task 5 (`runSolvencyPhase`-логика без сети), `export.WriteAll`, `resolveRun`, `store.LeadsByRun`.
- Produces: команда `recompute` §11; реестр и леджер для Ф7.

- [ ] **Step 1: failing-тест recompute_test.go** — temp-БД: лида с solvency=0 (R14-начальное) и socials_live=1/socials_checked=1, last_review_at=nil, branch_count=nil; cmdRecompute: solvency/tier/why записаны (кэш social_checks НЕ читается — проверка: соцссылка есть, socials_checked=0 в другом лиде → признак 0 + предупреждение «соцсети: не проверены…» в why, сеть не дёргается — стаб-HTTP-счётчик = 0); WriteAll перегенерировал 13 файлов; -run N — по указанному прогону, без флага — последний; exit 1 при «прогонов нет».
- [ ] **Step 2: прогнать** — FAIL.
- [ ] **Step 3: реализация recompute.go** — resolveRun → LeadsByRun → пересчёт solvency/tier/why по данным лида (та же функция, что Task 5, без verify) → UpsertLead → WriteAll; кэш social_checks не читается (§11); exitStub 3 снимается — все 4 команды реальные.
- [ ] **Step 4: прогнать** — PASS; полный `go test -count=1 ./...` (диспетчер).
- [ ] **Step 5: Commit** — `feat(v2): cli — команда recompute: пересчёт solvency/tier/why без сети (§11)`.
- [ ] **Step 6: PARITY §9 «CLI (Ф6)»** — пунктами (каждый — выбор v2 либо уточнение существующей записи, с «Зафиксировано: Ф6/план Ф6» и «Закрывается: Ф7»): (1) ClaimNextJob — однопроцессная модель run: строго последовательный Claim-цикл в одном процессе, конкурентный доступ не предусмотрен (выбор зафиксирован в контракте Ф6 по передаче Ф3); (2) orgs.site_url — единый источник normalize.ClassifyURLs для ОБОИХ источников, yandex.Detail.SiteURL не используется (уточнение существующей записи §6); card_url у 2ГИС — шаблон DetailURL, у Яндекса — полный CardURL сниппета; URL detail-фазы = orgs.card_url; (3) сигнал «0 организаций» для 2ГИС-страниц — stderr, не errors (передача Ф3); у Яндекса сигнала нет; (4) сборка both-лида: поля от Яндекса, reviews/rating = max(y,t) (факт эталона 1133/1133), phone/socials/bookings = union (порядок y, затем t); эталон смешивает поля сторон (пример: lead «А. Гиза студия» хранит адрес 2ГИС) — известное расхождение, v1-сборка не восстановлена; (5) niche: рубрика вне списков config → «Прочее» (факт эталона: 262 в старых прогонах, 0 в run 24); (6) categories = payload-рубрики прогона ∪ org.rubrics (v1-состав не восстановлен); (7) статус: site_checks/social_checks — глобальные счётчики кэшей (в таблицах нет run_id); skipped (post-фактум) = passing-лиды прогона без сайта, чей verify-ключ отсутствует в site_checks; (8) мессенджеры для reachability = {wa.me, whatsapp.com, t.me, telegram.me, max.ru} (подмножество domains.socials; точный список v1 не восстановлен); (9) merge detail-полей (правило Task 3); (10) отмена прогона → FinishRun с error, статус finished; resume не предусмотрен — повторный run создаёт новый прогон.
- [ ] **Step 7: финальные гейты (диспетчер)** — `go build ./...`; `go vet ./...`; `gofmt -l parser/v2` пусто; `go test -count=1 ./...` — 18 ok / 0 FAIL; `git grep -n "net/http" parser/v2/internal/cli` — только verify-файл cli (Runner уже с net/http через verify — проверка: net/http в cli/ допустим ТОЛЬКО для httptest-стабов в тестах; grep прод-файлов cli (не _test.go) — пусто); `git diff 0d96da3..HEAD -- parser/data docs/RECON.md parser/postproc` пуст; дифф-пакет `git diff --output=<file> 0d96da3..HEAD` для финального ревью.
- [ ] **Step 8: DECISIONS «Ф6 закрыт»** — append-only запись диспетчера (счётчики, rulings, передачи в Ф7, вопрос о пуше). Commit — `docs: DECISIONS — Ф6 закрыт (запись диспетчера SDD)`.

## Самопроверка (self-review)

1. **Покрытие спеки:** §3 пайплайн — T3 (list/detail), T4 (match/лиды/dedup), T5 (verify/solvency/export/FinishRun); §11 все 4 команды — T2 (export/status), T5 (run), T6 (recompute); §11a — T5 (RunSiteChecks до RunSocials, бюджет, LeadRef, кэш через Runner); §12 — тесты без сети, стабы; R5 — T3 (порог а) + T4 (порог б) + Review Focus №1; R8 — T2 (status JSON); R14 — T5/T6 (solvency один раз, recompute без verify). Gaps: сайт-чек-квота verify.max_per_run — внутри Runner (Ф4), план не дублирует; summary/stats — WriteAll (Ф5).
2. **Шаги по одному действию:** каждый шаг — тест с фиксированными значениями / реализация с точной сигнатурой / прогон / коммит; тел функций нет; единственные дословные блоки — merge-правило и формулы skipped/niche/messenger (решения, которые имплементатор не может принять сам).
3. **Типы согласованы:** `pageFetcher` — T3 определяет, T5 потребляет в run_test; `solvency.Input` сборка — T5 (verify.go), T6 (recompute) через ту же функцию; `app/resolveRun` — T2 определяет, T3–T6 потребляют; `UpdateLeadSocials` — T1 определяет, T5 потребляет; `SiteCheckCounts/SocialCheckCounts` — T1 → T2; `rubricRuns` — T3 → T4; порог (а)/(б) — T3/T4, оба через `threshold.Pass`.
4. **Review Focus:** №1 → leads_test (T4, кейсы б/в); №2 → verify_test/run_test (T5) + recompute_test (T6); №3 → detail_test (T3); №4 → list_test (T3, сигнал только 2ГИС); №5 → run_test (T5, отмена) + status_test (T2, skipped-формула).
5. **Пропорция:** план ~ 1.3× размера плана Ф5 при большем скоупе (4 команды + пайплайн); блоки кода отсутствуют — только контракты и rulings.
