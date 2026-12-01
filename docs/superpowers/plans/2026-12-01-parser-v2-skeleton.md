# Parser v2 — каркас (Ф2) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Каркас `parser/v2/` по V2-SPEC §10: все пакеты существуют, компилируются и покрыты тестами там, где спека/RECON задают поведение полностью (normalize, threshold, score, solvency, store, match, URL-билдеры, verify-билдеры); парсинг HTML источников, verify по сети и экспорты — Ф3+, здесь только контракты.

**Architecture:** Модуль `evanora/parser/v2`, только stdlib + modernc.org/sqlite + gopkg.in/yaml.v3. Чистая логика (normalize/solvency/match) — без I/O, тестируется на фикстурах из эталонной БД. Хранение — SQLite-схема §8 спеки с глобальными UNIQUE. CLI — тонкая обёртка.

**Tech Stack:** Go 1.27.4 (установлен: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` — go может отсутствовать в PATH текущего процесса, вызывать по полному пути), modernc.org/sqlite, gopkg.in/yaml.v3.

**Spec:** `docs/V2-SPEC.md` (авторитет) + `docs/RECON.md` §2/§5/§6 (точные алгоритмы v1) + `docs/DECISIONS.md` (R1–R14). Читать обе перед задачей.

## Global Constraints

- Модуль `evanora/parser/v2`, go.mod: `go 1.27`. Зависимости ТОЛЬКО: `modernc.org/sqlite`, `gopkg.in/yaml.v3`. Запрещены: golang.org/x/net/html и goquery (отложено до Ф3), colly, chromedp/playwright, любые Telegram SDK.
- Эталоны не трогать: `parser/data/scraper.db`, `parser/data/export/*`, `parser/scraper`, `parser/config.yaml` (живой конфиг v1), `parser/postproc/`. Новый код — только в `parser/v2/**`.
- Тесты без сети и без эталонной БД: чистые функции + временные каталоги (`t.TempDir()`).
- fingerprint = hex(sha256(fpSource)[0:16]) — 32 hex-символа; v2-канонизация R4: `sortedPhones[0]` (лексикографический минимум нормализованных телефонов) — для fingerprint и verify-query (R10).
- tier: A ≥ work(60), B [45, 60), C < queue(45) или нет телефона; solvency 0..115, без клэмпа; score = value = solvency (R2).
- `sent_to_tg` всегда 0, `sent_at` — NULL только в БД (R11); `district` — всегда `''` (R10).
- Комментарии и why-строки — русский (AGENTS.md); идентификаторы — английские.
- Каждый таск заканчивается: `gofmt -l .` пусто, `go vet ./...` чисто, тесты таска зелёные, commit в main (локально, без push).

## Review Focus

1. **Ветки Phone** (RECON §2): `89033052390`→`79033052390`; `779625627086`→`79625627086`; `7903305239`→`77903305239` (10 цифр → «7»+номер); `9033052390`→`79033052390`; мусор→`""`. Тест — Task 3. (Опечатка брифа «`7903305239`→`79033052390`» исправлена: 21→10 значащих цифр не даёт 11-значный номер; фактические векторы — normalize_test.go.)
2. **Границы tier на float**: 44.9→C, 45.0→B, 59.9→B, 60.0→A; без телефона — всегда C при любом solvency. Тест — Task 6.
3. **score.yaml без признака/с пустой niches**: отсутствующий признак → вес 0 без ошибки; пустая niches → предупреждение один раз. Тест — Task 5.
4. **Идемпотентность store**: повторный upsert orgs/leads не создаёт дублей, `fetched_at` обновляется. Тест — Task 7.
5. **Similarity — выбор v2** (формула v1 не восстановлена): нормированное расстояние Левенштейна; отклонение задокументировать комментарием «выбор v2, сверка на Ф7 в PARITY». Пороги 0.8/0.5/0.6/0.65/500м/2000м — из констант. Тест — Task 8.

---

### Task 1: Модуль, main, CLI-каркас

**Files:**
- Create: `parser/v2/go.mod`, `parser/v2/main.go`, `parser/v2/internal/cli/cli.go`, `parser/v2/internal/cli/cli_test.go`

**Interfaces:**
- Produces: `cli.Main(args []string) int` — парсит `-config`, команды `run|status|recompute|export`, флаги `-run N`, `-rubric ...`, `-source yandex|2gis|both`, `-max-pages N`, `-min-reviews N`; неизвестная команда → код 2, usage в stderr. Пока команды возвращают заглушку «Ф3+: не реализовано» с кодом 3. `main.go` — `os.Exit(cli.Main(os.Args[1:]))`.

- [ ] **Step 1:** Тест: `cli.Main([]string{"status", "-config", "x.yaml"})` возвращает 3 без паники; `cli.Main([]string{"bogus"})` возвращает 2.
- [ ] **Step 2:** Запустить тест — падает (пакета нет).
- [ ] **Step 3:** Реализовать: go.mod (`module evanora/parser/v2`, `go 1.27`, deps `modernc.org/sqlite`, `gopkg.in/yaml.v3`), cli.Main, main.go. `go mod tidy`.
- [ ] **Step 4:** `go test ./...` зелёный, `go vet ./...` чисто.
- [ ] **Step 5:** Commit `feat(v2): каркас модуля и CLI`.

### Task 2: config + parser/v2/config.yaml

**Files:**
- Create: `parser/v2/internal/config/config.go`, `config_test.go`, `parser/v2/config.yaml`

**Interfaces:**
- Produces:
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
- `parser/v2/config.yaml` = копия значений `parser/config.yaml` + добавления §9 спеки: `rate.robots: true`, `domains:` (booking 7, socials 15, ignore_site 66 — списки дословно из V2-SPEC §9), `storage.db: "../data/v2.db"`, `storage.export_dir: "../data/export-v2"`, `score_path: "../../score.yaml"`. Пути storage/score_path разрешаются относительно каталога конфига. Файл `parser/config.yaml` НЕ менять.

- [ ] **Step 1:** Тест: Load на `parser/v2/config.yaml` → City/MinReviews/MaxPages/Domains заполнены; warnings содержат `browser`, `telegram`, `raw_jsonl`, `tier_a_score`, `niche_value` (секции есть в конфиге v1 и игнорируются по §2 спеки).
- [ ] **Step 2:** Запустить — падает.
- [ ] **Step 3:** Реализовать Load (yaml.v3) + создать config.yaml (значения сверить с `parser/config.yaml` чтением, не копированием файла вслепую).
- [ ] **Step 4:** Тест зелёный, vet чисто.
- [ ] **Step 5:** Commit `feat(v2): config + конфиг v2 с domains/robots (§9)`.

### Task 3: normalize — формулы v1 (RECON §2/§5) + R4

**Files:**
- Create: `parser/v2/internal/normalize/normalize.go`, `normalize_test.go`

**Interfaces:**
- Produces:
```go
func Name(s string) string            // RECON §2: TrimSpace→lower→ё→е→«»"'`→пробел→не-буква/цифра→пробел→Fields→стоп-слова→Join→\s+→" "
func Address(s string) string        // RECON §2: как Name, но перед посимвольной чисткой 24 пары-синонима→пробел (список в RECON §2)
func Phone(s string) string          // RECON §2: \D+→""; 11 цифр и первая 7|8→7+хвост10; 12 и «77»→срез первой; 10→7+номер; иначе ""
func Phones(raw string) []string     // Split ", " → Phone каждое, пустые выбросить
func Unique(ss []string) []string
func Similarity(a, b string) float64 // выбор v2: 1 - levenshtein/maxLen (см. Review Focus 5)
func Fingerprint(name, address string, phones []string) string // R4: firstPhone = min(Phones) лексикографически
func FingerprintV1(name, address, firstPhoneRaw string) string // v1-паритет: первый телефон источника
func LinkKind(host string, booking, socials, ignoreSite []string) Kind // Kind: KindBooking|KindSocial|KindIgnore|KindOwn (RECON §5: точный хост или *.{домен})
func HostOf(rawURL string) string
func DistanceMeters(lat1, lon1, lat2, lon2 float64) float64
func Clean(s string) string
```
Стоп-слова Name: `ооо оао зао пао ао ип нко фгуп муп гуп`.

- [ ] **Step 1:** Тест-фикстуры (значения из эталонной БД, дословно):
  - `Name("Шоколад")`→`"шоколад"`; `Name("ООО Ёлка")`→`"елка"`.
  - `Address("Улица Адоратского, 27, Казань")` == `Address("ул. Адоратского, 27")` == `"адоратского 27"`; `Address("ул. Салиха Батыева, 17, офис 1007")`→`"салиха батыева 17 офис 1007"`.
  - Phone-ветки: `"89033052390"`→`"79033052390"`, `"779625627086"`→`"79625627086"`, `"7903305239"`→`"77903305239"` (10 цифр → «7»+номер), `"9033052390"`→`"79033052390"`, `"abc"`→`""`.
  - `FingerprintV1("Шоколад", "ул. Салиха Батыева, 17, офис 1007", "79172349313")`→`"07642b7cd6593a38a1a1652afbb1a0e0"`; `FingerprintV1("Aitan Babayeva", "Улица Адоратского, 27, Казань", "79179259436")`→`"bbffa0a86025abcf774df266278ce06f"`; то же имя/адрес, firstPhone `"79625627086"`→`"56d9860a557fcfc4033118acb23decb5"`.
  - R4: `Fingerprint` от Аймеди (`phones = "79297614777, 79033052390"`): перестановка телефонов в строке НЕ меняет результат; результат != `FingerprintV1(..., "79297614777")` (v1-эталон `0b0a903a87c6057684bff5bb6aca2fa5`); для Шоколада (один телефон) `Fingerprint` == v1-эталон.
  - `LinkKind("yclients.com", …)`→booking; `("vk.com",…)`→social; `("2gis.ru",…)`→ignore; `("my-salon-kzn.ru",…)`→own; `("foo.yclients.com",…)`→booking (суффикс).
  - `DistanceMeters` одинаковых точек → 0; ~40 м при ~0.00036° широты.
- [ ] **Step 2:** Запустить — падает.
- [ ] **Step 3:** Реализовать по RECON §2/§5; юникод-категории — `unicode.IsLetter/IsDigit`.
- [ ] **Step 4:** Тест зелёный, vet чисто.
- [ ] **Step 5:** Commit `feat(v2): normalize — формулы v1 + канонизация R4`.

### Task 4: threshold

**Files:**
- Create: `parser/v2/internal/threshold/threshold.go`, `threshold_test.go`

**Interfaces:**
- Produces: `func Pass(reviews int, rating float64, minReviews int, minRating float64) bool` (обе границы включительные, R5); `func RejectReason(reviews int, rating float64, minReviews int, minRating float64) string` (пусто, если Pass; иначе причина по-русски).

- [ ] **Step 1:** Тест-таблица на min 50/4.0: (50,4.0)→true; (49,4.0)→false; (50,3.99)→false; (100,5.0)→true; (0,0)→false.
- [ ] **Step 2:** Падает.
- [ ] **Step 3:** Реализовать.
- [ ] **Step 4:** Зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): threshold.Pass — единый порог R5`.

### Task 5: score — чтение score.yaml

**Files:**
- Create: `parser/v2/internal/score/score.go`, `score_test.go`

**Interfaces:**
- Consumes: файл `score.yaml` в корне репо (не менять).
- Produces:
```go
type Spec struct {
    Features map[string]float64 // вес по имени признака
    Multiplier float64          // no_own_site
    Scale float64
    Work, Queue float64          // thresholds
    Niches map[string]float64
    NichesEmpty bool
}
func Load(path string) (*Spec, []string, error) // warnings
func (s *Spec) Weight(name string) float64      // признака нет → 0
```

- [ ] **Step 1:** Тест: Load реального `score.yaml` → Weight("reviews")==0.25, Weight("bogus")==0, Multiplier==1.15, Scale==100, Work==60, Queue==45, NichesEmpty==true; Load временного yaml без `features.freshness` → Weight("freshness")==0; Load yaml с `niches: {barbershop: 0.6}` → Niches["barbershop"]==0.6.
- [ ] **Step 2:** Падает.
- [ ] **Step 3:** Реализовать (yaml.v3).
- [ ] **Step 4:** Зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): score.Load — веса score.yaml по имени`.

### Task 6: solvency — формула §6, why, tier

**Files:**
- Create: `parser/v2/internal/solvency/solvency.go`, `solvency_test.go`

**Interfaces:**
- Consumes: `score.Spec` (Task 5).
- Produces:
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
Признаки §6: reviews `log10(n)/2.5` потолок 1.0; rating `(r−3.5)/1.5` без клэмпа; freshness ≤30д=1.0/≤90=0.6/≤180=0.3/иначе 0, NULL→0+«свежесть — нет данных о дате последнего отзыва (0)»; niche из sp.Niches, нет→0+«ниша «X» отсутствует в score.yaml — 0»; size 1=0.3/2–3=0.6/≥4=1.0, NULL→0+«точки — нет данных о числе точек (0)»; reachability тел+месс=1.0/только одно=0.6/нет=0; socials (R12): live≥1→1.0, checked>0 и live=0→0.4, total=0→0, есть unchecked и live=0→0+«соцсети: проверены не все (живых A, мёртвых D, непроверенных U из M)». Множитель: !SiteYandex && !Site2gis → ×sp.Multiplier (R9). Value=Σ(признак×вес)×множитель×Scale, без клэмпа. Max = Scale×(множитель или 1)×Σ(весов) (R13). Why — части через ` · `, финал `· solvency {Value:.1f}/{Max:.0f}`. Tier: A ≥Work; B [Queue, Work); C <Queue или !HasPhone.

- [ ] **Step 1:** Тест-таблица (по реальному score.yaml):
  - Reviews=59, Rating=4.9, LastReviewAt=nil, Niche="", BranchCount=2, HasPhone=true, HasMessenger=false, SocialsTotal=2/ Live=1/ Checked=2, без сайта → Value==61.8 (допуск ±0.05), Max==115, Tier=="A", Why содержит «итог 61.8/115»-фрагмент `solvency 61.8/115`.
  - Тот же ввод + HasPhone=false → Tier=="C".
  - Reviews=59, Rating=4.9, остальные нули, без телефона → Value≈ (0.1775+0.1395)×1.15×100≈36.5, Tier=="C".
  - Границы: Value 45.0→B, 59.9→B, 60.0→A (подобрать Rating для точных Value при фиксированных прочих).
  - Соцсети: SocialsTotal=3, Live=0, Checked=3 → 0.4; SocialsTotal=3, Live=0, Checked=2 → 0 + предупреждение «проверены не все».
- [ ] **Step 2:** Падает.
- [ ] **Step 3:** Реализовать.
- [ ] **Step 4:** Зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): solvency — формула score.yaml, why, tier (R2/R9/R12/R13)`.

### Task 7: store — схема §8 + upsert-ы

**Files:**
- Create: `parser/v2/internal/store/store.go`, `schema.go`, `store_test.go`

**Interfaces:**
- Consumes: modernc.org/sqlite.
- Produces:
```go
type Org struct{ ID int64; RunID int64; Source, SourceID, Name, NameNorm, Address, AddressNorm, District string; Lat, Lon float64; Phones, Rubrics, Socials, Bookings []string; Rating float64; Reviews int; HasSite bool; SiteURL, CardURL string; DetailsFetched bool; FetchedAt time.Time; LastReviewAt *time.Time; BranchCount *int }
type Lead struct{ ID int64; RunID int64; Kind, Name, Niche string; Categories, Socials, Bookings []string; Address, District, Phone string; Rating float64; Reviews int; SiteYandex, Site2gis bool; YandexURL, TwogisURL string; Confidence float64; Score, Value float64; Tier, Why string; HasPhone bool; SentToTg bool /*всегда false*/; Fingerprint string; CreatedAt time.Time; Solvency float64; SolvencyWhy string; SocialsLive, SocialsChecked int; LastReviewAt *time.Time; BranchCount *int }
type Match struct{ YandexOrgID, TwogisOrgID int64; Confidence float64; Method, Status string }
type SiteCheck struct{ Key, Query, Status, URL string; CheckedAt time.Time }
type SocialCheck struct{ Key, Status string; CheckedAt time.Time } // status: alive|dead|unchecked
func Open(path string) (*Store, error) // создаёт схему §8: runs, jobs, orgs UNIQUE(source,source_id), matches UNIQUE(yandex_org_id,twogis_org_id), leads UNIQUE(fingerprint) + solvency NOT NULL DEFAULT 0, errors, site_checks UNIQUE(key), social_checks UNIQUE(key), leads_quarantine = схема leads
func (s *Store) UpsertOrg(o Org) error   // повторный вызов: строка одна, FetchedAt обновлён
func (s *Store) UpsertLead(l Lead) error
func (s *Store) UpsertMatch(m Match) error
func (s *Store) AddError(stage, source, ref, msg string) error
func (s *Store) SiteCheck(key string) (*SiteCheck, bool, error); func (s *Store) PutSiteCheck(c SiteCheck) error
func (s *Store) SocialCheck(key string) (*SocialCheck, bool, error); func (s *Store) PutSocialCheck(c SocialCheck) error
func (s *Store) Close() error
```

- [ ] **Step 1:** Тест на `t.TempDir()`-БД: Open→EnsureSchema (таблицы существуют, pragma foreign intact); двойной UpsertOrg одного (source, source_id) → COUNT=1, FetchedAt второй раз новее; UpsertLead с одним fingerprint дважды → COUNT=1; PutSiteCheck/PutSocialCheck → Get возвращает запись; leads.Solvency DEFAULT 0.
- [ ] **Step 2:** Падает.
- [ ] **Step 3:** Реализовать (SQL в schema.go одним файлом-строкой).
- [ ] **Step 4:** Зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): store — схема §8, UNIQUE-идемпотентность, кэши проверок`.

