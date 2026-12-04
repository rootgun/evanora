# Отчёт: Ф3, батч Tasks 5+6 — twogis.ParseList + twogis.ParseDetail

## Что реализовано

**Task 5 — twogis.ParseList** (`parser/v2/internal/sources/twogis/parse.go`):
- Кандидаты: элементы `a` с непустым href, где href содержит `/search/` ИЛИ начинается с `/{citySlug}/firm/` (ФАКТ v1, RECON §4). SourceID — первый захват `/firm/(\d+)`; нет захвата → ссылка пропускается (пагинация/навигация отфильтровываются здесь).
- Текстовые потомки ссылки (все текстовые узлы, каждый TrimSpace): первый, матчащий `^[0-5](?:[.,]\d)?$` → Rating (`,`→`.` + ParseFloat); первый, матчащий `^(\d[\d\s\x{00a0}]*)\s*(?:оценк|отзыв)` → Reviews (пробелы/NBSP из цифр убираются, Atoi); первый, матчащий узловую форму `^\d+\s+филиал.*$` → BranchCount = N (ведущие цифры матча; исходная форма v1 `\s+\d+\s+филиал.*$` упомянута в комментарии как ПРЕДПОЛОЖЕНИЕ RECON §4).
- Name = `normalize.Clean` остатка текстов (не вошедших в rating/reviews/branch); пустое или >160 рун → элемент скипается (правило v1).
- `ErrBlocked` НЕ возвращается никогда (у 2ГИС нет капча-строк) — пакет `sources` даже не импортируется.
- Rubrics 2ГИС НЕ извлекаются: комментарий в заголовке файла (parseRubrics v1 не реконструирован, RECON §14; фиксация в PARITY — Task 11), поле не заводится.

**Task 6 — twogis.ParseDetail** (`parser/v2/internal/sources/twogis/detail.go`):
- Lat/Lon — регэксп point ФАКТ v1 дословно: `(?s)"point"\s*:\s*\{\s*"lat"\s*:\s*([0-9.]+)\s*,\s*"lon"\s*:\s*([0-9.]+)`; оба числа не парсятся → 0,0.
- Rating/Reviews — `cardjson.ReviewsBlock` (ok=false → 0/0); Address — `cardjson.Address`; URLs — `cardjson.URLList` (привязка к 2ГИС — ПРЕДПОЛОЖЕНИЕ RECON §4, отмечено в комментарии).
- Phones — `cardjson.PhonesBlock` → `cardjson.PhoneObjects` → в каждом объекте с `"type"\s*:\s*"phone"` захват `"text"\s*:\s*"([^"]+)"`; fax-объекты игнорируются; сырые значения, без разворота JSON-эскейпов (тот же выбор, что в cardjson).
- `LastReviewAt`/`BranchCount` — всегда nil в Ф3 (doc-комментарии полей; BranchCount в карточке не определяется — только список, Task 5).
- Строка-маркер `"contact_groups"` — ФАКТ v1, к извлечению не используется — комментарий в заголовке файла.

Мелкая правка сверх новых файлов: doc-комментарий пакета `twogis.go` («парсинг HTML здесь нет») устарел после появления parse.go/detail.go — поправлен, поведение не менялось.

## Тесты и результаты

Файлы: `parse_test.go` (6 тестов), `testdata/list.html`, `testdata/detail.html` — синтетические фикстуры по брифу дословно (кейсы 4–5 списка — инлайн-строки).

- `TestParseList` — фикстура: len==2; items[0] SourceID `70000001012345678`, Name `Шоколад`, Rating 4.8, Reviews 59, BranchCount nil; items[1] SourceID `70000001012345679`, Name `Аймеди`, Rating/Reviews 0/0, BranchCount != nil и ==2; пагинационная `/kazan/search/барбершоп/page/2` («Далее») пропущена.
- `TestParseListEmpty` — `ParseList("", "kazan")` → 0 items, nil error.
- `TestParseListSkips` — firm-ссылка с пустым текстом и с именем 161 руна → 0 items.
- `TestParseListFormats` — рейтинг без дробной части («5»), число отзывов с NBSP внутри цифр («1 NBSP 592 отзыва» → 1592), имя из остатка узлов.
- `TestParseDetail` — Lat 55.7965 / Lon 49.1082; Rating 4.8, Reviews 59; Address «ул. Баумана, 44»; Phones `["+7 (843) 291-10-16"]` (fax игнорируется); URLs `[vk, сайт]`; LastReviewAt/BranchCount nil.
- `TestParseDetailNoJSON` — страница без JSON → нулевой Detail, nil error.

