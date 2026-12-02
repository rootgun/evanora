# Parser v2 — сетевой слой (Ф4) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Фаза 4 — HTTP-слой v2: fetch-клиент источников (rate-паузы, ретраи с бэкоффом, анти-бот через ErrBlocked, robots.txt по R3) и сеть verify по §11a (site_checks через DuckDuckGo Lite + живость socials с общим бюджетом verify.max_per_run и кэшем с TTL).

**Architecture:** Новый пакет `internal/fetch` — единственный владелец сетевой политики источников (UA, timeout, delay±jitter, retries+backoff, robots-кэш на время жизни клиента; парсер вызывает `handle(body)` — ErrBlocked от парсера = ретраебельная ошибка). Пакет `internal/verify` получает два сетевых файла: site_checks (DDG Lite, без ретраев: сбой → inconclusive) и socials (HEAD/405→GET, без ретраев) поверх ОДНОГО раннера с общим бюджетом новых проверок за прогон; кэши — существующие store-функции, свежесть по checked_at + cache_days. Вся классификация ответов — чистые функции, сетевые обёртки тонкие. Тесты — только `httptest.Server` (127.0.0.1), внешней сети нет.

**Tech Stack:** Go 1.27.4 (`& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` — полный путь), stdlib net/http + существующие x/net/html (dom), modernc.org/sqlite, gopkg.in/yaml.v3. Новых зависимостей НЕТ.

**Spec:** `docs/V2-SPEC.md` (§2 config→поведение, §3 пайплайн/ошибки, §11a verify детально, R3 robots), `docs/RECON.md` (§1 форматы ошибок и site_checks, §4 анти-бот), `docs/DECISIONS.md` (R1/R3/R9/R12), `docs/PARITY.md` (реестр отклонений — Ф4 дополнит), леджер Ф3 (передачи: сигнал «0 организаций» — Ф6). Читать перед задачей.

BASE для Task 1: `74a1f38`.

## Global Constraints

- Новый код — только `parser/v2/**` (плюс правка `docs/PARITY.md` в финальной задаче). Эталоны не трогать: `parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`.
- Новых зависимостей НЕТ: stdlib + уже введённые (modernc.org/sqlite, gopkg.in/yaml.v3, golang.org/x/net/html). Запрещены: colly (в т.ч. его robotstxt — минимальный парсер пишем сами), chromedp/playwright, Telegram SDK.
- Тесты БЕЗ внешней сети: только `httptest.Server`; DNS/NXDOMAIN — через чистые функции классификации с `*net.DNSError`. Времена (паузы, TTL) — инъекция (`sleep func(d time.Duration)`, `now func() time.Time`), в тестах — нулевые/фиксированные; реальных sleep в тестах нет.
- Анти-бот (V2-SPEC §3): `sources.ErrBlocked` от парсера = ошибка источника → ретраи по rate; после retries — запись в errors (формат RECON §1 `fetch <url> after retries: <причина>`) — это Ф6; Ф4 возвращает ошибку в этом формате.
- robots.txt (R3): уважать при `rate.robots=true` (default true); кэш правил на время жизни клиента; сообщение об отказе — дословно строка v1 «URL blocked by robots.txt»; ошибка загрузки robots.txt → разрешено всё (выбор v2).
- verify (§11a): ретраев НЕТ — сбой сети/пустой ответ → inconclusive (site) / unchecked (socials); пауза verify.delay_ms между проверками; общий бюджет `verify.max_per_run` НОВЫХ сетевых проверок (site_checks приоритет, socials — по остатку); кэш-хиты свежее `verify.cache_days` НЕ тратят бюджет; inconclusive кэшируется с тем же TTL.
- Классификация socials (R12, подтверждено человеком): alive = 2xx/3xx; dead = ТОЛЬКО 404/410 и NXDOMAIN; unchecked = всё прочее (403/429/timeout, 400/401, 5xx, DNS-сбои кроме NXDOMAIN) + лимит + verify.enabled=false.
- Комментарии — русский; идентификаторы — английские.
- Каждый таск: TDD (тест → RED → реализация → GREEN), `gofmt -l .` пусто (именно `-l`), `go vet ./...` чисто, полный `go test -count=1 ./...` зелёный перед коммитом (именно -count=1 — урок кэша), commit в локальный main (push — по решению человека).
- Go звать только по полному пути (см. Tech Stack).
- Живые прогоны на источниках — НЕ Ф4 (Ф6+/Ф7).