### Task 8: match — константы и score

**Files:**
- Create: `parser/v2/internal/match/match.go`, `match_test.go`

**Interfaces:**
- Consumes: `normalize.Similarity`, `normalize.DistanceMeters`, `store.Org`.
- Produces:
```go
var BrandKeys = []string{ /* 28 слов RECON §6 дословно */ }
type Result struct{ Confidence float64; Method, Status string }
func Score(a, b store.Org, coordMeters int, nameThreshold float64) Result
```
Методы/уверенности (RECON §1/§6): phone 0.98/matched; phone+near(≤500м) 0.85/matched; phone+far(≤2000м) 0.60/ambiguous; coords+name (≤coordMeters=40м, Similarity≥0.8) 0.93/matched; coords+weakname (≤40м, brand-key overlap) 0.84/has_site; name+near 0.72/ambiguous; address+name 0.95|0.80/has_site. Приоритет: phone > coords+name > coords+weakname > address+name > phone+near > name+near (спека §3). Нет пары → Confidence 0, Method "", Status "".

- [ ] **Step 1:** Тест-таблица: пары орг с известными полями → ожидаемые (Method, Confidence, Status); отдельно пороги: дистанция 40.1м при name≥0.8 → не coords+name; Similarity 0.79 → не coords+name.
- [ ] **Step 2:** Падает.
- [ ] **Step 3:** Реализовать.
- [ ] **Step 4:** Зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): match — таблица методов v1 (RECON §1/§6)`.

### Task 9: dedup — ключ сущности

**Files:**
- Create: `parser/v2/internal/dedup/dedup.go`, `dedup_test.go`

**Interfaces:**
- Consumes: `normalize.Fingerprint`.
- Produces: `func EntityKey(name, address string, phones []string) string` (= normalize.Fingerprint, R4) — отдельный пакет ради границы §10; других функций в Ф2 нет.

- [ ] **Step 1:** Тест: EntityKey на фикстуре Шоколада == v1-эталон `07642b7c…`; перестановка телефонов Аймеди не меняет ключ.
- [ ] **Step 2:** Падает → реализовать → зелёный, vet.
- [ ] **Step 3:** Commit `feat(v2): dedup — fingerprint-ключ сущности (R4)`.

### Task 10: sources — URL-билдеры и ref-форматы (R6)

**Files:**
- Create: `parser/v2/internal/sources/yandex/yandex.go`, `yandex_test.go`, `parser/v2/internal/sources/twogis/twogis.go`, `twogis_test.go`

**Interfaces:**
- Produces:
```go
// yandex
func ListURL(region, citySlug, query string, page int) string // https://yandex.ru/maps/{region}/{citySlug}/search/{query}/?page={n}
func ListJobRef(rubric string, query string, page int) string  // query=="" → "rubric#page", иначе "rubric@query#page" (R6)
func DetailURL(slug, id string) string                          // https://yandex.ru/maps/org/{slug}/{id}/
// twogis
func ListURL(citySlug, rubric string, page int) string // page>1 → https://2gis.ru/{citySlug}/search/{rubric}/page/{n}, иначе без суффикса
func DetailURL(citySlug, sourceID string) string       // https://2gis.ru/{citySlug}/firm/{sourceID}
```
Парсинг HTML (ParseList/ParseDetail) — Ф3: в Ф2 не создавать.

- [ ] **Step 1:** Тесты: ListURL точные строки (region 43, kazan, «барбершоп», page 2 → `https://yandex.ru/maps/43/kazan/search/барбершоп/?page=2`); twogis ListURL page 1 без суффикса, page 2 c `/page/2`; ListJobRef оба вида R6; URL-encoding запроса — `%20` или `+`? — решить: `url.QueryEscape` (безопасный выбор v2, отметить комментарием).
- [ ] **Step 2:** Падает → реализовать → зелёный, vet.
- [ ] **Step 3:** Commit `feat(v2): sources — URL-шаблоны v1 и форматы джобов R6`.

