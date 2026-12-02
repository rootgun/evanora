# Parser v2 — парсинг HTML (Ф3) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Фаза 3 — ParseList/ParseDetail обоих источников (RECON §4), отложенные minors финального ревью Ф2 (M5/M6/M7/M12), контракт runs/jobs API (спроектирован здесь, до кода) и PARITY.md — реестр осознанных отклонений v2 от v1.

**Architecture:** Решение §10 спеки: **golang.org/x/net/html без goquery/cascadia** — списочный разбор это простой обход DOM по классам/атрибутам (хелпер `dom`), карточки обоих источников разбираются регэкспами по встроенному JSON, как в v1 (общие регэкспы — пакет `cardjson`). Парсинг чистый: принимает строку HTML, никакой сети (net/http — Ф4). Анти-бот страницы возвращают sentinel `sources.ErrBlocked` — контракт для retry-слоя Ф4. Живых страниц v1 не сохранялось: тесты на синтетических фикстурах по RECON §4, расхождения реконструкции — в PARITY.md, живая сверка Ф7.

**Tech Stack:** Go 1.27.4 (`& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` — в PATH родительского процесса устарел), новая зависимость: `golang.org/x/net/html`. Прочие запреты прежние (colly/chromedp/playwright/Telegram — нет).

**Spec:** `docs/V2-SPEC.md` (§4–§10), `docs/RECON.md` (§4 разбор, §5 LinkKind, §6 матчинг), `docs/DECISIONS.md` (R1–R14), леджер `.superpowers/sdd/parser-v2-fix/progress.md` (отложенные minors финального ревью Ф2). Читать перед задачей.

BASE для Task 1: `5410d66` (текущий main).

## Global Constraints

- Новый код — только `parser/v2/**` (+ `docs/PARITY.md`). Эталоны не трогать: `parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`.
- Единственная новая зависимость: `golang.org/x/net/html`. goquery/cascadia НЕ вводятся (решение §10 — stdlib-минимум). Запрещены по-прежнему: colly, chromedp/playwright, Telegram SDK, браузеры.
- Парсинг не делает I/O и не импортирует `net/http`: функции принимают строку HTML; ретраи/паузы — Ф4. Проверка границы: в Ф3 ни один файл `internal/sources/**` не импортирует `net/http`.
- Анти-бот (RECON §4, только Яндекс): маркеры `unusual traffic`, `are you a robot`, `подтвердите, что вы не робот` → `sources.ErrBlocked` ДО разбора; парсер сам не ретраит. У 2ГИС капча-строк нет: ParseList/ParseDetail 2ГИС ErrBlocked не возвращают (502 — уровень fetch, Ф4).
- Новые поля (§5): не выдумывать. `last_review_at` — nil в Ф3 у обоих источников (RECON §4 не документирует поле даты последнего отзыва в карточках; заполнение — по живой карточке на Ф7). `branch_count` — только 2ГИС-список «N филиал» (регэксп-ФАКТ из init v1); карточки branch_count не дают.
- Все регэкспы RECON §4 — дословно (ФАКТ из бинарника); поведение поверх них, не восстановленное у v1 (DOM-структура 2ГИС-списка, чистка имён), — выбор v2, каждый такой пункт регистрируется в PARITY.md (Task 11).
- Тесты без сети и без эталонной БД: синтетические HTML-фикстуры в `testdata/`, значения фикстур заданы в шагах тестов.
- Комментарии и why-строки — русский; идентификаторы — английские (AGENTS.md).
- Каждый таск заканчивается: `gofmt -l .` пусто, `go vet ./...` чисто, тесты таска зелёные, commit в main локально (без push).
- Go звать только по полному пути (см. Tech Stack).

## Review Focus

1. **Анти-бот страница Яндекса** → `sources.ErrBlocked`, а не «0 организаций» (иначе Ф4 молча теряет прогоны). Тесты — Task 3 (list) и Task 4 (detail).
2. **Координаты (0,0) у обеих org** (схема DEFAULT 0 = «координат нет») → матчинг НЕ даёт ложный coords+name. Тест — Task 9.
3. **Пустой хост/битая ссылка в urls карточки** → не становится «своим сайтом» (`LinkKind("")→KindIgnore`, M7; ClassifyURLs отбрасывает). Тесты — Task 7.
4. **Повторный EnqueueJobs тех же джобов** → 0 новых строк (UNIQUE(run_id,kind,source,ref)); повторный прогон не плодит джобы. Тест — Task 8.
5. **2ГИС-список: навигационные `/search/`-ссылки** (пагинация) не становятся организациями — фильтр регэкспа `/firm/(\d+)`. Тест — Task 5.

