# Task 3 — normalize: отчёт

## СТАТУС

done (с одной задокументированной оговоркой по фикстуре Phone — см. «НЕ УДАЛОСЬ»/«РИСКИ»).

## СДЕЛАНО

- Создан пакет `internal/normalize`: чистая логика без I/O и без зависимостей от других пакетов проекта.
- `Name` — RECON §2 дословно: TrimSpace → lower → ё→е → «»"'` → пробел → посимвольно (unicode.IsLetter/IsDigit, остальное → пробел) → Fields → удаление стоп-слов (`ооо оао зао пао ао ип нко фгуп муп гуп`) → Join(" ") → `\s+` → " ".
- `Address` — RECON §2: TrimSpace → lower → ё→е → 24 пары-синонима → " " (дословный список, каждая пара проверена тестом) → посимвольная чистка → TrimSpace → `\s+` → " ".
- `Phone` — RECON §2/дизассемблер: `\D+`→""; 11 цифр с первой 7|8 → «7»+хвост10; 12 цифр и «77» → срез первой; 10 цифр → «7»+номер; иначе "".
- `Phones` — разбор по запятой (как Split в v1-Fingerprint), Phone на каждое, пустые/мусор выбрасываются.
- `Unique` — дедуп с сохранением порядка первого вхождения.
- `Similarity` — 1 − Левенштейн/maxLen по рунам; в комментарии отмечено «выбор v2, сверка на Ф7 в PARITY».
- `Fingerprint` — R4: firstPhone = лексикографический минимум нормализованных телефонов, порядок списка не влияет; формула хэша общая с v1.
- `FingerprintV1` — v1-паритет: `hex(sha256(Name+"|"+Address+"|"+Phone(firstPhone))[0:16])`, 32 hex-символа. Дополнительно реализован найденный в дизассемблере v1 фолбэк: если склейка состоит только из «| », хэшируется `lower(trimspace(raw-склейка))`.
- `LinkKind`/`Kind` (KindOwn|KindBooking|KindSocial|KindIgnore) — RECON §5: точное совпадение хоста или суффикс `*.{домен}`; приоритет booking → social → ignore → own.
- `HostOf` — по дизассемблеру v1: TrimSpace, подстановка `http://` при отсутствии схемы, хост без порта, нижний регистр, срез префикса `www.`, некорректный URL → "".
- `DistanceMeters` — хаверсин, R = 6 371 000 м.
- `Clean` — по дизассемблеру v1: NBSP, U+200B..U+200D, BOM → пробел, TrimSpace, `\s+` → " ".
- Тесты: все фикстуры брифа (кроме оговорённого входа Phone), плюс границы — все 24 пары Address, все ветки Phone, стоп-слова, кавычки, суффикс-домены, приоритет списков, пустые входы.
- `go.mod` не менялся, `go mod tidy` не запускался, новых зависимостей нет (stdlib: crypto/sha256, encoding/hex, math, net/url, regexp, strings, unicode).

## ФАЙЛЫ

- `parser/v2/internal/normalize/normalize.go` — новый, 334 строки.
- `parser/v2/internal/normalize/normalize_test.go` — новый, 308 строк (14 тестов).

## ПРОВЕРКА

TDD:

- **RED**: `go test ./internal/normalize/` → `FAIL evanora/parser/v2/internal/normalize [build failed]`, ошибки `undefined: Name`, `undefined: Address`, `undefined: Phone`, `undefined: Phones`, `undefined: Unique`, `undefined: Similarity`, `undefined: FingerprintV1`, `undefined: Fingerprint` (и далее). Причина: тесты написаны до реализации и ссылаются на ещё не созданные символы пакета — компиляция невозможна.
- **GREEN**: `go test ./...` →
  - `? evanora/parser/v2 [no test files]`
  - `ok evanora/parser/v2/internal/cli (cached)`
  - `ok evanora/parser/v2/internal/config (cached)`
  - `ok evanora/parser/v2/internal/normalize 0.351s`
  - `go test ./internal/normalize/ -v` — 14/14 PASS (Name, Address, AddressPairsAll, Phone, Phones, Unique, Similarity, FingerprintV1, FingerprintR4, FingerprintEmptyFallback, LinkKind, HostOf, DistanceMeters, Clean).

Прочее:

- `go vet ./...` — без вывода, код 0.
- `gofmt -l .` — пусто.
- Дополнительная сверка с эталонной БД (временный пакет `tmpcheck`, после проверки удалён и в коммит не попал): `go run ./tmpcheck` по `parser/data/scraper.db` (mode=ro) → `distinct rows: 1501, v1 mismatches: 0, R4 changed: 38`. То есть `FingerprintV1` совпал с `leads.fingerprint` на всех 1501 различных наборах (покрывают все 11528 живых строк); R4 меняет ключ у 38 наборов — ожидаемое следствие минимума вместо первого телефона.

