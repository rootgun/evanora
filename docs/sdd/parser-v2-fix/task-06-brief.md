# Task 6 — solvency: формула §6, why, tier

## Требования (полный текст задачи)

**Files:**
- Create: `parser/v2/internal/solvency/solvency.go`, `solvency_test.go`

**Interfaces:**
Consumes (реализовано в Task 5): `internal/score`:
```go
type Spec struct {
    Features map[string]float64 // вес по имени
    Multiplier float64          // no_own_site
    Scale float64
    Work, Queue float64
    Niches map[string]float64
    NichesEmpty bool
}
func (s *Spec) Weight(name string) float64 // признака нет → 0
```
Produces:
```go
type Input struct {
    Reviews int; Rating float64
    LastReviewAt *time.Time
    Niche string
    BranchCount *int
    HasPhone, HasMessenger bool
    SocialsTotal, SocialsLive, SocialsChecked int // checked = alive+dead (R12/П5)
    SiteYandex, Site2gis bool
}
type Result struct { Value float64; Tier string; Why string; Max float64 }
func Compute(in Input, sp *score.Spec, now time.Time) Result
```

**Формула (V2-SPEC §6, строго score.yaml, R2):**
- Признаки: reviews `log10(n)/2.5` потолок 1.0; rating `(r−3.5)/1.5` без клэмпа; freshness: LastReviewAt ≤30д=1.0 / ≤90=0.6 / ≤180=0.3 / иначе 0, nil → 0 + why «свежесть — нет данных о дате последнего отзыва (0)»; niche: sp.Niches[Niche], нет значения → 0 + «ниша «X» отсутствует в score.yaml — 0»; size: BranchCount 1=0.3 / 2–3=0.6 / ≥4=1.0, nil → 0 + «точки — нет данных о числе точек (0)»; reachability: тел+месс=1.0 / только одно (тел ИЛИ месс)=0.6 / ни одного=0; socials (R12): ссылок нет (SocialsTotal=0) → 0; есть ≥1 живая (SocialsLive≥1) → 1.0; есть проверенные (SocialsChecked>0) и живых нет → 0.4; живых нет и есть непроверенные (SocialsTotal > SocialsChecked) → 0 + предупреждение «соцсети: проверены не все (живых A, мёртвых D, непроверенных U из M)».
- Value = Σ(признак × sp.Weight(имя)) × множитель × sp.Scale, без клэмпа (0..115 при текущем score.yaml). Множитель: !SiteYandex && !Site2gis → ×sp.Multiplier (R9), иначе ×1.
- Max (R13) = sp.Scale × (sp.Multiplier если нет своего сайта, иначе 1) × Σ(весов) — из файла, не хардкод.
- Tier (R2): A ≥ sp.Work; B [sp.Queue, sp.Work); C < sp.Queue или !HasPhone — без телефона всегда C.
- Why: части через « · », порядок: отзывы, рейтинг, свежесть, ниша, точки, доступность, соцсети, затем «нет своего сайта ×{multiplier}» (если применён) и финал «· solvency {Value:.1f}/{Max:.0f}». Каждый нулевой-по-причине признак объяснён. Русский текст.

**Шаги (TDD):**
1. Тест-таблица (по реальному score.yaml): Reviews=59, Rating=4.9, LastReviewAt=nil, Niche="", BranchCount=2, HasPhone=true, HasMessenger=false, SocialsTotal=2, SocialsLive=1, SocialsChecked=2, без сайта → Value==61.8 (±0.05), Max==115, Tier=="A", Why содержит «solvency 61.8/115». Тот же ввод + HasPhone=false → Tier=="C". Границы: Value 45.0→B, 59.9→B, 60.0→A (входы подобрать). Соцсети: Total=3, Live=0, Checked=3 → 0.4; Total=3, Live=0, Checked=2 → 0 + «проверены не все». Есть сайт (SiteYandex=true) → множитель 1, Max==100.
2. Красный → реализация → зелёный.
3. `go mod tidy` НЕ гонять; gofmt/vet чисто; весь `go test ./...` зелёный.
4. Commit `feat(v2): solvency — формула score.yaml, why, tier (R2/R9/R12/R13)`.

## Global Constraints

- Новый код — только `parser/v2/**`; stdlib + уже прописанные deps; тесты без сети/БД; комментарии русский, идентификаторы английские; commit локально без push.
- Ни одно число не хардкодится из score.yaml (только через sp.*); «61.8/115» — следствие текущих весов, а не константа.

## Окружение

- Git-корень: C:\project-evanora. Go: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` (или добавь в $env:Path в начале команды).
- Спека: docs/V2-SPEC.md §6 — прочитай перед реализацией.