---

### Task 1: dom — обход HTML (golang.org/x/net/html)

**Files:**
- Modify: `parser/v2/go.mod` (+ `golang.org/x/net/html`, `go mod tidy`)
- Create: `parser/v2/internal/sources/dom/dom.go`, `dom_test.go`

**Interfaces:**
- Produces (потребляют Tasks 3, 5):
```go
package dom
func Parse(pageHTML string) (*html.Node, error)                                  // html.Parse; мусорный HTML ошибкой не считается
func FindAll(root *html.Node, pred func(*html.Node) bool) []*html.Node            // все потомки в порядке документа, включая root
func FindFirst(root *html.Node, pred func(*html.Node) bool) *html.Node            // nil, если нет
func Elements(root *html.Node, tag string) []*html.Node                           // потомки с тегом tag (lowercase)
func HasClass(n *html.Node, class string) bool                                    // class-атрибут разбит по пробелам, точное слово
func Attr(n *html.Node, key string) string                                        // значение атрибута, "" если нет
func Text(n *html.Node) string                                                    // конкатенация текстовых потомков без чистки
func WithTag(tag string) func(*html.Node) bool
func WithTagClass(tag, class string) func(*html.Node) bool
```

- [ ] **Step 1:** Тесты: `Parse("<ul><li class=\"a b\">X</li></ul>")` → FindFirst по WithTagClass("li","b") находит узел, Text()=="X"; HasClass различает слова (class "search-snippet-view2" НЕ содержит "search-snippet-view"); Attr nil-безопасен; мусор `"<<<"` → Parse без паники; FindAll на пустом дереве → 0.
- [ ] **Step 2:** Запустить — падает (пакета нет).
- [ ] **Step 3:** Реализовать; добавить зависимость в go.mod (`go mod tidy` — импорт реальный, стабильность tidy не нарушена).
- [ ] **Step 4:** Тест зелёный, vet чисто.
- [ ] **Step 5:** Commit `feat(v2): dom — обход HTML на x/net/html (решение §10: без goquery)`.

### Task 2: cardjson — общие регэкспы встроенного JSON карточек

**Files:**
- Create: `parser/v2/internal/sources/cardjson/cardjson.go`, `cardjson_test.go`

**Interfaces:**
- Produces (потребляют Tasks 4, 6). Регэкспы — дословно RECON §4 (ФАКТ бинарника):
```go
package cardjson
func ReviewsBlock(pageHTML string) (rating float64, reviews int, ok bool)
// "reviews"\s*:\s*\{\s*"general_rating"\s*:\s*([0-9.]+)\s*,\s*"general_review_count"\s*:\s*(\d+)(?:\s*,\s*"general_review_count_with_stars"\s*:\s*(\d+))?
// третий захват (with_stars) существует в регэкспе v1 и игнорируется
func Address(pageHTML string) string          // "address"\s*:\s*"([^"]+)"
func PhonesBlock(pageHTML string) (string, bool) // (?s)"phones"\s*:\s*\[(.*?)\] — внутренности массива
func URLList(pageHTML string) []string
// (?s)"urls"\s*:\s*\[((?:\s*"[^"]*"\s*,?)*)\]  + элементы "([^"]+)"
func PhoneObjects(block string) []string      // блок phones → объекты \{[^{}]*\} (для 2ГИС: type/text)
```
Захваты сырые: JSON-эскейпы (`\"`, `\uXXXX`) не разворачиваются — выбор v2, регистрируется в PARITY (Task 11), живая сверка Ф7.