## Review Focus

1. **Анти-бот страница на всех ретраях** → после retries клиент возвращает ошибку формата v1 `fetch <url> after retries: …`, а не бесконечный цикл; 4xx (кроме анти-бота) НЕ ретраится. Тест — Task 2.
2. **robots.txt Disallow** не роняет прогон сетевой ошибкой: ошибкой `URL blocked by robots.txt` (строка v1), robots 404/битый → allow-all. Тест — Task 3.
3. **Свежий кэш site_checks не ходит в сеть и не тратит бюджет**; inconclusive кэшируется с тем же TTL. Тесты — Tasks 5, 6.
4. **NXDOMAIN → dead; таймаут/403/429 → unchecked (НЕ dead)**. Тест — Task 7 (чистая функция классификации с `net.DNSError{IsNotFound:true}`).
5. **Бюджет общий**: site_checks ест первым; исчерпание → socials-ссылки не проверяются (unchecked), свежие кэш-хиты бесплатны. Тест — Task 8.

---

### Task 1: fetch — базовый клиент (UA, timeout, пауза delay±jitter, статус-ошибки)

**Files:**
- Create: `parser/v2/internal/fetch/fetch.go`, `fetch_test.go`

**Interfaces:**
- Produces:
```go
package fetch
type Options struct {
    UserAgent string
    TimeoutMS int // rate.timeout_ms
    DelayMS   int // пауза перед каждым сетевым запросом
    JitterMS  int // случайная добавка 0..JitterMS к паузе
    Retries   int // доп. попытки ПОСЛЕ первой (использует Task 2)
    Robots    bool
}
type Client struct { /* … */ }
func New(opts Options) *Client
// Get выполняет ОДИН запрос: пауза DelayMS+rand(0..JitterMS) → GET с UA и Timeout.
// 2xx → (body, nil). Не-2xx → ошибка формата v1: fmt.Errorf("http %d for %s", code, url).
// Сетевая ошибка/таймаут → обёрнута: fmt.Errorf("get %s: %w", url, err).
// Инъекция для тестов: NewWithNowSleep(opts, sleep func(time.Duration)) *Client
// (New задаёт sleep = time.Sleep).
```
Пауза перед КАЖДЫМ сетевым запросом, включая первый (выбор v2; при последовательных джобах Ф6 это и есть «между запросами»). Кэш robots и Fetch-ретраи — Tasks 2/3; Get в Task 1 уже проверяет robots, если Robots=true и правила загружены (кэш появится в Task 3 — в Task 1 Robots=false в тестах).

- [ ] **Step 1:** Тесты на httptest.Server: сервер отдаёт «тело» на `/ok` → Get возвращает тело; сервер 503 на `/err` → ошибка содержит `http 503 for` и URL; сервер закрыт → ошибка содержит `get ` и URL; UA в запросе == Options.UserAgent (сервер проверяет r.Header.Get("User-Agent")); пауза: sleep-инъекция записывает длительности, DelayMS=1100, JitterMS=0 → ровно одна пауза 1100мс перед запросом; JitterMS=400 → пауза в [1100, 1500).
- [ ] **Step 2:** Падает → **Step 3:** реализовать (http.Client{Timeout}, Transport по умолчанию; rand.Intn для jitter — math/rand) → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): fetch — базовый HTTP-клиент (UA/timeout/пауза/статус-ошибки)`.

### Task 2: fetch — Fetch с ретраями, анти-ботом и бэкоффом

**Files:**
- Modify: `parser/v2/internal/fetch/fetch.go`, `fetch_test.go`

**Interfaces:**
- Consumes: `sources.ErrBlocked` (Ф3), Get из Task 1.
- Produces:
```go
// Fetch: до Retries+1 попыток. Каждая попытка = Get + handle(body) при 2xx.
// Ретраебельно: сетевая ошибка/таймаут Get, HTTP 5xx, sources.ErrBlocked от handle.
// НЕ ретраебельно: прочие 4xx (Get вернул «http NNN …») и любые ошибки handle,
// кроме ErrBlocked. Перед повторной попыткой N (N=2..Retries+1) — бэкофф-пауза
// TimeoutMS*(N-1) (выбор v2; эталон ≈65 с между ретраями — PARITY). После
// исчерпания — ошибка формата RECON §1:
//   fmt.Errorf("fetch %s after retries: %v", url, последняяПричина)
// где последняяПричина — «http %d for %s» или сетевая ошибка.
func (c *Client) Fetch(ctx context.Context, rawURL string, handle func(body string) error) error
```
ctx: отмена контекста прерывает ожидание пауз и запросы (Get должен принимать ctx — расширить сигнатуру Get до `Get(ctx, rawURL)`).

- [ ] **Step 1:** Тесты (sleep-инъекция): сервер 502×3 → 200 на 4-й, Retries=3 → Fetch успешен; пауз всего 7: rate-пауза перед каждой из 4 попыток + бэкофф-паузы перед попытками 2,3,4 (TimeoutMS×1, ×2, ×3). Сервер всегда 502, Retries=2 → ошибка `fetch <url> after retries: http 502 for <url>` (дословно). handle возвращает sources.ErrBlocked дважды, потом nil → ретраи сработали. handle возвращает другую ошибку → немедленный возврат её, БЕЗ ретраев. Сервер 404 → немедленная ошибка `http 404 for <url>`, ноль ретраев. Retries=0 → ровно одна попытка. ctx отменён до вызова → ошибка без сетевой активности.
- [ ] **Step 2:** Падает → **Step 3:** реализовать → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): fetch — ретраи/бэкофф/анти-бот, формат ошибки v1 (RECON §1)`.

