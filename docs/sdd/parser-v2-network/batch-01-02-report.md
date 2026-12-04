# Отчёт: батч Task 1 + Task 2 — fetch (базовый клиент + Fetch с ретраями)

Фаза 4 (сетевой слой) парсера v2. Бриф: `batch-01-02-brief.md`. План: `docs/superpowers/plans/2026-12-02-parser-v2-network.md`. Выполнено сабагентом лично, без субдиспетчеризации.

## Что реализовано

Новый пакет `parser/v2/internal/fetch` (module `evanora/parser/v2`), только stdlib + уже введённые зависимости (новых нет).

### Task 1 — базовый клиент (коммит 8ba6be6)

- `Options{UserAgent, TimeoutMS, DelayMS, JitterMS, Retries, Robots}` — имена и семантика по брифу дословно. `Robots` — только поле-место под Task 3, поведение не реализовано (в тестах Robots=false).
- `New(opts)` — задаёт `sleep = time.Sleep`; `NewWithNowSleep(opts, sleep)` — инъекция пауз для тестов (имя из брифа дословно).
- `Client`: `http.Client{Timeout: TimeoutMS}` , transport по умолчанию.
- `Get(rawURL)`: пауза `DelayMS + rand.Intn(JitterMS)` перед КАЖДЫМ сетевым запросом (включая первый; `rand.Intn(JitterMS)` — чтобы граница была `[DelayMS, DelayMS+JitterMS)`, как требует тест; при `JitterMS<=0` — 0), затем GET с `User-Agent`. 2xx → `(body, nil)`; не-2xx → `fmt.Errorf("http %d for %s", code, url)`; сетевая ошибка/таймаут → `fmt.Errorf("get %s: %w", url, err)`.

### Task 2 — Fetch с ретраями/анти-ботом/бэкоффом (коммит 9e6c5e5)

- Сигнатура `Get` расширена до `Get(ctx, rawURL)` (по брифу — в Task 2): `http.NewRequestWithContext`, запрос отменяется по ctx.
- `Fetch(ctx, rawURL, handle)`: до `Retries+1` попыток, каждая = Get + `handle(body)` при 2xx.
  - Ретраебельно: сетевая ошибка/таймаут Get, HTTP 5xx, `sources.ErrBlocked` от handle (`errors.Is`).
  - НЕ ретраебельно: прочие 4xx (возвращается немедленно, дословно `http NNN for <url>`) и любые ошибки handle, кроме ErrBlocked (возвращаются как есть, `errors.Is` работает).
  - Бэкофф перед повторной попыткой N: `TimeoutMS*(N-1)` через ту же инъекцию sleep.
  - После исчерпания: `fmt.Errorf("fetch %s after retries: %v", url, последняяПричина)` (RECON §1).
- Отмена ctx: проверяется до каждой попытки, прерывает паузы (pause: `select` на `ctx.Done()`; в проде `time.Sleep` в горутине + select — ожидание реально прерывается) и запросы; ошибки ctx — не ретраебельны (`fetch <url>: context canceled`, errors.Is на context.Canceled работает).
- Классификация 5xx/4xx — через внутренний тип `statusError` с сообщением формата v1 `http %d for %s` (внешний формат ошибки не изменился; потребителю без разницы).

## TDD-evidence

### Task 1

- RED: тесты написаны первыми, пакет не существует.
  Команда: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe" test -count=1 ./internal/fetch/` (из `parser/v2`)
  Вывод: `undefined: NewWithNowSleep / Options … FAIL evanora/parser/v2/internal/fetch [build failed]`
- GREEN: после реализации той же команды — `ok evanora/parser/v2/internal/fetch 0.695s`.
- Полный гейт перед коммитом: `go test -count=1 ./...` — все ok (18 пакетов); `go vet ./...` — чисто; `gofmt -l .` — пусто. Коммит `8ba6be6`.

### Task 2

- RED: расширенные тесты (`Get(ctx, …)` во всех Get-тестах + 8 новых Fetch-тестов).
  Команда та же; вывод: `too many arguments in call to c.Get … c.Fetch undefined … FAIL [build failed]`
- GREEN: после реализации — `ok evanora/parser/v2/internal/fetch 1.058s`.
- gofmt после первого GREEN поймал выравнивание/пробелы в fetch_test.go — `gofmt -w`, после этого `gofmt -l .` пусто.
- Полный гейт перед коммитом: `go test -count=1 ./...` — все ok; `go vet ./...` — чисто; `gofmt -l .` — пусто. Коммит `9e6c5e5`.

## Тесты (итог, все httptest.Server, без внешней сети и реальных sleep)

