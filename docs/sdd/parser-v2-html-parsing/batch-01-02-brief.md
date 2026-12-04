# Бриф: Ф3, батч Tasks 1+2 (dom + cardjson)

Ты имплементируешь первые две задачи фазы 3 парсера v2 (модуль `evanora/parser/v2`, каркас Ф2 уже существует, 13 пакетов, 77 тестов зелёные). Читай этот бриф как требования; значения и регэкспы — дословно.

## Global Constraints (обязательны)

- Новый код — только `parser/v2/**`. Эталоны не трогать: `parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`.
- Единственная новая зависимость: `golang.org/x/net/html`. goquery/cascadia НЕ вводятся. Запрещены: colly, chromedp/playwright, Telegram SDK, браузеры.
- Парсинг не делает I/O и не импортирует `net/http`: функции принимают строку HTML; сеть — Ф4.
- Тесты без сети и без эталонной БД: чистые функции, значения заданы ниже.
- Комментарии — русский; идентификаторы — английские.
- Go звать ТОЛЬКО по полному пути: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` (в PATH родительского процесса устарел).
- Каждый таск: TDD (тест сначала, увидеть падение, реализация, зелёный), `gofmt -l .` пусто, `go vet ./...` чисто, полный `go test ./...` зелёный перед коммитом, commit в локальный main (push запрещён).
- Регэкспы RECON §4 — дословно, это ФАКТ из бинарника v1; не «улучшать» их.

## Task 1: dom — обход HTML (golang.org/x/net/html)

Files:
- Modify: `parser/v2/go.mod` (+ `golang.org/x/net/html`, `go mod tidy`)
- Create: `parser/v2/internal/sources/dom/dom.go`, `dom_test.go`

Interfaces (потребуют Tasks 3 и 5 — точные сигнатуры):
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

Шаги:
1. Тесты: `Parse("<ul><li class=\"a b\">X</li></ul>")` → FindFirst по WithTagClass("li","b") находит узел, Text()=="X"; HasClass различает слова (class "search-snippet-view2" НЕ содержит "search-snippet-view"); Attr nil-безопасен (узла нет / атрибута нет → ""); мусор `"<<<"` → Parse без паники; FindAll на пустом дереве → 0.
2. Запустить — падает (пакета нет).
3. Реализовать; добавить зависимость в go.mod (`go mod tidy` — импорт реальный, стабильность tidy не нарушена).
4. Тест зелёный, vet чисто.
5. Commit `feat(v2): dom — обход HTML на x/net/html (решение §10: без goquery)`.

## Task 2: cardjson — общие регэкспы встроенного JSON карточек

Files:
- Create: `parser/v2/internal/sources/cardjson/cardjson.go`, `cardjson_test.go`

Interfaces (потребуют Tasks 4 и 6 — точные сигнатуры):
```go
package cardjson
func ReviewsBlock(pageHTML string) (rating float64, reviews int, ok bool)
func Address(pageHTML string) string          // "" если нет
func PhonesBlock(pageHTML string) (string, bool) // внутренности массива phones
func URLList(pageHTML string) []string
func PhoneObjects(block string) []string      // блок phones → объекты \{[^{}]*\}
```
Регэкспы — дословно RECON §4 (ФАКТ бинарника v1):
- ReviewsBlock: `"reviews"\s*:\s*\{\s*"general_rating"\s*:\s*([0-9.]+)\s*,\s*"general_review_count"\s*:\s*(\d+)(?:\s*,\s*"general_review_count_with_stars"\s*:\s*(\d+))?` — третий захват (with_stars) существует в регэкспе v1 и игнорируется.
- Address: `"address"\s*:\s*"([^"]+)"`
- PhonesBlock: `(?s)"phones"\s*:\s*\[(.*?)\]`
- URLList: `(?s)"urls"\s*:\s*\[((?:\s*"[^"]*"\s*,?)*)\]` + элементы `"([^"]+)"`
- PhoneObjects: объекты `\{[^{}]*\}` внутри блока.

Захваты сырые: JSON-эскейпы (`\"`, `\uXXXX`) не разворачиваются — выбор v2, регистрируется в PARITY на этапе Task 11, живая сверка Ф7. Не додумывать дополнительную логику (YAGNI).

Шаги:
1. Тест на синтетическом JSON:
   `{"reviews":{"general_rating":4.8,"general_review_count":59,"general_review_count_with_stars":3},"address":"ул. Баумана, 44","phones":[{"value":"+7 (917) 234-93-13"}],"urls":["https://vk.com/x","https://foo.ru"]}`
   → ReviewsBlock (4.8, 59, true); Address=="ул. Баумана, 44"; PhonesBlock: ok==true, внутренности содержат `{"value":"+7 (917) 234-93-13"}`; URLList==["https://vk.com/x","https://foo.ru"].
   Негативные кейсы: ReviewsBlock на строке без блока → (0, 0, false); Address без блока → ""; PhoneObjects на пустой строке → 0 объектов; URLList без блока → nil.
2. Запустить — падает.
3. Реализовать.
4. Зелёный, vet.
5. Commit `feat(v2): cardjson — регэкспы карточек v1 (RECON §4)`.