### Task 3: fetch — robots.txt (R3)

**Files:**
- Create: `parser/v2/internal/fetch/robots.go`, `robots_test.go`

**Interfaces:**
- Consumes: Get из Task 1 (robots.txt грузится одним запросом — пауза/timeout клиента; НЕ через Fetch-ретраи).
- Produces:
```go
// parseRobots(txt, userAgent string) *robotRules — минимальный парсер v2 (PARITY):
// группы по User-agent (точное совпадение + группа "*"); в группе Disallow/Allow
// (префиксы путей); правило = самый длинный совпадающий префикс, при равенстве — Allow;
// пустой Disallow ("Disallow:") = полное разрешение.
func parseRobots(txt string, userAgent string) *robotRules
func (r *robotRules) allowed(path string) bool
// Клиент: Robots=true → перед каждым GET правила хоста проверяются; правила
// кэшируются на клиенте (загрузка /robots.txt одного хоста — один раз).
// Disallow → ошибка errors.New("URL blocked by robots.txt") // строка v1 дословно
// Ошибка загрузки/парсинга/404 robots.txt → allow-all (выбор v2, PARITY).
var ErrRobots = errors.New("URL blocked by robots.txt")
```
Загрузка robots идёт с тем же UA и timeout; сбой сети при загрузке robots → allow-all (не ретраится, не падает прогоном).

