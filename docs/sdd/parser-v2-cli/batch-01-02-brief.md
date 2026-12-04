# Бриф батча T1+T2 — Ф6 (CLI: инфраструктура, export, status)

Читай: `docs/superpowers/plans/2026-12-03-parser-v2-cli.md` (полностью) + `AGENTS.md` + `CONTRACT.md`. Твой скоуп — **только Task 1 и Task 2** плана, TDD-цикл каждого шага (failing-тест → FAIL → реализация → PASS). Задачи T3–T6 НЕ трогать.

## Что делаешь

**Task 1** — `parser/v2/internal/store/cli.go` + `cli_test.go`: `SiteCheckCounts()`, `SocialCheckCounts()` (глобальные COUNT по status: found|not_found|inconclusive / alive|dead|unchecked; отсутствующие статусы — нет ключа в map), `UpdateLeadSocials(leadID, live, checked int)` (UPDATE leads SET socials_live, socials_checked).

**Task 2** — `parser/v2/internal/cli/common.go` + `export.go` + `status.go` (+ обновление `cli_test.go`):
- `type app struct { cfg *config.Config; warns []string; sc *score.Spec; st *store.Store }`, `openApp(configPath)` — config.Load → предупреждения конфига в stderr (один раз), score.Load, store.Open(cfg.Storage.DB); ошибки — `fmt.Errorf(...): %w`, код выхода 1;
- `resolveRun(a, flagRunID)` — flagRunID>0 → Run(id), иначе LastRun; нет прогона → ошибка «прогонов нет»;
- `cmdExport` — resolveRun → LeadsByRun/ErrorsByRun/AmbiguousByRun/OrgCounts/CountJobs("pending"/"failed") → `export.WriteAll(cfg.Storage.ExportDir, Input{...})` → краткая сводка Report в stderr (формат свободный);
- `cmdStatus` — JSON §11 в stdout: ключи city, status, started_at, finished_at, stats; stats порядок §11 дословно (orgs, orgs_yandex, orgs_2gis, details, leads, incomplete, single, tier_a, tier_b, tier_c, sent_tg, pending_jobs, failed_jobs, site_checks, social_checks); finished_at=null пока running; sent_tg=0;
- коды: usage 2 (есть), успех 0, ошибка 1 (константа exitFail), заглушки run/recompute — 3 (остаются до T5/T6).

**Формулы статуса (rulings — не менять):**
- passing-набор лидов — `threshold.Pass(l.Reviews, l.Rating, cfg.Filters.MinReviews, cfg.Filters.MinRating)`;
- stats.leads = все passing; incomplete = passing без телефона; single = passing kind=single; tier_a/b/c = passing по tier;
- site_checks: {found, not_found, inconclusive} — из SiteCheckCounts (глобально по кэшу, в таблице нет run_id); **skipped** = passing-лиды без сайта (site_yandex==0 && site_2gis==0), чей ключ `verify.Key(verify.Query(name, phones))` отсутствует в site_checks (phones — split(l.Phone, ", "));
- social_checks: {alive, dead, unchecked} — из SocialCheckCounts (глобально).

## Границы и запреты

- Тесты на temp-БД (`store.Open` в t.TempDir) и конфиг-фикстура yaml в t.TempDir (db/export_dir → temp; миним.). Конфиг-фикстура — смотри rawConfig в internal/config/config.go для обязательных полей (city, city_slug, yandex_region, user_agent, score_path, sources, filters, rate, verify, matching, storage).
- Сеть не трогать: internal/fetch, internal/verify, internal/sources не править. Никаких реальных HTTP-запросов в тестах.
- `git` тебе недоступен: коммиты делает диспетчер. `go test` только по своим пакетам: `./internal/store/`, `./internal/cli/`; vet/gofmt — по указанию брифа. Полные `./...` и коммиты — диспетчер.
- Комментарии/сообщения — русский, стиль соседних файлов. JSON SetEscapeHTML(false). Лид-фикстуры: смотри store.Lead (store.go:52) — обязательные поля (Fingerprint, RunID, Kind...).
- cli_test.go: существующие тесты каркаса не ломать — адаптировать под то, что export/status теперь реальные (exit 0/1), run/recompute остаются заглушками (3).

## Отчёт

По CONTRACT.md: СТАТУС / СДЕЛАНО / ФАЙЛЫ / ПРОВЕРКА (команда и ожидаемый вывод; прогоны только своих пакетов) / НЕ УДАЛОСЬ / РИСКИ. Отдельным блоком: открытые выборы, которые ты сделал сам (имена, дефолты) — диспетчер их триажирует.
