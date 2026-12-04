# Батч: Task 4 (threshold) + Task 5 (score) + Task 9 (dedup)

Три маленькие однотипные задачи — один диспатч, одно ревью. Каждая: новый мини-пакет + табличный тест, TDD.

## Task 4 — threshold

**Files:** `parser/v2/internal/threshold/threshold.go`, `threshold_test.go`

**Interfaces (Produces):**
```go
func Pass(reviews int, rating float64, minReviews int, minRating float64) bool // обе границы включительные (R5)
func RejectReason(reviews int, rating float64, minReviews int, minRating float64) string // "" если Pass; иначе причина по-русски
```

**Тесты:** таблица на min 50/4.0: (50,4.0)→true; (49,4.0)→false; (50,3.99)→false; (100,5.0)→true; (0,0)→false; RejectReason(""↔непусто).

**Commit:** `feat(v2): threshold.Pass — единый порог R5`.

## Task 5 — score

**Files:** `parser/v2/internal/score/score.go`, `score_test.go`

**Interfaces (Produces):**
```go
type Spec struct {
    Features map[string]float64 // вес по имени признака
    Multiplier float64          // no_own_site
    Scale float64
    Work, Queue float64          // thresholds
    Niches map[string]float64
    NichesEmpty bool
}
func Load(path string) (*Spec, []string, error)
func (s *Spec) Weight(name string) float64 // признака нет → 0, без ошибки
```
Consumes: файл `score.yaml` в корне репо (ЧИТАТЬ, не менять).

**Тесты:** Load реального `score.yaml` → Weight("reviews")==0.25, Weight("bogus")==0, Multiplier==1.15, Scale==100, Work==60, Queue==45, NichesEmpty==true; Load временного yaml (t.TempDir) без `features.freshness` → Weight("freshness")==0; yaml с `niches: {barbershop: 0.6}` → Niches["barbershop"]==0.6, NichesEmpty==false.

**Commit:** `feat(v2): score.Load — веса score.yaml по имени`.

## Task 9 — dedup

**Files:** `parser/v2/internal/dedup/dedup.go`, `dedup_test.go`

**Interfaces (Consumes from Task 3):** `normalize.Fingerprint(name, address string, phones []string) string` — уже реализована в `internal/normalize`.

**Interfaces (Produces):** `func EntityKey(name, address string, phones []string) string` (= normalize.Fingerprint, R4) — отдельный пакет ради границы §10 спеки; других функций в Ф2 нет.

**Тесты:** EntityKey на фикстуре Шоколада (`"Шоколад"`, `"ул. Салиха Батыева, 17, офис 1007"`, `["79172349313"]`) == `"07642b7cd6593a38a1a1652afbb1a0e0"`; Аймеди (`phones=["79297614777","79033052390"]` в любом порядке) — ключ одинаков при перестановке.

**Commit:** `feat(v2): dedup — fingerprint-ключ сущности (R4)`.

## Global Constraints (обязательны для всех трёх)

- Новых зависимостей НЕ добавлять (stdlib + уже прописанные). `go mod tidy` НЕ гонять.
- Эталоны не трогать (`parser/data/…`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`); `score.yaml` — читать, не менять; в тестах использовать копию во временном каталоге для мутаций.
- Тесты без сети/БД; чистые функции + t.TempDir().
- Комментарии — русский; идентификаторы — английские.
- Каждый таск: gofmt/vet чисто, тесты зелёные, СВОЙ commit (три отдельных коммита, сообщения выше), локально без push.

## Окружение

- Git-корень: C:\project-evanora. Go: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` (или добавь в $env:Path).
- Требование спеки по score.Load (§6): «Ничего не хардкодится: веса/множитель/scale/пороги — только из score.yaml; отсутствие признака в features → вес 0»; предупреждение при старте, если thresholds/features неполны, и один раз если niches пуста.