- [ ] **Step 1:** Тесты: parseRobots на тексте с группой «MyBot» (Disallow: /private), «*» (Disallow: /search) и Allow: /search/public в «*»: allowed("/private")==false для MyBot (своя группа), allowed("/other")==true; «*»-группа для неименованного UA: "/search" запрещён, "/search/public" разрешён (Allow длиннее); «Disallow:» пустой → всё разрешено; битый текст → allow-all. Сетевые: httptest-сервер с /robots.txt (Disallow: /blocked) + /blocked → New(Options{Robots:true}) Get("/blocked") → ErrRobots (errors.Is); Get разрешённого пути → ок; правила кэшируются (счётчик запросов /robots.txt == 1 при двух GET); сервер без /robots.txt (404) → allow-all; /robots.txt отдаёт мусор → allow-all; Robots=false → /robots.txt не запрашивается вовсе.
- [ ] **Step 2:** Падает → **Step 3:** реализовать (кэш map по host: scheme://host; путь для правил = u.Path) → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): fetch — robots.txt (R3): минимальный парсер, кэш, ErrRobots строкой v1`.

### Task 4: config — TrimSpace путевых полей до resolvePath (остаток Ф3)

**Files:**
- Modify: `parser/v2/internal/config/config.go`, `config_test.go`

**Interfaces:**
- Produces: поведение Load: raw-значения `score_path`, `storage.db`, `storage.export_dir` обрезаются `strings.TrimSpace` ДО resolvePath; пустое после трима → существующая ошибка «пустое поле». Существующие тесты не ломаются.

- [ ] **Step 1:** Тест: `score_path: "   "` → ошибка валидации `config: score_path:`; `storage.db: "   "` → ошибка; реальный config.yaml — без ошибок (существующий тест зелёный).
- [ ] **Step 2:** Падает → **Step 3:** реализовать (трим на raw-значениях до resolvePath; тримнутое значение и попадает в resolvePath) → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `fix(v2): config — пробельные путевые поля режутся до resolvePath (остаток ревью Ф3)`.

### Task 5: verify — site_checks: классификация выдачи DDG + сетевая проверка + кэш

**Files:**
- Create: `parser/v2/internal/verify/sitecheck.go`, `sitecheck_test.go`

**Interfaces:**
- Consumes: `verify.Query/Key` (существуют), `store.SiteCheck/PutSiteCheck` (существуют), `dom` (Ф3), `normalize.HostOf/LinkKind`.
- Produces (Task 6 строит Runner поверх этих примитивов):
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

- [ ] **Step 1:** Тесты: classifySite — выдача с `https://shokolad-kzn.ru/contact` + `https://2gis.ru/foo` (списки: 2gis.ru в ignore) → (found, "https://shokolad-kzn.ru/contact"); выдача только из списков → not_found; пустая выдача → not_found; HTML с «captcha» → inconclusive (даже при ссылках). fetchDDG на httptest-DDG (сервер отдаёт lite-страницу с результатами; URL кодирован — сервер проверяет r.URL.Query().Get("q")) → (HTML, true); сервер 500 → ("", false); сбой соединения → ("", false); пауза delayMS записана sleep-инъекцией. fresh(): 29 дней при cacheDays=30 → true; 31 день → false; cacheDays=0 → false.
- [ ] **Step 2:** Падает → **Step 3:** реализовать (три чистые функции; classifySite использует dom.Elements(a) + normalize.HostOf + normalize.LinkKind) → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): verify — site_checks: DDG Lite, классификация выдачи, inconclusive-маркеры (§11a)`.

### Task 6: verify — Runner site_checks: бюджет, кэш, skipped, статистика

**Files:**
- Create: `parser/v2/internal/verify/runner.go`, `runner_test.go`

**Interfaces:**
- Consumes: Task 5 (CheckSite/fresh/classifySite), store-кэши.
- Produces (потребит Ф6):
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
Детерминизм: порядок входа; новые проверки считаются каждая (кэш-хиты бесплатны).

- [ ] **Step 1:** Тесты (временная БД, httptest-DDG): два лида, свежий кэш у обоих → Cached=2, сетевых запросов 0, budget=0; лид без кэша при MaxPerRun=1 → сетевых 1, budget=1, второй лид Skipped=1; inconclusive записан в кэш (прочитан обратно); Enabled=false → Skipped=N, запросов 0; паузы равны DelayMS на каждую СЕТЕВУЮ проверку (не на кэш-хиты); порядок: query лида 1 проверен раньше лида 2 (фиксированные ответы сервера по порядку).
- [ ] **Step 2:** Падает → **Step 3:** реализовать → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): verify — Runner site_checks: бюджет/кэш/skipped (§11a, R1)`.

### Task 7: verify — socials: классификация ответов + HEAD/405→GET + кэш

**Files:**
- Create: `parser/v2/internal/verify/socials.go`, `socials_test.go`

**Interfaces:**
- Consumes: store.SocialCheck/PutSocialCheck, `verify.Key`.
- Produces:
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

