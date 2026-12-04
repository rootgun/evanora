## Commits
0c09f41 docs(v2): ╨┐╨╗╨░╨╜ ╨ñ2 ΓÇö ╨╕╤ü╨┐╤Ç╨░╨▓╨╗╨╡╨╜╨░ ╨╛╨┐╨╡╤ç╨░╤é╨║╨░ ╤ä╨╕╨║╤ü╤é╤â╤Ç╤ï Phone (RECON ┬º2)
30b468c fix(v2): ╤ä╨╕╨╜╨░╨╗╤î╨╜╨░╤Å ╨▓╨╛╨╗╨╜╨░ ╤Ç╨╡╨▓╤î╤Ä ╨ñ2 (I1-I4, M2, M4)

## Stat
 .../plans/2026-12-01-parser-v2-skeleton.md         | 324 +++++++++++++++++++++
 parser/v2/internal/config/config.go                |  11 +-
 parser/v2/internal/config/config_test.go           |  42 ++-
 parser/v2/internal/dedup/dedup_test.go             |  16 +
 parser/v2/internal/normalize/normalize.go          |  15 +-
 parser/v2/internal/normalize/normalize_test.go     |  21 ++
 parser/v2/internal/store/store.go                  |  36 ++-
 parser/v2/internal/store/store_test.go             |  84 ++++++
 parser/v2/internal/threshold/threshold.go          |  16 +-
 parser/v2/internal/threshold/threshold_test.go     |  20 +-
 parser/v2/internal/verify/verify.go                |  25 +-
 parser/v2/internal/verify/verify_test.go           |   8 +
 12 files changed, 580 insertions(+), 38 deletions(-)

