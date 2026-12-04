# Бриф: батч Task 7 + Task 8 — verify: socials (классификация/HEAD-GET/кэш) + Runner socials (бюджет по остатку)

Проект: парсер лидов v2 (Go, `parser/v2/`, module evanora/parser/v2). Фаза 4 — сетевой слой.
Батч из плана `docs/superpowers/plans/2026-12-02-parser-v2-network.md`. Текст задач — твои требования дословно; значения, имена и форматы использовать как есть.

## Глобальные ограничения (bind)

- Новый код — только `parser/v2/**`. Эталоны не трогать: `parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`, `parser/v2/config.yaml`.
- Новых зависимостей НЕТ. Запрещены colly/браузеры/Telegram.
- Тесты БЕЗ внешней сети: только `httptest.Server`. Времена — инъекция; реальных sleep в тестах нет (кроме намеренного реального таймаута с малым TimeoutMS — этот случай план разрешает).
- Классификация socials (R12, подтверждено человеком): alive = 2xx/3xx; dead = ТОЛЬКО 404/410 и NXDOMAIN; unchecked = всё прочее (403/429/timeout, 400/401, 5xx, DNS-сбои кроме NXDOMAIN) + лимит + verify.enabled=false.
- Ретраев в verify НЕТ. Общий бюджет verify.max_per_run с site_checks; кэш-хиты бесплатны; unchecked кэшируется с тем же TTL.
- Комментарии — русский; идентификаторы — английские.
- TDD; `gofmt -l .` пусто; `go vet ./...` чисто; полный `go test -count=1 ./...` зелёный перед коммитом (из `parser/v2`).
- Go звать только полным путём: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`.
- Коммиты — в локальный main (C:\project-evanora). Push НЕ делать. Worktree НЕ создавать.
- Сабагентов не звать.

## Контекст и существующие интерфейсы (сверено)

- `internal/verify` (после батча T5+T6): константы StatusFound/StatusNotFound/StatusInconclusive, classifySite, fetchDDG, fresh(checkedAt, now, cacheDays) — sitecheck.go; Runner/LeadRef/NewRunner/SiteStats, RunSiteChecks, поле budget — runner.go. Прочитай runner.go/sitecheck.go перед работой.
- `internal/store`: `store.SocialCheck` / `(*Store).SocialCheck(key)` / `(*Store).PutSocialCheck(c)` — store.go:106-383 (поля SocialCheck: key, status, checked_at).
- `verify.Key(s)` — существующий (Ф2), sha256[:32 hex].
- Тесты сетевых проверок — httptest.Server напрямую (rawURL в тесте = URL тест-сервера, инъекция Transport НЕ нужна).

## Task 7: verify — socials: классификация ответов + HEAD/405→GET + кэш

Files: Create `parser/v2/internal/verify/socials.go`, `socials_test.go`

Consumes: store.SocialCheck/PutSocialCheck, `verify.Key`.

Produces:

```go
const (StatusAlive = "alive"; StatusDead = "dead"; StatusUnchecked = "unchecked")
// classifySocial — ЧИСТАЯ (R12, подтверждено человеком): 2xx/3xx → alive;
// 404/410 → dead; NXDOMAIN (errors.As(*net.DNSError, IsNotFound) → dead;
// прочее (403/429/timeout/400/401/5xx/DNS-без-IsNotFound) → unchecked.
func classifySocial(status int, err error) string
// checkLink — ОДНА проверка без ретраев: HEAD; при 405 — повтор GET тем же
// клиентом; авто-редиректы отключены (CheckRedirect = ErrUseLastResponse —
// 3xx считается живым по первому ответу; выбор v2 — PARITY); таймаут
// Verify.TimeoutMS; классификация по финальному статусу/ошибке.
func checkLink(ctx context.Context, client *http.Client, rawURL string) string
// fresh — переиспользуется из Task 5 (та же функция, тот же TTL).
```

Кэш social_checks: key=Key(url), статусы alive/dead/unchecked; unchecked кэшируется с тем же TTL (R12: «непроверенные» — тоже результат для бюджета).

Шаги (TDD):
1. Тесты: classifySocial: (200,nil)→alive; (301,nil)→alive; (404,nil)→dead; (410,nil)→dead; (403,nil)→unchecked; (429,nil)→unchecked; (0, &net.DNSError{IsNotFound:true})→dead; (0, &net.DNSError{})→unchecked; (0, context.DeadlineExceeded)→unchecked. checkLink на httptest: 200 HEAD → alive; 405 на HEAD → GET следует → ответ GET решает (200 → alive, 404 → dead); 301 без follow → alive; таймаут (сервер спит больше TimeoutMS) → unchecked (реальный таймаут с малым TimeoutMS).
2. RED.
3. Реализовать.
4. GREEN, vet.
5. Commit `feat(v2): verify — socials: HEAD/405→GET, alive/dead/unchecked строго R12`.

## Task 8: verify — Runner socials: бюджет по остатку, порядок, live/checked

Files: Modify `parser/v2/internal/verify/runner.go`, `runner_test.go`

Consumes: Task 7 (checkLink, classifySocial), Task 6 (Runner, бюджет, LeadRef).

Produces (потребит Ф6 — считает leads.socials_live/socials_checked):

```go
// RunSocials: лиды по порядку входа (Ф6 передаст их отсортированными по id ASC,
// §11a), ссылки каждого лида — в порядке массива Socials. Каждая ссылка:
// кэш свежий → Cached++ (сети нет, бюджет не тратится); бюджет (ОСТАТОК после
// RunSiteChecks) исчерпан → ссылка НЕ проверена: Unchecked++, БЕЗ записи в кэш;
// иначе budget++, пауза DelayMS, сетевая проверка, PutSocialCheck.
// Enabled=false → все ссылки Unchecked (сети нет, кэш не читается/не пишется).
// Возвращает по лидам Live/Checked (checked = alive+dead, R12) и агрегаты по ссылкам.
func (r *Runner) RunSocials(ctx context.Context, leads []LeadRef) ([]SocialLeadResult, SocialStats, error)
type SocialLeadResult struct { Live, Checked int }
type SocialStats struct { Alive, Dead, Unchecked, Cached int }
```

Одна функция (без agg-only дубля — YAGNI): Ф6 нужны и по-лидовые Live/Checked, и агрегаты.

Шаги (TDD):
1. Тесты (временная БД, httptest-socials-сервер, один Runner с site-фазой ранее или без неё): 2 лида × 2 ссылки, сервер: первые две ссылки alive, третья dead → по-лидовые результаты [2,0]/[1,1], агрегаты Alive=3, Dead=1; бюджет: RunSiteChecks уже израсходовал MaxPerRun → все 4 ссылки Unchecked, сетевых 0, кэш не писан; исчерпание на месте: MaxPerRun=3, site-фаза не запускалась → 3 ссылки проверены, 4-я Unchecked без записи кэша; кэш-хит: PutSocialCheck(alive, свежее) → Cached, сети нет; порядок: сервер возвращает статусы по порядку приходящих URL; Enabled=false → Unchecked=4, сетевых 0; паузы DelayMS только на сетевых проверках (не на кэш-хитах).
2. RED.
3. Реализовать.
4. GREEN, vet.
5. Commit `feat(v2): verify — Runner socials: общий бюджет/порядок/live+checked (R12)`.

## Отчёт

Полный отчёт — в файл `C:\project-evanora\.superpowers\sdd\parser-v2-network\batch-07-08-report.md`:
что реализовано; тесты и результаты; TDD-evidence (RED/GREEN); изменённые файлы; self-review; концерны.
В сообщении — краткий контракт (≤15 строк, по CONTRACT.md):
СТАТУС: done | done_with_concerns | blocked | failed; СДЕЛАНО; ФАЙЛЫ; ПРОВЕРКА; НЕ УДАЛОСЬ; РИСКИ; коммиты; путь отчёта.
Вопросы — ДО начала работы (статус blocked/needs_context).
