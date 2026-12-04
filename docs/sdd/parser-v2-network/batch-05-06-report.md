# Отчёт: батч Task 5 + Task 6 — verify: site_checks (DDG Lite, классификация, кэш) + Runner (бюджет/skipped)

Фаза 4 (сетевой слой) парсера v2, `parser/v2/` (module evanora/parser/v2).
Дата: 2026-12-02. Коммиты в локальный main (без push, без worktree).

## Что реализовано

### Task 5 — `internal/verify`: site_checks (DDG Lite, классификация, кэш)
Файлы: `parser/v2/internal/verify/sitecheck.go`, `sitecheck_test.go` (добавлены в существующий пакет verify).

- Константы статусов: `StatusFound = "found"`, `StatusNotFound = "not_found"`, `StatusInconclusive = "inconclusive"`.
- `classifySite(pageHTML string, booking, socials, ignoreSite []string) (status, foundURL string)` — чистая функция. Маркеры анти-бота (`anomaly`, `captcha`, `challenge` — `strings.Contains` по нижнему регистру) проверяются ПЕРВЫМИ: inconclusive даже при наличии ссылок (ПРЕДПОЛОЖЕНИЕ §11a — PARITY). Затем разбор `dom.Parse` + `dom.Elements(root, "a")`: первый `<a href>` с хостом вне списков (через `normalize.HostOf` + `normalize.LinkKind == normalize.KindOwn`) → found, URL сохраняется как есть; выдача пуста или все хосты из списков → not_found.
- `fetchDDG(ctx context.Context, client *http.Client, sleep func(time.Duration), delayMS int, query string) (pageHTML string, ok bool)` — ОДИН запрос без ретраев: пауза `delayMS` через инъекцию sleep (включая первую проверку — при последовательных проверках это и есть «между проверками») → GET `https://lite.duckduckgo.com/lite/?q={url.QueryEscape(query)}` (URL захардкожен константой `ddgLiteURL`, ruling диспетчера; UA/timeout — в client, строит Runner). 2xx → (HTML, true); сетевой сбой/не-2xx/ошибка чтения → ("", false) — inconclusive любой ценой, в errors не пишется (§11a).
- `fresh(checkedAt, now time.Time, cacheDays int) bool` — `checkedAt + cacheDays·24ч ≥ now`; `cacheDays <= 0` → всегда несвежий (выбор v2, PARITY).

### Task 6 — `internal/verify`: Runner site_checks
Файлы: `parser/v2/internal/verify/runner.go`, `runner_test.go`.

- `LeadRef{ID, Name, Phones, Socials}` — общий вход раннера (RunSiteChecks — Name/Phones; RunSocials — Socials, Ф6 фильтрует и сортирует).
- `Runner` — поля дословно по брифу: Store, UserAgent, TimeoutMS, DelayMS, MaxPerRun (общий бюджет НОВЫХ сетевых проверок site+socials), CacheDays, Enabled, Booking/Socials/IgnoreSite, инъекции Now/Sleep/HTTP, приватный `budget` (остаток бюджета сохраняется между вызовами Run* — потребление Ф6/RunSocials, план §Runner: «бюджет (ОСТАТОК после RunSiteChecks)»).
- `NewRunner(store, userAgent, timeoutMS, delayMS, maxPerRun, cacheDays, enabled, booking, socials, ignoreSite) *Runner` — боевые дефолты: `Now = time.Now`, `Sleep = time.Sleep`, `HTTP = &http.Client{Timeout: TimeoutMS·ms}`. В RunSiteChecks дополнительно guard от прямой сборки структуры без NewRunner (те же дефолты).
- `SiteStats{Found, NotFound, Inconclusive, Skipped, Cached}`.
- `RunSiteChecks(ctx, leads) (SiteStats, error)` — порядок входа: `query = Query(name, phones)`, `key = Key(query)`; свежий кэш → `Cached++` (сети и бюджета нет; счётчики Found/NotFound не инкрементируются — семантика «итоги действий прогона», план: «кэш свежий → Cached++, сети/бюджета нет»); бюджет исчерпан → `Skipped++` (кэш НЕ пишется, сети нет); иначе `budget++`, сетевая проверка (одна пауза `DelayMS` на сетевую проверку — внутри fetchDDG через `r.Sleep`), `PutSiteCheck` включая inconclusive (тот же TTL), `CheckedAt = Now()`. `Enabled=false` → ВСЕ лиды Skipped (сети нет, кэш не читается и не пишется). Ошибка БД / отмена ctx → возврат ошибки. Ретраев нет (§11a).

