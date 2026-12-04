# Бриф: батч Task 3 + Task 4 — fetch: robots.txt (R3) + config: TrimSpace путевых полей

Проект: парсер лидов v2 (Go, `parser/v2/`, module evanora/parser/v2). Фаза 4 — сетевой слой.
Батч из плана `docs/superpowers/plans/2026-12-02-parser-v2-network.md`. Текст задач — твои требования дословно; значения, имена и форматы использовать как есть.

## Глобальные ограничения (bind)

- Новый код — только `parser/v2/**`. Эталоны не трогать: `parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`, `parser/v2/config.yaml` (живой конфиг v2 не менять).
- Новых зависимостей НЕТ. Запрещены: colly (в т.ч. его robotstxt — минимальный парсер пишем сами), chromedp/playwright, Telegram SDK.
- Тесты БЕЗ внешней сети: только `httptest.Server`. Времена — инъекция, реальных sleep в тестах нет.
- Комментарии — русский; идентификаторы — английские.
- TDD; `gofmt -l .` пусто; `go vet ./...` чисто; полный `go test -count=1 ./...` зелёный перед коммитом (из каталога `parser/v2`).
- Go звать только полным путём: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`.
- Коммиты — в локальный main (C:\project-evanora). Push НЕ делать. Worktree НЕ создавать.
- Сабагентов не звать.

## Контекст

- Батч T1+T2 уже в main: пакет `internal/fetch` с Options{UserAgent, TimeoutMS, DelayMS, JitterMS, Retries, Robots}, Client, New, NewWithNowSleep(opts, sleep), Get(ctx, rawURL) (пауза DelayMS+jitter перед КАЖДЫМ запросом; не-2xx → `http %d for %s`; сетевая ошибка → `get %s: %w`), Fetch(ctx, rawURL, handle) с ретраями/бэкоффом. Прочитай `parser/v2/internal/fetch/fetch.go` перед работой — Task 3 встраивается в этот код (Get уже обязан проверять robots при Robots=true; сейчас поле не задействовано).
- Task 4 — config: закрывает остаток финального ревью Ф3: raw-значения путевых полей проходят в resolvePath непроверенными, whitespace-only становится абсолютным путём ДО проверки «пустое поле». Прочитай `parser/v2/internal/config/config.go` (resolvePath, Load, валидация) и существующие тесты.

## Task 3: fetch — robots.txt (R3)

Files: Create `parser/v2/internal/fetch/robots.go`, `robots_test.go`

Consumes: Get (robots.txt грузится одним запросом — пауза/timeout клиента; НЕ через Fetch-ретраи).

Интерфейс:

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

Шаги (TDD):
1. Тесты: parseRobots на тексте с группой «MyBot» (Disallow: /private), «*» (Disallow: /search) и Allow: /search/public в «*»: allowed("/private")==false для MyBot (своя группа), allowed("/other")==true; «*»-группа для неименованного UA: "/search" запрещён, "/search/public" разрешён (Allow длиннее); «Disallow:» пустой → всё разрешено; битый текст → allow-all. Сетевые: httptest-сервер с /robots.txt (Disallow: /blocked) + /blocked → New(Options{Robots:true}) Get("/blocked") → ErrRobots (errors.Is); Get разрешённого пути → ок; правила кэшируются (счётчик запросов /robots.txt == 1 при двух GET); сервер без /robots.txt (404) → allow-all; /robots.txt отдаёт мусор → allow-all; Robots=false → /robots.txt не запрашивается вовсе.
2. RED.
3. Реализовать (кэш map по host: scheme://host; путь для правил = u.Path).
4. GREEN, vet.
5. Commit `feat(v2): fetch — robots.txt (R3): минимальный парсер, кэш, ErrRobots строкой v1`.

## Task 4: config — TrimSpace путевых полей до resolvePath (остаток Ф3)

Files: Modify `parser/v2/internal/config/config.go`, `config_test.go`

Интерфейс (поведение Load): raw-значения `score_path`, `storage.db`, `storage.export_dir` обрезаются `strings.TrimSpace` ДО resolvePath; пустое после трима → существующая ошибка «пустое поле». Существующие тесты не ломаются.

Шаги (TDD):
1. Тест: `score_path: "   "` → ошибка валидации `config: score_path:`; `storage.db: "   "` → ошибка; реальный config.yaml — без ошибок (существующий тест зелёный).
2. RED.
3. Реализовать (трим на raw-значениях до resolvePath; тримнутое значение и попадает в resolvePath).
4. GREEN, vet.
5. Commit `fix(v2): config — пробельные путевые поля режутся до resolvePath (остаток ревью Ф3)`.

## Отчёт

Полный отчёт — в файл `C:\project-evanora\.superpowers\sdd\parser-v2-network\batch-03-04-report.md`:
что реализовано; тесты и результаты; TDD-evidence (RED/GREEN с командами и выводом); изменённые файлы; self-review; концерны.
В сообщении обратно — только краткий контракт (≤15 строк, по CONTRACT.md):
СТАТУС: done | done_with_concerns | blocked | failed; СДЕЛАНО; ФАЙЛЫ; ПРОВЕРКА (команда + ожидание); НЕ УДАЛОСЬ; РИСКИ; коммиты (short SHA + subject); путь отчёта.
Вопросы — ДО начала работы (статус blocked/needs_context).
