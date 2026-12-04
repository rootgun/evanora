# Task 8 — match: константы и score

## Требования

**Files:**
- Create: `parser/v2/internal/match/match.go`, `match_test.go`

**Interfaces:**
Consumes (реализовано ранее):
- `internal/normalize`: `Similarity(a, b string) float64`, `DistanceMeters(lat1, lon1, lat2, lon2 float64) float64`, `Name(s string) string`, `Address(s string) string`, `Phone(s string) string`, `Phones(raw string) []string`.
- `internal/store`: `Org` (структура из Task 7 — поля Name/NameNorm/Address/AddressNorm/Lat/Lon/Phones/Rating…; сверяй с фактическим кодом internal/store).

Produces:
```go
var BrandKeys = []string{ /* 28 слов из RECON §6 дословно */ }
type Result struct{ Confidence float64; Method, Status string }
func Score(a, b store.Org, coordMeters int, nameThreshold float64) Result
```

**Таблица методов (RECON §1 — константы из бинарника v1, ФАКТ):**

| метод | status | confidence | условие |
|---|---|---|---|
| phone | matched | 0.98 | равен нормализованный телефон |
| phone+near | matched | 0.85 | телефон равен, дистанция ≤500 м |
| phone+far | ambiguous | 0.60 | телефон равен, дистанция ≤2000 м |
| coords+name | matched | 0.93 | ≤coordMeters (40 м) и Similarity ≥ nameThreshold (0.8) |
| coords+weakname | has_site | 0.84 | ≤coordMeters, слабое имя: общий brandKey |
| address+name | has_site | 0.95 / 0.80 | адрес+имя (0.95 если Similarity ≥ nameThreshold, иначе 0.80) |
| name+near | ambiguous | 0.72 | Similarity ≥ nameThreshold, дистанция ≤500 м |
| (нет пары) | — | 0 | Method "", Status "" |

**Приоритет методов (V2-SPEC §3):** phone > coords+name > coords+weakname > address+name > phone+near > name+near — первый подходящий по условиям; пороги дистанции/имени из аргументов coordMeters/nameThreshold.

BrandKeys (RECON §6, 28 слов): `салон студия центр клиника барбершоп медицинский красоты красота сервис кабинет мастерская школа магазин компания сеть филиал beauty studio salon clinic center barbershop barber spa medical service group company`.

**Шаги (TDD):**
1. Тест-таблица: пары Org с подобранными полями → ожидаемые (Method, Confidence, Status) для каждой строки таблицы; отдельно границы: дистанция coordMeters+0.1 при Similarity ≥ nameThreshold → НЕ coords+name (падение в слабые/ниже); Similarity nameThreshold−ε → НЕ coords+name; телефон равен и 2500 м → не phone+near/far (проверь фактическое поведение v1-таблицы: >2000 м — какой статус? в RECON нет строки >2000 при равном телефоне — СпЕка §3 приоритет говорит phone первый: равный телефон.matched 0.98 независимо от дистанции, phone+near/far не достигаются — значит строки phone+near/phone+far в таблице относятся к СЛАБОМУ совпадению телефона? НЕТ — сверись с RECON §1: все три phone-строки существуют в данных v1. Противоречие! РЕШЕНИЕ диспетчера: приоритет из §3 спеки — phone (0.98, matched) срабатывает первым при равенстве телефонов; phone+near (0.85) и phone+far (0.60) в данных v1 — артефакты иного порядка проверки v1; в v2 они НЕДОСТИЖИМЫ при строгом приоритете §3 — оставить их в таблице/тестах как «сценарии v1-данных», но в Score они перекрываются phone. Если видишь другое прочтение RECON — BLOCKED с вопросом, не додумывай.)
2. Красный → реализация → зелёный.
3. `go mod tidy` НЕ гонять. Финал: весь `go test ./...` зелёный, vet чисто, gofmt пусто.
4. Commit `feat(v2): match — таблица методов v1 (RECON §1/§6)`.

## Global Constraints

- Новый код — только `parser/v2/**`; stdlib + internal/normalize + internal/store; тесты без сети/БД (чистые структуры Org в памяти); Комментарии — русский; commit локально без push.
- Константы уверенности (0.98/0.85/0.60/0.93/0.84/0.95/0.80/0.72) — ФАКТЫ из бинарника v1 (RECON §1), их хардкодить НУЖНО (это не score.yaml-значения).

## Контекст от предыдущих задач

Модуль parser/v2: cli/config/normalize/threshold/score/dedup/solvency/store (HEAD на момент диспатча). match потребляет normalize и store.Org; его Result будет потреблять пайплайн (Ф6) для записей в matches.

## Окружение

- Git-корень: C:\project-evanora. Go: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` (или добавь в $env:Path в начале команды).
- Источники: docs/RECON.md §1 (таблица method/status/confidence — прочитай), §6 (brandKeys, пороги 40 м/0.8/500/2000); docs/V2-SPEC.md §3 (приоритет методов).
