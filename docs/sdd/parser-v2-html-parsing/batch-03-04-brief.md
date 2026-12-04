# Бриф: Ф3, батч Tasks 3+4 (yandex ParseList + ParseDetail)

Ты имплементируешь задачи 3 и 4 фазы 3 парсера v2: разбор страниц Яндекс.Карт. Читай этот бриф как требования; значения фикстур и селекторы — дословно.

## Global Constraints (обязательны)

- Новый код — только `parser/v2/**`. Эталоны не трогать: `parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`.
- Парсинг не делает I/O и не импортирует `net/http`: функции принимают строку HTML; ретраи/паузы — фаза 4. Парсер сам НЕ ретраит.
- Анти-бот (только Яндекс): маркеры `unusual traffic`, `are you a robot`, `подтвердите, что вы не робот` → `sources.ErrBlocked` ДО разбора.
- Новые поля — не выдумывать: `LastReviewAt` — всегда nil в Ф3 (RECON §4 не документирует поле даты последнего отзыва); `BranchCount` — всегда nil (из карточки Яндекса не определяется).
- Селекторы/регэкспы — ФАКТ из бинарника v1 (RECON §4): не «улучшать», не заменять.
- Тесты без сети: синтетические HTML-фикстуры в `testdata/`.
- Комментарии — русский; идентификаторы — английские.
- Go звать ТОЛЬКО по полному пути: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`.
- Каждый таск: TDD (тест → RED → реализация → GREEN), `gofmt -l .` пусто, `go vet ./...` чисто, полный `go test ./...` зелёный перед коммитом, commit в локальный main (push запрещён).

## Интерфейсы из готовых задач 1+2 (существуют в дереве — сверись с кодом при необходимости)

- `internal/sources/dom` (пакет dom): `Parse(pageHTML string) (*html.Node, error)`, `FindAll(root, pred) []*html.Node`, `FindFirst(root, pred) *html.Node`, `Elements(root, tag string) []*html.Node`, `HasClass(n, class string) bool` (class-атрибут разбит по пробелам, точное слово), `Attr(n, key string) string`, `Text(n) string`, `WithTag(tag)`, `WithTagClass(tag, class)`.
- `internal/sources/cardjson` (пакет cardjson): `ReviewsBlock(pageHTML) (rating float64, reviews int, ok bool)`, `Address(pageHTML) string`, `PhonesBlock(pageHTML) (string, bool)`, `URLList(pageHTML) []string`, `PhoneObjects(block) []string`.
- `internal/normalize`: `Clean(s string) string` — чистка текста (NBSP/zero-width/BOM → пробел, TrimSpace, \s+→" ").

## Task 3: yandex.ParseList

Files:
- Create: `parser/v2/internal/sources/sources.go` (package `sources`, каталог `internal/sources/`)
- Create: `parser/v2/internal/sources/yandex/parse.go`, `parse_test.go`, `testdata/list.html`, `testdata/list_blocked.html`

Interfaces:
```go
package sources
var ErrBlocked = errors.New("sources: анти-бот страница") // контракт errors.Is для Ф4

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

Разбор по RECON §4:
- Сниппеты = элементы `li` с классом `search-snippet-view` И атрибутом `data-object="search-list-item"` (оба условия на ОДНОМ элементе).
- SourceID = attr `data-id`; пустой → сниппет пропускается.
- Name = первый потомок класса `search-business-snippet-view__title` (текст через `normalize.Clean`; нет элемента → "").
- Address = первый потомок класса `search-business-snippet-view__address` (аналогично).
- Rating = первый потомок класса `business-rating-badge-view__rating-text` (,→., ParseFloat; нет/не парсится → 0).
- Reviews = первый потомок класса `business-rating-with-text-view__count` (первая последовательность цифр; нет → 0).
- Rubrics = все потомки класса `search-business-snippet-view__category` (Clean, порядок документа).
- Lat/Lon = attr `data-coordinates` "lat,lon" (split по ","); нет/не парсится → 0,0.
- CardURL = первый потомок `a` класса `link-overlay`: href с префиксом `/maps/org/` → `https://yandex.ru`+href, иначе href как есть; нет → "".
- Селектор `.business-verified-badge` известен (RECON §4), поле НЕ сохраняется — зафиксировать комментарием в коде.
- ErrBlocked: `strings.Contains` любой из трёх маркеров — проверка ДО разбора; пустая/мусорная страница → 0 items, nil error (НЕ ErrBlocked).

