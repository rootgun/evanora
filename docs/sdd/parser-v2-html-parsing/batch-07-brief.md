# Бриф: Ф3, Task 7 (normalize.ClassifyURLs + M7)

Ты имплементируешь задачу 7 фазы 3 парсера v2: расклад ссылок карточки по классам LinkKind и фикс M7. Читай этот бриф как требования; значения — дословно.

## Global Constraints (обязательны)

- Правки — только в `parser/v2/internal/normalize/**`. Эталоны не трогать.
- Комментарии — русский; идентификаторы — английские; тесты без сети.
- Go звать ТОЛЬКО по полному пути: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`.
- TDD (тест → RED → реализация → GREEN), `gofmt -l .` пусто (именно `-l`), `go vet ./...` чисто, полный `go test -count=1 ./...` зелёный перед коммитом (именно -count=1: кэш go test не отслеживает внешние файлы — урок леджера), commit в локальный main (push запрещён).
- Существующие функции normalize (LinkKind/HostOf/Unique/Clean) не ломать: их используют Ф2-тесты.

## Контекст

В `parser/v2/internal/normalize/normalize.go` уже есть: `LinkKind(host string, booking, socials, ignoreSite []string) Kind` (приоритет booking → social → ignore → own), `HostOf(rawURL string) string` (хост, www-префикс срезается, некорректный URL → ""), `Unique(ss []string) []string`. Kind-константы: KindOwn, KindBooking, KindSocial, KindIgnore.

RECON §5: «свой сайт» = первый хост из urls карточки, НЕ попавший в списки (ignore/booking/socials); booking → orgs.bookings; social → orgs.socials.

## Task 7

Files:
- Modify: `parser/v2/internal/normalize/normalize.go` (новая функция ClassifyURLs + фикс LinkKind)
- Modify: `parser/v2/internal/normalize/normalize_test.go`

Interfaces (потребит фаза 6 при записи orgs):
```go
// ClassifyURLs: siteURL — первый URL с хостом KindOwn; socials — KindSocial;
// bookings — KindBooking (в порядке входа, Unique). KindIgnore и пустые хосты
// отбрасываются. «Свой сайт» = первый хост НЕ из списков (RECON §5).
func ClassifyURLs(rawURLs []string, booking, socials, ignoreSite []string) (siteURL string, socials, bookings []string)
```
M7 (фикс из ревью Ф2): `LinkKind("", booking, socials, ignoreSite)` должен возвращать `KindIgnore` — пустой хост НЕ «свой сайт» (раньше падал в KindOwn). Ветка для "" — первой, до проверок списков. Поведение для непустых хостов не меняется (Ф2-тесты LinkKind должны остаться зелёными — проверь прогоном).

Тесты (точные значения):
1. Вход `["https://shokolad-kzn.ru", "", "https://vk.com/shokolad", "https://yclients.com/shokolad", "https://2gis.ru/foo"]`, списки: booking=["yclients.com"], socials=["vk.com"], ignoreSite=["2gis.ru"] → siteURL "https://shokolad-kzn.ru", socials ["https://vk.com/shokolad"], bookings ["https://yclients.com/shokolad"] (пустая строка и ignore-хост отброшены).
2. Все ссылки из ignore (напр. только "https://2gis.ru/foo") → ("", nil, nil); пустой вход → ("", nil, nil).
3. `LinkKind("", booking, socials, ignoreSite)` == KindIgnore (M7).
4. Прогон Ф2-тестов normalize (пакет целиком) — зелёные.

Commit: `feat(v2): ClassifyURLs — классификация ссылок карточки (RECON §5, M7)`.