## Diff
diff --git a/docs/superpowers/plans/2026-12-01-parser-v2-skeleton.md b/docs/superpowers/plans/2026-12-01-parser-v2-skeleton.md
new file mode 100644
index 0000000..f308024
--- /dev/null
+++ b/docs/superpowers/plans/2026-12-01-parser-v2-skeleton.md
@@ -0,0 +1,324 @@
+# Parser v2 — каркас (Ф2) Implementation Plan
+
+> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.
+
+**Goal:** Каркас `parser/v2/` по V2-SPEC §10: все пакеты существуют, компилируются и покрыты тестами там, где спека/RECON задают поведение полностью (normalize, threshold, score, solvency, store, match, URL-билдеры, verify-билдеры); парсинг HTML источников, verify по сети и экспорты — Ф3+, здесь только контракты.
+
+**Architecture:** Модуль `evanora/parser/v2`, только stdlib + modernc.org/sqlite + gopkg.in/yaml.v3. Чистая логика (normalize/solvency/match) — без I/O, тестируется на фикстурах из эталонной БД. Хранение — SQLite-схема §8 спеки с глобальными UNIQUE. CLI — тонкая обёртка.
+
+**Tech Stack:** Go 1.27.4 (установлен: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` — go может отсутствовать в PATH текущего процесса, вызывать по полному пути), modernc.org/sqlite, gopkg.in/yaml.v3.
+
+**Spec:** `docs/V2-SPEC.md` (авторитет) + `docs/RECON.md` §2/§5/§6 (точные алгоритмы v1) + `docs/DECISIONS.md` (R1–R14). Читать обе перед задачей.
+
+## Global Constraints
+
+- Модуль `evanora/parser/v2`, go.mod: `go 1.27`. Зависимости ТОЛЬКО: `modernc.org/sqlite`, `gopkg.in/yaml.v3`. Запрещены: golang.org/x/net/html и goquery (отложено до Ф3), colly, chromedp/playwright, любые Telegram SDK.
+- Эталоны не трогать: `parser/data/scraper.db`, `parser/data/export/*`, `parser/scraper`, `parser/config.yaml` (живой конфиг v1), `parser/postproc/`. Новый код — только в `parser/v2/**`.
+- Тесты без сети и без эталонной БД: чистые функции + временные каталоги (`t.TempDir()`).
+- fingerprint = hex(sha256(fpSource)[0:16]) — 32 hex-символа; v2-канонизация R4: `sortedPhones[0]` (лексикографический минимум нормализованных телефонов) — для fingerprint и verify-query (R10).
+- tier: A ≥ work(60), B [45, 60), C < queue(45) или нет телефона; solvency 0..115, без клэмпа; score = value = solvency (R2).
+- `sent_to_tg` всегда 0, `sent_at` — NULL только в БД (R11); `district` — всегда `''` (R10).
+- Комментарии и why-строки — русский (AGENTS.md); идентификаторы — английские.
+- Каждый таск заканчивается: `gofmt -l .` пусто, `go vet ./...` чисто, тесты таска зелёные, commit в main (локально, без push).
+
+## Review Focus
+
+1. **Ветки Phone** (RECON §2): `89033052390`→`79033052390`; `779625627086`→`79625627086`; `7903305239`→`77903305239` (10 цифр → «7»+номер); `9033052390`→`79033052390`; мусор→`""`. Тест — Task 3. (Опечатка брифа «`7903305239`→`79033052390`» исправлена: 21→10 значащих цифр не даёт 11-значный номер; фактические векторы — normalize_test.go.)
+2. **Границы tier на float**: 44.9→C, 45.0→B, 59.9→B, 60.0→A; без телефона — всегда C при любом solvency. Тест — Task 6.
+3. **score.yaml без признака/с пустой niches**: отсутствующий признак → вес 0 без ошибки; пустая niches → предупреждение один раз. Тест — Task 5.
+4. **Идемпотентность store**: повторный upsert orgs/leads не создаёт дублей, `fetched_at` обновляется. Тест — Task 7.
+5. **Similarity — выбор v2** (формула v1 не восстановлена): нормированное расстояние Левенштейна; отклонение задокументировать комментарием «выбор v2, сверка на Ф7 в PARITY». Пороги 0.8/0.5/0.6/0.65/500м/2000м — из констант. Тест — Task 8.
+
+---
+
+### Task 1: Модуль, main, CLI-каркас
+
+**Files:**
+- Create: `parser/v2/go.mod`, `parser/v2/main.go`, `parser/v2/internal/cli/cli.go`, `parser/v2/internal/cli/cli_test.go`
+
+**Interfaces:**
+- Produces: `cli.Main(args []string) int` — парсит `-config`, команды `run|status|recompute|export`, флаги `-run N`, `-rubric ...`, `-source yandex|2gis|both`, `-max-pages N`, `-min-reviews N`; неизвестная команда → код 2, usage в stderr. Пока команды возвращают заглушку «Ф3+: не реализовано» с кодом 3. `main.go` — `os.Exit(cli.Main(os.Args[1:]))`.
+
+- [ ] **Step 1:** Тест: `cli.Main([]string{"status", "-config", "x.yaml"})` возвращает 3 без паники; `cli.Main([]string{"bogus"})` возвращает 2.
+- [ ] **Step 2:** Запустить тест — падает (пакета нет).
+- [ ] **Step 3:** Реализовать: go.mod (`module evanora/parser/v2`, `go 1.27`, deps `modernc.org/sqlite`, `gopkg.in/yaml.v3`), cli.Main, main.go. `go mod tidy`.
+- [ ] **Step 4:** `go test ./...` зелёный, `go vet ./...` чисто.
+- [ ] **Step 5:** Commit `feat(v2): каркас модуля и CLI`.
+
+### Task 2: config + parser/v2/config.yaml
+
+**Files:**
+- Create: `parser/v2/internal/config/config.go`, `config_test.go`, `parser/v2/config.yaml`
+
+**Interfaces:**
+- Produces:
+```go
+type Config struct {
+    City, CitySlug, YandexRegion, UserAgent, ScorePath string
+    Districts []string
+    Niches map[string][]string // ниша → рубрики
+    Sources struct{ Yandex, Twogis bool }
+    Filters struct{ MinReviews int; MinRating float64; MaxPages int; IgnoreBookingSites bool }
+    Domains struct{ Booking, Socials, IgnoreSite []string }
+    Rate struct{ DelayMS, JitterMS, TimeoutMS, Retries int; Robots bool }
+    Verify struct{ Enabled bool; DelayMS, TimeoutMS, MaxPerRun, CacheDays int }
+    Matching struct{ CoordMeters int; NameThreshold float64 }
+    Storage struct{ DB, ExportDir string }
+}
+func Load(path string) (*Config, []string, error) // warnings: игнорируемые секции
+```
+- `parser/v2/config.yaml` = копия значений `parser/config.yaml` + добавления §9 спеки: `rate.robots: true`, `domains:` (booking 7, socials 15, ignore_site 66 — списки дословно из V2-SPEC §9), `storage.db: "../data/v2.db"`, `storage.export_dir: "../data/export-v2"`, `score_path: "../../score.yaml"`. Пути storage/score_path разрешаются относительно каталога конфига. Файл `parser/config.yaml` НЕ менять.
+
+- [ ] **Step 1:** Тест: Load на `parser/v2/config.yaml` → City/MinReviews/MaxPages/Domains заполнены; warnings содержат `browser`, `telegram`, `raw_jsonl`, `tier_a_score`, `niche_value` (секции есть в конфиге v1 и игнорируются по §2 спеки).
+- [ ] **Step 2:** Запустить — падает.
+- [ ] **Step 3:** Реализовать Load (yaml.v3) + создать config.yaml (значения сверить с `parser/config.yaml` чтением, не копированием файла вслепую).
+- [ ] **Step 4:** Тест зелёный, vet чисто.
+- [ ] **Step 5:** Commit `feat(v2): config + конфиг v2 с domains/robots (§9)`.
+
+### Task 3: normalize — формулы v1 (RECON §2/§5) + R4
+
+**Files:**
+- Create: `parser/v2/internal/normalize/normalize.go`, `normalize_test.go`
+
+**Interfaces:**
+- Produces:
+```go
+func Name(s string) string            // RECON §2: TrimSpace→lower→ё→е→«»"'`→пробел→не-буква/цифра→пробел→Fields→стоп-слова→Join→\s+→" "
+func Address(s string) string        // RECON §2: как Name, но перед посимвольной чисткой 24 пары-синонима→пробел (список в RECON §2)
+func Phone(s string) string          // RECON §2: \D+→""; 11 цифр и первая 7|8→7+хвост10; 12 и «77»→срез первой; 10→7+номер; иначе ""
+func Phones(raw string) []string     // Split ", " → Phone каждое, пустые выбросить
+func Unique(ss []string) []string
+func Similarity(a, b string) float64 // выбор v2: 1 - levenshtein/maxLen (см. Review Focus 5)
+func Fingerprint(name, address string, phones []string) string // R4: firstPhone = min(Phones) лексикографически
+func FingerprintV1(name, address, firstPhoneRaw string) string // v1-паритет: первый телефон источника
+func LinkKind(host string, booking, socials, ignoreSite []string) Kind // Kind: KindBooking|KindSocial|KindIgnore|KindOwn (RECON §5: точный хост или *.{домен})
+func HostOf(rawURL string) string
+func DistanceMeters(lat1, lon1, lat2, lon2 float64) float64
+func Clean(s string) string
+```
+Стоп-слова Name: `ооо оао зао пао ао ип нко фгуп муп гуп`.
+
+- [ ] **Step 1:** Тест-фикстуры (значения из эталонной БД, дословно):
+  - `Name("Шоколад")`→`"шоколад"`; `Name("ООО Ёлка")`→`"елка"`.
+  - `Address("Улица Адоратского, 27, Казань")` == `Address("ул. Адоратского, 27")` == `"адоратского 27"`; `Address("ул. Салиха Батыева, 17, офис 1007")`→`"салиха батыева 17 офис 1007"`.
+  - Phone-ветки: `"89033052390"`→`"79033052390"`, `"779625627086"`→`"79625627086"`, `"7903305239"`→`"77903305239"` (10 цифр → «7»+номер), `"9033052390"`→`"79033052390"`, `"abc"`→`""`.
+  - `FingerprintV1("Шоколад", "ул. Салиха Батыева, 17, офис 1007", "79172349313")`→`"07642b7cd6593a38a1a1652afbb1a0e0"`; `FingerprintV1("Aitan Babayeva", "Улица Адоратского, 27, Казань", "79179259436")`→`"bbffa0a86025abcf774df266278ce06f"`; то же имя/адрес, firstPhone `"79625627086"`→`"56d9860a557fcfc4033118acb23decb5"`.
+  - R4: `Fingerprint` от Аймеди (`phones = "79297614777, 79033052390"`): перестановка телефонов в строке НЕ меняет результат; результат != `FingerprintV1(..., "79297614777")` (v1-эталон `0b0a903a87c6057684bff5bb6aca2fa5`); для Шоколада (один телефон) `Fingerprint` == v1-эталон.
+  - `LinkKind("yclients.com", …)`→booking; `("vk.com",…)`→social; `("2gis.ru",…)`→ignore; `("my-salon-kzn.ru",…)`→own; `("foo.yclients.com",…)`→booking (суффикс).
+  - `DistanceMeters` одинаковых точек → 0; ~40 м при ~0.00036° широты.
+- [ ] **Step 2:** Запустить — падает.
+- [ ] **Step 3:** Реализовать по RECON §2/§5; юникод-категории — `unicode.IsLetter/IsDigit`.
+- [ ] **Step 4:** Тест зелёный, vet чисто.
+- [ ] **Step 5:** Commit `feat(v2): normalize — формулы v1 + канонизация R4`.
+
+### Task 4: threshold
+
+**Files:**
+- Create: `parser/v2/internal/threshold/threshold.go`, `threshold_test.go`
+
+**Interfaces:**
+- Produces: `func Pass(reviews int, rating float64, minReviews int, minRating float64) bool` (обе границы включительные, R5); `func RejectReason(reviews int, rating float64, minReviews int, minRating float64) string` (пусто, если Pass; иначе причина по-русски).
+
+- [ ] **Step 1:** Тест-таблица на min 50/4.0: (50,4.0)→true; (49,4.0)→false; (50,3.99)→false; (100,5.0)→true; (0,0)→false.
+- [ ] **Step 2:** Падает.
+- [ ] **Step 3:** Реализовать.
+- [ ] **Step 4:** Зелёный, vet.
+- [ ] **Step 5:** Commit `feat(v2): threshold.Pass — единый порог R5`.
+
+### Task 5: score — чтение score.yaml
+
+**Files:**
+- Create: `parser/v2/internal/score/score.go`, `score_test.go`
+
+**Interfaces:**
+- Consumes: файл `score.yaml` в корне репо (не менять).
+- Produces:
+```go
+type Spec struct {
+    Features map[string]float64 // вес по имени признака
+    Multiplier float64          // no_own_site
+    Scale float64
+    Work, Queue float64          // thresholds
+    Niches map[string]float64
+    NichesEmpty bool
+}
+func Load(path string) (*Spec, []string, error) // warnings
+func (s *Spec) Weight(name string) float64      // признака нет → 0
+```
+
+- [ ] **Step 1:** Тест: Load реального `score.yaml` → Weight("reviews")==0.25, Weight("bogus")==0, Multiplier==1.15, Scale==100, Work==60, Queue==45, NichesEmpty==true; Load временного yaml без `features.freshness` → Weight("freshness")==0; Load yaml с `niches: {barbershop: 0.6}` → Niches["barbershop"]==0.6.
+- [ ] **Step 2:** Падает.
+- [ ] **Step 3:** Реализовать (yaml.v3).
+- [ ] **Step 4:** Зелёный, vet.
+- [ ] **Step 5:** Commit `feat(v2): score.Load — веса score.yaml по имени`.
+
+### Task 6: solvency — формула §6, why, tier
+
+**Files:**
+- Create: `parser/v2/internal/solvency/solvency.go`, `solvency_test.go`
+
+**Interfaces:**
+- Consumes: `score.Spec` (Task 5).
+- Produces:
+```go
+type Input struct {
+    Reviews int; Rating float64
+    LastReviewAt *time.Time
+    Niche string
+    BranchCount *int
+    HasPhone, HasMessenger bool
+    SocialsTotal, SocialsLive, SocialsChecked int // checked = alive+dead (R12/П5)
+    SiteYandex, Site2gis bool
+}
+type Result struct { Value float64; Tier string; Why string; Max float64 }
+func Compute(in Input, sp *score.Spec, now time.Time) Result
+```
+Признаки §6: reviews `log10(n)/2.5` потолок 1.0; rating `(r−3.5)/1.5` без клэмпа; freshness ≤30д=1.0/≤90=0.6/≤180=0.3/иначе 0, NULL→0+«свежесть — нет данных о дате последнего отзыва (0)»; niche из sp.Niches, нет→0+«ниша «X» отсутствует в score.yaml — 0»; size 1=0.3/2–3=0.6/≥4=1.0, NULL→0+«точки — нет данных о числе точек (0)»; reachability тел+месс=1.0/только одно=0.6/нет=0; socials (R12): live≥1→1.0, checked>0 и live=0→0.4, total=0→0, есть unchecked и live=0→0+«соцсети: проверены не все (живых A, мёртвых D, непроверенных U из M)». Множитель: !SiteYandex && !Site2gis → ×sp.Multiplier (R9). Value=Σ(признак×вес)×множитель×Scale, без клэмпа. Max = Scale×(множитель или 1)×Σ(весов) (R13). Why — части через ` · `, финал `· solvency {Value:.1f}/{Max:.0f}`. Tier: A ≥Work; B [Queue, Work); C <Queue или !HasPhone.
+
+- [ ] **Step 1:** Тест-таблица (по реальному score.yaml):
+  - Reviews=59, Rating=4.9, LastReviewAt=nil, Niche="", BranchCount=2, HasPhone=true, HasMessenger=false, SocialsTotal=2/ Live=1/ Checked=2, без сайта → Value==61.8 (допуск ±0.05), Max==115, Tier=="A", Why содержит «итог 61.8/115»-фрагмент `solvency 61.8/115`.
+  - Тот же ввод + HasPhone=false → Tier=="C".
+  - Reviews=59, Rating=4.9, остальные нули, без телефона → Value≈ (0.1775+0.1395)×1.15×100≈36.5, Tier=="C".
+  - Границы: Value 45.0→B, 59.9→B, 60.0→A (подобрать Rating для точных Value при фиксированных прочих).
+  - Соцсети: SocialsTotal=3, Live=0, Checked=3 → 0.4; SocialsTotal=3, Live=0, Checked=2 → 0 + предупреждение «проверены не все».
+- [ ] **Step 2:** Падает.
+- [ ] **Step 3:** Реализовать.
+- [ ] **Step 4:** Зелёный, vet.
+- [ ] **Step 5:** Commit `feat(v2): solvency — формула score.yaml, why, tier (R2/R9/R12/R13)`.
+
+### Task 7: store — схема §8 + upsert-ы
+
+**Files:**
+- Create: `parser/v2/internal/store/store.go`, `schema.go`, `store_test.go`
+
+**Interfaces:**
+- Consumes: modernc.org/sqlite.
+- Produces:
+```go
+type Org struct{ ID int64; RunID int64; Source, SourceID, Name, NameNorm, Address, AddressNorm, District string; Lat, Lon float64; Phones, Rubrics, Socials, Bookings []string; Rating float64; Reviews int; HasSite bool; SiteURL, CardURL string; DetailsFetched bool; FetchedAt time.Time; LastReviewAt *time.Time; BranchCount *int }
+type Lead struct{ ID int64; RunID int64; Kind, Name, Niche string; Categories, Socials, Bookings []string; Address, District, Phone string; Rating float64; Reviews int; SiteYandex, Site2gis bool; YandexURL, TwogisURL string; Confidence float64; Score, Value float64; Tier, Why string; HasPhone bool; SentToTg bool /*всегда false*/; Fingerprint string; CreatedAt time.Time; Solvency float64; SolvencyWhy string; SocialsLive, SocialsChecked int; LastReviewAt *time.Time; BranchCount *int }
+type Match struct{ YandexOrgID, TwogisOrgID int64; Confidence float64; Method, Status string }
+type SiteCheck struct{ Key, Query, Status, URL string; CheckedAt time.Time }
+type SocialCheck struct{ Key, Status string; CheckedAt time.Time } // status: alive|dead|unchecked
+func Open(path string) (*Store, error) // создаёт схему §8: runs, jobs, orgs UNIQUE(source,source_id), matches UNIQUE(yandex_org_id,twogis_org_id), leads UNIQUE(fingerprint) + solvency NOT NULL DEFAULT 0, errors, site_checks UNIQUE(key), social_checks UNIQUE(key), leads_quarantine = схема leads
+func (s *Store) UpsertOrg(o Org) error   // повторный вызов: строка одна, FetchedAt обновлён
+func (s *Store) UpsertLead(l Lead) error
+func (s *Store) UpsertMatch(m Match) error
+func (s *Store) AddError(stage, source, ref, msg string) error
+func (s *Store) SiteCheck(key string) (*SiteCheck, bool, error); func (s *Store) PutSiteCheck(c SiteCheck) error
+func (s *Store) SocialCheck(key string) (*SocialCheck, bool, error); func (s *Store) PutSocialCheck(c SocialCheck) error
+func (s *Store) Close() error
+```
+
+- [ ] **Step 1:** Тест на `t.TempDir()`-БД: Open→EnsureSchema (таблицы существуют, pragma foreign intact); двойной UpsertOrg одного (source, source_id) → COUNT=1, FetchedAt второй раз новее; UpsertLead с одним fingerprint дважды → COUNT=1; PutSiteCheck/PutSocialCheck → Get возвращает запись; leads.Solvency DEFAULT 0.
+- [ ] **Step 2:** Падает.
+- [ ] **Step 3:** Реализовать (SQL в schema.go одним файлом-строкой).
+- [ ] **Step 4:** Зелёный, vet.
+- [ ] **Step 5:** Commit `feat(v2): store — схема §8, UNIQUE-идемпотентность, кэши проверок`.
+
+### Task 8: match — константы и score
+
+**Files:**
+- Create: `parser/v2/internal/match/match.go`, `match_test.go`
+
+**Interfaces:**
+- Consumes: `normalize.Similarity`, `normalize.DistanceMeters`, `store.Org`.
+- Produces:
+```go
+var BrandKeys = []string{ /* 28 слов RECON §6 дословно */ }
+type Result struct{ Confidence float64; Method, Status string }
+func Score(a, b store.Org, coordMeters int, nameThreshold float64) Result
+```
+Методы/уверенности (RECON §1/§6): phone 0.98/matched; phone+near(≤500м) 0.85/matched; phone+far(≤2000м) 0.60/ambiguous; coords+name (≤coordMeters=40м, Similarity≥0.8) 0.93/matched; coords+weakname (≤40м, brand-key overlap) 0.84/has_site; name+near 0.72/ambiguous; address+name 0.95|0.80/has_site. Приоритет: phone > coords+name > coords+weakname > address+name > phone+near > name+near (спека §3). Нет пары → Confidence 0, Method "", Status "".
+
+- [ ] **Step 1:** Тест-таблица: пары орг с известными полями → ожидаемые (Method, Confidence, Status); отдельно пороги: дистанция 40.1м при name≥0.8 → не coords+name; Similarity 0.79 → не coords+name.
+- [ ] **Step 2:** Падает.
+- [ ] **Step 3:** Реализовать.
+- [ ] **Step 4:** Зелёный, vet.
+- [ ] **Step 5:** Commit `feat(v2): match — таблица методов v1 (RECON §1/§6)`.
+
+### Task 9: dedup — ключ сущности
+
+**Files:**
+- Create: `parser/v2/internal/dedup/dedup.go`, `dedup_test.go`
+
+**Interfaces:**
+- Consumes: `normalize.Fingerprint`.
+- Produces: `func EntityKey(name, address string, phones []string) string` (= normalize.Fingerprint, R4) — отдельный пакет ради границы §10; других функций в Ф2 нет.
+
+- [ ] **Step 1:** Тест: EntityKey на фикстуре Шоколада == v1-эталон `07642b7c…`; перестановка телефонов Аймеди не меняет ключ.
+- [ ] **Step 2:** Падает → реализовать → зелёный, vet.
+- [ ] **Step 3:** Commit `feat(v2): dedup — fingerprint-ключ сущности (R4)`.
+
+### Task 10: sources — URL-билдеры и ref-форматы (R6)
+
+**Files:**
+- Create: `parser/v2/internal/sources/yandex/yandex.go`, `yandex_test.go`, `parser/v2/internal/sources/twogis/twogis.go`, `twogis_test.go`
+
+**Interfaces:**
+- Produces:
+```go
+// yandex
+func ListURL(region, citySlug, query string, page int) string // https://yandex.ru/maps/{region}/{citySlug}/search/{query}/?page={n}
+func ListJobRef(rubric string, query string, page int) string  // query=="" → "rubric#page", иначе "rubric@query#page" (R6)
+func DetailURL(slug, id string) string                          // https://yandex.ru/maps/org/{slug}/{id}/
+// twogis
+func ListURL(citySlug, rubric string, page int) string // page>1 → https://2gis.ru/{citySlug}/search/{rubric}/page/{n}, иначе без суффикса
+func DetailURL(citySlug, sourceID string) string       // https://2gis.ru/{citySlug}/firm/{sourceID}
+```
+Парсинг HTML (ParseList/ParseDetail) — Ф3: в Ф2 не создавать.
+
+- [ ] **Step 1:** Тесты: ListURL точные строки (region 43, kazan, «барбершоп», page 2 → `https://yandex.ru/maps/43/kazan/search/барбершоп/?page=2`); twogis ListURL page 1 без суффикса, page 2 c `/page/2`; ListJobRef оба вида R6; URL-encoding запроса — `%20` или `+`? — решить: `url.QueryEscape` (безопасный выбор v2, отметить комментарием).
+- [ ] **Step 2:** Падает → реализовать → зелёный, vet.
+- [ ] **Step 3:** Commit `feat(v2): sources — URL-шаблоны v1 и форматы джобов R6`.
+
+### Task 11: verify — билдеры query/key + типы
+
+**Files:**
+- Create: `parser/v2/internal/verify/verify.go`, `verify_test.go`
+
+**Interfaces:**
+- Consumes: `normalize` (сортировка телефонов).
+- Produces:
+```go
+func Query(name string, phones []string) string // "{name} {+7 XXX XXX-XX-XX}" из sortedPhones[0]; без телефона → "{name}" (§11a)
+func FormatPhone(p string) string               // "7XXXXXXXXXX" → "+7 XXX XXX-XX-XX"; иначе ""
+func Key(s string) string                       // hex(sha256(s)[:16]) — 32 символа (R1)
+```
+Сетевые проверки (DDG Lite, socials) — Ф4+: не создавать.
+
+- [ ] **Step 1:** Тесты: `Query("Межрегиональный клинико-диагностический центр", []string{"78432911016","78432911023",…})` → `"Межрегиональный клинико-диагностический центр +7 843 291-10-16"` (эталон site_checks.query, RECON §1); `FormatPhone("78432911016")`→`"+7 843 291-10-16"`; `Key` — 32 hex-символа, стабильный для одинаковой строки.
+- [ ] **Step 2:** Падает → реализовать → зелёный, vet.
+- [ ] **Step 3:** Commit `feat(v2): verify — query/key по R1/§11a (сеть — Ф4)`.
+
+### Task 12: export — контракт заголовков + status-JSON
+
+**Files:**
+- Create: `parser/v2/internal/export/export.go`, `export_test.go`
+
+**Interfaces:**
+- Consumes: `store.Lead`.
+- Produces:
+```go
+var CSVHeader = []string{ /* 24 колонки: 22 v1 (RECON §9) + last_review_at + branch_count, порядок §7 */ }
+var FileNames = []string{ /* leads.csv, tier_a.csv, tier_b.csv, tier_c.csv, single_source.csv, incomplete.csv, all_leads.csv, errors.csv, ambiguous.csv, leads.json, leads.jsonl, site_briefs.jsonl, summary.json */ }
+type Status struct { // R8: JSON-вывод status CLI
+    City, Status, StartedAt string; FinishedAt *string
+    Stats struct{ Orgs, OrgsYandex, Orgs2gis, Details, Leads, Incomplete, Single, TierA, TierB, TierC, SentTg, PendingJobs, FailedJobs int; SiteChecks map[string]int; SocialChecks map[string]int }
+}
+```
+Генерация файлов — Ф5+: в Ф2 только константы и тип (записи файлов нет).
+
+- [ ] **Step 1:** Тесты: len(CSVHeader)==24; CSVHeader[0:22] дословно == эталонной шапке RECON §9 (`name;niche;categories;address;district;phone;socials;bookings;rating;reviews;tier;why;site_yandex;site_2gis;yandex_url;2gis_url;confidence;score;value;kind;solvency;solvency_why` — вшить строку в тест, эталонные файлы в тестах не читать); csvHeader[22:24]==["last_review_at","branch_count"]; json.Marshal(Status) содержит ключи `city`,`stats`,`site_checks`,`social_checks` и `sent_tg:0`.
+- [ ] **Step 2:** Падает → реализовать → зелёный, vet.
+- [ ] **Step 3:** Commit `feat(v2): export — контракт 24 колонок и status-JSON (R8)`.
+
+### Task 13: финальный проход
+
+**Files:** без новых.
+
+- [ ] **Step 1:** `go build ./...`, `go vet ./...`, `go test ./...` — всё зелёное; `gofmt -l .` пусто.
+- [ ] **Step 2:** Сверка: пакетов из §10 нет только `internal/sources/*/ParseList/ParseDetail` (Ф3), verify/export runtime-части (Ф4/Ф5) — зафиксировать в комментарии плана (этот файл, секция ниже).
+- [ ] **Step 3:** Commit `chore(v2): Ф2 каркас собран, тесты зелёные` (если остались незакоммиченные правки).
+
+**Границы Ф2 (что НЕ входит):** ParseList/ParseDetail обоих источников (Ф3), HTTP-клиент/verify-сеть/robots (Ф4), экспорт файлов и golden-тесты §12c (Ф5), пайплайн run и CLI-команды целиком (Ф6), приёмка §13 (Ф7).
diff --git a/parser/v2/internal/config/config.go b/parser/v2/internal/config/config.go
index 7922904..c3bdb71 100644
--- a/parser/v2/internal/config/config.go
+++ b/parser/v2/internal/config/config.go
@@ -194,17 +194,24 @@ func (r *rawConfig) warnings() []string {
 	add(r.Storage.RawJSONL != nil, "storage.raw_jsonl: игнорируется в v2")
 	add(r.Quality.TierAScore != nil, "quality.tier_a_score: игнорируется в v2, tier считается по score.yaml.thresholds")
 	add(r.Quality.TierBScore != nil, "quality.tier_b_score: игнорируется в v2, tier считается по score.yaml.thresholds")
 	add(len(r.Quality.NicheValue) > 0, "quality.niche_value: игнорируется в v2, solvency считается строго по score.yaml")
 	add(r.Quality.TelegramLimit != nil, "quality.telegram_limit: не переносится в v2 (Telegram отсутствует)")
 	add(r.Quality.MaxSharedPhone != nil, "quality.max_shared_phone: не переносится в v2 (Telegram отсутствует)")
 	return w
 }
 
 // resolvePath разрешает путь p относительно каталога конфига base.
