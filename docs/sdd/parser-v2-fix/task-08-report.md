# Task 8 — match: константы и score — отчёт

## СТАТУС

✅ **ГОТОВО** — имплементировано по брифу, TDD RED→GREEN, весь `go test ./...` зелёный, `go vet` чисто, `gofmt -l` пусто, закоммичено локально.

## СДЕЛАНО

Пакет `parser/v2/internal/match` — таблица методов матчинга v1 (RECON §1/§6) с детерминированным приоритетом V2-SPEC §3.

- **Константы (ФАКТ бинарника v1, хардкод по брифу):** уверенности `ConfPhone` 0.98, `ConfPhoneNear` 0.85, `ConfPhoneFar` 0.60, `ConfCoordsName` 0.93, `ConfCoordsWeakname` 0.84, `ConfAddressName` 0.95, `ConfAddressNameWeak` 0.80, `ConfNameNear` 0.72; дистанционные пороги `NearMeters` 500 / `FarMeters` 2000; имена методов (`phone`, `phone+near`, `phone+far`, `coords+name`, `coords+weakname`, `address+name`, `name+near`) и статусы (`matched`/`has_site`/`ambiguous`).
- **`BrandKeys`** — 28 слов из RECON §6 дословно (16 русских + 12 английских), тест фиксирует состав и порядок.
- **`Result`** — `{Confidence float64; Method, Status string}`; нулевое значение = «нет пары».
- **`Score(a, b store.Org, coordMeters int, nameThreshold float64) Result`** — приоритет §3: `phone > coords+name > coords+weakname > address+name > phone+near > name+near`, первый подходящий метод; границы включительные (≤ дистанция, ≥ Similarity). `coordMeters`/`nameThreshold` — из аргументов (тесты проверяют и другие значения порога: 10 и 100).
- **Рейтинг диспетчера по phone-строкам применён:** при равенстве нормализованных телефонов `phone` (0.98, matched) срабатывает первым независимо от дистанции; `phone+near`/`phone+far` в v2 недостижимы — сохранены в доккомментарии-таблице пакета, константах и тестах как «сценарии v1-данных» (тесты 300 м и 1500 м с равным телефоном → `phone 0.98 matched`; 2500 м — тоже `phone`). Реализации недостижимых веток в `Score` нет — только документация (мертвого кода не оставлено).
- **Потребление `internal/normalize`:** `Similarity` (имена), `DistanceMeters` (хаверсин), `Name`/`Address` (фолбэк при пустых `NameNorm`/`AddressNorm`), `Phone`/`Phones` (элементы `Org.Phones` могут прийти в любом формате — прогоняются через `normalize.Phones`). Потребление `internal/store`: `store.Org` (сверено с фактическим кодом: Name/NameNorm/Address/AddressNorm/Lat/Lon/Phones…).
- **Слабое имя (weakname):** в обоих нормализованных именах встречается одно и то же слово-ключ из `BrandKeys` (`strings.Contains`, RECON §6).

## ФАЙЛЫ

- Создано: `parser/v2/internal/match/match.go` (185 строк), `parser/v2/internal/match/match_test.go` (384 строки).

## ПРОВЕРКА (TDD: RED+GREEN)

- **RED:** тест-таблица написана первой — сборка пакета падает (`undefined: Result, ConfPhone, …`), FAIL `build failed`. Зафиксировано до реализации.
- **GREEN:** после реализации — `go test ./internal/match/ -v`: 10 тестовых функций, все PASS, включая построчную таблицу методов и границы.
- **Тест-таблица (по каждой строке RECON §1):** phone 0.98 (2500 м, равный телефон); coords+name 0.93/matched; coords+weakname 0.84/has_site (общий brandKey «салон», Similarity 6/11 ≈ 0.55); address+name 0.95 (сильное имя) и 0.80 (слабое имя); name+near 0.72/ambiguous (300 м); «нет пары» → `Result{0, "", ""}`; два v1-сценария phone+near/phone+far → перекрыты phone.
- **Границы:** ровно 40 м → coords+name (≤ включительно); 40.1 м → падение в name+near (сильное имя) или «нет пары» (слабое); coordMeters=100/10 из аргумента; ровно 500 м → name+near; 500.1 м → нет пары; Similarity ровно = nameThreshold → coords+name, на один ulp выше порога → не coords+name (порог вычисляется той же `normalize.Similarity` — точная float-граница без магии констант); 2500 м с равным телефоном → phone.
- **Дополнительно:** фолбэк нормализации сырых полей, нормализация телефонов «8-900…»/«+7 (900)…», пустые/мусорные телефоны не дают phone, пустые адреса не дают address+name (guard), симметричность `Score(a,b) == Score(b,a)`, константы v1 (уверенности/методы/статусы/пороги), состав BrandKeys (28).
- **Финал:** `go test ./...` — все 9 пакетов ok; `go vet ./...` — чисто; `gofmt -l .` — пусто. `go mod tidy` не гонялся (новых зависимостей нет — только stdlib + internal/normalize + internal/store). Тесты без сети/БД.

