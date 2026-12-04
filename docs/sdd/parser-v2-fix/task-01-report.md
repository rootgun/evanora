# Отчёт Task 1 — Модуль, main, CLI-каркас (parser/v2)

СТАТУС: done

СДЕЛАНО: Создан Go-модуль `evanora/parser/v2` (go 1.27) с зависимостями `modernc.org/sqlite` и `gopkg.in/yaml.v3`; `cli.Main` разбирает команды `run|status|recompute|export` и флаги `-config`, `-run`, `-rubric`, `-source`, `-max-pages`, `-min-reviews`, неизвестная команда/флаг → код 2 + usage в stderr, пока команды возвращают «Ф3+: не реализовано» с кодом 3; `main.go` вызывает `os.Exit(cli.Main(os.Args[1:]))`.

ФАЙЛЫ:
- `parser/v2/go.mod` (создан)
- `parser/v2/go.sum` (создан, нужен для зафиксированных зависимостей)
- `parser/v2/main.go` (создан)
- `parser/v2/internal/cli/cli.go` (создан)
- `parser/v2/internal/cli/cli_test.go` (создан)

ПРОВЕРКА (TDD):
- RED: `cd parser/v2; go test ./...` до реализации — `FAIL ./... [setup failed]: pattern ./...: directory prefix . does not contain main module or its selected dependencies`. Ожидаемо: модуля/пакета ещё нет.
- GREEN: `cd parser/v2; go test -v -count=1 ./...` — `ok evanora/parser/v2/internal/cli`, все тесты PASS: `TestStubCommandsReturn3` (+4 подтеста), `TestUnknownCommandReturns2`, `TestNoArgsReturns2`, `TestFlagsParsed`, `TestSourceValues` (+3), `TestInvalidSourceReturns2`, `TestUnknownFlagReturns2`, `TestMainWiring` (исходные кейсы брифа: `Main(status, -config x.yaml)` = 3, `Main(bogus)` = 2).
- `go test ./...` — `ok evanora/parser/v2/internal/cli`; `? evanora/parser/v2 [no test files]`.
- `go vet ./...` — пусто.
- `gofmt -l .` — пусто.
- `go mod tidy` выполнен; затем `go get modernc.org/sqlite@v1.34.5 gopkg.in/yaml.v3@v3.0.1` вернул обе зависимости в go.mod + go.sum (tidy удаляет их, пока нет импортов — см. РИСКИ).

НЕ УДАЛОСЬ: —

РИСКИ:
- `go.mod` не является tidy-stable: ни один пакет Ф2-каркаса ещё не импортирует yaml/sqlite, поэтому повторный `go mod tidy` временно удалит обе зависимости. Task 2 (yaml) и Task 7 (sqlite) закроют это импортами; до тех пор tidy прогонять не нужно.
- Семантика `-rubric` выбрана как строка через запятую; если поздний таск захочет повторяемый флаг (`-rubric a -rubric b`), потребуется доработка парсинга.
- `-source` валидируется в CLI (значение вне `yandex|2gis|both` → код 2); пайплайн Ф3+ должен использовать уже валидированное значение.
- Значения флагов пока только разбираются и не используются (заглушка Ф3+); `stdout` в `run` зарезервирован под будущий вывод.

Коммиты:
- `9ab34f2` feat(v2): каркас модуля и CLI (main, локально, без push)

---

# Fix round 1 — Important 1: `-rubric` не повторяемый

СТАТУС: done

СДЕЛАНО: `-rubric` переведён на кастомный `flag.Value` (`stringList` поверх `[]string`), собирает все вхождения без перезаписи; usage обновлён на «-rubric R (можно повторять)» вместо «через запятую». Разбор флагов вынесен в `newFlagSet`, который используют и `run`, и тест.

ФАЙЛЫ (изменены):
- `parser/v2/internal/cli/cli.go`
- `parser/v2/internal/cli/cli_test.go`

ПРОВЕРКА:
- RED: `cd parser/v2; go test ./internal/cli` до реализации — `[build failed] internal\cli\cli_test.go:104:14: undefined: newFlagSet; :108:10: undefined: stringList` (ожидаемо: новой семантики ещё нет).
- GREEN: `go test -run TestRubricFlagRepeatable -v -count=1 ./internal/cli` — `--- PASS: TestRubricFlagRepeatable`, `ok evanora/parser/v2/internal/cli`. Тест `TestRubricFlagRepeatable` парсит `-rubric a -rubric b` и проверяет, что собраны ровно два значения `[a b]` (а не одна строка с запятой).
- `go test -count=1 ./...` — `ok evanora/parser/v2/internal/cli`; `? evanora/parser/v2 [no test files]`.
- `go vet ./...` — пусто; `gofmt -l .` — пусто.
- `go mod tidy` не запускался (по указанию диспетчера).

НЕ УДАЛОСЬ: —

РИСКИ:
- `-rubric=a,b` теперь означает одно значение «a,b», а не два; пайплайн Ф3+ должен читать список как есть (рубрики передаются повторами флага, как в v1).
- Остальные отложенные minors (tidy-стабильность go.mod, неиспользуемый `stdout`, лишние позиционные аргументы) не тронуты — на финальное ревью.

Коммиты:
- `d0c1320` fix(v2): -rubric — повторяемый флаг (ревью Task 1)