### Сопутствующая правка
- `parser/v2/internal/verify/verify.go` — только шапка пакета: снят устаревший «Пакет чистый: сети здесь нет» (Ф4 добавил сеть в пакет); код не менялся.

## Тесты

### sitecheck_test.go (Task 5)
- `TestClassifySiteFound` — выдача с `https://shokolad-kzn.ru/contact` + `https://2gis.ru/foo` (2gis.ru в ignore) → (found, `https://shokolad-kzn.ru/contact`); агрегатор первым — пропускается.
- `TestClassifySiteNotFound` — только из списков; страница без ссылок; пустая строка; все хосты в booking/socials/ignore → not_found.
- `TestClassifySiteInconclusive` — «Anomaly detected», «Please solve the CAPTCHA», «browser CHALLENGE required» (регистр) → inconclusive даже при ссылках.
- `TestFetchDDGSuccess` — запрос уходит на httptest.Server через RoundTripper-инъекцию (ruling диспетчера): сервер проверяет `r.URL.Path == "/lite/"` и `r.URL.Query().Get("q") == "Шоколад +7 843 291-10-16"` (исходная строка — кодирование проверено); одна пауза 150ms через sleep-инъекцию.
- `TestFetchDDGServerError` — 500 → ("", false), пауза перед запросом записана.
- `TestFetchDDGConnectionFailure` — закрытый сервер (real refusal) → ("", false), без ретраев.
- `TestFresh` — 29 дней при cacheDays=30 → true; 31 день → false; ровно 30 → true (граница ≥); cacheDays=0 → false.
- Внешней сети нет: только httptest + `rewriteTransport` (переписывает Scheme/Host на тест-сервер, Path/Query сохраняет). Реальных sleep нет — инъекции.

### runner_test.go (Task 6)
- `TestRunSiteChecksAllCached` — два лида со свежим кэшем → Cached=2, запросов 0, budget=0, пауз 0 (кэш-хиты бесплатны).
- `TestRunSiteChecksBudget` — MaxPerRun=1, без кэша: сетевой запрос 1 (query лида 1 — порядок входа), budget=1, пауза [250ms]=DelayMS, кэш лида 1 записан (status found, URL, CheckedAt = фиксированное Now), кэш лида 2 отсутствует, второй лид Skipped.
- `TestRunSiteChecksInconclusiveCached` — сервер 500 → Inconclusive=1; запись прочитана обратно (inconclusive, URL="", CheckedAt=Now); повторный прогон → Cached=1, новых запросов нет (тот же TTL).
- `TestRunSiteChecksDisabled` — Enabled=false → Skipped=2, запросов 0, budget=0, кэш не читается (лид 1 со свежим кэшем тоже skipped) и не пишется (лид 2 отсутствует).
- `TestRunSiteChecksOrderAndPauses` — MaxPerRun=2, фиксированные ответы по порядку (1-й запрос → found, 2-й → not_found): порядок q = [query1, query2], Found=1, NotFound=1, budget=2, паузы [300ms 300ms].
- Временная БД по образцу store_test.go (`store.Open(t.TempDir()+"/test.db")`), Runner через NewRunner + подмена полей напрямую (Now/Sleep/HTTP).

## TDD-evidence

Task 5:
- RED (команда `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe" test -count=1 ./internal/verify/` из `parser/v2`):
  `internal\verify\sitecheck_test.go:35:22: undefined: classifySite` (+ StatusFound/StatusNotFound/…) — `[build failed]`.