-// Пустое значение и абсолютный путь возвращаются как есть.
+// База приводится к абсолютному виду (filepath.Abs): результат не зависит от
+// текущего рабочего каталога процесса. Пустое значение и абсолютный путь
+// возвращаются как есть.
 func resolvePath(base, p string) string {
 	if p == "" || filepath.IsAbs(p) {
 		return p
 	}
-	return filepath.Join(base, p)
+	joined := filepath.Join(base, p)
+	abs, err := filepath.Abs(joined)
+	if err != nil {
+		return joined
+	}
+	return abs
 }
diff --git a/parser/v2/internal/config/config_test.go b/parser/v2/internal/config/config_test.go
index bac165d..ad58c5d 100644
--- a/parser/v2/internal/config/config_test.go
+++ b/parser/v2/internal/config/config_test.go
@@ -102,29 +102,33 @@ func TestLoadV2Config(t *testing.T) {
 		{cfg.Domains.Booking, "yclients.com"},
 		{cfg.Domains.Socials, "t.me"},
 		{cfg.Domains.IgnoreSite, "2gis.ru"},
 		{cfg.Domains.IgnoreSite, "nums.ru"},
 	} {
 		if !contains(c.list, c.want) {
 			t.Errorf("в списке доменов нет %q: %v", c.want, c.list)
 		}
 	}
 