### Task 11: verify — билдеры query/key + типы

**Files:**
- Create: `parser/v2/internal/verify/verify.go`, `verify_test.go`

**Interfaces:**
- Consumes: `normalize` (сортировка телефонов).
- Produces:
```go
func Query(name string, phones []string) string // "{name} {+7 XXX XXX-XX-XX}" из sortedPhones[0]; без телефона → "{name}" (§11a)
func FormatPhone(p string) string               // "7XXXXXXXXXX" → "+7 XXX XXX-XX-XX"; иначе ""
func Key(s string) string                       // hex(sha256(s)[:16]) — 32 символа (R1)
```
Сетевые проверки (DDG Lite, socials) — Ф4+: не создавать.

- [ ] **Step 1:** Тесты: `Query("Межрегиональный клинико-диагностический центр", []string{"78432911016","78432911023",…})` → `"Межрегиональный клинико-диагностический центр +7 843 291-10-16"` (эталон site_checks.query, RECON §1); `FormatPhone("78432911016")`→`"+7 843 291-10-16"`; `Key` — 32 hex-символа, стабильный для одинаковой строки.
- [ ] **Step 2:** Падает → реализовать → зелёный, vet.
- [ ] **Step 3:** Commit `feat(v2): verify — query/key по R1/§11a (сеть — Ф4)`.