- [ ] **Step 1:** Тест на синтетическом JSON: `{"reviews":{"general_rating":4.8,"general_review_count":59,"general_review_count_with_stars":3},"address":"ул. Баумана, 44","phones":[{"value":"+7 (917) 234-93-13"}],"urls":["https://vk.com/x","https://foo.ru"]}` → (4.8, 59, true); Address=="ул. Баумана, 44"; PhonesBlock внутренности содержат `{"value":"+7 (917) 234-93-13"}`; URLList==["https://vk.com/x","https://foo.ru"]; ReviewsBlock на строке без блока → (0,0,false); PhoneObjects на пустой строке → 0 объектов.
- [ ] **Step 2:** Падает → **Step 3:** реализовать → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): cardjson — регэкспы карточек v1 (RECON §4)`.

### Task 3: yandex.ParseList

**Files:**
- Create: `parser/v2/internal/sources/sources.go` (package `sources`, корень `internal/sources/`)
- Create: `parser/v2/internal/sources/yandex/parse.go`, `parse_test.go`, `testdata/list.html`, `testdata/list_blocked.html`

**Interfaces:**
- Produces (Ф4/Ф6; см. также Task 4):
```go
package sources
var ErrBlocked = errors.New("sources: анти-бот страница") // контракт для errors.Is в Ф4

package yandex
type ListItem struct {
    SourceID string // attr data-id
    Name     string
    Address  string
    Lat, Lon float64 // attr data-coordinates "lat,lon"; нет → 0,0
    Rating   float64
    Reviews  int
    Rubrics  []string
    CardURL  string
}
func ParseList(pageHTML string) ([]ListItem, error) // анти-бот → sources.ErrBlocked
```
Разбор по RECON §4: сниппеты = `li` с классом `search-snippet-view` И атрибутом `data-object="search-list-item"` (оба условия на одном элементе); SourceID = attr `data-id` (пустой → сниппет пропускается); Name = первый потомок класса `search-business-snippet-view__title` (`normalize.Clean` текста; нет элемента → ""); Address = `search-business-snippet-view__address` (аналогично); Rating = `business-rating-badge-view__rating-text` (,→., ParseFloat; нет/не парсится → 0); Reviews = `business-rating-with-text-view__count` (первая последовательность цифр; нет → 0); Rubrics = все потомки `search-business-snippet-view__category` (Clean, порядок документа); CardURL = первый потомок `a` класса `link-overlay`: href с префиксом `/maps/org/` → `https://yandex.ru`+href, иначе href как есть; нет → "". Селектор `.business-verified-badge` известен (RECON §4), поле не сохраняется — комментарий в коде.

- [ ] **Step 1:** Тесты (фикстура `testdata/list.html`, 3 сниппета: полный; только имя+data-id; без data-id):
  - items[0]: SourceID "yndx-001", Name "Барбершоп Шоколад", Address "ул. Салиха Батыева, 17", Lat 55.8721, Lon 49.1082, Rating 4.8, Reviews 59, Rubrics ["Барбершоп","Салон красоты"], CardURL "https://yandex.ru/maps/org/barbershop_shokolad/123/".
  - items[1]: SourceID "yndx-002", Name "Маникюрная студия Аймеди", Address "", Rating 0, Reviews 0, Rubrics [], Lat 0, Lon 0, CardURL "".
  - Сниппет без data-id → в результате отсутствует (len==2).
  - `ParseList(testdata list_blocked.html)` → `errors.Is(err, sources.ErrBlocked)`.
  - `ParseList("")` и `ParseList("<div>нет сниппетов</div>")` → 0 items, nil error.