- GREEN (после sitecheck.go + rewriteTransport): `ok evanora/parser/v2/internal/verify 1.167s`. Затем `go vet ./internal/verify/` чисто; `gofmt -l internal/verify/` — пусто (один прогон поймал выравнивание const-блока — исправлено).
- Коммит `dca19ba` `feat(v2): verify — site_checks: DDG Lite, классификация выдачи, inconclusive-маркеры (§11a)`.

Task 6:
- RED (после runner_test.go): `undefined: Runner / NewRunner / LeadRef` — `[build failed]` (две правки самого теста по ходу: `store.SiteCheck` квалификация; самоссылающийся кложур в ddgStub → `var stub *ddgStub; stub = …`).
- GREEN (после runner.go): `ok evanora/parser/v2/internal/verify 0.580s`.
- Коммит `bf1d6b6` `feat(v2): verify — Runner site_checks: бюджет/кэш/skipped (§11a, R1)`.

## Проверка перед коммитами (из parser/v2, Go 1.27.4 по полному пути)

- `go test -count=1 ./...` — все пакеты ok (cli, config, dedup, export, fetch, match, normalize, score, solvency, cardjson, dom, twogis, yandex, store, threshold, verify).
- `go vet ./...` — чисто.
- `gofmt -l .` — пусто.

## Изменённые файлы

- `parser/v2/internal/verify/sitecheck.go` (новый, 107 строк)
- `parser/v2/internal/verify/sitecheck_test.go` (новый, 230 строк)
- `parser/v2/internal/verify/runner.go` (новый, 148 строк)
- `parser/v2/internal/verify/runner_test.go` (новый, 317 строк)
- `parser/v2/internal/verify/verify.go` (только шапка пакета, 2 строки)

Запрещённые пути не тронуты: parser/data/, parser/scraper, parser/config.yaml, parser/postproc/, parser/v2/config.yaml. Новых зависимостей нет (stdlib + x/net/html уже введён).

## Self-review

- Сигнатуры — дословно по брифу (classifySite/fetchDDG/fresh/LeadRef/Runner/NewRunner/SiteStats/RunSiteChecks сверены построчно).
- Ruling диспетчера соблюдён: URL DDG захардкожен в коде; тесты направляют запросы на httptest.Server через `rewriteTransport` (RoundTripper переписывает Scheme/Host, сохраняя Path/Query); сервер проверяет `q`; внешней сети нет.
- Бюджет — общий на Runner (site+socials, поле persist-ится между Run-вызовами) — потребность Ф6 (план: «бюджет (ОСТАТОК после RunSiteChecks)»).
- Пауза DelayMS выполняется ровно одна на СЕТЕВУЮ проверку — внутри fetchDDG (по брифу Task 5 «пауза delayMS → GET»; повторная пауза в Runner далa бы две паузы на проверку и сломала бы тест «паузы равны DelayMS на каждую СЕТЕВУЮ проверку»). Зафиксировано комментарием в runner.go и тестом.
- Кэш-хиты: инкремент только Cached (не Found) — по плану («кэш свежий → Cached++, сети/бюджета нет»); зафиксировано тестом `st.Found+…+Skipped == 0` при Cached=2.
- inconclusive кэшируется с тем же TTL — тестом.
- EOL-мусор рабочих копий (config.go, config_test.go, fetch.go, robots.go, robots_test.go — CRLF от предыдущих сессий, из-за чего `gofmt -l .` был непуст): выровнены gofmt-ом; содержимое идентично HEAD (git diff пуст, блобы не менялись, ничего лишнего не закоммичено).

## Концерны / риски

1. `fetchDDG` вызывает `sleep(...)` безусловно (даже при delayMS=0 — sleep(0)); в проде это time.Sleep(0) — no-op. Если Ф6 захочет «нулевой delay без вызова sleep» — семантику легко уточнить, сейчас выбран простой вариант «пауза всегда перед сетевым запросом».
2. `Runner.RunSocials` (Task 7+ в других батчах) должен переиспользовать `r.budget` — поле приватное, доступ у него в пакете есть; пока реализации нет, контракт «остаток бюджета после site-фазы» ничем, кроме тестов site-фазы, не закреплён.
3. Маркеры inconclusive — подстроки в нижнем регистре по ВСЕМУ HTML (PARITY-предположение §11a); легитимный результат, содержащий «challenge» в URL/тексте, даст inconclusive — принято как PARITY.
4. Сопутствующий третий коммит `755c1e2` (docs, шапка verify.go) — вне двух брифовых коммитов; добавлен по итогам self-review (устаревший «сетей нет» противоречил содержимому пакета). Кода не менял.

