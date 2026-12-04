# Task 1 — Модуль, main, CLI-каркас (parser/v2)

## Требования (полный текст задачи)

**Files:**
- Create: `parser/v2/go.mod`, `parser/v2/main.go`, `parser/v2/internal/cli/cli.go`, `parser/v2/internal/cli/cli_test.go`

**Interfaces (Produces):**
- `cli.Main(args []string) int` — парсит `-config`, команды `run|status|recompute|export`, флаги `-run N`, `-rubric ...`, `-source yandex|2gis|both`, `-max-pages N`, `-min-reviews N`; неизвестная команда → код 2, usage в stderr. Пока команды возвращают заглушку «Ф3+: не реализовано» с кодом 3. `main.go` — `os.Exit(cli.Main(os.Args[1:]))`.

**Шаги (TDD):**
1. Тест: `cli.Main([]string{"status", "-config", "x.yaml"})` возвращает 3 без паники; `cli.Main([]string{"bogus"})` возвращает 2.
2. Запустить тест — падает (пакета нет).
3. Реализовать: go.mod (`module evanora/parser/v2`, `go 1.27`, deps `modernc.org/sqlite`, `gopkg.in/yaml.v3`), cli.Main, main.go. `go mod tidy`.
4. `go test ./...` зелёный, `go vet ./...` чисто.
5. Commit `feat(v2): каркас модуля и CLI`.

## Global Constraints (обязательны)

- Модуль `evanora/parser/v2`, go.mod: `go 1.27`. Зависимости ТОЛЬКО: `modernc.org/sqlite`, `gopkg.in/yaml.v3`. Запрещены: golang.org/x/net/html, goquery, colly, chromedp/playwright, любые Telegram SDK.
- Эталоны не трогать: `parser/data/scraper.db`, `parser/data/export/*`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`. Новый код — только в `parser/v2/**`.
- Тесты без сети и без эталонной БД: чистые функции + `t.TempDir()`.
- Комментарии — русский; идентификаторы — английские.
- Финал таска: `gofmt -l .` пусто, `go vet ./...` чисто, тесты зелёные, commit в main ЛОКАЛЬНО (без push).

## Окружение

- Git-репозиторий: корень `C:\project-evanora`, работай оттуда (`git` доступен; фиксируй изменения сам).
- Go 1.27.4 установлен, но PATH родительского процесса устарел: вызывай `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe test ./...` (или добавь `$env:Path += ";$env:LOCALAPPDATA\Programs\go\bin"` в начале каждой команды).
- `go mod tidy` может тянуть модули из сети (proxy.golang.org) — это допустимо.