- [ ] **Step 2:** Падает → **Step 3:** реализовать (маркеры блокировки — до разбора, `strings.Contains` любой из трёх) → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): yandex.ParseList — селекторы v1 (RECON §4), ErrBlocked`.

### Task 4: yandex.ParseDetail

**Files:**
- Create: `parser/v2/internal/sources/yandex/detail.go` (или продолжение parse.go — на выбор имплементатора, пакет тот же), тест в `parse_test.go`, `testdata/detail.html`, `testdata/detail_blocked.html`

**Interfaces:**
- Consumes: `cardjson` (Task 2), `sources.ErrBlocked` (Task 3).
- Produces:
```go
type Detail struct {
    Rating       float64
    Reviews      int
    Address      string
    Phones       []string   // «value» из phones-блока + tel:-href; СЫРЫЕ строки, нормализация — конвейер (Ф6)
    URLs         []string   // cardjson.URLList
    SiteURL      string     // "url"\s*:\s*"(https?://[^"]+)" — первое совпадение
    LastReviewAt *time.Time // Ф3: всегда nil (§5, не выдумывать; живая сверка Ф7)
    BranchCount  *int       // Ф3: всегда nil (из карточки Яндекса не определяется)
}
func ParseDetail(pageHTML string) (Detail, error)
```
Регэкспы дословно RECON §4: телефоны «value» — `"value"\s*:\s*"([^"]+)"` внутри `cardjson.PhonesBlock`; tel: — `href="tel:([^"]+)"`; порядок Phones: JSON-значения, затем tel:-hrefs, не дублирующиеся по сырому сравнению. Блокировка — те же три маркера, до разбора.

- [ ] **Step 1:** Тесты (`testdata/detail.html` — карточка с JSON-блоками и `href="tel:+78432911016"`):
  - Rating 4.8, Reviews 59; Address "ул. Салиха Батыева, 17";
  - Phones `["+7 (917) 234-93-13", "+78432911016"]`;
  - URLs `["https://vk.com/shokolad","https://shokolad-kzn.ru","https://2gis.ru/shokolad"]`; SiteURL "https://shokolad-kzn.ru";
  - LastReviewAt nil, BranchCount nil.
  - Страница без JSON-блоков → нулевой Detail, nil error; `detail_blocked.html` → ErrBlocked.
- [ ] **Step 2:** Падает → **Step 3:** реализовать → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): yandex.ParseDetail — регэкспы карточки v1 (RECON §4)`.

### Task 5: twogis.ParseList

**Files:**
- Create: `parser/v2/internal/sources/twogis/parse.go`, `parse_test.go`, `testdata/list.html`

**Interfaces:**
- Consumes: `dom` (Task 1), `normalize.Clean`.
- Produces (Ф4/Ф6):
```go
package twogis
type ListItem struct {
    SourceID    string
    Name        string
    Rating      float64
    Reviews     int
    BranchCount *int // «N филиал» из текста ссылки; нет → nil
}
func ParseList(pageHTML, citySlug string) ([]ListItem, error)
```
Алгоритм (RECON §4, список реконструирован частично — выбор v2, PARITY Task 11):
- Кандидаты: все `a` с непустым href, где href содержит `/search/` ИЛИ начинается с `/{citySlug}/firm/` (обе строки-ФАКТ v1); SourceID — первый захват `/firm/(\d+)`; нет — ссылка пропускается.
- Текстовые потомки каждой ссылки (TrimSpace каждого):
  - первый, матчащий `^[0-5](?:[.,]\d)?$` → Rating (,→., ParseFloat);
  - первый, матчащий `^(\d[\d\s\x{00a0}]*)\s*(?:оценк|отзыв)` → Reviews (цифры без пробелов/NBSP);
  - первый, матчащий `^\d+\s+филиал.*$` → BranchCount = N (регэксп-«филиал» — ФАКТ в init v1; форма v1 `\s+\d+\s+филиал.*$` была для вырезания из середины ПОЛНОЙ строки имени — при сопоставлении целых текстовых узлов якорь на начало узла, выбор v2, PARITY).
- Name = `normalize.Clean`(конкатенация текстовых потомков, НЕ вошедших в rating/reviews/branch); скип, если пусто или >160 рун (правило v1: TrimSpace, скип пустых и >160).
- 2ГИС: ErrBlocked не возвращает (капча-строк нет, RECON §4).

- [ ] **Step 1:** Тесты (`testdata/list.html`):
  - items[0] href `/kazan/firm/70000001012345678`, тексты: «Шоколад», «4,8», «59 отзывов» → SourceID "70000001012345678", Name "Шоколад", Rating 4.8, Reviews 59, BranchCount nil.
  - items[1] href `/kazan/firm/70000001012345679`, тексты: «Аймеди», «2 филиала» → Name "Аймеди", Rating 0, Reviews 0, BranchCount != nil и ==2.
  - Пагинационная ссылка `/kazan/search/барбершоп/page/2` («Далее») → пропущена (нет firm-id).
  - Ссылка с firm-id, но пустым текстом → пропущена; имя >160 рун → пропущено.
  - `ParseList("", "kazan")` → 0 items, nil error.
- [ ] **Step 2:** Падает → **Step 3:** реализовать → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): twogis.ParseList — ссылки/регэкспы v1, branch_count (RECON §4)`.

### Task 6: twogis.ParseDetail

**Files:**
- Create: `parser/v2/internal/sources/twogis/detail.go`, тест в `parse_test.go`, `testdata/detail.html`

**Interfaces:**
- Consumes: `cardjson` (Task 2).
- Produces:
```go
type Detail struct {
    Lat, Lon     float64 // (?s)"point"\s*:\s*\{\s*"lat"\s*:\s*([0-9.]+)\s*,\s*"lon"\s*:\s*([0-9.]+) — ФАКТ RECON §4
    Rating       float64 // cardjson.ReviewsBlock (привязка к 2ГИС — ПРЕДПОЛОЖЕНИЕ RECON §4)
    Reviews      int
    Address      string  // cardjson.Address (ПРЕДПОЛОЖЕНИЕ RECON §4)
    Phones       []string // из cardjson.PhoneObjects(PhonesBlock): объект с "type"\s*:\s*"phone" → capture "text"\s*:\s*"([^"]+)"; сырые
    URLs         []string // cardjson.URLList
    LastReviewAt *time.Time // Ф3: nil
    BranchCount  *int       // Ф3: nil (branch — только список, Task 5)
}
func ParseDetail(pageHTML string) (Detail, error)
```
Маркер `"contact_groups"` — ФАКТ-строка v1, к извлечению не используется (комментарий). Rubrics 2ГИС НЕ извлекаются: parseRubrics v1 не реконструирован (RECON §14) — комментарий + PARITY (Task 11), orgs.rubrics для 2ГИС остаётся `[]`, решение пересматривается на Ф7 по живой карточке.

- [ ] **Step 1:** Тесты (`testdata/detail.html`: point, contact_groups, phones с type phone + type fax, urls, reviews-блок, address):
  - Lat 55.7965, Lon 49.1082; Rating 4.8, Reviews 59; Address "ул. Баумана, 44";
  - Phones `["+7 (843) 291-10-16"]` (fax-объект игнорируется);
  - URLs `["https://vk.com/aasalon3d","https://aasalon3d.ru"]`; LastReviewAt nil, BranchCount nil.
  - Страница без JSON → нулевой Detail, nil error.
- [ ] **Step 2:** Падает → **Step 3:** реализовать → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): twogis.ParseDetail — point/phones/urls v1 (RECON §4)`.

### Task 7: normalize.ClassifyURLs — расклад ссылок карточки

**Files:**
- Modify: `parser/v2/internal/normalize/normalize.go` (+LinkKind-фикс M7: пустой хост → KindIgnore)
- Modify: `parser/v2/internal/normalize/normalize_test.go`

**Interfaces:**
- Consumes: `LinkKind`, `HostOf`, `Unique` (существуют).
- Produces (Ф6: socials/bookings/site_url при записи orgs, RECON §5):
```go
// ClassifyURLs: siteURL — первый URL с хостом KindOwn; socials — KindSocial;
// bookings — KindBooking (в порядке входа, Unique). KindIgnore и пустые хосты
// отбрасываются. «Свой сайт» = первый хост НЕ из списков (RECON §5).
func ClassifyURLs(rawURLs []string, booking, socials, ignoreSite []string) (siteURL string, socials, bookings []string)
```
Списки доменов передаёт конвейер из config (`domains.booking/socials/ignore_site`); `filters.ignore_booking_sites` применяется на уровне конвейера Ф6 (booking-домены и так входят в ignore-список 66 — RECON §5).

- [ ] **Step 1:** Тесты:
  - Вход `["https://shokolad-kzn.ru","", "https://vk.com/shokolad","https://yclients.com/shokolad","https://2gis.ru/foo"]` (списки: booking=[yclients.com], socials=[vk.com], ignore=[2gis.ru]) → siteURL "https://shokolad-kzn.ru", socials ["https://vk.com/shokolad"], bookings ["https://yclients.com/shokolad"].
  - Все ссылки из ignore → ("", nil, nil); пустой вход → ("", nil, nil).
  - `LinkKind("", booking, socials, ignoreSite)` == KindIgnore (M7; ранее KindOwn).
- [ ] **Step 2:** Падает → **Step 3:** реализовать (LinkKind-ветка для "" — первой) → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): ClassifyURLs — классификация ссылок карточки (RECON §5, M7)`.

### Task 8: store — runs/jobs API (контракт спроектирован здесь, до кода)

**Files:**
- Create: `parser/v2/internal/store/jobs.go`, `jobs_test.go`

**Interfaces:**
- Consumes: схема §8 (`schema.go` — runs/jobs уже созданы: UNIQUE(run_id,kind,source,ref), idx_jobs_claim(run_id,state,id)).
- Produces (Ф6: пайплайн run; R6-подготовка джобов использует `yandex.ListJobRef`/`twogis` из Ф2):
```go
// Константы состояний/видов (значения — ФАКТ v1, RECON §1)
const (
    KindList = "list"; KindDetail = "detail"
    StatePending = "pending"; StateRunning = "running"; StateDone = "done"; StateFailed = "failed"
)
type Run struct { ID int64; City, Status string; DetailsPrepared bool; StartedAt time.Time; FinishedAt *time.Time; Error string }
type Job struct { ID, RunID int64; Kind, Source, Ref, Payload, State string; Attempts int; Error string; UpdatedAt time.Time }