## НЕ УДАЛОСЬ

- Ничего существенного. Отмечу: `CONTRACT.md` по пути из задания не существует (в каталоге `.superpowers/sdd/parser-v2-fix/` только брифы/диффы/прогрессы) — отчёт написан по формату из текста задачи (СТАТУС/СДЕЛАНО/ФАЙЛЫ/ПРОВЕРКА/НЕ УДАЛОСЬ/РИСКИ/Коммиты). Третьего прочтения RECON §1 не встретил — ruling диспетчера однозначен, BLOCKED не потребовался.

## РИСКИ

- **address+name — интерпретация условия.** В брифе условие «адрес+имя» с 0.95/0.80; для достижимости ветки 0.80 прочтено как: адреса равны И (Similarity ≥ порога ИЛИ общий brandKey), где сильное имя даёт 0.95, слабое — 0.80 (структурная параллель с coords+name/coords+weakname). Если диспетчер считает иначе (например, только сильное имя с 0.80 как v1-артефакт) — правка точечная (один case в `Score`).
- **weakname через `strings.Contains`:** ключ ищется подстрокой в нормализованном имени (закрывает словоформы вроде «медицинская»); на тестовых данных различие substring/word-match не влияет.
- **`FarMeters`/`ConfPhoneNear`/`ConfPhoneFar`/`MethodPhoneNear`/`MethodPhoneFar` в логике `Score` не используются** — сознательно (недостижимые строки v1-таблицы, документировано в доккомментарии пакета).
- **Точные float-границы (ровно 40 м / ровно 500 м)** построены инверсией хаверсина по меридиану; на текущей платформе детерминированы (пройдены), теоретически чувствительны к математике платформы — обычный риск для гео-тестов.
- `Result` будет потребляться пайплайном (Ф6) для записей в `matches` (`store.Match` поля Confidence/Method/Status совпадают 1:1).

## Коммиты

- `6013b16` feat(v2): match — таблица методов v1 (RECON §1/§6) — 2 файла, +569 строк (локально, без push; HEAD 9d6b8ea → 6013b16).

---

# Fix round 1 — Critical: guard пустых имён

## ЧТО ИЗМЕНЕНО

Находка ревью (Critical, подтверждена воспроизведением в RED): `Score(store.Org{}, store.Org{}, 40, 0.8)` давал `{0.93, coords+name, matched}` — `normalize.Similarity("", "") == 1` (задокументировано в normalize.go) → `strong=true`, а `DistanceMeters(0,0,0,0) == 0 ≤ coordMeters`; шире — две безымянные Org на ~300 м давали `{0.72, name+near, ambiguous}`. Вырожденные записи попадали в matches.

Фикс в `Score` (parser/v2/internal/match/match.go):
- Guard добавлен **сразу после phone-ветки** (по решению из ревью): `if nameA == "" || nameB == "" { return Result{} }` — пустое нормализованное имя любой из сторон не даёт имя-зависимых методов (coords+name, coords+weakname, address+name, name+near).
- Phone-ветка оставлена первой без изменений — равенство телефонов от имён не зависит и осмысленно само по себе (покрыто тестом).
- В док-таблицу пакета добавлено: строка «(нет пары)» включает пустое нормализованное имя любой из сторон.

## ПОКРЫВАЮЩИЕ ТЕСТЫ

Новый тест `TestScoreEmptyNamesGuard` (3 кейса):
1. `Score(store.Org{}, store.Org{}, 40, 0.8)` → `Result{}` (точечный сценарий ревьюера; до фикса — `{0.93, coords+name, matched}`).
2. Две безымянные Org («   » и «"» — нормализуются в пусто) на ~300 м → `Result{}` (до фикса — `{0.72, name+near, ambiguous}`).
3. Равный телефон при пустых именах → `phone 0.98/matched` — phone-ветка выше guard'а сохранена.

Minors из ревью (sharesBrandKey подстрока, ре-нормализация nameOf/addressOf, доп. пины) — не тронуты, отложены по указанию диспетчера.

## КОМАНДА И ВЫВОД

TDD: RED — `go test ./internal/match/ -run TestScoreEmptyNamesGuard` до фикса:
```
--- FAIL: TestScoreEmptyNamesGuard
    match_test.go:330: Score(Org{}, Org{}) = {Confidence:0.93 Method:coords+name Status:matched}, ожидался нулевой Result
    match_test.go:337: Score(безымянные, 300 м) = {Confidence:0.72 Method:name+near Status:ambiguous}, ожидался нулевой Result
```
GREEN — после фикса: `go test ./...` — все 9 пакетов ok; `go vet ./...` — чисто; `gofmt -l .` — пусто. `go mod tidy` не гонялся.

## КОММИТ

- `7fda902` fix(v2): match — guard пустых имён (ревью Task 8) — 2 файла, +41/−1 (локально, без push).
