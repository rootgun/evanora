# Бриф: Ф3, батч Tasks 9+10 (minors M5/M6 + валидация config M12)

Ты имплементируешь задачи 9 и 10 фазы 3 парсера v2: отложенные minors финального ревью Ф2 (M5 — brandKeys по словам; M6 — guard координат (0,0)) и валидация config (M12). Читай бриф как требования; значения — дословно.

## Global Constraints (обязательны)

- Правки — только `parser/v2/internal/match/**` (Task 9) и `parser/v2/internal/config/**` (Task 10). Эталоны не трогать.
- Существующие Ф2-тесты пакетов match/config должны остаться зелёными (кроме случаев, где тест прямо пинил старое поведение — таких нет; оба изменения чинят известные дефекты, не меняя пиннинг здоровых векторов).
- Комментарии — русский; идентификаторы — английские; тесты без сети/БД (config — временные yaml в t.TempDir(); реальный parser/v2/config.yaml в тестах читается как раньше).
- Go звать ТОЛЬКО по полному пути: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`.
- Каждый таск: TDD (тест → RED → реализация → GREEN), `gofmt -l .` пусто (именно `-l`), `go vet ./...` чисто, полный `go test -count=1 ./...` зелёный перед коммитом (именно -count=1 — урок леджера), commit в локальный main (push запрещён).

## Task 9: отложенные minors M5/M6 (match)

Files:
- Modify: `parser/v2/internal/match/match.go`, `match_test.go`

Существующее (сверься с кодом): `Score(a, b store.Org, coordMeters int, nameThreshold float64) Result`; константы Conf*/Method*/Status*; `BrandKeys` (28 слов); приватные `sharesBrandKey(nameA, nameB)` — сейчас по `strings.Contains` (дефект M5: «spa» ⊂ «spaghetti»); дистанционные ветки coords+name/coords+weakname/name+near без проверки координат (дефект M6: обе (0,0) → дистанция 0 ≤ порога → ложный coords+name).

Изменения поведения (сигнатуры НЕ меняются):
- **M5 sharesBrandKey — по словам, не подстрокам:** ключ считается совпавшим, только если он равен ЦЕЛОМУ слову нормализованного имени (разбиение по пробелам, `strings.Fields`).
- **M6 координаты (0,0) = «координат нет»:** дистанционные методы (coords+name, coords+weakname, name+near) требуют валидные координаты ОБЕИХ сторон: `valid = !(Lat==0 && Lon==0)` (схема orgs: lat/lon REAL DEFAULT 0 — 0,0 означает отсутствие). phone и address+name от координат не зависят и guard-ом не режутся.

Тесты (через `match.Score`, оба орга с ВАЛИДНЫМИ координатами ≤40 м, если не сказано иное):
1. "Barber Spaghetti" vs "Spa Studio" (адреса разные, телефонов нет, координаты валидные рядом) → `Result{}` (раньше ложный coords+weakname: «spa» ⊂ «spaghetti» — RECON-минор из ревью Ф2).
2. "Салон Шоколад" vs "Салон красоты" (валидные координаты ≤40 м) → coords+weakname 0.84 (слово «салон» общее).
3. Оба орга (0,0), иена Similarity ≥0.8 (напр. одинаковые имена), адреса разные, телефонов нет → `Result{}` (раньше ложный coords+name 0.93).
4. Оба (0,0), адреса равны, имена похожие → address+name (guard не режет адресный метод).
5. Прогон существующих тестов match — зелёные.

Commit: `fix(v2): match — brandKeys по словам (M5), guard координат (0,0) (M6)`.

## Task 10: config — валидация (M12)

Files:
- Modify: `parser/v2/internal/config/config.go`, `config_test.go`

Существующее (сверься с кодом): `Load(path string) (*Config, []string, error)` — возвращает cfg, warnings, err; сейчас валидации значений нет.

Добавить валидацию ПОСЛЕ разбора yaml (до возврата). Ошибки (fail-fast, формат `config: <поле>: <причина>`, возврат nil cfg):
- пустые: `city`, `city_slug`, `yandex_region`, `user_agent`, `score_path`, `storage.db`, `storage.export_dir`;
- `sources`: оба false (yandex и 2gis);
- `filters.min_reviews` < 0; `filters.min_rating` ∉ [0,5]; `filters.max_pages` < 1;
- `rate.timeout_ms` ≤ 0; `rate.delay_ms`/`rate.jitter_ms`/`rate.retries` < 0;
- `verify.max_per_run` < 0; `verify.cache_days` < 0;
- `matching.coord_meters` ≤ 0; `matching.name_threshold` ∉ (0,1].

Предупреждения (НЕ ошибки; добавляются к существующим warnings):
- пустая `niches` (list-джобы только из CLI `-rubric`, фаза 6);
- пустые `districts` (только базовые джобы);
- пустые `domains.booking` / `domains.socials` / `domains.ignore_site` (каждый отдельным предупреждением; LinkKind деградирует).

Тесты (временные yaml в t.TempDir(); писать файлы с UTF-8):
1. Оба источника false → ошибка, сообщение упоминает `sources`.
2. `max_pages: 0` → ошибка; `min_rating: 5.5` → ошибка; `name_threshold: 0` → ошибка; пустой `city` → ошибка.
3. Пустые `districts` → предупреждение, НЕ ошибка; пустой `domains.ignore_site` → предупреждение `domains.ignore_site`.
4. Реальный `parser/v2/config.yaml` — без ошибок валидации, предупреждения прежние (существующий тест должен остаться зелёным).

Commit: `feat(v2): config — валидация Load (M12: fail-fast + предупреждения)`.