func (s *Store) CreateRun(city string) (int64, error)        // INSERT runs(city, status='running', started_at=now)
func (s *Store) FinishRun(runID int64, errMsg string) error  // status='finished', finished_at=now, error=errMsg (пусто при успехе)
func (s *Store) Run(runID int64) (*Run, bool, error)
func (s *Store) LastRun() (*Run, bool, error)                 // максимальный id (CLI status без -run, R8)
func (s *Store) MarkDetailsPrepared(runID int64) error       // runs.details_prepared=1 (RECON §1)
func (s *Store) EnqueueJobs(runID int64, js []Job) (inserted int, err error)
    // INSERT OR IGNORE по UNIQUE(run_id,kind,source,ref); Payload пустой → '{}';
    // идемпотентность: повторный вызов → inserted 0
func (s *Store) ClaimNextJob(runID int64) (*Job, bool, error)
    // первый pending по idx_jobs_claim (ORDER BY id) →
    // UPDATE state='running', attempts=attempts+1, updated_at=now (SQL v1, RECON §1);
    // однопроцессный воркер, SELECT-then-UPDATE без гонок (документировать)
func (s *Store) FinishJob(jobID int64) error                  // state='done', error=NULL (SQL v1)
func (s *Store) FailJob(jobID int64, msg string) error        // state='failed', error=msg
func (s *Store) ResetRunningJobs(runID int64) error          // state='running' → 'pending' (сброс зависших, SQL v1)
func (s *Store) CountJobs(runID int64, state string) (int, error) // pending/failed для summary/status (R8)
```
Caller задаёт в Job только Kind/Source/Ref/Payload; RunID проставляется, State='pending', Attempts=0. Время в БД — RFC3339 UTC (конвенция store).

- [ ] **Step 1:** Тесты на `t.TempDir()`-БД:
  - CreateRun("Казань") → Run: Status "running", DetailsPrepared false; второй CreateRun → LastRun().ID новее.
  - EnqueueJobs 2 джобов → inserted 2; повторный вызов тех же → 0; итог COUNT(jobs)==2.
  - ClaimNextJob → State running, Attempts 1, Payload вернулся как записан; FinishJob → CountJobs(pending)==0, CountJobs(done)==1; больше нет pending → ClaimNextJob ok==false.
  - FailJob → CountJobs(failed)==1, Job.Error записан.
  - ResetRunningJobs: незавершённый running → pending (Attempts сохраняется).
  - MarkDetailsPrepared + FinishRun("") → Run.Status "finished", FinishedAt != nil, DetailsPrepared true, Error "".
- [ ] **Step 2:** Падает → **Step 3:** реализовать → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): store — runs/jobs API (контракт плана Ф3, SQL v1)`.

