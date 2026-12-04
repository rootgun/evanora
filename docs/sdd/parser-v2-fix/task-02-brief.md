# Task 2 — config + parser/v2/config.yaml

## Требования (полный текст задачи)

**Files:**
- Create: `parser/v2/internal/config/config.go`, `config_test.go`, `parser/v2/config.yaml`

**Interfaces (Produces):**
```go
type Config struct {
    City, CitySlug, YandexRegion, UserAgent, ScorePath string
    Districts []string
    Niches map[string][]string // ниша → рубрики
    Sources struct{ Yandex, Twogis bool }
    Filters struct{ MinReviews int; MinRating float64; MaxPages int; IgnoreBookingSites bool }
    Domains struct{ Booking, Socials, IgnoreSite []string }
    Rate struct{ DelayMS, JitterMS, TimeoutMS, Retries int; Robots bool }
    Verify struct{ Enabled bool; DelayMS, TimeoutMS, MaxPerRun, CacheDays int }
    Matching struct{ CoordMeters int; NameThreshold float64 }
    Storage struct{ DB, ExportDir string }
}
func Load(path string) (*Config, []string, error) // warnings: игнорируемые секции
```
- `parser/v2/config.yaml` = значения `parser/config.yaml` + добавления §9 спеки: `rate.robots: true`, `domains:` (booking 7, socials 15, ignore_site 66 — списки дословно из V2-SPEC §9), `storage.db: "../data/v2.db"`, `storage.export_dir: "../data/export-v2"`, `score_path: "../../score.yaml"`. Пути storage/score_path разрешаются относительно каталога конфига. Файл `parser/config.yaml` НЕ менять (живой конфиг v1, только чтение для копирования значений).

**Шаги (TDD):**
1. Тест: Load на `parser/v2/config.yaml` → City/MinReviews/MaxPages/Domains заполнены; warnings содержат `browser`, `telegram`, `raw_jsonl`, `tier_a_score`, `niche_value` (секции есть в конфиге v1 и игнорируются по §2 спеки).
2. Запустить — падает.
3. Реализовать Load (yaml.v3) + создать config.yaml (значения сверить с `parser/config.yaml` чтением, не копированием вслепую).
4. Тест зелёный, vet чисто.
5. Commit `feat(v2): config + конфиг v2 с domains/robots (§9)`.

## Global Constraints (обязательны)

- Зависимости ТОЛЬКО: `modernc.org/sqlite`, `gopkg.in/yaml.v3` (уже в go.mod от Task 1). Новых не добавлять.
- Эталоны не трогать: `parser/data/scraper.db`, `parser/data/export/*`, `parser/scraper`, `parser/config.yaml` (ЧИТАТЬ можно, ИЗМЕНЯТЬ нельзя), `parser/postproc/`. Новый код — только в `parser/v2/**`.
- Тесты без сети и без эталонной БД. Чтение `parser/v2/config.yaml` и (если нужно для сравнения) `parser/config.yaml` в тесте — допустимо.
- Комментарии — русский; идентификаторы — английские.
- Финал: `gofmt -l .` пусто, `go vet ./...` чисто, все тесты модуля зелёные, commit в main ЛОКАЛЬНО (без push).

## Контекст от Task 1

- Модуль `evanora/parser/v2` уже существует: `parser/v2/go.mod` (go 1.27), `main.go`, `internal/cli`. Твоя задача добавляет `internal/config` и конфиг-файл.
- Спека секций и предупреждений: `docs/V2-SPEC.md` §2 (таблица config→поведение) и §9 (добавления). Читай их.

## Окружение

- Git-корень: C:\project-evanora. Go: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` (или добавь в $env:Path в начале команды).
