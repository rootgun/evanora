# Task 7 — store: схема §8 + upsert-ы

## Требования

**Files:**
- Create: `parser/v2/internal/store/store.go`, `schema.go`, `store_test.go`

**Interfaces (Produces):**
```go
type Org struct {
    ID int64; RunID int64
    Source, SourceID, Name, NameNorm, Address, AddressNorm, District string
    Lat, Lon float64
    Phones, Rubrics, Socials, Bookings []string // в БД — JSON-массивы TEXT
    Rating float64; Reviews int
    HasSite bool; SiteURL, CardURL string
    DetailsFetched bool; FetchedAt time.Time
    LastReviewAt *time.Time; BranchCount *int
}
type Lead struct {
    ID int64; RunID int64
    Kind, Name, Niche string
    Categories, Socials, Bookings []string
    Address, District, Phone string // District всегда '' (R10)
    Rating float64; Reviews int
    SiteYandex, Site2gis bool
    YandexURL, TwogisURL string
    Confidence float64
    Score, Value float64 // = solvency (R2)
    Tier, Why string
    HasPhone bool
    SentToTg bool        // всегда false (R11); SentAt — только NULL в БД, поля в структуре нет
    Fingerprint string
    CreatedAt time.Time
    Solvency float64      // NOT NULL DEFAULT 0 в схеме (§8)
    SolvencyWhy string
    SocialsLive, SocialsChecked int // только БД, в экспорты не входят
    LastReviewAt *time.Time; BranchCount *int
}
type Match struct{ YandexOrgID, TwogisOrgID int64; Confidence float64; Method, Status string }
type SiteCheck struct{ Key, Query, Status, URL string; CheckedAt time.Time }
type SocialCheck struct{ Key, Status string; CheckedAt time.Time } // status: alive|dead|unchecked

func Open(path string) (*Store, error) // создаёт схему §8; для тестов путь в t.TempDir()
func (s *Store) Close() error
func (s *Store) UpsertOrg(o Org) error    // UNIQUE(source, source_id): повтор — обновление, fetched_at новее
func (s *Store) UpsertLead(l Lead) error  // UNIQUE(fingerprint): повтор — обновление данных + run_id последнего прогона
func (s *Store) UpsertMatch(m Match) error // UNIQUE(yandex_org_id, twogis_org_id)
func (s *Store) AddError(stage, source, ref, msg string) error
func (s *Store) SiteCheck(key string) (*SiteCheck, bool, error)   // bool — найдено
func (s *Store) PutSiteCheck(c SiteCheck) error
func (s *Store) SocialCheck(key string) (*SocialCheck, bool, error)
func (s *Store) PutSocialCheck(c SocialCheck) error
```

**Схема (V2-SPEC §8, SQL одним файлом-строкой в schema.go):**
- Таблицы: `runs, jobs, orgs, matches, leads, errors, site_checks, social_checks` (NEW, R12) + `leads_quarantine` (схема = leads). Схемы v1 — docs/RECON.md §1 (jobs: UNIQUE(run_id, kind, source, ref) + idx_jobs_claim; runs/jobs/orgs/matches/errors/site_checks как там).
- Изменения v2: orgs `UNIQUE(source, source_id)` ГЛОБАЛЬНО (не per-run) + last_review_at TEXT NULL + branch_count INTEGER NULL; leads `UNIQUE(fingerprint)` + solvency REAL NOT NULL DEFAULT 0 + solvency_why TEXT + sent_to_tg/sent_at в схеме (не заполняются, R11) + last_review_at/branch_count/socials_live/socials_checked; matches UNIQUE(yandex_org_id, twogis_org_id); site_checks key TEXT PK; social_checks key TEXT PK, status TEXT ('alive'|'dead'|'unchecked'), checked_at TEXT.
- Драйвер: modernc.org/sqlite (CGO-free, уже в go.mod — первый реальный импорт этой зависимости).

**Шаги (TDD):**
1. Тест на t.TempDir()-БД: Open → таблицы существуют (запрос sqlite_master); двойной UpsertOrg одного (source, source_id) → COUNT=1, FetchedAt второй раз новее; UpsertLead одного fingerprint дважды → COUNT=1; PutSiteCheck/PutSocialCheck → Get возвращает запись; leads.Solvency DEFAULT 0 у вставки без значения; leads_quarantine существует со схемой leads; AddError пишет строку.
2. Красный → реализация → зелёный.
3. `go mod tidy` НЕ гонять. Финал: весь `go test ./...` зелёный, vet чисто, gofmt пусто.
4. Commit `feat(v2): store — схема §8, UNIQUE-идемпотентность, кэши проверок`.

## Global Constraints

- Новый код — только `parser/v2/**`; ЭТАЛОНЫ не трогать (никаких обращений к parser/data/scraper.db — ни в коде, ни в тестах); тесты — только временные БД; `go mod tidy` НЕ гонять (импорт sqlite уже был прописан, tidy теперь безопасен, но правило общее).
- Комментарии — русский; идентификаторы — английские; JSON-массивы (phones/rubrics/socials/bookings) — через encoding/json.

## Контекст от предыдущих задач

Модуль parser/v2: cli (T1), config (T2), normalize (T3), threshold/score/dedup (батч), solvency (T6, HEAD на момент диспатча). store ни от кого из них не зависит; его структуры будут потреблять match (T8) и export (T12).

## Окружение

- Git-корень: C:\project-evanora. Go: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` (или добавь в $env:Path в начале команды).
- Источник схемы v1: docs/RECON.md §1 — прочитай. Спека: docs/V2-SPEC.md §8.