### Task 9: отложенные minors M5/M6 (match)

**Files:**
- Modify: `parser/v2/internal/match/match.go`, `match_test.go`

**Interfaces:**
- Consumes: `store.Org`, существующие константы.
- Produces: поведение `Score` меняется (сигнатуры не меняются):
  - **M5 sharesBrandKey — по словам, не подстрокам:** ключ считается совпавшим, если он равен ЦЕЛОМУ слову нормализованного имени (разбиение по пробелам). «spa» больше не матчит «spaghetti».
  - **M6 координаты (0,0) — «координат нет»:** дистанционные методы (coords+name, coords+weakname, name+near) требуют валидные координаты ОБЕИХ сторон: `valid = !(Lat==0 && Lon==0)` (схема orgs DEFAULT 0). phone и address+name не зависят от координат.

- [ ] **Step 1:** Тесты (через `Score`, оба орга с валидными координатами ≤40 м):
  - "Barber Spaghetti" vs "Spa Studio" (адреса разные, телефонов нет) → `Result{}` (раньше ложный coords+weakname: «spa» ⊂ «spaghetti»).
  - "Салон Шоколад" vs "Салон красоты" → coords+weakname 0.84 (слово «салон» общее).
  - Оба (0,0), иена Similarity ≥0.8, адреса разные → `Result{}` (раньше ложный coords+name 0.93).
  - Оба (0,0), адреса равны, имена похожи → address+name (координатный guard не режет адресный метод).
