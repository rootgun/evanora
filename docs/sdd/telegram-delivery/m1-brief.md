# Бриф M1 — Флаги парсера `-niche` и `-district`

Источник: PLAN.md (корень репо), веха M1. Текст вехи — дословно; сноски «Контекст» — интерфейсы существующего кода, «Ruling» — решения диспетчера.

## Файлы

- Изменить: `parser/v2/internal/cli/cli.go`
- Изменить: `parser/v2/internal/cli/run.go`
- Тест: `parser/v2/internal/cli/run_test.go`

## Интерфейсы (из плана)

- В `options` добавить `niche string` и `district stringList`.
- `newFlagSet` регистрирует `-niche` (строка) и `-district` (повторяемый).
- `prepareListJobs(runID int64, opts *options) (int, error)` использует `opts.niche` и `opts.district`.
- `run(args []string, stdout, stderr io.Writer) int` возвращает `exitUsage` (2) при конфликте `-niche`/`-rubric` и при неизвестной нише/районе.

## Шаги (TDD, порядок не менять)

- [ ] 1. В `run_test.go` добавить тест `TestPrepareListJobsNicheAndDistrict`. Во временном конфиге две ниши (`Кофейни` с рубрикой `кофе`, `Медицина` с `клиника` и `узи`) и два района (`Район`, `Второй`). Собрать `options{niche: "Медицина", district: stringList{"Второй"}, source: "yandex", maxPages: 1}`. Ожидание: 4 list-джоба (2 рубрики × (1 базовая + 1 районная)); среди ref есть `клиника@клиника Второй#1` и `узи@узи Второй#1`; района `Район` нет.
- [ ] 2. Прогнать `go test ./internal/cli -run TestPrepareListJobsNicheAndDistrict -count=1`. Ожидание: FAIL, поля/флаги ещё не существуют.
- [ ] 3. Добавить поля и флаги в `cli.go`. Валидацию сделать после `openApp` и только для команды `run`: `-niche` вместе с `-rubric` → сообщение «нельзя одновременно -niche и -rubric» и exit 2; неизвестная ниша → «неизвестная ниша»; неизвестный район → «неизвестный район». Значения ниши брать из `cfg.Niches`, районов из `cfg.Districts`.
- [ ] 4. В `prepareListJobs` заменить источник рубрик: при непустом `opts.niche` брать `cfg.Niches[opts.niche]`, иначе прежняя логика (`-rubric`, затем все ниши). Районы: при непустом `opts.district` брать его, иначе `cfg.Districts`.
- [ ] 5. Прогнать тест из шага 1. Ожидание: PASS.
- [ ] 6. Добавить тесты `TestRunRejectsNicheWithRubric`, `TestRunRejectsUnknownNiche`, `TestRunRejectsUnknownDistrict`: вызов `run` с валидным временным конфигом, ожидание кода 2 и текста ошибки в stderr.
- [ ] 7. Прогнать `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .`. Ожидание: 0 FAIL, пусто.
- [ ] 8. Коммит: `feat(v2): cli — флаги -niche и -district для слайса прогона`.

**Проверка вехи:** все тесты зелёные; `-niche` без флага не меняет прежнее поведение; экспорт не тронут.

## Контекст: существующий код

- `options` (cli.go:18-25): `config string; runID int; rubric stringList; source string; maxPages, minReviews int`. `stringList` — готовый тип повторяемого флага (cli.go:29-36), переиспользовать для `district`.
- `newFlagSet(cmd, stderr)` (cli.go:88-100) — общий для всех 4 команд; добавить оба флага в него.
- `run()` (cli.go:44-85): парсинг флагов → проверка `-source` → `openApp(opts.config)` → switch по команде. Валидацию ниши/района вставить после `openApp`, гейт `cmd == "run"`. Конфликт `-niche`+`-rubric` и неизвестные значения — exit 2 (`exitUsage`).
- `prepareListJobs` (run.go:123-176): сейчас рубрики из `opts.rubric` или всех `cfg.Niches` (сортировка имён для детерминизма — сохранить), районы из `cfg.Districts` (run.go:158). Метод пайплайна — сигнатуру не менять.
- `yandex.ListJobRef(rubric, query, page)` даёт ref `rubric@query#page` (в тесте ожидание `клиника@клиника Второй#1` — query = `клиника Второй`).
- `cfg.Niches` — `map[string][]string` (ниша → рубрики), `cfg.Districts` — `[]string` (config.go:37, 26).
- Ruling R4: строку `usage` (cli.go:102-105) дополнить `-niche`/`-district`.
- Тесты в этом пакете уже строят временные конфиги (`run_test.go`, `common_test.go`) — следуй существующим хелперам/паттернам пакета.

## Ограничения (глобальные, из плана)

- Сторонних зависимостей нет; стандартная библиотека.
- Комментарии в коде — по-русски, стиль файла соблюдай.
- Экспорт и golden-тесты не трогаются: файлы только внутри `internal/cli`.
- `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .` из `parser/v2` — всё чисто.
- В коммит — только `parser/v2/internal/cli/cli.go`, `run.go`, `run_test.go`. Чужие изменения (`CONTRACT.md`, `scripts/deploy-demo.sh`, `agents_n8n/`, `.opencode/`) не коммитить.
- Коммит один, сообщение из шага 8.