-	// storage и score_path разрешены относительно каталога конфига.
-	base := filepath.Dir(path)
-	if want := filepath.Join(base, "../data/v2.db"); cfg.Storage.DB != want {
+	// storage и score_path разрешены относительно каталога конфига —
+	// результат абсолютный (не зависит от CWD процесса).
+	absBase, err := filepath.Abs(filepath.Dir(path))
+	if err != nil {
+		t.Fatalf("Abs: %v", err)
+	}
+	if want := filepath.Join(absBase, "../data/v2.db"); cfg.Storage.DB != want {
 		t.Errorf("Storage.DB = %q, ожидалось %q", cfg.Storage.DB, want)
 	}
-	if want := filepath.Join(base, "../data/export-v2"); cfg.Storage.ExportDir != want {
+	if want := filepath.Join(absBase, "../data/export-v2"); cfg.Storage.ExportDir != want {
 		t.Errorf("Storage.ExportDir = %q, ожидалось %q", cfg.Storage.ExportDir, want)
 	}
-	if want := filepath.Join(base, "../../score.yaml"); cfg.ScorePath != want {
+	if want := filepath.Join(absBase, "../../score.yaml"); cfg.ScorePath != want {
 		t.Errorf("ScorePath = %q, ожидалось %q", cfg.ScorePath, want)
 	}
 	if _, err := os.Stat(cfg.ScorePath); err != nil {
 		t.Errorf("ScorePath %q недоступен: %v", cfg.ScorePath, err)
 	}
 
 	// Игнорируемые секции v1 должны попасть в предупреждения (§2).
 	joined := strings.Join(warnings, "\n")
 	for _, name := range []string{"browser", "telegram", "raw_jsonl", "tier_a_score", "niche_value"} {
 		if !strings.Contains(joined, name) {
@@ -174,10 +178,38 @@ func TestLoadDefaultsAndErrors(t *testing.T) {
 }
 
 func contains(list []string, want string) bool {
 	for _, v := range list {
 		if v == want {
 			return true
 		}
 	}
 	return false
 }
+
+// TestResolvePathCWDIndependent проверяет M4: база приводится к абсолютному
+// виду (filepath.Abs), поэтому результат не зависит от рабочего каталога
+// процесса; пустое и абсолютное значения возвращаются как есть.
+func TestResolvePathCWDIndependent(t *testing.T) {
+	got := resolvePath(filepath.Join("relative", "config", "dir"), filepath.Join("data", "db.sqlite"))
+	if !filepath.IsAbs(got) {
+		t.Errorf("resolvePath вернул относительный путь %q — зависимости от CWD нет быть не должно", got)
+	}
+	want, err := filepath.Abs(filepath.Join("relative", "config", "dir", "data", "db.sqlite"))
+	if err != nil {
+		t.Fatalf("Abs: %v", err)
+	}
+	if got != want {
+		t.Errorf("resolvePath = %q, ожидалось %q", got, want)
+	}
+
+	if got := resolvePath("dir", ""); got != "" {
+		t.Errorf("пустой путь должен возвращаться как есть, получено %q", got)
+	}
+	abs := t.TempDir()
+	if !filepath.IsAbs(abs) {
+		t.Fatalf("TempDir не абсолютный: %q", abs)
+	}
+	if got := resolvePath("dir", filepath.Join(abs, "db.sqlite")); got != filepath.Join(abs, "db.sqlite") {
+		t.Errorf("абсолютный путь должен возвращаться как есть: %q != %q", got, filepath.Join(abs, "db.sqlite"))
+	}
+}
diff --git a/parser/v2/internal/dedup/dedup_test.go b/parser/v2/internal/dedup/dedup_test.go
index bff7011..2f84768 100644
--- a/parser/v2/internal/dedup/dedup_test.go
+++ b/parser/v2/internal/dedup/dedup_test.go
@@ -26,10 +26,26 @@ func TestEntityKeyPhoneOrderAgnostic(t *testing.T) {
 	phones := []string{"79297614777", "79033052390"}
 	want := EntityKey(aimediName, aimediAddress, phones)
 	if want == "" {
 		t.Fatal("EntityKey вернул пустой ключ")
 	}
 	if rev := EntityKey(aimediName, aimediAddress,
 		[]string{"79033052390", "79297614777"}); rev != want {
 		t.Errorf("EntityKey при перестановке телефонов = %q, ожидалось %q", rev, want)
 	}
 }
+
+// TestEntityKeyCommaElement проверяет §4 через dedup: элемент списка
+// телефонов «tel1, tel2» (источник отдаёт телефоны одной строкой) даёт тот
+// же ключ, что два раздельных элемента — dedup делегирует
+// normalize.Fingerprint, отдельной логики здесь нет и быть не должно.
+func TestEntityKeyCommaElement(t *testing.T) {
+	joined := EntityKey(aimediName, aimediAddress, []string{"79297614777, 79033052390"})
+	split := EntityKey(aimediName, aimediAddress, []string{"79297614777", "79033052390"})
+	if joined == "" {
+		t.Fatal("EntityKey вернул пустой ключ для элемента «tel1, tel2»")
+	}
+	if joined != split {
+		t.Errorf("EntityKey от элемента «tel1, tel2» = %q, от двух элементов = %q",
+			joined, split)
+	}
+}
diff --git a/parser/v2/internal/normalize/normalize.go b/parser/v2/internal/normalize/normalize.go
index 8145987..fc96f27 100644
--- a/parser/v2/internal/normalize/normalize.go
+++ b/parser/v2/internal/normalize/normalize.go
@@ -203,28 +203,31 @@ func min3(a, b, c int) int {
 	m := a
 	if b < m {
 		m = b
 	}
 	if c < m {
 		m = c
 	}
 	return m
 }
 
-// Fingerprint — канонизация R4: firstPhone — лексикографический минимум по
-// нормализованным телефонам (входные телефоны прогоняются через Phone;
-// V2-SPEC §4), поэтому ни формат, ни порядок списка не влияют на ключ.
-// Формула хэша — та же, что v1 (FingerprintV1).
+// Fingerprint — канонизация R4 (V2-SPEC §4): список телефонов сначала
+// склеивается запятой и разбирается Phones — элемент списка может сам быть
+// «tel1, tel2» (источник отдаёт телефоны одной строкой, §4:
+// phones := normalize.Phones(org.phones)). Первый телефон —
+// лексикографический минимум по нормализованным номерам, поэтому ни формат,
+// ни порядок списка не влияют на ключ. Формула хэша — та же, что v1
+// (FingerprintV1).
 func Fingerprint(name, address string, phones []string) string {
 	first := ""
-	for _, p := range phones {
-		if v := Phone(p); v != "" && (first == "" || v < first) {
+	for _, v := range Phones(strings.Join(phones, ",")) {
+		if first == "" || v < first {
 			first = v
 		}
 	}
 	return FingerprintV1(name, address, first)
 }
 
 // FingerprintV1 — формула v1 (RECON §2) без фолбэков:
 // hex(sha256(Name(name)+"|"+Address(address)+"|"+Phone(firstPhone))[0:16]),
 // 32 hex-символа. firstPhoneRaw — первый телефон источника (до нормализации).
 // Вырожденный вход (все части пусты) даёт sha256("||") — детерминированно.
diff --git a/parser/v2/internal/normalize/normalize_test.go b/parser/v2/internal/normalize/normalize_test.go
index 4ab5d96..4ba8ac9 100644
--- a/parser/v2/internal/normalize/normalize_test.go
+++ b/parser/v2/internal/normalize/normalize_test.go
@@ -202,20 +202,41 @@ func TestFingerprintR4MixedFormats(t *testing.T) {
 	normalized := Fingerprint(name, address, []string{"79033052390", "79625627086"})
 	if mixed != normalized {
 		t.Errorf("формат/порядок телефонов изменил результат: %q != %q", mixed, normalized)
 	}
 	// Минимальный нормализованный телефон — «79033052390».
 	if want := FingerprintV1(name, address, "79033052390"); mixed != want {
 		t.Errorf("Fingerprint = %q, ожидался ключ от min-телефона %q", mixed, want)
 	}
 }
 
+// TestFingerprintCommaElement проверяет §4: элемент списка телефонов может
+// сам содержать «tel1, tel2» — один такой элемент даёт тот же ключ, что
+// два раздельных элемента (раньше такой элемент терялся через Phone).
+func TestFingerprintCommaElement(t *testing.T) {
+	const name, address = "Аймеди", "село Усады, Счастливая ул., 11"
+	joined := Fingerprint(name, address, []string{"79297614777, 79033052390"})
+	split := Fingerprint(name, address, []string{"79297614777", "79033052390"})
+	if joined == "" {
+		t.Fatal("Fingerprint вернул пустой ключ для элемента «tel1, tel2»")
+	}
+	if joined != split {
+		t.Errorf("элемент «79297614777, 79033052390» дал ключ %q, два раздельных — %q",
+			joined, split)
+	}
+	// И при перестановке внутри элемента — тот же ключ (R4).
+	rev := Fingerprint(name, address, []string{"79033052390, 79297614777"})
+	if rev != joined {
+		t.Errorf("перестановка телефонов внутри элемента изменила ключ: %q != %q", rev, joined)
+	}
+}
+
 // TestFingerprintDegenerate проверяет вырожденный вход: все части пусты →
 // склейка «||», хэш считается по формуле без фолбэков (RECON §2).
 func TestFingerprintDegenerate(t *testing.T) {
 	// hex(sha256("||")[:16]) — вычислено по формуле, не из эталонной БД.
 	got := Fingerprint("ООО", "", []string{""})
 	if want := "565d240f5343e625ae579a4d45a770f1"; got != want {
 		t.Errorf("Fingerprint(пустые части) = %q, ожидалось %q", got, want)
 	}
 }
 
diff --git a/parser/v2/internal/store/store.go b/parser/v2/internal/store/store.go
index aa88c0d..50bb8e2 100644
--- a/parser/v2/internal/store/store.go
+++ b/parser/v2/internal/store/store.go
@@ -3,20 +3,21 @@
 // временные БД, эталонный parser/data/scraper.db не используется.
 // Ключи идемпотентности (§4): orgs — (source, source_id) глобально,
 // leads — fingerprint, matches — (yandex_org_id, twogis_org_id),
 // site_checks/social_checks — key. Время в БД — RFC3339 UTC («Z»).
 package store
 
 import (
 	"database/sql"
 	"encoding/json"
 	"errors"
+	"strings"
 	"time"
 
 	_ "modernc.org/sqlite" // драйвер "sqlite", без CGO (§8)
 )
 
 // Org — строка orgs (§8); phones/rubrics/socials/bookings — JSON-массивы TEXT.
 // last_review_at/branch_count — NULL, если источник не отдаёт (§5).
 type Org struct {
 	ID             int64
 	RunID          int64
@@ -113,38 +114,48 @@ type SocialCheck struct {
 type Store struct {
 	db *sql.DB
 }
 
 // currentRunIDExpr — run_id для записей, у которых прогон не передаётся
 // явно (matches, errors): текущий (последний созданный) прогон; 0, если
 // прогонов ещё нет.
 const currentRunIDExpr = `(SELECT COALESCE(MAX(id), 0) FROM runs)`
 
 // Open открывает БД по пути и создаёт схему §8 (идемпотентно).
-// Для тестов путь должен указывать в t.TempDir().
+// busy_timeout задаётся в DSN (см. dsn): разовый `PRAGMA busy_timeout`
+// действует только на то соединение пула, через которое он выполнен, —
+// остальные соединения остались бы без таймаута (пайплайн Ф3–Ф6 пишет
+// параллельно). Для тестов путь должен указывать в t.TempDir().
 func Open(path string) (*Store, error) {
-	db, err := sql.Open("sqlite", path)
+	db, err := sql.Open("sqlite", dsn(path))
 	if err != nil {
 		return nil, err
 	}
-	// Ждать блокировку записи до 5 с (два писателя в один момент — не ошибка).
-	if _, err := db.Exec(`PRAGMA busy_timeout = 5000`); err != nil {
-		db.Close()
-		return nil, err
-	}
 	if _, err := db.Exec(schemaSQL); err != nil {
 		db.Close()
 		return nil, err
 	}
 	return &Store{db: db}, nil
 }
 
+// dsn строит DSN драйвера modernc.org/sqlite: путь БД плюс
+// `_pragma=busy_timeout(5000)` — параметр применяется к каждому соединению
+// пула (ждать блокировку записи до 5 с; два писателя в один момент — не
+// ошибка).
+func dsn(path string) string {
+	sep := "?"
+	if strings.Contains(path, "?") {
+		sep = "&"
+	}
+	return path + sep + "_pragma=busy_timeout(5000)"
+}
+
 // Close закрывает БД.
 func (s *Store) Close() error {
 	return s.db.Close()
 }
 
 // formatTime — RFC3339 UTC («Z»), формат created_at/checked_at эталона (§5).
 func formatTime(t time.Time) string {
 	return t.UTC().Format(time.RFC3339)
 }
 
@@ -172,20 +183,22 @@ func marshalStrings(v []string) string {
 // parseTime — чтение RFC3339 из БД; пустая строка → нулевое время.
 func parseTime(s string) (time.Time, error) {
 	if s == "" {
 		return time.Time{}, nil
 	}
 	return time.Parse(time.RFC3339, s)
 }
 
 // UpsertOrg вставляет организацию; повтор по UNIQUE(source, source_id) —
 // обновление строки, fetched_at берётся из записи (у повторов он новее, §4).
+// district пишется всегда ” (R10: район не хранится в orgs), поле District
+// структуры при записи игнорируется (остаётся в структуре для чтения).
 func (s *Store) UpsertOrg(o Org) error {
 	fetchedAt := o.FetchedAt
 	if fetchedAt.IsZero() {
 		fetchedAt = time.Now()
 	}
 	const q = `INSERT INTO orgs (
 		run_id, source, source_id, name, name_norm, address, address_norm,
 		district, lat, lon, phones, rubrics, socials, bookings, rating,
 		reviews, has_site, site_url, card_url, details_fetched, fetched_at,
 		last_review_at, branch_count
@@ -207,31 +220,34 @@ func (s *Store) UpsertOrg(o Org) error {
 		reviews = excluded.reviews,
 		has_site = excluded.has_site,
 		site_url = excluded.site_url,
 		card_url = excluded.card_url,
 		details_fetched = excluded.details_fetched,
 		fetched_at = excluded.fetched_at,
 		last_review_at = excluded.last_review_at,
 		branch_count = excluded.branch_count`
 	_, err := s.db.Exec(q,
 		o.RunID, o.Source, o.SourceID, o.Name, o.NameNorm, o.Address, o.AddressNorm,
-		o.District, o.Lat, o.Lon, marshalStrings(o.Phones), marshalStrings(o.Rubrics),
+		"" /* R10: district всегда '' */, o.Lat, o.Lon, marshalStrings(o.Phones), marshalStrings(o.Rubrics),
 		marshalStrings(o.Socials), marshalStrings(o.Bookings), o.Rating,
 		o.Reviews, b2i(o.HasSite), o.SiteURL, o.CardURL, b2i(o.DetailsFetched),
 		formatTime(fetchedAt), timeOrNull(o.LastReviewAt), intOrNull(o.BranchCount),
 	)
 	return err
 }
 
 // UpsertLead вставляет лид; повтор по UNIQUE(fingerprint) — обновление данных
 // и run_id последнего прогона (§4). id и created_at при этом не меняются
 // (created_at — время первой вставки); sent_at не пишется вовсе (R11: NULL).
+// При записи пишутся литералы: district всегда ” (R10), sent_to_tg всегда 0
+// (R11) — поля District/SentToTg структуры игнорируются (остаются в
+// структуре для чтения).
 func (s *Store) UpsertLead(l Lead) error {
 	createdAt := l.CreatedAt
 	if createdAt.IsZero() {
 		createdAt = time.Now()
 	}
 	const q = `INSERT INTO leads (
 		run_id, kind, name, niche, categories, address, district, phone,
 		socials, bookings, rating, reviews, site_yandex, site_2gis,
 		yandex_url, twogis_url, confidence, score, value, tier, why,
 		has_phone, sent_to_tg, fingerprint, created_at, solvency,
@@ -263,25 +279,25 @@ func (s *Store) UpsertLead(l Lead) error {
 		has_phone = excluded.has_phone,
 		sent_to_tg = excluded.sent_to_tg,
 		solvency = excluded.solvency,
 		solvency_why = excluded.solvency_why,
 		last_review_at = excluded.last_review_at,
 		branch_count = excluded.branch_count,
 		socials_live = excluded.socials_live,
 		socials_checked = excluded.socials_checked`
 	_, err := s.db.Exec(q,
 		l.RunID, l.Kind, l.Name, l.Niche, marshalStrings(l.Categories),
-		l.Address, l.District, l.Phone,
+		l.Address, "" /* R10: district всегда '' */, l.Phone,
 		marshalStrings(l.Socials), marshalStrings(l.Bookings),
 		l.Rating, l.Reviews, b2i(l.SiteYandex), b2i(l.Site2gis),
 		l.YandexURL, l.TwogisURL, l.Confidence, l.Score, l.Value,
-		l.Tier, l.Why, b2i(l.HasPhone), b2i(l.SentToTg),
+		l.Tier, l.Why, b2i(l.HasPhone), 0, /* R11: sent_to_tg всегда 0 */
 		l.Fingerprint, formatTime(createdAt), l.Solvency,
 		l.SolvencyWhy, timeOrNull(l.LastReviewAt), intOrNull(l.BranchCount),
 		l.SocialsLive, l.SocialsChecked,
 	)
 	return err
 }
 
 // UpsertMatch вставляет пару матчинга; повтор по
 // UNIQUE(yandex_org_id, twogis_org_id) — обновление (§4). run_id — текущий
 // прогон (currentRunIDExpr).
diff --git a/parser/v2/internal/store/store_test.go b/parser/v2/internal/store/store_test.go
index 08490b6..06fbee3 100644
--- a/parser/v2/internal/store/store_test.go
+++ b/parser/v2/internal/store/store_test.go
@@ -1,16 +1,17 @@
 // Тесты пакета store: схема §8 создаётся, upsert-ы идемпотентны,
 // кэши проверок читаются/пишутся. Только временные БД (t.TempDir()),
 // эталонный scraper.db тестами не затрагивается.
 package store
 
 import (
+	"context"
 	"database/sql"
 	"testing"
 	"time"
 )
 
 // openTemp открывает БД во временном каталоге и закрывает её по завершении теста.
 func openTemp(t *testing.T) *Store {
 	t.Helper()
 	s, err := Open(t.TempDir() + "/test.db")
 	if err != nil {
@@ -398,10 +399,93 @@ func TestAddError(t *testing.T) {
 	).Scan(&stage, &source, &ref, &msg, &createdAt); err != nil {
 		t.Fatalf("select errors: %v", err)
 	}
 	if stage != "list" || source != "yandex" || ref != "кафе@район#3" || msg != "fetch after retries: http 502" {
 		t.Errorf("errors строка = (%q,%q,%q,%q), неожиданно", stage, source, ref, msg)
 	}
 	if createdAt == "" {
 		t.Errorf("created_at пуст")
 	}
 }
+
+// TestOpenBusyTimeoutPerConnection проверяет, что busy_timeout приходит из
+// DSN и виден на каждом соединении пула: разовая `PRAGMA busy_timeout`
+// действовала бы только на одно соединение, а пайплайн Ф3–Ф6 пишет
+// параллельно. Conn держит соединение до Close, поэтому второй Conn даёт
+// заведомо другое соединение.
+func TestOpenBusyTimeoutPerConnection(t *testing.T) {
+	s := openTemp(t)
+	ctx := context.Background()
+
+	c1, err := s.db.Conn(ctx)
+	if err != nil {
+		t.Fatalf("первое соединение пула: %v", err)
+	}
+	defer c1.Close()
+	c2, err := s.db.Conn(ctx)
+	if err != nil {
+		t.Fatalf("второе соединение пула: %v", err)
+	}
+	defer c2.Close()
+
+	for i, c := range []*sql.Conn{c1, c2} {
+		var timeout int
+		if err := c.QueryRowContext(ctx, `PRAGMA busy_timeout`).Scan(&timeout); err != nil {
+			t.Fatalf("PRAGMA busy_timeout (соединение %d): %v", i+1, err)
+		}
+		if timeout != 5000 {
+			t.Errorf("соединение %d: busy_timeout = %d, ожидалось 5000 (из DSN)", i+1, timeout)
+		}
+	}
+}
+
+// TestUpsertWritesDistrictAndSentToTgLiterals проверяет R10/R11: при записи
+// пишутся литералы — district всегда ” и sent_to_tg всегда 0, значения
+// полей District/SentToTg структур продюсером игнорируются.
+func TestUpsertWritesDistrictAndSentToTgLiterals(t *testing.T) {
+	s := openTemp(t)
+
+	org := Org{
+		RunID: 1, Source: "yandex", SourceID: "42", Name: "Шоколад",
+		NameNorm: "шоколад", Address: "ул. Баумана, 1",
+		District:  "Вахитовский", // продюсер передал район — должен быть проигнорирован
+		Phones:    []string{"78432911016"},
+		FetchedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
+	}
+	if err := s.UpsertOrg(org); err != nil {
+		t.Fatalf("UpsertOrg: %v", err)
+	}
+	var orgDistrict string
+	if err := s.db.QueryRow(
+		`SELECT district FROM orgs WHERE source='yandex' AND source_id='42'`,
+	).Scan(&orgDistrict); err != nil {
+		t.Fatalf("select orgs: %v", err)
+	}
+	if orgDistrict != "" {
+		t.Errorf("orgs.district = %q, ожидалось '' (R10)", orgDistrict)
+	}
+
+	lead := Lead{
+		RunID: 1, Kind: "single", Name: "Шоколад", Niche: "кофейни",
+		Address:  "ул. Баумана, 1",
+		District: "Вахитовский", // R10: должен быть проигнорирован
+		Phone:    "78432911016", HasPhone: true,
+		SentToTg:    true, // R11: должен быть проигнорирован
+		Fingerprint: "abcdef0123456789",
+	}
+	if err := s.UpsertLead(lead); err != nil {
+		t.Fatalf("UpsertLead: %v", err)
+	}
+	var leadDistrict string
+	var sentToTg int
+	if err := s.db.QueryRow(
+		`SELECT district, sent_to_tg FROM leads WHERE fingerprint='abcdef0123456789'`,
+	).Scan(&leadDistrict, &sentToTg); err != nil {
+		t.Fatalf("select leads: %v", err)
+	}
+	if leadDistrict != "" {
+		t.Errorf("leads.district = %q, ожидалось '' (R10)", leadDistrict)
+	}
+	if sentToTg != 0 {
+		t.Errorf("leads.sent_to_tg = %d, ожидалось 0 (R11)", sentToTg)
+	}
+}
diff --git a/parser/v2/internal/threshold/threshold.go b/parser/v2/internal/threshold/threshold.go
index 42fc414..c57ad70 100644
--- a/parser/v2/internal/threshold/threshold.go
+++ b/parser/v2/internal/threshold/threshold.go
@@ -1,28 +1,38 @@
 // Package threshold — единый порог допуска R5 (V2-SPEC §3): лид проходит в
 // разбор, если отзывов не меньше minReviews И рейтинг не меньше minRating.
 // Обе границы включительные: ровно minReviews отзывов и ровно minRating
 // проходят. Пакет чистый, I/O не выполняет.
 package threshold
 
-import "fmt"
+import (
+	"fmt"
+	"math"
+)
 
 // Pass сообщает, проходит ли лид порог R5: обе границы включительные.
 func Pass(reviews int, rating float64, minReviews int, minRating float64) bool {
 	return reviews >= minReviews && rating >= minRating
 }
 
 // RejectReason возвращает "" для проходящего порог лида, иначе причину отсева
-// по-русски (для why/логов). Если нарушены оба условия, перечисляются оба.
+// по-русски (для why/логов). Причина строится от !Pass: рейтинг NaN порог не
+// проходит, поэтому получает непустую причину. Если нарушены оба условия,
+// перечисляются оба.
 func RejectReason(reviews int, rating float64, minReviews int, minRating float64) string {
+	if Pass(reviews, rating, minReviews, minRating) {
+		return ""
+	}
 	reason := ""
 	if reviews < minReviews {
 		reason = fmt.Sprintf("отзывов %d < порога %d", reviews, minReviews)
 	}
-	if rating < minRating {
+	// NaN не проходит ни одно сравнение >=, поэтому явный кейс: без него
+	// причина для NaN-рейтинга осталась бы пустой при непустом !Pass.
+	if math.IsNaN(rating) || rating < minRating {
 		if reason != "" {
 			reason += "; "
 		}
 		reason += fmt.Sprintf("рейтинг %.2f ниже порога %.2f", rating, minRating)
 	}
 	return reason
 }
diff --git a/parser/v2/internal/threshold/threshold_test.go b/parser/v2/internal/threshold/threshold_test.go
index 1f82e2d..b430f5c 100644
--- a/parser/v2/internal/threshold/threshold_test.go
+++ b/parser/v2/internal/threshold/threshold_test.go
@@ -1,13 +1,16 @@
 package threshold
 
-import "testing"
+import (
+	"math"
+	"testing"
+)
 
 // TestPass — табличный тест порога R5 на min_reviews=50, min_rating=4.0:
 // обе границы включительные (ровно 50 отзывов и ровно 4.0 проходят).
 func TestPass(t *testing.T) {
 	const minReviews = 50
 	const minRating = 4.0
 
 	cases := []struct {
 		name     string
 		reviews  int
@@ -55,10 +58,25 @@ func TestRejectReason(t *testing.T) {
 				t.Errorf("RejectReason(%d, %.2f) = %q, ожидалось пусто",
 					c.reviews, c.rating, got)
 			}
 			if c.want != "" && got == "" {
 				t.Errorf("RejectReason(%d, %.2f) пуст, ожидалась причина",
 					c.reviews, c.rating)
 			}
 		})
 	}
 }
+
+// TestRejectReasonNaN проверяет NaN-рейтинг: Pass=false (NaN не проходит ни
+// одно сравнение >=), и причина НЕ пустая — она строится от !Pass, а не от
+// сырых сравнений <.
+func TestRejectReasonNaN(t *testing.T) {
+	const minReviews = 50
+	const minRating = 4.0
+	if Pass(100, math.NaN(), minReviews, minRating) {
+		t.Error("Pass(100, NaN) = true, ожидалось false")
+	}
+	got := RejectReason(100, math.NaN(), minReviews, minRating)
+	if got == "" {
+		t.Error("RejectReason(100, NaN) пуст, ожидалась причина")
+	}
+}
diff --git a/parser/v2/internal/verify/verify.go b/parser/v2/internal/verify/verify.go
index f33fc08..0b41996 100644
--- a/parser/v2/internal/verify/verify.go
+++ b/parser/v2/internal/verify/verify.go
@@ -6,39 +6,42 @@
 //
 //	query = "{name} {+7 XXX XXX-XX-XX}" — телефон sortedPhones[0] лида;
 //	без телефона query = "{name}";
 //	key   = hex(sha256(query)[:16]) — 32 hex-символа.
 package verify
 
 import (
 	"crypto/sha256"
 	"encoding/hex"
 	"sort"
+	"strings"
+
+	"evanora/parser/v2/internal/normalize"
 )
 
 // Query собирает query site_checks по §11a: имя + телефон в формате
-// "+7 XXX XXX-XX-XX". Телефон — лексикографический минимум списка
-// (sortedPhones[0]; R4 — перестановка телефонов не меняет query;
-// normalize не нужен — список уже в "7XXXXXXXXXX"). Без телефонов —
-// только имя.
+// "+7 XXX XXX-XX-XX". Список может прийти сырым (пустые элементы,
+// «+7 (843) 291-10-16», «8 …»): сначала Phones(strings.Join(phones, ","))
+// — §4, затем sort.Strings; телефон — лексикографический минимум
+// нормализованных номеров (sortedPhones[0]; R4 — перестановка телефонов не
+// меняет query). Без телефонов — только имя.
 func Query(name string, phones []string) string {
-	if len(phones) == 0 {
+	list := normalize.Phones(strings.Join(phones, ","))
+	if len(list) == 0 {
 		return name
 	}
-	sorted := make([]string, len(phones))
-	copy(sorted, phones)
-	sort.Strings(sorted)
-	if formatted := FormatPhone(sorted[0]); formatted != "" {
+	sort.Strings(list)
+	if formatted := FormatPhone(list[0]); formatted != "" {
 		return name + " " + formatted
 	}
-	// Телефон есть, но не в формате 7XXXXXXXXXX — некуда форматировать;
-	// не оставляем хвостовой пробел, query остаётся по имени.
+	// Недостижимо после Phones (элементы уже «7XXXXXXXXXX»); guard против
+	// хвостового пробела — query остаётся по имени.
 	return name
 }
 
 // FormatPhone форматирует "7XXXXXXXXXX" в "+7 XXX XXX-XX-XX" (эталон RECON §1:
 // «+7 843 291-10-16»). Всё, что не 11 цифр с ведущей «7», — пустая строка.
 func FormatPhone(p string) string {
 	if len(p) != 11 || p[0] != '7' {
 		return ""
 	}
 	for i := 0; i < len(p); i++ {
diff --git a/parser/v2/internal/verify/verify_test.go b/parser/v2/internal/verify/verify_test.go
index 7595232..cab73ce 100644
--- a/parser/v2/internal/verify/verify_test.go
+++ b/parser/v2/internal/verify/verify_test.go
@@ -21,20 +21,28 @@ func TestQuery(t *testing.T) {
 	}{
 		{"эталон RECON §1", "Межрегиональный клинико-диагностический центр",
 			[]string{"78432911016", "78432911023", "78432911024"},
 			"Межрегиональный клинико-диагностический центр +7 843 291-10-16"},
 		{"перестановка телефонов не меняет минимум (R4)", "X",
 			[]string{"78432911024", "78432911016", "78432911023"},
 			"X +7 843 291-10-16"},
 		{"один телефон", "Salon", []string{"78432111111"}, "Salon +7 843 211-11-11"},
 		{"без телефона — только имя", "X", nil, "X"},
 		{"пустой список — только имя", "X", []string{}, "X"},
+		{"сырые телефоны: пустой элемент и форматы нормализуются (§4)", "X",
+			[]string{"", "+7 (843) 291-10-16", "78432911023"},
+			"X +7 843 291-10-16"},
+		{"восьмёрка и плюс-формат дают один минимум", "X",
+			[]string{"88432911023", "+7 (843) 291-10-16"},
+			"X +7 843 291-10-16"},
+		{"одни мусорные элементы — только имя", "X",
+			[]string{"", "abc"}, "X"},
 	}
 	for _, c := range cases {
 		t.Run(c.name, func(t *testing.T) {
 			if got := Query(c.title, c.phones); got != c.want {
 				t.Errorf("Query(%q, %v) = %q, ожидалось %q", c.title, c.phones, got, c.want)
 			}
 		})
 	}
 }
 