### Task 12: export — контракт заголовков + status-JSON

**Files:**
- Create: `parser/v2/internal/export/export.go`, `export_test.go`

**Interfaces:**
- Consumes: `store.Lead`.
- Produces:
```go
var CSVHeader = []string{ /* 24 колонки: 22 v1 (RECON §9) + last_review_at + branch_count, порядок §7 */ }
var FileNames = []string{ /* leads.csv, tier_a.csv, tier_b.csv, tier_c.csv, single_source.csv, incomplete.csv, all_leads.csv, errors.csv, ambiguous.csv, leads.json, leads.jsonl, site_briefs.jsonl, summary.json */ }
type Status struct { // R8: JSON-вывод status CLI
    City, Status, StartedAt string; FinishedAt *string
    Stats struct{ Orgs, OrgsYandex, Orgs2gis, Details, Leads, Incomplete, Single, TierA, TierB, TierC, SentTg, PendingJobs, FailedJobs int; SiteChecks map[string]int; SocialChecks map[string]int }
}
```
Генерация файлов — Ф5+: в Ф2 только константы и тип (записи файлов нет).

- [ ] **Step 1:** Тесты: len(CSVHeader)==24; CSVHeader[0:22] дословно == эталонной шапке RECON §9 (`name;niche;categories;address;district;phone;socials;bookings;rating;reviews;tier;why;site_yandex;site_2gis;yandex_url;2gis_url;confidence;score;value;kind;solvency;solvency_why` — вшить строку в тест, эталонные файлы в тестах не читать); csvHeader[22:24]==["last_review_at","branch_count"]; json.Marshal(Status) содержит ключи `city`,`stats`,`site_checks`,`social_checks` и `sent_tg:0`.
- [ ] **Step 2:** Падает → реализовать → зелёный, vet.
- [ ] **Step 3:** Commit `feat(v2): export — контракт 24 колонок и status-JSON (R8)`.

### Task 13: финальный проход

**Files:** без новых.

- [ ] **Step 1:** `go build ./...`, `go vet ./...`, `go test ./...` — всё зелёное; `gofmt -l .` пусто.
- [ ] **Step 2:** Сверка: пакетов из §10 нет только `internal/sources/*/ParseList/ParseDetail` (Ф3), verify/export runtime-части (Ф4/Ф5) — зафиксировать в комментарии плана (этот файл, секция ниже).
- [ ] **Step 3:** Commit `chore(v2): Ф2 каркас собран, тесты зелёные` (если остались незакоммиченные правки).

**Границы Ф2 (что НЕ входит):** ParseList/ParseDetail обоих источников (Ф3), HTTP-клиент/verify-сеть/robots (Ф4), экспорт файлов и golden-тесты §12c (Ф5), пайплайн run и CLI-команды целиком (Ф6), приёмка §13 (Ф7).
