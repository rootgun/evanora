# Бриф: батч Task 5 + Task 6 — verify: site_checks (DDG Lite, классификация, кэш) + Runner (бюджет/skipped)

Проект: парсер лидов v2 (Go, `parser/v2/`, module evanora/parser/v2). Фаза 4 — сетевой слой.
Батч из плана `docs/superpowers/plans/2026-12-02-parser-v2-network.md`. Текст задач — твои требования дословно; значения, имена и форматы использовать как есть.

## Глобальные ограничения (bind)

- Новый код — только `parser/v2/**`. Эталоны не трогать: `parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`, `parser/v2/config.yaml`.
- Новых зависимостей НЕТ: stdlib + уже введённые (dom = golang.org/x/net/html). Запрещены colly/браузеры/Telegram.
- Тесты БЕЗ внешней сети: только `httptest.Server`; реальные DDG-запросы — Ф7. Времена — инъекция (`now func() time.Time`, `sleep func(time.Duration)`), реальных sleep в тестах нет.
- verify (§11a): ретраев НЕТ — сбой сети/пустой ответ → inconclusive; пауза verify.delay_ms между СЕТЕВЫМИ проверками; бюджет `verify.max_per_run` НОВЫХ сетевых проверок; кэш-хиты свежее `verify.cache_days` НЕ тратят бюджет; inconclusive кэшируется с тем же TTL.
- Комментарии — русский; идентификаторы — английские.
- TDD; `gofmt -l .` пусто; `go vet ./...` чисто; полный `go test -count=1 ./...` зелёный перед коммитом (из `parser/v2`).
- Go звать только полным путём: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`.
- Коммиты — в локальный main (C:\project-evanora). Push НЕ делать. Worktree НЕ создавать.
- Сабагентов не звать.

## Контекст и существующие интерфейсы (сверено, существуют)

- `internal/verify` уже есть (Ф2): `verify.Query(name string, phones []string) string`, `verify.FormatPhone(p string)`, `verify.Key(s string) string` (sha256[:32 hex]) — verify.go. Новые файлы task-а добавляются в этот же пакет.
- `internal/store` (Ф2/Ф3): `store.SiteCheck` / `(*Store).SiteCheck(key) (*SiteCheck, bool, error)` / `(*Store).PutSiteCheck(c SiteCheck) error` — store.go:97-358. Поля SiteCheck: key, query, status, url, checked_at (строки; время в БД — RFC3339 UTC «Z», см. комментарии store.go). Временная БД в тестах — по образцу store_test.go (как там открывается тестовый Store).
- `internal/sources/dom` (Ф3): `dom.Parse`, `dom.Elements(root, "a")` — все <a> поддерева.
- `internal/normalize` (Ф2/Ф3): `normalize.HostOf(rawURL string) string`, `normalize.LinkKind(host string, booking, socials, ignoreSite []string) Kind` (Kind: KindOwn/KindSocial/KindBooking/KindIgnore — проверь точные имена констант в normalize.go).
- Ruling диспетчера (тесты против httptest): сигнатуры ниже сохраняй дословно, URL `https://lite.duckduckgo.com/lite/?q=...` хардкодится в коде. Тесты направляют запросы на httptest.Server через инъекцию в http.Client: RoundTripper (custom Transport), который перед RoundTrip переписывает req.URL.Scheme/Host на тест-сервер (и оставляет Path/Query). Сети нет, сервер проверяет r.URL.Query().Get("q").

## Task 5: verify — site_checks: классификация выдачи DDG + сетевая проверка + кэш

Files: Create `parser/v2/internal/verify/sitecheck.go`, `sitecheck_test.go`

Produces (Task 6 строит Runner поверх этих примитивов):

```go
package verify
// Константы статусов.
const (StatusFound = "found"; StatusNotFound = "not_found"; StatusInconclusive = "inconclusive")
// classifySite — ЧИСТАЯ: HTML выдачи + списки доменов → статус и URL.
// found: первый URL с хостом вне booking/socials/ignore_site (URL сохраняется);
// not_found: выдача пуста ИЛИ все хосты из списков;
// inconclusive: маркеры анти-бота в HTML — "anomaly", "captcha", "challenge"
// (strings.Contains, нижний регистр; ПРЕДПОЛОЖЕНИЕ §11a — PARITY).
func classifySite(pageHTML string, booking, socials, ignoreSite []string) (status, foundURL string)
// fetchDDG — ОДИН запрос без ретраев: пауза delayMS → GET
// https://lite.duckduckgo.com/lite/?q={url.QueryEscape(query)} (UA/timeout — в
// client, его строит Task 6). 2xx → (HTML, true); сбой/не-2xx → ("", false).
// false = inconclusive любой ценой (§11a: ретраев нет, в errors не пишется).
func fetchDDG(ctx context.Context, client *http.Client, sleep func(time.Duration), delayMS int, query string) (pageHTML string, ok bool)
// fresh: запись кэша свежее cacheDays (checkedAt + cacheDays·24ч ≥ now) → кэш-хит.
// cacheDays=0 → всегда несвежий (выбор v2, PARITY).
func fresh(checkedAt, now time.Time, cacheDays int) bool
```

