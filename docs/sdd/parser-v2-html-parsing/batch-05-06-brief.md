# Бриф: Ф3, батч Tasks 5+6 (twogis ParseList + ParseDetail)

Ты имплементируешь задачи 5 и 6 фазы 3 парсера v2: разбор страниц 2ГИС. Читай этот бриф как требования; значения фикстур и регэкспы — дословно.

## Global Constraints (обязательны)

- Новый код — только `parser/v2/**`. Эталоны не трогать: `parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`.
- Парсинг не делает I/O и не импортирует `net/http`: функции принимают строку HTML; сеть — фаза 4.
- У 2ГИС капча-строк НЕТ (RECON §4): ParseList/ParseDetail 2ГИС НЕ возвращают `sources.ErrBlocked` (502 — уровень fetch, Ф4).
- Новые поля — не выдумывать: `LastReviewAt` — всегда nil в Ф3; `BranchCount` в ParseDetail — всегда nil (branch определяется ТОЛЬКО в списке по «N филиал», Task 5).
- Rubrics 2ГИС НЕ извлекаются: parseRubrics v1 не реконструирован (RECON §14) — комментарий в коде + фиксация в PARITY на этапе Task 11; orgs.rubrics для 2ГИС остаётся `[]`.
- Регэкспы RECON §4 — дословно (ФАКТ из бинарника v1); не «улучшать».
- Тесты без сети: синтетические HTML-фикстуры в `testdata/`.
- Комментарии — русский; идентификаторы — английские.
- Go звать ТОЛЬКО по полному пути: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`.
- Каждый таск: TDD (тест → RED → реализация → GREEN), `gofmt -l .` пусто (именно `-l`), `go vet ./...` чисто, полный `go test ./...` зелёный перед коммитом, commit в локальный main (push запрещён).

## Интерфейсы из готовых задач 1+2 (существуют в дереве — сверись с кодом при необходимости)

- `internal/sources/dom` (пакет dom): `Parse(pageHTML string) (*html.Node, error)`, `FindAll(root, pred) []*html.Node`, `FindFirst(root, pred) *html.Node` (nil при отсутствии — ОБЯЗАТЕЛЕН nil-check до использования), `Elements(root, tag string) []*html.Node`, `HasClass(n, class string) bool` (НЕ nil-safe — не передавай nil), `Attr(n, key string) string` (nil-safe), `Text(n) string`, `WithTag(tag)`, `WithTagClass(tag, class)`.
- `internal/sources/cardjson` (пакет cardjson): `ReviewsBlock(pageHTML) (rating float64, reviews int, ok bool)`, `Address(pageHTML) string`, `PhonesBlock(pageHTML) (string, bool)`, `URLList(pageHTML) []string`, `PhoneObjects(block) []string` (объекты `\{[^{}]*\}` внутри блока).
- `internal/normalize`: `Clean(s string) string` — чистка текста (NBSP/zero-width/BOM → пробел, TrimSpace, \s+→" ").
- В соседнем пакете yandex уже есть паттерн разбора (Tasks 3+4): `internal/sources/yandex/parse.go` — style-ориентир.

## Task 5: twogis.ParseList

Files:
- Create: `parser/v2/internal/sources/twogis/parse.go`, `parse_test.go`, `testdata/list.html`

Interfaces:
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
Алгоритм (RECON §4; список v1 реконструирован частично — этот алгоритм есть зафиксированный выбор v2):
- Кандидаты: все элементы `a` с непустым href, где href содержит `/search/` ИЛИ начинается с `/{citySlug}/firm/` (обе строки — ФАКТ v1). SourceID — первый захват регэкспа `/firm/(\d+)`; нет захвата → ссылка пропускается (пагинация и навигация отфильтровываются здесь).
- Текстовые потомки каждой ссылки (каждый TrimSpace):
  - первый, матчащий `^[0-5](?:[.,]\d)?$` → Rating (,→., ParseFloat);
  - первый, матчащий `^(\d[\d\s\x{00a0}]*)\s*(?:оценк|отзыв)` → Reviews (цифры: убрать пробелы/NBSP, Atoi);
  - первый, матчающий `^\d+\s+филиал.*$` → BranchCount = N (якорь на начало текстового узла; узловая форма v2, исходная форма v1 `\s+\d+\s+филиал.*$` была для вырезания из середины полной строки — ПРЕДПОЛОЖЕНИЕ RECON §4).
- Name = `normalize.Clean`(конкатенация текстовых потомков, НЕ вошедших в rating/reviews/branch); скип, если пусто или >160 РУН (правило v1: TrimSpace, скип пустых и >160).
- ErrBlocked НЕ возвращается никогда (у 2ГИС нет капча-строк).

Фикстура `testdata/list.html`:
1. a href="/kazan/firm/70000001012345678", текстовые узлы: «Шоколад», «4,8», «59 отзывов» → SourceID "70000001012345678", Name "Шоколад", Rating 4.8, Reviews 59, BranchCount nil.
2. a href="/kazan/firm/70000001012345679", текстовые узлы: «Аймеди», «2 филиала» → SourceID "70000001012345679", Name "Аймеди", Rating 0, Reviews 0, BranchCount != nil и ==2.
3. Пагинационная a href="/kazan/search/барбершоп/page/2" («Далее») → пропущена (нет firm-id).
4. a с firm-href, но пустым текстом → пропущена; ссылка с именем >160 рун → пропущена (кейсы 4–5 можно инлайн-строками в тесте).

Тест-ожидания: len==2, значения выше; `ParseList("", "kazan")` → 0 items, nil error.

Commit: `feat(v2): twogis.ParseList — ссылки/регэкспы v1, branch_count (RECON §4)`.

## Task 6: twogis.ParseDetail

Files:
- Create: `parser/v2/internal/sources/twogis/detail.go` (или продолжение parse.go — на выбор), тесты в `parse_test.go`, `testdata/detail.html`

Interfaces:
```go
type Detail struct {
    Lat, Lon     float64 // (?s)"point"\s*:\s*\{\s*"lat"\s*:\s*([0-9.]+)\s*,\s*"lon"\s*:\s*([0-9.]+) — ФАКТ RECON §4
    Rating       float64 // cardjson.ReviewsBlock (привязка к 2ГИС — ПРЕДПОЛОЖЕНИЕ RECON §4)
    Reviews      int
    Address      string  // cardjson.Address (ПРЕДПОЛОЖЕНИЕ RECON §4)
    Phones       []string // из cardjson.PhoneObjects(PhonesBlock): объект с "type"\s*:\s*"phone" → захват "text"\s*:\s*"([^"]+)"; сырые
    URLs         []string // cardjson.URLList
    LastReviewAt *time.Time // Ф3: nil
    BranchCount  *int       // Ф3: nil (branch — только список)
}
func ParseDetail(pageHTML string) (Detail, error)
```
- Маркер `"contact_groups"` — ФАКТ-строка v1, к извлечению не используется — комментарий в коде.
- Rubrics НЕ извлекаются (см. Global Constraints) — комментарий в коде.
- Rating/Reviews из `cardjson.ReviewsBlock`; ok=false → 0/0.
- Телефоны: `cardjson.PhonesBlock` → `cardjson.PhoneObjects` → в каждом объекте, содержащем `"type"\s*:\s*"phone"`, захват `"text"\s*:\s*"([^"]+)"`; объекты без type:"phone" (напр. fax) игнорируются.

Фикстура `testdata/detail.html`: страница со встроенным JSON вида
```
{"point":{"lat":55.7965,"lon":49.1082},
 "contact_groups":[{"type":"phone","text":"+7 (843) 291-10-16"},{"type":"fax","text":"123"}],
 "phones":[{"type":"phone","text":"+7 (843) 291-10-16"},{"type":"fax","text":"123"}],
 "urls":["https://vk.com/aasalon3d","https://aasalon3d.ru"],
 "reviews":{"general_rating":4.8,"general_review_count":59},
 "address":"ул. Баумана, 44"}
```

Тест-ожидания: Lat 55.7965, Lon 49.1082; Rating 4.8, Reviews 59; Address "ул. Баумана, 44"; Phones `["+7 (843) 291-10-16"]` (fax-объект игнорируется); URLs `["https://vk.com/aasalon3d","https://aasalon3d.ru"]`; LastReviewAt nil, BranchCount nil.
Страница без JSON → нулевой Detail, nil error.

Commit: `feat(v2): twogis.ParseDetail — point/phones/urls v1 (RECON §4)`.
