# Бриф: батч Task 1 + Task 2 — fetch: базовый клиент + Fetch с ретраями/анти-ботом/бэкоффом

Проект: парсер лидов v2 (Go, `parser/v2/`, module evanora/parser/v2). Фаза 4 — сетевой слой.
Этот батч — первые две задачи плана `docs/superpowers/plans/2026-12-02-parser-v2-network.md`.
Текст задач ниже — твои требования дословно; значения, имена и форматы использовать как есть.

## Глобальные ограничения (bind)

- Новый код — только `parser/v2/**`. Эталоны не трогать: `parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`.
- Новых зависимостей НЕТ: stdlib (net/http, math/rand и т.п.) + уже введённые. Запрещены: colly (в т.ч. его robotstxt), chromedp/playwright, Telegram SDK.
- Тесты БЕЗ внешней сети: только `httptest.Server`. Времена (паузы) — инъекция (`sleep func(d time.Duration)`), реальных sleep в тестах нет.
- Анти-бот: `sources.ErrBlocked` от парсера = ретраебельная ошибка; после retries — ошибка формата RECON §1 `fetch <url> after retries: <причина>`.
- Комментарии — русский; идентификаторы — английские.
- TDD (тест → RED → реализация → GREEN); `gofmt -l .` пусто (именно `-l`); `go vet ./...` чисто; полный `go test -count=1 ./...` зелёный перед коммитом (именно `-count=1`, из каталога `parser/v2`).
- Go звать только полным путём: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`.
- Коммиты — в локальный main (в корне репо C:\project-evanora). Push НЕ делать. Worktree НЕ создавать.
- Сабагентов не звать; всё делать самому.

## Контекст

- Пакет `internal/sources` (Ф3) уже существует; анти-бот-контракт: `var ErrBlocked = errors.New(...)` в `parser/v2/internal/sources/sources.go` — проверяется через `errors.Is(err, sources.ErrBlocked)`. Яндекс-парсер возвращает его на капче; 2ГИС — никогда.
- Сегодняшний HTTP-код в parser/v2 отсутствует вовсе — ты создаёшь новый пакет `internal/fetch` с нуля.
- Robots.txt — Task 3 (следующий батч), НЕ твой: в Task 1 поле `Robots` есть в Options, поведение при Robots=true появится позже; в твоих тестах Robots=false. Ничего для robots не реализовывать (кроме, при желании, места под будущее поле — не обязательно).
- Потребитель будущего (Ф6) будет звать `Fetch(ctx, url, handle)`; `handle` — функция парсера тела: возвращает sources.ErrBlocked на анти-бот странице, иную ошибку — на битом HTML.

## Task 1: fetch — базовый клиент (UA, timeout, пауза delay±jitter, статус-ошибки)

Files: Create `parser/v2/internal/fetch/fetch.go`, `fetch_test.go`

Интерфейс:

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

Пауза перед КАЖДЫМ сетевым запросом, включая первый (выбор v2; при последовательных джобах Ф6 это и есть «между запросами»). Get в Task 1 уже проверяет robots, если Robots=true и правила загружены — но кэш правил появится в Task 3; в тестах Task 1 Robots=false.

Шаги (TDD):
1. Тесты на httptest.Server: сервер отдаёт «тело» на `/ok` → Get возвращает тело; сервер 503 на `/err` → ошибка содержит `http 503 for` и URL; сервер закрыт → ошибка содержит `get ` и URL; UA в запросе == Options.UserAgent (сервер проверяет r.Header.Get("User-Agent")); пауза: sleep-инъекция записывает длительности, DelayMS=1100, JitterMS=0 → ровно одна пауза 1100мс перед запросом; JitterMS=400 → пауза в [1100, 1500).
2. RED.
3. Реализовать (http.Client{Timeout}, Transport по умолчанию; rand.Intn для jitter — math/rand).
4. GREEN, vet.
5. Commit `feat(v2): fetch — базовый HTTP-клиент (UA/timeout/пауза/статус-ошибки)`.

## Task 2: fetch — Fetch с ретраями, анти-ботом и бэкоффом

Files: Modify `parser/v2/internal/fetch/fetch.go`, `fetch_test.go`

Consumes: `sources.ErrBlocked` (parser/v2/internal/sources), Get из Task 1.

Интерфейс:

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

ctx: отмена контекста прерывает ожидание пауз и запросы (расширить сигнатуру Get до `Get(ctx, rawURL)`).

Шаги (TDD):
1. Тесты (sleep-инъекция): сервер 502×3 → 200 на 4-й, Retries=3 → Fetch успешен; пауз всего 7: rate-пауза перед каждой из 4 попыток + бэкофф-паузы перед попытками 2,3,4 (TimeoutMS×1, ×2, ×3). Сервер всегда 502, Retries=2 → ошибка `fetch <url> after retries: http 502 for <url>` (дословно). handle возвращает sources.ErrBlocked дважды, потом nil → ретраи сработали. handle возвращает другую ошибку → немедленный возврат её, БЕЗ ретраев. Сервер 404 → немедленная ошибка `http 404 for <url>`, ноль ретраев. Retries=0 → ровно одна попытка. ctx отменён до вызова → ошибка без сетевой активности.
2. RED.
3. Реализовать.
4. GREEN, vet.
5. Commit `feat(v2): fetch — ретраи/бэкофф/анти-бот, формат ошибки v1 (RECON §1)`.

## Отчёт

Полный отчёт — в файл `C:\project-evanora\.superpowers\sdd\parser-v2-network\batch-01-02-report.md`:
что реализовано; тесты и результаты; TDD-evidence (RED: команда и падающий вывод до реализации; GREEN: команда и проходящий после); изменённые файлы; self-review; концерны.
В сообщении обратно — только краткий контракт (≤15 строк, по CONTRACT.md):
СТАТУС: done | done_with_concerns | blocked | failed; СДЕЛАНО; ФАЙЛЫ; ПРОВЕРКА (команда + ожидание); НЕ УДАЛОСЬ; РИСКИ; коммиты (short SHA + subject); путь отчёта.
Вопросы/неясности — задавай ДО начала работы (в сообщении, статус blocked/needs_context).
