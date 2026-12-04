# Task 3 — normalize: формулы v1 (RECON §2/§5) + канонизация R4

## Требования (полный текст задачи)

**Files:**
- Create: `parser/v2/internal/normalize/normalize.go`, `normalize_test.go`

**Interfaces (Produces):**
```go
func Name(s string) string            // RECON §2: TrimSpace→lower→ё→е→«»"'`→пробел→не-буква/цифра→пробел→Fields→стоп-слова→Join→\s+→" "
func Address(s string) string        // RECON §2: как Name, но перед посимвольной чисткой 24 пары-синонима→пробел
func Phone(s string) string          // RECON §2: \D+→""; 11 цифр и первая 7|8→7+хвост10; 12 и «77»→срез первой; 10→7+номер; иначе ""
func Phones(raw string) []string     // Split ", " → Phone каждое, пустые выбросить
func Unique(ss []string) []string
func Similarity(a, b string) float64 // выбор v2: 1 - levenshtein/maxLen; комментарий: «выбор v2, сверка на Ф7 в PARITY»
func Fingerprint(name, address string, phones []string) string // R4: firstPhone = лексикографический минимум phones
func FingerprintV1(name, address, firstPhoneRaw string) string // v1-паритет: первый телефон источника
func LinkKind(host string, booking, socials, ignoreSite []string) Kind // Kind: KindBooking|KindSocial|KindIgnore|KindOwn; точное совпадение хоста ИЛИ суффикс *.{домен} (RECON §5)
func HostOf(rawURL string) string
func DistanceMeters(lat1, lon1, lat2, lon2 float64) float64
func Clean(s string) string
```
Стоп-слова Name: `ооо оао зао пао ао ип нко фгуп муп гуп`. 24 пары Address и списки доменов — дословно из RECON §2/§5 (`docs/RECON.md`).

**Алгоритмы — источник истины:** `docs/RECON.md` §2 (нормализаторы, fingerprint — дизассемблированы, точные) и §5 (LinkKind/списки). Читай их перед реализацией. Формула: `fp = hex(sha256(Name(name)+"|"+Address(address)+"|"+Phone(firstPhone))[0:16])` — 32 hex-символа.

**Шаги (TDD):**
1. Тест-фикстуры (значения из эталонной БД, дословно):
   - `Name("Шоколад")`→`"шоколад"`; `Name("ООО Ёлка")`→`"елка"`.
   - `Address("Улица Адоратского, 27, Казань")` == `Address("ул. Адоратского, 27")` == `"адоратского 27"`; `Address("ул. Салиха Батыева, 17, офис 1007")`→`"салиха батыева 17 офис 1007"`.
   - Phone-ветки: `"89033052390"`→`"79033052390"`, `"779625627086"`→`"79625627086"`, `"7903305239"`→`"79033052390"`, `"abc"`→`""`.
   - `FingerprintV1("Шоколад", "ул. Салиха Батыева, 17, офис 1007", "79172349313")`→`"07642b7cd6593a38a1a1652afbb1a0e0"`; `FingerprintV1("Aitan Babayeva", "Улица Адоратского, 27, Казань", "79179259436")`→`"bbffa0a86025abcf774df266278ce06f"`; то же имя/адрес, firstPhone `"79625627086"`→`"56d9860a557fcfc4033118acb23decb5"`.
   - R4: `Fingerprint` от Аймеди (`phones = "79297614777, 79033052390"`): перестановка телефонов НЕ меняет результат; результат != `FingerprintV1(..., "79297614777")` (v1-эталон `0b0a903a87c6057684bff5bb6aca2fa5`); для Шоколада (один телефон) `Fingerprint` == v1-эталон.
   - `LinkKind("yclients.com", booking, socials, ignore)`→booking; `("vk.com",…)`→social; `("2gis.ru",…)`→ignore; `("my-salon-kzn.ru",…)`→own; `("foo.yclients.com",…)`→booking (суффикс-домен).
   - `DistanceMeters` одинаковых точек → 0; ~40 м при разнице широты ~0.00036°.
2. Запустить — падает.
3. Реализовать по RECON §2/§5; юникод — `unicode.IsLetter/IsDigit`.
4. Тест зелёный, vet чисто.
5. Commit `feat(v2): normalize — формулы v1 + канонизация R4`.

## Global Constraints (обязательны)

- Новых зависимостей НЕ добавлять (чистая логика, stdlib: crypto/sha256, unicode, strings, regexp, net/url, math).
- Эталоны не трогать. Тесты — чистые функции, без файлов и сети.
- Комментарии — русский; идентификаторы — английские.
- Финал: `gofmt -l .` пусто, `go vet ./...` чисто, все тесты модуля зелёные, commit в main ЛОКАЛЬНО (без push).

## Контекст от предыдущих задач

- Модуль `evanora/parser/v2` существует (Task 1: go.mod/main/cli; Task 2: internal/config). Твоя задача — `internal/normalize`, ни на чьи интерфейсы не опирается, её будут потреблять match/dedup/verify (Tasks 8/9/11).

## Окружение

- Git-корень: C:\project-evanora. Go: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"` (или добавь в $env:Path в начале команды).
- `docs/RECON.md` — прочитай §2 и §5 полностью перед реализацией.
