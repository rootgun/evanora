# Отчёт: Ф3, батч Tasks 1+2 (dom + cardjson)

## Что реализовано

### Task 1: dom — обход HTML (`parser/v2/internal/sources/dom/`)
Новый пакет `dom` на `golang.org/x/net/html` (решение §10: без goquery/cascadia). Все 9 функций из брифа дословно:

- `Parse(pageHTML string) (*html.Node, error)` — обёртка над `html.Parse`; мусорный HTML ошибкой не считается (html.Parse восстанавливает сам).
- `FindAll(root, pred)` — все потомки в порядке документа, включая сам root; nil-безопасен (пустое дерево → 0).
- `FindFirst(root, pred)` — первый в порядке документа или nil.
- `Elements(root, tag)` — потомки с тегом tag (в дереве x/net/html имена тегов уже lowercase).
- `HasClass(n, class)` — class-атрибут разбит `strings.Fields`, точное слово («search-snippet-view2» НЕ содержит «search-snippet-view»).
- `Attr(n, key)` — значение атрибута или ""; nil-безопасен (бриф).
- `Text(n)` — конкатенация данных текстовых потомков без чистки.
- `WithTag(tag)`, `WithTagClass(tag, class)` — предикаты (элемент + точное слово в class).

Зависимость добавлена: `golang.org/x/net v0.63.0` (прямая), `go mod tidy` — tidy стабилен; косвенно подтянулся `golang.org/x/sys v0.50.0` (требование x/net, заменил v0.22.0 в indirect-секции — обычный эффект `go get`).

### Task 2: cardjson — регэкспы карточек (`parser/v2/internal/sources/cardjson/`)
Новый пакет с 5 регэкспами RECON §4 **дословно** (не «улучшены»):

- `reviewsRe` — блок reviews, третий захват `general_review_count_with_stars` присутствует в регэкспе и игнорируется.
- `addressRe`, `phonesRe` (`(?s)`), `urlsRe` (`(?s)` + элементы `"([^"]+)"`), `phoneObjectRe` (`\{[^{}]*\}`).

Функции: `ReviewsBlock` → (rating, reviews, ok; ParseFloat/Atoi, блок не найден → (0,0,false)); `Address` → "" если нет; `PhonesBlock` → (внутренности массива, ok); `URLList` → nil если нет; `PhoneObjects` → объекты блока.

Выбор v2 «сырые захваты» (JSON-эскейпы не разворачиваются) — в док-комментарии пакета и теста, зарегистрировано для PARITY Task 11.

## Тесты и результаты

Все значения из брифа дословно: синтетический JSON с (4.8, 59, with_stars=3), адрес «ул. Баумана, 44», телефон «+7 (917) 234-93-13», urls vk.com/x + foo.ru; HTML `<ul><li class="a b">X</li></ul>`.

Позитив: ReviewsBlock (4.8, 59, true); Address; PhonesBlock ok=true и блок содержит объект телефона; URLList порядок [vk, foo]; PhoneObjects 1 объект.
Негатив: ReviewsBlock без блока → (0,0,false); Address → ""; PhonesBlock ok=false; URLList → nil; PhoneObjects("") → 0.
Дополнительно (из шагов брифа): FindFirst по WithTagClass("li","b"), Text=="X"; HasClass точное слово; Attr(nil)/Attr без атрибута → ""; `Parse("<<<")` без паники и ошибки; FindAll(nil) → 0.

Команды и итоги:
- `go test ./internal/sources/dom/` → ok (11 тест-функций)
- `go test ./internal/sources/cardjson/ -v` → 7/7 PASS
- `go test ./...` → все 15 пакетов ok
- `gofmt -l .` → пусто; `go vet ./...` → чисто

## TDD Evidence

### Task 1 — RED
Команда: `go test ./internal/sources/dom/`
Вывод (фрагмент): `undefined: Parse / undefined: FindFirst / undefined: WithTagClass / undefined: Text / undefined: HasClass ... FAIL [build failed]`
Ожидаемо: пакета ещё нет — RED подтверждён.

### Task 1 — GREEN
Команда: `go get golang.org/x/net/html` → `go mod tidy` → `go test ./internal/sources/dom/`
Вывод: `ok evanora/parser/v2/internal/sources/dom 0.345s` — все тесты зелёные.

### Task 2 — RED
Команда: `go test ./internal/sources/cardjson/`
Вывод (фрагмент): `undefined: ReviewsBlock / undefined: Address / undefined: PhonesBlock ... FAIL [build failed]`
Ожидаемо: пакет не реализован.

### Task 2 — GREEN
Команда: `go test ./internal/sources/cardjson/ -v`
Вывод: 7/7 PASS (`ok evanora/parser/v2/internal/sources/cardjson`).

## Изменённые файлы

- `parser/v2/go.mod`, `parser/v2/go.sum` — + golang.org/x/net v0.63.0
- `parser/v2/internal/sources/dom/dom.go` (новый, 124 строки), `dom_test.go` (новый)
- `parser/v2/internal/sources/cardjson/cardjson.go` (новый, 88 строк), `cardjson_test.go` (новый)

## Коммиты (локальный main, push запрещён)

- `43a1224` feat(v2): dom — обход HTML на x/net/html (решение §10: без goquery)
- `56b74cf` feat(v2): cardjson — регэкспы карточек v1 (RECON §4)

## Self-review findings

1. **Исправлено в процессе:** первый тест на «сырой захват» был написан неверно — я ожидал, что регэксп v1 пройдёт сквозь экранированную кавычу `\"`, но верbatim-регэксп `[^"]+` останавливается на первой `"` — это и есть корректное сырое поведение v1. Тест переписан на `\uXXXX`-эскейпы без кавычек (`\u041c\u0423\u041f` → возвращается без декодирования в кириллицу). Смысл проверки (эскейпы не разворачиваются) сохранён.
2. `HasClass` намеренно не nil-безопасен: бриф требует nil-безопасность только для Attr; вызов HasClass(nil) в коде задач 3/5 не предполагается (предикаты всегда зовутся на узлах дерева). Отмечено как точка внимания для ревью.
3. `Text` собирает текст и от самого узла, если он текстовый — удобство для `Text(Elements(...)[0])` на текстовом узле; на элементах поведение ровно «текстовые потомки».
4. Обновление `golang.org/x/sys` v0.22.0 → v0.50.0 (indirect) — следствие `go get golang.org/x/net`; вне области tasks 1+2 по смыслу, но в рамках «новая зависимость» и `go mod tidy`.
5. I/O и net/http в парсинге отсутствуют; вне `parser/v2/**` ничего не изменено; эталоны (`parser/data/`, `parser/scraper`, `parser/config.yaml`, `parser/postproc/`) не тронуты.

## Замечания/опасения

Нет блокеров. Единственное решение, не покрытое брифом буквально: `Text` включает собственный текстовый узел root (см. п. 3 self-review) — если tasks 3/5/6 потребуют строго «потомки», правка тривиальна.