- [ ] **Step 2:** Падает → **Step 3:** реализовать (wordSet из strings.Fields; validCoords guard перед дистанционными ветками) → **Step 4:** зелёный, vet; существующие тесты Task 8 Ф2 не сломаны.
- [ ] **Step 5:** Commit `fix(v2): match — brandKeys по словам (M5), guard координат (0,0) (M6)`.

### Task 10: config — валидация (M12)

**Files:**
- Modify: `parser/v2/internal/config/config.go`, `config_test.go`

**Interfaces:**
- Produces: `Load` после разбора выполняет валидацию. Ошибки (fail-fast, `config: <поле>: …`):
  - пустые: `city`, `city_slug`, `yandex_region`, `user_agent`, `score_path`, `storage.db`, `storage.export_dir`;
  - `sources`: оба false;
  - `filters.min_reviews` < 0; `filters.min_rating` ∉ [0,5]; `filters.max_pages` < 1;
  - `rate.timeout_ms` ≤ 0; `rate.delay_ms`/`rate.jitter_ms`/`rate.retries` < 0;
  - `verify.max_per_run` < 0; `verify.cache_days` < 0;
  - `matching.coord_meters` ≤ 0; `matching.name_threshold` ∉ (0,1].
  Предупреждения (не ошибки): пустая `niches` (list-джобы только из `-rubric`, Ф6), пустые `districts` (только базовые джобы), пустые `domains.booking/socials/ignore_site` (каждый отдельно; LinkKind деградирует).

- [ ] **Step 1:** Тесты на временных yaml: оба источника false → ошибка упоминает `sources`; `max_pages: 0` → ошибка; `min_rating: 5.5` → ошибка; `name_threshold: 0` → ошибка; пустые `districts` → предупреждение `districts`; пустой `domains.ignore_site` → предупреждение `domains.ignore_site`; реальный `parser/v2/config.yaml` — без ошибок валидации, предупреждения прежние.
- [ ] **Step 2:** Падает → **Step 3:** реализовать → **Step 4:** зелёный, vet.
- [ ] **Step 5:** Commit `feat(v2): config — валидация Load (M12: fail-fast + предупреждения)`.

### Task 11: docs/PARITY.md — реестр осознанных отклонений

**Files:**
- Create: `docs/PARITY.md`

