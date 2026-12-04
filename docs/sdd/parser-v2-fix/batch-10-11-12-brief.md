# Батч: Task 10 (sources URL) + Task 11 (verify builders) + Task 12 (export контракты)

Три однотипные задачи чистых билдеров/констант — один диспатч, одно ревью. Каждая: новый мини-пакет + табличный тест, TDD. Парсинг HTML (ParseList/ParseDetail), сеть (DDG/socials HTTP) и генерация файлов — Ф3/Ф4/Ф5, здесь их НЕ создавать.

## Task 10 — sources: URL-билдеры и ref-форматы (R6)

**Files:** `parser/v2/internal/sources/yandex/yandex.go`, `yandex_test.go`, `parser/v2/internal/sources/twogis/twogis.go`, `twogis_test.go`

**Interfaces (Produces):**
```go
// yandex
func ListURL(region, citySlug, query string, page int) string  // https://yandex.ru/maps/{region}/{citySlug}/search/{query}/?page={n}
func ListJobRef(rubric string, query string, page int) string  // query=="" → "rubric#page"; иначе "rubric@query#page" (R6: базовые и районные джобы)
func DetailURL(slug, id string) string                         // https://yandex.ru/maps/org/{slug}/{id}/
// twogis
func ListURL(citySlug, rubric string, page int) string // page>1 → https://2gis.ru/{citySlug}/search/{rubric}/page/{n}; page<=1 → без суффикса
func DetailURL(citySlug, sourceID string) string        // https://2gis.ru/{citySlug}/firm/{sourceID}
```
Query-encoding: `url.QueryEscape` (выбор v2 — комментарий в коде; в эталоне v1 запросы уже в URL-encoded виде).

**Тесты (точные строки):** yandex ListURL(«43», «kazan», «барбершоп», 2) → `https://yandex.ru/maps/43/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF/?page=2`; twogis ListURL(«kazan», «барбершоп», 1) → без /page, (…,2) → `.../search/барбершоп-encoded/page/2`; DetailURL обоих; ListJobRef оба вида R6: («парикмахерские», «», 3) → `парикмахерские#3`, («парикмахерские», «парикмахерские Вахитовский», 3) → `парикмахерские@парикмахерские Вахитовский#3`.

**Commit:** `feat(v2): sources — URL-шаблоны v1 и форматы джобов R6`.

## Task 11 — verify: билдеры query/key (R1/§11a)

**Files:** `parser/v2/internal/verify/verify.go`, `verify_test.go`

**Interfaces (Produces):**
```go
func Query(name string, phones []string) string // "{name} {+7 XXX XXX-XX-XX}" из лексикографического минимума телефонов (R4/§11a — сортировка внутри, normalize не нужен); без телефона → "{name}"
func FormatPhone(p string) string              // "7XXXXXXXXXX" → "+7 XXX XXX-XX-XX"; иначе ""
func Key(s string) string                      // hex(sha256(s)[:16]) — 32 hex-символа (R1)
```

**Тесты (эталон из RECON §1 site_checks.query):** `Query("Межрегиональный клинико-диагностический центр", []string{"78432911016","78432911023","78432911024"})` → `"Межрегиональный клинико-диагностический центр +7 843 291-10-16"`; `Query("X", nil)` → `"X"`; `FormatPhone("78432911016")` → `"+7 843 291-10-16"`; `FormatPhone("abc")` → `""`; `Key` — 32 hex, стабилен, `Key("")` ≠ `Key("a")`.

**Commit:** `feat(v2): verify — query/key по R1/§11a (сеть — Ф4)`.

## Task 12 — export: контракт заголовков + status-JSON (R8)

**Files:** `parser/v2/internal/export/export.go`, `export_test.go`

**Interfaces (Consumes):** `store.Lead` (структура из Task 7 — сверись с фактическим кодом; тип используется только в doc-комментарии, записи файлов в Ф2 нет).

**Interfaces (Produces):**
```go
var CSVHeader = []string{ /* 24 колонки: 22 v1 (ниже дословно) + "last_review_at", "branch_count" */ }
var FileNames = []string{ /* 13: leads.csv, tier_a.csv, tier_b.csv, tier_c.csv, single_source.csv, incomplete.csv, all_leads.csv, errors.csv, ambiguous.csv, leads.json, leads.jsonl, site_briefs.jsonl, summary.json */ }
type Status struct { // R8: JSON-вывод status CLI
    City, Status, StartedAt string
    FinishedAt *string // null если идёт
    Stats struct {
        Orgs, OrgsYandex, Orgs2gis, Details, Leads, Incomplete int
        Single, TierA, TierB, TierC, SentTg, PendingJobs, FailedJobs int
        SiteChecks map[string]int // found/not_found/inconclusive/skipped
        SocialChecks map[string]int // alive/dead/unchecked
    }
}
```
Эталонная шапка v1 (RECON §9, 22 колонки, дословно — вшить в тест независимой строкой, эталонные файлы в тестах НЕ читать):
`name;niche;categories;address;district;phone;socials;bookings;rating;reviews;tier;why;site_yandex;site_2gis;yandex_url;2gis_url;confidence;score;value;kind;solvency;solvency_why`

**Тесты:** len(CSVHeader)==24; CSVHeader[0:22] join(";") == эталонной строке; CSVHeader[22:24] == ["last_review_at","branch_count"]; len(FileNames)==13; json.Marshal(Status{}) содержит ключи `city`,`stats`,`site_checks`,`social_checks` и `"sent_tg":0`; json key порядок и `FinishedAt` null при nil.

**Commit:** `feat(v2): export — контракт 24 колонок и status-JSON (R8)`.

## Global Constraints (все три)

- Новый код — только `parser/v2/**`; новых зависимостей (stdlib: net/url, crypto/sha256, encoding/hex, encoding/json); тесты без сети/БД/эталонных файлов; `go mod tidy` НЕ гонять.
- Комментарии — русский; идентификаторы — английские; gofmt/vet чисто; ТРИ отдельных локальных коммита без push.
- URL-шаблоны — ФАКТЫ v1 (RECON §4/спека §2): yandex `https://yandex.ru/maps/{region}/{city_slug}/search/{query}/?page={n}`; 2gis `https://2gis.ru/{city_slug}/search/{rubric}` (+`/page/{n}` при n>1); detail `https://2gis.ru/{city_slug}/firm/{id}`; яндекс-деталь `https://yandex.ru/maps/org/{slug}/{id}/`.

## Окружение

- Git-корень: C:\project-evanora. Go: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` (или добавь в $env:Path в начале команды).
- Спека: docs/V2-SPEC.md §2 (URL), §7 (экспорты), §11 (status), §11a (verify); RECON §4 (шаблоны), §9 (шапка).