Шаги (TDD):
1. Тесты: classifySite — выдача с `https://shokolad-kzn.ru/contact` + `https://2gis.ru/foo` (списки: 2gis.ru в ignore) → (found, "https://shokolad-kzn.ru/contact"); выдача только из списков → not_found; пустая выдача → not_found; HTML с «captcha» → inconclusive (даже при ссылках). fetchDDG на httptest-DDG (сервер отдаёт lite-страницу с результатами; URL кодирован — сервер проверяет r.URL.Query().Get("q")) → (HTML, true); сервер 500 → ("", false); сбой соединения → ("", false); пауза delayMS записана sleep-инъекцией. fresh(): 29 дней при cacheDays=30 → true; 31 день → false; cacheDays=0 → false.
2. RED.
3. Реализовать (три чистые функции; classifySite использует dom.Elements(a)! или dom.Parse — решай по коду dom, + normalize.HostOf + normalize.LinkKind).
4. GREEN, vet.
5. Commit `feat(v2): verify — site_checks: DDG Lite, классификация выдачи, inconclusive-маркеры (§11a)`.

## Task 6: verify — Runner site_checks: бюджет, кэш, skipped, статистика

Files: Create `parser/v2/internal/verify/runner.go`, `runner_test.go`

Consumes: Task 5 (classifySite/fetchDDG/fresh), store-кэши.

Produces (потребит Ф6):

```go
type LeadRef struct { // общий вход раннера; RunSiteChecks использует Name/Phones,
    ID      int64 // RunSocials — Socials; Ф6 фильтрует и сортирует (§11a)
    Name    string
    Phones  []string
    Socials []string
}
type Runner struct {
    Store      *store.Store
    UserAgent   string
    TimeoutMS   int  // verify.timeout_ms
    DelayMS     int  // verify.delay_ms — пауза между СЕТЕВЫМИ проверками
    MaxPerRun   int  // общий бюджет НОВЫХ сетевых проверок (site+socials)
    CacheDays   int
    Enabled     bool // verify.enabled
    Booking, Socials, IgnoreSite []string
    // инъекции для тестов:
    Now   func() time.Time
    Sleep func(time.Duration)
    HTTP  *http.Client
    budget int // израсходовано новых проверок в этом прогоне
}
func NewRunner(store *store.Store, userAgent string, timeoutMS, delayMS, maxPerRun, cacheDays int, enabled bool, booking, socials, ignoreSite []string) *Runner
type SiteStats struct { Found, NotFound, Inconclusive, Skipped, Cached int }
// RunSiteChecks: для каждого лида (порядок входа): query = verify.Query(name, phones);
// key = verify.Key(query); кэш свежий → результат из кэша (Cached++, сети/бюджета нет);
// иначе если бюджет исчерпан → Skipped++ (кэш НЕ пишется, сети нет);
// иначе budget++, пауза DelayMS, сетевая проверка, PutSiteCheck (включая inconclusive).
// Enabled=false → ВСЕ лиды Skipped (сети нет, кэш не читается/не пишется).
func (r *Runner) RunSiteChecks(ctx context.Context, leads []LeadRef) (SiteStats, error)
```

NewRunner задаёт дефолты инъекций (Now = time.Now, Sleep = time.Sleep, HTTP = клиент с UA/timeout из параметров); тесты подменяют поля напрямую. Детерминизм: порядок входа; новые проверки считаются каждая (кэш-хиты бесплатны).

Шаги (TDD):
1. Тесты (временная БД, httptest-DDG через RoundTripper-инъекцию Runner.HTTP): два лида, свежий кэш у обоих → Cached=2, сетевых запросов 0, budget=0; лид без кэша при MaxPerRun=1 → сетевых 1, budget=1, второй лид Skipped=1; inconclusive записан в кэш (прочитан обратно); Enabled=false → Skipped=N, запросов 0; паузы равны DelayMS на каждую СЕТЕВУЮ проверку (не на кэш-хиты); порядок: query лида 1 проверен раньше лида 2 (фиксированные ответы сервера по порядку).
2. RED.
3. Реализовать.
4. GREEN, vet.
5. Commit `feat(v2): verify — Runner site_checks: бюджет/кэш/skipped (§11a, R1)`.

## Отчёт

Полный отчёт — в файл `C:\project-evanora\.superpowers\sdd\parser-v2-network\batch-05-06-report.md`:
что реализовано; тесты и результаты; TDD-evidence (RED/GREEN); изменённые файлы; self-review; концерны.
В сообщении — краткий контракт (≤15 строк, по CONTRACT.md):
СТАТУС: done | done_with_concerns | blocked | failed; СДЕЛАНО; ФАЙЛЫ; ПРОВЕРКА; НЕ УДАЛОСЬ; РИСКИ; коммиты; путь отчёта.
Вопросы — ДО начала работы (статус blocked/needs_context).
