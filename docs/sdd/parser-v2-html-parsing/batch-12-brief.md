# Бриф: Ф3, Task 12 (финальный проход)

Фаза 3 парсера v2 завершена (задачи 1–11). Финальный проход: верификация сборки и границ фазы. Новых файлов и правок кода НЕ планируется (коммит — только если найдётся незакоммиченный мусор).

## Global Constraints

- Эталоны не трогать: `parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`.
- Работай из C:\project-evanora\parser\v2; Go звать ТОЛЬКО `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`.
- Проверки прогоняй со свежим результатом: тесты с `-count=1` (кэш go test не отслеживает внешние файлы — урок леджера).

## Шаги

1. `go build ./...` — без ошибок.
2. `go vet ./...` — чисто; `gofmt -l .` — пусто.
3. `go test -count=1 ./...` — все пакеты ok, ноль FAIL.
4. Границы Ф3:
   - `net/http` НЕ импортируется в `parser/v2/internal/sources/**` (проверь grep-ом по *.go: `Select-String -Pattern 'net/http'` НО через [IO.File]::ReadAllText или `git grep -n "net/http" -- internal/sources` — Select-String на UTF-8 без BOM в этом окружении может давать ложный ноль);
   - `parser/v2/go.mod`: новые зависимости от Ф2 — ровно `golang.org/x/net/html` (косвенный bump x/sys — допустим, зафиксируй версию);
   - пайплайн/CLI/экспорты не тронуты: `git diff --stat 061d3b4..HEAD -- parser/v2/internal/cli parser/v2/internal/export` — пусто (это территории Ф5/Ф6);
   - эталоны не тронуты: `git diff --stat 061d3b4..HEAD -- parser/data parser/scraper parser/config.yaml parser/postproc` — пусто.
5. Счётчики для отчёта: число пакетов с тестами, число тест-функций (сумма по `go test -count=1 ./... -v 2>&1 | Select-String '=== RUN'` или `grep -c '^func Test'`), число коммитов фазы (`git log --oneline 061d3b4..HEAD | Measure-Object -Line`).
6. Если рабочее дерево чисто и все проверки зелёные — коммит НЕ нужен; если нашёл незакоммиченные правки — закоммить `chore(v2): Ф3 парсинг собран, тесты зелёные`.

## Отчёт

Строго по CONTRACT.md из корня C:\project-evanora: СТАТУС/СДЕЛАНО/ФАЙЛЫ/ПРОВЕРКА/НЕ УДАЛОСЬ/РИСКИ. В ПРОВЕРКУ включи: команды, ожидание, факт. В СДЕЛАНО — счётчики (пакеты, тесты, коммиты фазы).