Get: тело 2xx; `http 503 for <url>` дословно; сетевая ошибка `get <url>…`; UA в запросе; пауза ровно 1100мс при JitterMS=0; пауза в [1100,1500) при JitterMS=400 (10 итераций).
Fetch: 502×3→200 на 4-й (Retries=3): успех, 4 запроса, handle×1, ровно 7 пауз с точной последовательностью `[10ms,1000,10,2000,10,3000,10]`; всегда 502, Retries=2 → `fetch <url> after retries: http 502 for <url>` дословно, 5 пауз; ErrBlocked дважды → nil на 3-й (3 запроса); иная ошибка handle → немедленный возврат, 1 запрос; 404 → немедленно `http 404 for <url>`, 1 запрос, 1 пауза; Retries=0 → 1 попытка, без бэкоффа; ctx отменён до вызова → ошибка (errors.Is context.Canceled), 0 запросов, 0 пауз.

## Файлы

- `parser/v2/internal/fetch/fetch.go` (новый, 181 строка)
- `parser/v2/internal/fetch/fetch_test.go` (новый, 347 строк)

Коммиты в локальный main (корень репо): `8ba6be6` feat(v2): fetch — базовый HTTP-клиент (UA/timeout/пауза/статус-ошибки); `9e6c5e5` feat(v2): fetch — ретраи/бэкофф/анти-бот, формат ошибки v1 (RECON §1). Push не делался.

## Self-review

- Соответствие брифу: все поля Options, имена (в т.ч. `NewWithNowSleep`), форматы ошибок, порядок и число пауз — дословно; проверено по тексту брифа и тестами на дословные сообщения.
- Гигиена тестов: счётчики запросов через `sync/atomic`; паузы только через инъекцию; никаких внешних сетей; таймаут-поведение не тестируется отдельно (реальный sleep запрещён правилами; поведение — stdlib `http.Client{Timeout}`).
- YAGNI: из роботов — только поле `Robots` в Options (Task 3); никаких заготовок сверх этого.
- Русские комментарии, английские идентификаторы; стиль пакета повторяет соседние (verify, sources).
- `go test -race` недоступен в среде (нет gcc/cgo — `cgo: C compiler "gcc" not found`); это ограничение машины, не кода. Гонки в тестах маловероятны: sleep-запись и чтение синхронизированы через close(done)/select, счётчики — atomic.

## Концерны/риски

- В проде при отмене ctx посреди паузы горутина с `time.Sleep` спокойно доигрывает паузу и завершается (не утечка, но «хвост» до конца паузы существует). Максимальный хвост = TimeoutMS*(Retries) — при эталонных ~65с заметно; на поведение Fetch не влияет (следующая попытка уже не начнётся).
- Отрицательный `Retries` из конфига даст 0 попыток и ошибку `after retries: <nil>`; валидация конфига — вне пакета (config, Ф0). Не в объёме брифа.

## Фикс-раунд (ревью Important): таймаут Client.Timeout ретраится

Коммит `ea4aabd` `fix(v2): fetch — таймаут Client.Timeout ретраится; отмена решается по ctx.Err()`.

### Что изменилось

- `fetch.go` (Fetch): прежняя классификация `errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)` по ошибке Get ошибочно считала пер-запросный таймаут `http.Client{Timeout}` (он оборачивается как `context.DeadlineExceeded`) отменой ctx вызывающего — Fetch прерывался сразу, без ретраев, вопреки мандату «Ретраебельно: сетевая ошибка/таймаут Get». Заменено на проверку состояния ctx вызывающего: `if err := ctx.Err(); err != nil { return fmt.Errorf("fetch %s: %w", rawURL, err) }`. Теперь ошибки Client.Timeout идут в путь `lastErr = err; continue` и исчерпание даёт мандатный формат `fetch <url> after retries: get <url>: …`. Отмена/дедлайн ctx вызывающего по-прежнему прерывает паузы (pause) и запросы и возвращается без ретраев.
- `fetch_test.go`: новый тест `TestFetch_ClientTimeoutRetried` + хелпер `rtFunc` (RoundTripper из функции). Клиенту инъекцией подменён `httpClient` с Transport, возвращающим `context.DeadlineExceeded` (обёртка `url.Error` от `Do` даёт ту же форму ошибки, что реальный Client.Timeout, и тот же `errors.Is`). Утверждения: ретраи идут (3 rate-паузы + 2 бэкоффа = 5 пауз), сервер не вызывается, финальная ошибка дословно `fetch <url> after retries: get <url>: Get "<url>": context deadline exceeded`. Тест без сети и без каких-либо пауз; старый код на нём падал (немедленный `fetch <url>: get <url>: …` без «after retries»).

### Проверка

- Фокус: `go test -count=1 ./internal/fetch/` — сначала FAIL по дословной строке (уточнена форма ошибки из-за двойной обёртки `url.Error` в первой версии теста), после правки теста — `ok evanora/parser/v2/internal/fetch`.
- Полный гейт перед коммитом: `go test -count=1 ./...` — все ok; `go vet ./...` — чисто; `gofmt -l .` — пусто.

### Самопроверка фикса

- `TestFetch_CtxCancelledBeforeCall` (отмена ctx до вызова) остался зелёным — поведение отмены вызывающего не регрессировало.
- Миноры ревью (валидация Retries/TimeoutMS/DelayMS, тест отмены посреди паузы, чтение тела до проверки статуса, connection-refused) — не тронуты, отложены на финальное ревью по решению контроллера.

