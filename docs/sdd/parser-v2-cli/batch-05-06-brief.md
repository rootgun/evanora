# Бриф батча T5+T6 — Ф6 (команда run целиком, recompute, PARITY/DECISIONS)

Читай: `docs/superpowers/plans/2026-12-03-parser-v2-cli.md` (полностью; скоуп — **только Task 5 и Task 6, шаги 1–5**), `AGENTS.md`, `CONTRACT.md`, `.superpowers/sdd/parser-v2-cli/progress.md` (rulings предыдущих батчей). TDD-цикл каждого шага.

## Состояние

T1–T4 закрыты (HEAD 8f776bc): store-расширения, cli/common.go (app/openApp/resolveRun/exitFail), export.go, status.go, run.go (pipeline, newPipeline, prepareListJobs), list.go, detail.go, leads.go (runMatchPhase, buildLeads). В cli.go run/recompute — заглушки exitStub=3. Сигнатура cmdRun по плану: `cmdRun(a *app, opts *options, stderr io.Writer) int` (ruling консистентности — writer-инъекция, как cmdExport/cmdStatus).

## Что делаешь — Task 5 (run целиком)

Файлы: Modify `parser/v2/internal/cli/run.go` (cmdRun), Create `parser/v2/internal/cli/verify.go` (+ verify_test.go, run_test.go).

**cmdRun (полный пайплайн §3, план Task 5 Interfaces — дословно):**
1. `ctx = signal.NotifyContext(context.Background(), os.Interrupt)`, defer stop;
2. CreateRun(cfg.City) → prepareListJobs → runListPhase → MarkDetailsPrepared → runDetailPhase → runMatchPhase → buildLeads → runVerifyPhase → runSolvencyPhase → WriteAll(Input{Run: store.Run{ID/City/Status...}, Limits, Leads: LeadsByRun, Errors, Ambiguous, Orgs, PendingJobs, FailedJobs}) → FinishRun(runID, "");
3. сводка фаз в stderr (счётчики orgs/лидов/verify-статов — формат свободный);
4. ЛЮБАЯ ошибка (в т.ч. отмена ctx): FailJob текущего джоба уже сделан фазами; FinishRun(runID, errText); exit 1. Отмена не кэширует незавершённые вердикты — контракт Ф4 в Runner, не дублировать.

**verify-фаза (plan Task 5 — verify.go):**
- `solvencyInput(l store.Lead) solvency.Input` — сборка: Reviews/Rating, LastReviewAt, Niche, BranchCount, HasPhone=(Phone!=""), HasMessenger — есть ссылка лида с хостом из мессенджер-подмножества константа: {wa.me, whatsapp.com, t.me, telegram.me, max.ru} (ruling, пари — ссылка на PARITY §9), SocialsTotal=len(Socials), SocialsLive/SocialsChecked — поля лида, SiteYandex/Site2gis — флаги лида;
- `runVerifyPhase(ctx, runID) (verify.SiteStats, verify.SocialStats, error)`: LeadsByRun → passing (threshold.Pass по cfg-порогам) → siteLeads (site_yandex==0 && site_2gis==0) и socialLeads (непустые socials), оба в порядке id ASC → LeadRef{ID, Name, Phones=split(Phone, ", "), Socials}; **ОДИН Runner** (verify.NewRunner(store, cfg.UserAgent, cfg.Verify.TimeoutMS, cfg.Verify.DelayMS, cfg.Verify.MaxPerRun, cfg.Verify.CacheDays, cfg.Verify.Enabled, cfg.Domains.Booking, cfg.Domains.Socials, cfg.Domains.IgnoreSite)) — общий бюджет; **RunSiteChecks строго до RunSocials**; результаты RunSocials → `UpdateLeadSocials(leadID, live, checked)` по индексам (results[i] ↔ socialLeads[i]);
- `runSolvencyPhase(runID)`: LeadsByRun (уже с socials_live/checked) → solvency.Compute(solvencyInput(l), p.a.sc, time.Now()) → UpsertLead с Score=Value=Solvency, Tier, Why, SolvencyWhy (остальные поля уже в строке — upsert обновляет).