Фикстура `testdata/list.html` (3 сниппета — структура классов/атрибутов дословно как выше):
1. Полный: data-id="yndx-001"; имя «Барбершоп Шоколад»; адрес «ул. Салиха Батыева, 17»; rating-текст "4.8"; count-текст "59"; две категории «Барбершоп», «Салон красоты»; data-coordinates="55.8721,49.1082"; link-overlay href="/maps/org/barbershop_shokolad/123/".
2. Минимальный: data-id="yndx-002", имя «Маникюрная студия Аймеди», БЕЗ адреса/rating/reviews/категорий/координат/ссылки.
3. Без data-id → пропускается.

Тест-ожидания: items[0]: SourceID "yndx-001", Name "Барбершоп Шоколад", Address "ул. Салиха Батыева, 17", Lat 55.8721, Lon 49.1082, Rating 4.8, Reviews 59, Rubrics ["Барбершоп","Салон красоты"], CardURL "https://yandex.ru/maps/org/barbershop_shokolad/123/"; items[1]: SourceID "yndx-002", Name "Маникюрная студия Аймеди", Address "", Rating 0, Reviews 0, Rubrics [], Lat 0, Lon 0, CardURL ""; len==2.
`testdata/list_blocked.html`: страница, содержащая «подтвердите, что вы не робот» → `errors.Is(err, sources.ErrBlocked)`.
`ParseList("")` и `ParseList("<div>нет сниппетов</div>")` → 0 items, nil error.

Commit: `feat(v2): yandex.ParseList — селекторы v1 (RECON §4), ErrBlocked`.

## Task 4: yandex.ParseDetail

Files:
- Create: `parser/v2/internal/sources/yandex/detail.go` (или продолжение parse.go — на выбор), тесты в `parse_test.go`, `testdata/detail.html`, `testdata/detail_blocked.html`

Interfaces:
```go
type Detail struct {
    Rating       float64
    Reviews      int
    Address      string
    Phones       []string   // «value» из phones-блока + tel:-href; СЫРЫЕ строки, нормализация — конвейер (Ф6)
    URLs         []string   // cardjson.URLList
    SiteURL      string     // "url"\s*:\s*"(https?://[^"]+)" — первое совпадение
    LastReviewAt *time.Time // Ф3: всегда nil
    BranchCount  *int       // Ф3: всегда nil
}
func ParseDetail(pageHTML string) (Detail, error)
```
Регэкспы дословно RECON §4:
- rating/reviews: `cardjson.ReviewsBlock`; ok=false → 0/0.
- Address: `cardjson.Address`.
- Phones: `cardjson.PhonesBlock` → внутри захват `"value"\s*:\s*"([^"]+)"` (все); плюс tel: `href="tel:([^"]+)"` (все); порядок: JSON-значения, затем tel:-hrefs, не дублирующиеся по СЫРОМУ сравнению строк.
- URLs: `cardjson.URLList`.
- SiteURL: `"url"\s*:\s*"(https?://[^"]+)"` — первое совпадение; нет → "".
- Блокировка: те же три маркера, ДО разбора → `sources.ErrBlocked`.

Фикстура `testdata/detail.html`: страница с встроенным JSON вида
```
{"reviews":{"general_rating":4.8,"general_review_count":59,"general_review_count_with_stars":3},
 "address":"ул. Салиха Батыева, 17",
 "phones":[{"value":"+7 (917) 234-93-13"}],
 "urls":["https://vk.com/shokolad","https://shokolad-kzn.ru","https://2gis.ru/shokolad"],
 "url":"https://shokolad-kzn.ru"}
```
плюс где-то в HTML ссылка `href="tel:+78432911016"`.

Тест-ожидания: Rating 4.8, Reviews 59; Address "ул. Салиха Батыева, 17"; Phones `["+7 (917) 234-93-13", "+78432911016"]`; URLs `["https://vk.com/shokolad","https://shokolad-kzn.ru","https://2gis.ru/shokolad"]`; SiteURL "https://shokolad-kzn.ru"; LastReviewAt nil, BranchCount nil.
Страница без JSON-блоков → нулевой Detail, nil error; `testdata/detail_blocked.html` (маркер блокировки) → ErrBlocked.

Commit: `feat(v2): yandex.ParseDetail — регэкспы карточки v1 (RECON §4)`.
