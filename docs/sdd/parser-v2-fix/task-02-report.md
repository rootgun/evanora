# Отчёт Task 2 — config + parser/v2/config.yaml

СТАТУС: done

СДЕЛАНО:
- Добавлен пакет `internal/config`: `Config` по интерфейсу брифа, `Load(path)` читает YAML (gopkg.in/yaml.v3), возвращает настройки + предупреждения об игнорируемых секциях v1 (`browser`, `telegram`, `quality.tier_a_score/tier_b_score`, `quality.niche_value`, `quality.telegram_limit/max_shared_phone`, `storage.raw_jsonl`).
- Пути `score_path`, `storage.db`, `storage.export_dir` разрешаются относительно каталога конфига; `rate.robots` по умолчанию `true` (R3), даже если ключ отсутствует.
- Создан `parser/v2/config.yaml`: значения v1 сверены механически (все совпадают), плюс добавления §9 — `rate.robots: true`, `domains` (booking 7, socials 15, ignore_site 66 — дословно из спеки), `storage.db: ../data/v2.db`, `storage.export_dir: ../data/export-v2`, `score_path: ../../score.yaml`. `parser/config.yaml` не изменялся.

ФАЙЛЫ:
- `parser/v2/internal/config/config.go` (создан)
- `parser/v2/internal/config/config_test.go` (создан)
- `parser/v2/config.yaml` (создан)

ПРОВЕРКА (TDD):
- RED: `cd parser/v2; go test -count=1 ./internal/config` до реализации — `FAIL evanora/parser/v2/internal/config [build failed]`, `internal\config\config_test.go:15:24: undefined: Load` (и ещё 3 ссылки на `Load`). Ожидаемо: пакета/функции ещё нет.
- GREEN: `cd parser/v2; go test -count=1 -v ./internal/config` — `--- PASS: TestLoadV2Config`, `--- PASS: TestLoadDefaultsAndErrors`, `ok evanora/parser/v2/internal/config`. Тест реального `parser/v2/config.yaml` проверяет city/slug/region/user_agent, 7 районов, 3 ниши с составом рубрик, флаги источников, filters (50/4.0/80/true), rate (1100/400/30000/3/robots=true), verify (2000/12000/100/30), matching (40/0.8), размеры и элементы domains (7/15/66), разрешённые пути и существование `score.yaml`, наличие 5 предупреждений. Второй тест — дефолт `robots=true`, отсутствие лишних предупреждений на минимальном конфиге, ошибки на несуществующем файле и битом YAML.
- `cd parser/v2; go test -count=1 ./...` — `ok evanora/parser/v2/internal/cli`, `ok evanora/parser/v2/internal/config`, `? evanora/parser/v2 [no test files]`.
- `go vet ./...` — пусто (exit 0); `gofmt -l .` — пусто (exit 0).
- Сверка значений с v1: временный чекер (yaml → map, рекурсивный diff, затем удалён) на `parser/config.yaml` vs `parser/v2/config.yaml` показал только ожидаемые различия: `.domains` добавлен, `.rate.robots` добавлен, `.score_path`, `.storage.db`, `.storage.export_dir` изменены по §9; прочих расхождений нет.

НЕ УДАЛОСЬ: —

РИСКИ:
- Предупреждения дополнительно покрывают `quality.telegram_limit/max_shared_phone` (в §2 они помечены «не переносятся»); диспетчер/поздние задачи не должны считать их ошибкой — это информационные warnings.
- `Load` намеренно не валидирует обязательность полей (city/score_path и т.п.) — по брифу требуется только чтение + warnings; если пайплайну Ф3+ нужна строгая валидация, её стоит добавить отдельной задачей.
- Разрешённые пути остаются относительными, если путь конфига относительный (пример: `../../../data/v2.db` от CWD теста); корректность зависит от неизменности CWD после `Load`. CLI сейчас config не потребляет.
- `go mod tidy` не запускался; yaml.v3 теперь импортируется, поэтому модуль стал ближе к tidy-stable, но полный tidy по-прежнему не гонялся по указанию.

Коммиты:
- `6b3c00b` feat(v2): config + конфиг v2 с domains/robots (§9) (локально, без push)