**Тесты (минимум плана, шаги 1 и 5):**
- verify_test.go:Runner с инъекциями (Now/Sleep/HTTP — как тесты verify Ф4: runner_test.go, newTestRunner-стиль; DDG-стаб httptest, social-сервер httptest); порядок: site-стаб получает запросы ДО social-стаба (общий счётчик вызовов); результаты socials_live/checked обновлены (checked=alive+dead); verify.enabled=false → все skipped/unchecked, UpdateLeadSocials нулями; solvency-фаза: score.yaml реальный (путь как в solvency_test.go), why содержит «solvency X/{max}» (R13); HasMessenger: лид с wa.me+телефон → reachability 1.0 («телефон и мессенджер»), только телефон → 0.6.
- run_test.go: полный cmdRun на стабе pageFetcher: конфиг (1 рубрика, max_pages=1, sources оба), list-страницы с 1 org/источник выше порога, detail-карточки (телефоны совпадают → метод phone); итог: 13 файлов в export_dir, summary.json stats согласованы, runs.status=finished, finished_at не null; джоба с fetch-ошибкой → errors+failed, прогон завершается (FinishRun, exit 1); отмена ctx (стаб возвращает context.Canceled после N вызовов — проще, чем сигнал) → errors запись с текстом, FinishRun с error, exit 1, кэш НЕ содержит вердикт незавершённой проверки; повторный run → новый прогон, дублей orgs/лидов нет (идемпотентность UNIQUE).
- Note: cmdRun на стабе pageFetcher — для этого cmdRun должен собирать прод-функцию fetchPage = client.Fetch — инъекция через поле pipeline (p.fetchPage) или параметр; выбери минимальное, консистентно с list.go/detail.go (они принимают fetchPage параметром). Тест может звать фазы напрямую + cmdRun с прод-fetch на httptest — тоже допустимо (URL real localhost) — НО yandex/twogis ListURL жёстко строят yandex.ru/2gis.ru URL, до localhost не достучаться → тест cmdRun: подменяй p.fetchPage как поле после newPipeline (сделай его экспортируемым внутри пакета полем/функцией, doc-комментарий «инъекция тестов»).

## Что делаешь — Task 6 (recompute; PARITY/DECISIONS — НЕ твои, шаги 6–8 диспетчерские)

Файл: `parser/v2/internal/cli/recompute.go` (+ recompute_test.go). Шаги 1–3 плана:
- `cmdRecompute(a *app, opts *options, stdout, stderr io.Writer) int` — resolveRun → LeadsByRun → пересчёт solvency/tier/why по данным лида (ТА ЖЕ функция solvencyInput/Compute, что Task 5, БЕЗ verify; кэш social_checks НЕ читается — §11; при непустых socials и socials_checked=0 → признак 0 + предупреждение «соцсети: не проверены» — это даёт сам solvency.Input с Checked=0/Live=0, убедись по solvency.go) → UpsertLead → WriteAll(13 файлов) → краткая сводка stderr.
- Тест: лида solvency=0 → после recompute solvency/tier/why записаны; лид с socials и socials_checked=0 → признак 0 + предупреждение в why, HTTP-запросов НЕТ (счётчик стаба = 0); WriteAll создал 13 файлов; -run N и без флага (последний); «прогонов нет» → exit 1.
- cli.go: recompute → cmdRecompute (снятие заглушки; exitStub остаётся только для... — после T5/T6 заглушек НЕТ: убери exitStub-путь вообще, если все 4 команды реальные; usage/флаги не менять).

## Границы и запреты

- Сеть/fetch/verify/sources не трогать (Runner с инъекциями — только поля структуры verify.Runner, как тесты Ф4); новых зависимостей нет; русский язык; git недоступен (коммиты/полный ./... — диспетчер).
- shell: если go.exe отклоняется — не бейся, правь по коду, отмечай «прогоны — диспетчер» (прецедент батча T3+T4).
- PARITY.md/DECISIONS.md/леджер — НЕ твои (диспетчер).
- Отчёт по CONTRACT.md + блок «открытые выборы».