## Коммиты (локальный main, push не делался)

- `dca19ba` feat(v2): verify — site_checks: DDG Lite, классификация выдачи, inconclusive-маркеры (§11a)
- `bf1d6b6` feat(v2): verify — Runner site_checks: бюджет/кэш/skipped (§11a, R1)
- `755c1e2` docs(v2): verify — шапка пакета: сеть/Runner Ф4 перечислены, снят устаревший «сетей нет»

---

## Fix-отчёт (ревью Important): NewRunner строит клиент с UserAgent

Дата: 2026-12-02. Коммит `69bfcb7` `fix(v2): verify — NewRunner строит клиент с UserAgent (§11a анти-бот)`.

### Что изменилось

Находка: `Runner.UserAgent` был мёртвым полем — дефолтный клиент NewRunner (`&http.Client{Timeout: ...}`) не выставлял UA, и реальные запросы к DDG уходили с Go-дефолтом `Go-http-client/1.1`, подрывая анти-бот §11a. Тесты не ловили: newTestRunner подменял r.HTTP целиком.

- `runner.go`: добавлен `uaTransport{ua, base}` — RoundTripper-обёртка, выставляющая `User-Agent` (клонирует req, делегирует в base, nil → http.DefaultTransport); хелпер `newHTTPClient(userAgent, timeoutMS)` — клиент с TimeoutMS и UA-транспортом; NewRunner и nil-guard в RunSiteChecks теперь строят клиент через него. Комментарий NewRunner теперь соответствует коду. fetchDDG остался тонким (без знания о UA — заголовок в клиенте, Task 5/6 контракт).
- `sitecheck_test.go`: `rewriteTransport` получил поле `base` (nil → http.DefaultTransport) — редирект можно наслоить ПОД обёртку дефолтного клиента; существующие литералы `rewriteTransport{target: ...}` не изменились.
- `runner_test.go`: новый тест `TestNewRunnerDefaultClientUserAgent`.

### Покрывающий тест

`TestNewRunnerDefaultClientUserAgent` — Runner строится через NewRunner (store во временной БД, userAgent "TestUA/1.0"), HTTP остаётся ДЕФОЛТНЫМ от конструктора, подменяются только Now/Sleep; редирект — `r.HTTP.Transport = rewriteTransport{target: тест-сервер, base: r.HTTP.Transport}` (слой ПОД UA-обёрткой, чтобы заголовок выставлялся клиентом, как в указании ревью). Сервер видел UA.

### TDD-evidence

- RED: `go test -count=1 -run TestNewRunnerDefaultClientUserAgent ./internal/verify/` → `runner_test.go:114: User-Agent на сервере = [Go-http-client/1.1], ожидалось [TestUA/1.0]` — FAIL (точно находимка ревью).
- GREEN: после uaTransport/newHTTPClient → `ok evanora/parser/v2/internal/verify 0.823s`.

### Полный гейт перед коммитом (из parser/v2)

- `go test -count=1 ./...` — все пакеты ok (16 пакетов с тестами).
- `go vet ./...` — чисто.
- `gofmt -l .` — пусто.

### Файлы

- `parser/v2/internal/verify/runner.go` (+36/−3: uaTransport, newHTTPClient, NewRunner+guard, комментарий)
- `parser/v2/internal/verify/runner_test.go` (+36: TestNewRunnerDefaultClientUserAgent)
- `parser/v2/internal/verify/sitecheck_test.go` (+15/−3: rewriteTransport.base)

Отложенные миноры (к/л/м/н/о/п/р) не тронуты — только находимка UserAgent и её покрывающий тест.