- [ ] **Step 1:** Тесты: classifySocial: (200,nil)→alive; (301,nil)→alive; (404,nil)→dead; (410,nil)→dead; (403,nil)→unchecked; (429,nil)→unchecked; (0, &net.DNSError{IsNotFound:true})→dead; (0, &net.DNSError{})→unchecked; (0, context.DeadlineExceeded)→unchecked. checkLink на httptest: 200 HEAD → alive; 405 на HEAD → GET следует → ответ GET решает (200 → alive, 404 → dead); 301 без follow → alive; таймаут (сервер спит больше TimeoutMS) → unchecked (sleep-инъекция не нужна — реальный таймаут с малым TimeoutMS).
- [ ] **Step 2:** Падает → **Step 3:** реализовать → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): verify — socials: HEAD/405→GET, alive/dead/unchecked строго R12`.

### Task 8: verify — Runner socials: бюджет по остатку, порядок, live/checked

**Files:**
- Modify: `parser/v2/internal/verify/runner.go`, `runner_test.go`

**Interfaces:**
- Consumes: Task 7 (checkLink, classifySocial), Task 6 (Runner, бюджет, LeadRef).
- Produces (потребит Ф6 — считает leads.socials_live/socials_checked):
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

- [ ] **Step 1:** Тесты (временная БД, httptest-socials-сервер, один Runner с site-фазой ранее или без неё): 2 лида × 2 ссылки, сервер: первые две ссылки alive, третья dead → по-лидовые результаты Live/Checked [2,2]/[1,2] (checked = alive+dead, R12), агрегаты Alive=3, Dead=1; бюджет: RunSiteChecks уже израсходовал MaxPerRun → все 4 ссылки Unchecked, сетевых 0, кэш не писан; исчерпание на месте: MaxPerRun=3, site-фаза не запускалась → 3 ссылки проверены, 4-я Unchecked без записи кэша; кэш-хит: PutSocialCheck(alive, свежее) → Cached, сети нет; порядок: сервер возвращает статусы по порядку приходящих URL; Enabled=false → Unchecked=4, сетевых 0; паузы DelayMS только на сетевых проверках (не на кэш-хитах).
- [ ] **Step 2:** Падает → **Step 3:** реализовать → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): verify — Runner socials: общий бюджет/порядок/live+checked (R12)`.

### Task 9: финальный проход + PARITY-записи Ф4

**Files:**
- Modify: `docs/PARITY.md` (новый подраздел «8. Сеть (Ф4)»)

**Interfaces:** без новых. Обязательные PARITY-записи Ф4 (формат пунктов как у существующих — суть → причина → зафиксировано → закрывается Ф7):
1. Бэкофф ретраев `timeout_ms × (N−1)` — интервалы v1 не дизассемблированы (≈65 с между ретраями в errors).
2. Пауза delay±jitter перед КАЖДЫМ сетевым запросом, включая первый.
3. 4xx не ретраится (какие коды ретраились в v1 — неизвестно; 502 — ФАКТ из errors).
4. robots.txt: минимальный парсер v2 вместо colly-robotstxt (точная семантика v1 неизвестна); ошибка загрузки/битый robots → allow-all; сообщение «URL blocked by robots.txt» — строка v1 дословно.
5. DDG inconclusive-маркеры anomaly/captcha/challenge — ПРЕДПОЛОЖЕНИЕ §11a (точные маркеры v1 не восстановлены).
6. socials: авто-редиректы отключены (3xx = alive по первому ответу); HEAD с fallback GET при 405 — выбор v2 по §11a.
7. TTL кэша: cache_days=0 → кэш всегда несвежий (в v1 параметры кэша не дизассемблированы).

- [ ] **Step 1:** PARITY-дополнение записано; grep: `бэкофф`, `robotstxt`… минимум — `URL blocked by robots.txt`, `бэкофф`, `anomaly` присутствуют.
- [ ] **Step 2:** `go build ./...`, `go vet ./...`, `go test -count=1 ./...` зелёные; `gofmt -l .` пусто; `git grep "net/http" -- internal/cli internal/export` — пусто (сеть не протекла в чужие пакеты); эталоны не тронуты (`git diff --stat 74a1f38..HEAD -- parser/data parser/scraper parser/config.yaml parser/postproc` пусто).
- [ ] **Step 3:** Commit `chore(v2): Ф4 сеть собрана; PARITY — раздел 8` (если остались незакоммиченные правки).

**Границы Ф4 (что НЕ входит):** пайплайн run/CLI/status и сигнал «0 организаций» (Ф6); запись в errors/jobs при фейче — вызов сделает Ф6 (Ф4 только возвращает ошибку формата v1); экспорты (Ф5); live-проверка против реальных Яндекс/2ГИС/DDG (Ф7); M8 Status null-мапы (Ф6); выбор источника orgs.site_url (Ф6).

**Батчинг (для диспетчера SDD, политика моделей v4):** 1+2 (fetch базовый+ретраи), 3+4 (robots+config-мелочь), 5+6 (site_checks), 7+8 (socials) — имплементация glm-5.3-flash#high; Task 9 — deepseek-v4.1-flash#low; ревью каждого батча — hy4#high; дифф-пакеты через `git diff --output=<file>`; прогоны только `-count=1`.