Команды: `go test ./internal/sources/twogis/ -count=1` при итерациях; перед коммитами — полный `go test ./... -count=1` (все пакеты модуля ok), `gofmt -l .` пусто (один раз gofmt поймал выравнивание в parse.go — исправлено до коммита), `go vet ./...` чисто. Вывод тестов чистый (только PASS).

## TDD Evidence

**RED (Task 5)** — `go test ./internal/sources/twogis/ -count=1` после написания только тестов:
```
internal\sources\twogis\parse_test.go:27:16: undefined: ParseList
internal\sources\twogis\parse_test.go:70:16: undefined: ParseList
internal\sources\twogis\parse_test.go:86:16: undefined: ParseList
internal\sources\twogis\parse_test.go:102:16: undefined: ParseList
FAIL	evanora/parser/v2/internal/sources/twogis [build failed]
```
Ожидаемо: ParseList ещё не существует. (Попутно в тесте RED-этапа исправлен собственный баг: `\u00a0` внутри raw-string литерала — буквальный бэкслеш; NBSP теперь вставляется интерпретируемой строкой `"\u00a0"`.)

**GREEN (Task 5)** — после реализации parse.go: все 4 теста PASS (вывод `-v`: TestParseList, TestParseListEmpty, TestParseListSkips, TestParseListFormats PASS).

**RED (Task 6)** — та же команда после добавления detail-тестов:
```
internal\sources\twogis\parse_test.go:126:12: undefined: ParseDetail
internal\sources\twogis\parse_test.go:171:12: undefined: ParseDetail
FAIL	evanora/parser/v2/internal/sources/twogis [build failed]
```

**GREEN (Task 6)** — после detail.go + testdata/detail.html: все 6 тестов PASS; полный `go test ./... -count=1` модуля — все пакеты ok (cli, config, dedup, export, match, normalize, score, solvency, sources/*, store, threshold, verify).

## Изменённые файлы

- `parser/v2/internal/sources/twogis/parse.go` (новый, Task 5)
- `parser/v2/internal/sources/twogis/parse_test.go` (новый, тесты 5+6)
- `parser/v2/internal/sources/twogis/testdata/list.html` (новый)
- `parser/v2/internal/sources/twogis/detail.go` (новый, Task 6)
- `parser/v2/internal/sources/twogis/testdata/detail.html` (новый)
- `parser/v2/internal/sources/twogis/twogis.go` (doc-комментарий пакета — устаревшая строка о «парсинга здесь нет»)

Коммиты (локальный main, push не выполнялся):
- `aff632f` feat(v2): twogis.ParseList — ссылки/регэкспы v1, branch_count (RECON §4)
- `7f4ed85` feat(v2): twogis.ParseDetail — point/phones/urls v1 (RECON §4)

## Self-review

- Регэкспы дословно по брифу/RECON §4; branch-регэксп — узловая форма `^\d+\s+филиал.*$`, форма v1 отмечена в комментарии как ПРЕДПОЛОЖЕНИЕ.
- Ожидания фикстур совпадают с брифом; пагинационная /search/-ссылка отфильтровывается (покрыто тестом).
- I/O нет, `net/http` не импортируется; ErrBlocked нигде не возвращается; LastReviewAt/BranchCount(detail) всегда nil; Rubrics не заводятся.
- Имена идентификаторов английские, комментарии русские; стиль повторяет yandex-пакет.
- Один нюанс реализации (см. «Ограничения»): склейка текстовых узлов имени — `strings.Join(nameParts, " ")`.

## Ограничения / сомнения

1. **Разделитель при склейке имени.** Бриф: «конкатенация текстовых потомков». Имплементировано как join пробелом с последующим `normalize.Clean`: для однозначного имени фикстуры результат тот же («Шоколад»), но если имя реальной страницы разбито на несколько текстовых узлов, join сохраняет пробел между кусками (прямая конкатенация обрезанных TrimSpace узлов склеила бы слова: «Аптека»+«36,6» → «Аптека36,6»). Выбор v2 — зафиксировать в PARITY (Task 11) при живой сверке Ф7.
2. **Дедупликация по SourceID в списке** не делалась — в брифе не требуется (YAGNI); если одна firm-ссылка встретится дважды на странице, будут два ListItem. Живая сверка Ф7 покажет, нужно ли.
3. `pointRe` с `(?s)` допускает перенос строки между `"lat"` и значением — как в ФАКТЕ v1; постобработка/валидация координат — не уровень парсинга.