**Interfaces:**
- Produces: реестр отклонений v2 от v1 (спека §12c/§13 требует поимённо). Каждый пункт: суть → причина (решение человека / «не восстановлено» / «выбор v2») → где зафиксировано (R-номер, RECON §) → как закрывается (Ф7 живая сверка / решение Ф5). Разделы и обязательные записи:
  - **Формулы:** R2 (score=value=solvency; формула score v1 не восстановлена; tier 60/45 vs v1 70/45); R4 fingerprint `sortedPhones[0]` — ожидаемое расхождение **49/11528**; Similarity = нормированный Левенштейн (формула v1 не восстановлена); R13 why `solvency X/{max}` vs «потенциал N/100»; reachability «только мессенджер = 0.6» — документированное дополнение §6.
  - **Поля/экспорты:** R11 `sent_to_tg` всегда 0 (в v1 — **623 true**) и `sent_at` NULL; R12 живость socials по HTTP — поведение новое, строго score.yaml; solvency без нормализации/клэмпа (0..115).
  - **Матчинг:** детерминированный порядок методов (§3; порядок v1 неизвестен); `phone+near`/`phone+far` недостижимы (перекрыты phone; артефакты v1-данных); address+name 0.80 — ПРЕДПОЛОЖЕНИЕ (RECON §6); coords (0,0) = «нет координат» (M6, фикс Ф3); brandKeys по словам (M5, фикс Ф3; семантика v1 неизвестна).
  - **Сеть/URL:** `url.QueryEscape` (escape-набор v1 неизвестен); `site_checks.key` = sha256(query)[:32] (R1, формула v1 не вскрыта, кэш с нуля); общий бюджет verify site+socials 100 (новое; v1: только site_checks).
  - **Схема:** `leads_quarantine` UNIQUE(fingerprint) vs RECON §1 «без ограничений» — **решение Ф5 (M9, открыто)**; orgs UNIQUE(source,source_id) глобально и leads UNIQUE(fingerprint) vs per-run у v1 (§4); leads.id — не ключ идемпотентности.
  - **Разбор HTML (Ф3):** yandex list — класс+data-object на одном элементе; 2ГИС list — DOM-алгоритм по частичной реконструкции (текстовые узлы ссылки: имя/rating/reviews/branch), чистка имени по узловой форме `^\d+\s+филиал.*$` (форма v1 — ПРЕДПОЛОЖЕНИЕ RECON §4); rubrics 2ГИС не извлекаются (RECON §14, добавить по живой карточке Ф7 при необходимости); `orgs.site_url` — v2 хранит полный URL первого KindOwn (формат v1 не документирован); JSON-эскейпы captures не разворачиваются; `last_review_at` nil у обоих источников в Ф3 (не выдумывать, §5; Ф7 — по живой карточке); `branch_count` — только 2ГИС-список «N филиал».
  - **Прочее:** `quality.niche_value`/`tier_a_score`/`tier_b_score` игнорируются (R2); Telegram/browser отсутствуют (бриф); CLI `-rubric=a,b` — один рубрик «a,b», без сплита по запятой (семантика v1: повторяемый флаг; minor Ф2, решение Ф3).

- [ ] **Step 1:** Создать `docs/PARITY.md` по структуре выше.
- [ ] **Step 2:** Проверка: grep-маркеры на месте — `49/11528`, `623`, `QueryEscape`, `phone+near`, `Левенштейн`, `leads_quarantine`, `филиал`, `last_review_at`, `49` и `623` встречаются по одному разу в осмысленных записях; каждый пункт имеет причину и ссылку.
- [ ] **Step 3:** Commit `docs(v2): PARITY.md — реестр осознанных отклонений v2 от v1`.

### Task 12: финальный проход

**Files:** без новых.

- [ ] **Step 1:** `go build ./...`, `go vet ./...`, `go test ./...` зелёные; `gofmt -l .` пусто.
- [ ] **Step 2:** Границы Ф3: `grep net/http parser/v2/internal/sources/**` — пусто (сеть — Ф4); go.mod содержит ровно одну новую зависимость (x/net/html); пайплайн/CLI/экспорты не тронуты (Ф5/Ф6).
- [ ] **Step 3:** Commit `chore(v2): Ф3 парсинг собран, тесты зелёные` (если остались незакоммиченные правки).

**Границы Ф3 (что НЕ входит):** HTTP-клиент/robots/ретраи (Ф4), генерация файлов экспортов и golden-тесты §12c (Ф5), пайплайн run/CLI-команды (Ф6; EnqueueJobs наполняет Ф6 через R6-подготовку), M8 Status null-мапы (Ф6), M9 leads_quarantine UNIQUE — только PARITY-запись, решение Ф5, приёмка/живая сверка (Ф7).

**Батчинг (для диспетчера SDD, политика моделей v4):** 1+2 (фундамент), 3+4 (yandex), 5+6 (twogis), 9+10 (minors+config) — имплементация glm-5.3-flash#high; 7 и 8 отдельно; 11 — deepseek-v4.1-flash#low (док по готовому содержанию); ревью каждого батча — hy4#high; дифф-пакеты через `git diff --output=<file>`.