## НЕ УДАЛОСЬ

- Дословно воспроизвести фикстуру `Phone("7903305239") → "79033052390"` без нарушения паритета v1 — невозможно: RECON §2 («10 цифр → 7+номер») и дизассемблер v1 (ветка `len == 10` → `concat("7", digits)`) дают `"77903305239"`. Ожидаемое `"79033052390"` получается из 10-значного национального номера `"9033052390"`. Похоже на опечатку входа в брифе/плане (в эталонной БД 10-значных телефонов нет — проверено SQL по `leads.phone`). В тесте закреплены оба случая: `"9033052390" → "79033052390"` (намерение фикстуры) и `"7903305239" → "77903305239"` (фактическое поведение v1). Реализация — по RECON/дизассемблеру.

## РИСКИ

- Оговорка Phone выше: диспетчеру решить — исправить вход в брифе/плане на `"9033052390"` либо принять паритет v1 как есть. На продовых данных (11/12 цифр, 10-значные номера с 9) расхождения нет.
- `Similarity` — выбор v2 (v1-формула не восстановлена): пороги и сверка — на Ф7 в PARITY.
- R4 намеренно меняет fingerprint у 38/1501 distinct наборов (min ≠ первый телефон). В PARITY это ожидаемое расхождение, не баг.
- `LinkKind` по брифу принимает хост, тогда как v1 принимал сырой URL и сам вызывал `hostOf`. Потребителям (Tasks 8/9/11) передавать `normalize.HostOf(url)`; иначе суффикс-проверки на URL сработают неверно.
- Часть поведения v1 восстановлена из дизассемблера сверх текста RECON §2: фолбэк `Fingerprint`, `Clean`, подстановка схемы и срез `www.` в `HostOf`. Покрыто тестами, но `Clean` эталонными данными не сверялся (в RECON его описания нет).
- `go.mod` не трогал (по указанию); новых зависимостей нет.

## Коммиты

- `5aac8a9` — `feat(v2): normalize — формулы v1 + канонизация R4` (локально, без push).

---

# Fix round 1 (ревью Task 3)

## СТАТУС

done — оба ruling исполнены, регрессий нет.

## СДЕЛАНО

- **Ruling 1 (дословная формула).** Из `FingerprintV1` удалена ветка фолбэка (`strings.Trim(src, "| ") == ""` → `lower(trimspace(raw))`). Теперь безусловно: `hex(sha256(Name(name)+"|"+Address(address)+"|"+Phone(firstPhone))[0:16])`. Вырожденный вход (все части пусты) → `sha256("||")`. Комментарий функции обновлён (без фолбэков, вырожденный случай детерминирован).
- **Ruling 2 (семантика R4).** Комментарий `Fingerprint` уточнён: минимум по нормализованным телефонам (входные прогоняются через `Phone`; V2-SPEC §4); формат и порядок на ключ не влияют.
- **Тесты.**
  - `TestFingerprintEmptyFallback` заменён на `TestFingerprintDegenerate`: pinned `hex(sha256("||")[:16]) = 565d240f5343e625ae579a4d45a770f1` с подписью «вычислено по формуле, не из эталонной БД».
  - Добавлен `TestFingerprintR4MixedFormats`: `Fingerprint(…, ["779625627086","89033052390"])` == `Fingerprint(…, ["79033052390","79625627086"])` (сырые форматы == нормализованные с перестановкой) и == `FingerprintV1(…, "79033052390")` — минимум нормализованных.
  - В `TestFingerprintR4` R4-хэш `306ef52c…` помечен «вычислено по формуле, не из эталонной БД»; v1-эталоны из БД (`0b0a903a…`, `07642b7c…`) не тронуты.
- `Unique(nil)` / `Phones("")`-контракт не тронут; `go.mod` не менялся, `go mod tidy` не запускался.

## ПРОВЕРКА

- `go test ./...` →
  - `? evanora/parser/v2 [no test files]`
  - `ok evanora/parser/v2/internal/cli (cached)`
  - `ok evanora/parser/v2/internal/config (cached)`
  - `ok evanora/parser/v2/internal/normalize 0.364s`
- `go test ./internal/normalize/ -v` — 15/15 PASS, в т.ч. `TestFingerprintR4MixedFormats`, `TestFingerprintDegenerate`, `TestFingerprintV1`, `TestFingerprintR4`.
- `go vet ./...` — без вывода, код 0.
- `gofmt -l .` — пусто.
- Паритет с БД не затронут: ветка фолбэка в эталонных строках не срабатывала (сверка 1501/1501 ранее шла по чистой формуле).

## Коммиты

- `6c66915` — `fix(v2): FingerprintV1 без фолбэка + R4-семантика (ревью Task 3)` (локально, без push).

