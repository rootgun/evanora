# Отчёт: Ф3, батч Tasks 3+4 (yandex.ParseList + yandex.ParseDetail)

## Что реализовано

**Task 3 — yandex.ParseList**
- `parser/v2/internal/sources/sources.go` — пакет `sources`, sentinel `ErrBlocked = errors.New("sources: анти-бот страница")` (контракт `errors.Is` для Ф4).
- `parser/v2/internal/sources/yandex/parse.go` — `ListItem` + `ParseList(pageHTML string) ([]ListItem, error)`:
  - анти-бот маркеры (`unusual traffic`, `are you a robot`, `подтвердите, что вы не робот`) через `strings.Contains`, проверка **до** разбора → `sources.ErrBlocked`;
  - сниппеты: `li` с классом `search-snippet-view` И `data-object="search-list-item"` на одном элементе; без `data-id` — пропуск;
  - поля: SourceID (`data-id`), Name/Address (`search-business-snippet-view__title` / `__address`, через `normalize.Clean`), Rating (`business-rating-badge-view__rating-text`, `,`→`.`, ParseFloat, иначе 0), Reviews (`business-rating-with-text-view__count`, первая последовательность цифр `\d+`, иначе 0), Rubrics (`search-business-snippet-view__category`, Clean, порядок документа), Lat/Lon (`data-coordinates` "lat,lon", иначе 0,0), CardURL (первый `a.link-overlay`: href с префиксом `/maps/org/` → `https://yandex.ru`+href, иначе href как есть);
  - `.business-verified-badge` — селектор известен, поле НЕ заводится: зафиксировано комментарием в const-блоке parse.go;
  - пустая/мусорная страница → 0 items, nil error.

**Task 4 — yandex.ParseDetail**
- `parser/v2/internal/sources/yandex/detail.go` — `Detail` + `ParseDetail(pageHTML string) (Detail, error)`:
  - та же проверка блокировки до разбора → `sources.ErrBlocked`;
  - Rating/Reviews — `cardjson.ReviewsBlock` (ok=false → 0/0); Address — `cardjson.Address`; URLs — `cardjson.URLList`;
  - Phones: `cardjson.PhonesBlock` → внутри все `"value"\s*:\s*"([^"]+)"`, затем со всей страницы `href="tel:([^"]+)"` (все); порядок — JSON, потом tel:; дедупликация по СЫРОМУ сравнению строк; без телефонов → nil (нулевой Detail);
  - SiteURL: `"url"\s*:\s*"(https?://[^"]+)"`, первое совпадение, иначе "";
  - `LastReviewAt` / `BranchCount` — в Ф3 всегда nil (задокументированы в doc-комментарии полей и комментарием в ParseDetail);
  - страница без JSON-блоков → нулевой Detail, nil error.

**Попутная правка (doc-only):** doc-комментарий пакета в `yandex.go` обновлён — раньше говорилось, что парсинга HTML в пакете нет; теперь ParseList/ParseDetail есть (parse.go/detail.go), сеть по-прежнему Ф4. Логических изменений нет.

## TDD Evidence

**Task 3 RED:** `go test ./internal/sources/yandex/` →
```
# evanora/parser/v2/internal/sources/yandex
internal\sources\yandex\parse_test.go:9:2: package evanora/parser/v2/internal/sources is not in std
FAIL ... [setup failed]
```
Ожидаемо: пакета `sources` и функции `ParseList` ещё нет — тесты не компилируются.

**Task 3 GREEN:** `go test ./internal/sources/yandex/ -v` →
```
--- PASS: TestParseList, TestParseListBlocked, TestParseListEmpty, TestParseListFormats (все PASS)
```

**Task 4 RED:** после добавления detail-тестов `go test ./internal/sources/yandex/` →
```
internal\sources\yandex\parse_test.go:143:12: undefined: ParseDetail
internal\sources\yandex\parse_test.go:192:11: undefined: Detail
```
Ожидаемо: ParseDetail/Detail ещё не реализованы.

**Task 4 GREEN:** `go test ./internal/sources/yandex/ -v` → все 8 тестов PASS (включая TestParseDetail, TestParseDetailBlocked, TestParseDetailNoJSON, TestParseDetailPhonesDedup).

## Тесты и проверки

- Фокус-тесты во время итерации: `go test ./internal/sources/yandex/` — зелёный.
- Полный `go test -count=1 ./...`: все пакеты зелёные, КРОМЕ `internal/score` (TestLoadRealScoreYAML). **Сбой не из этого батча**: проверил на чистом worktree коммита `91934f4` (до моих коммитов) — идентичный сбой. Причина: коммит `061d3b4` «chore(score): niches v0» добавил niches в `score.yaml`, а тест `score_test.go:38-43` по-прежнему ждёт пустую секцию niches. Тест или yaml устарели — это вне моего таска, не трогал.
- `gofmt -l .` — пусто (прогонял именно gofmt -l; два файла сначала были отмечены — выправлены gofmt -w и перепроверены).
- `go vet ./...` — чисто.

## Файлы

Созданы: `parser/v2/internal/sources/sources.go`, `parser/v2/internal/sources/yandex/parse.go`, `detail.go`, `parse_test.go`, `testdata/list.html`, `list_blocked.html`, `detail.html`, `detail_blocked.html`.
Изменён: `parser/v2/internal/sources/yandex/yandex.go` (только doc-комментарий пакета).

## Коммиты

- `4d8c0a4` feat(v2): yandex.ParseList — селекторы v1 (RECON §4), ErrBlocked
- `e6e4f50` feat(v2): yandex.ParseDetail — регэкспы карточки v1 (RECON §4)

Оба в локальный main, push не выполнялся.

## Self-review

- Селекторы/регэкспы сверены с брифом дословно, ничего не «улучшено».
- Nil-guards: результат `dom.FindFirst` проверяется на nil до использования; `dom.HasClass` вызывается только на реальных узлах дерева (predicates идут по FindAll, nil не проходит) — parquet из ревью Tasks 1+2 соблюдён.
- Нет I/O, нет `net/http` в импортах парсинга.
- Fixtures синтетические, значения ожиданий — дословно из брифа; все тесты без сети.
- Доп-тесты не из фикстур: форматные варианты списка (запятая в rating, текст вокруг цифр) и дедуп телефонов — проверяют поведение, оговорённое брифом.
- Выходные значения (nil vs пустой слайс): Rubrics — всегда non-nil (бриф пишет "Rubrics []"); Phones/URLs — nil при отсутствии (бриф требует «нулевой Detail»); тесты проверяют len, а не DeepEqual, так что обе трактовки покрыты.
- По ходу были два своих бага (опечатка `snippetObjectAttr`, redeclare lat в parseCoordinates, неверный путь импорта cardjson, невалидное сравнение Detail через ==) — все найдены компилятором/тестами и исправлены до GREEN.

## Замечания/опасения

1. **Pre-existing сбой `internal/score`** (не из батча, см. выше): `score.yaml` имеет niches v0, тест ждёт пусто. Нужен апдейт теста или решение контроллера — оставляю на усмотрение ревьюера.
2. Doc-комментарий `yandex.go` изменён (см. выше) — единственное касание файла вне списка «Create», чисто документационное.
