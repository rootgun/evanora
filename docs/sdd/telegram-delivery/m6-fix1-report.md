# M6 fix1 report — редакция токена в ошибках Telegram-клиента

Дата: 2026-12-13. BASE: 1682d28. Веха M6 плана «Доставка лидов в Telegram»
(живая приёмка на VPS), фикс M4 шаг 4: «в ошибках не печатать URL с токеном».
Только `parser/v2`; план, экспорты, score, зависимости не менялись.

## Находка

Живой прогон notifier на VPS (реальная отправка) дал:

```
notifier: notify: документ не отправлен: telegram: sendDocument: parse "https://api.telegram.org/bot<8 цифр>:<35 симв.>\r/sendDocument": net/url: invalid control character in URL
```

Причина падения — `\r` в `.env` (CRLF), адресована вне кода (инвариант
«частичная отправка не помечает лид» сработал: отправок и `sent` нет).
Дефект кода: текст ошибки содержал URL с токеном.

Почему старый `redact` не спасал: `url.Error.Error()` печатает адрес через
`%q`, поэтому `\r` токена попадает в текст как escape-последовательность
`\r` (два символа: обратный слэш + `r`), а `strings.ReplaceAll(s, t.Token, …)`
искал сырой CR — совпадения не было. `TestTelegramNoRetry400` проверял только
ветку «сервер ответил 400», а ветка конструирования запроса
(`http.NewRequest` → `url.Parse`) шла наверх без редакции.

## Что сделано

- `internal/notify/telegram_test.go` — новый `TestTelegramParseErrorNoToken`:
  токен `"SECRET\rTOKEN"`, `SendMessage` и `SendDocument` (файл во
  `t.TempDir()`), ожидание: `err != nil`, в `err.Error()` и в
  `fmt.Errorf("notify: документ не отправлен: %w", err)` нет сырого токена,
  нет экранированного `SECRET\rTOKEN`, нет URL
  `api.telegram.org/bot<токен>`, есть `<redacted>`, префиксы
  `telegram: sendMessage:` / `telegram: sendDocument:` не изменились.
- `internal/notify/telegram.go` — `redact` расширен до всех форм записи
  токена (единая точка, через которую проходят все исходящие ошибки `do`):
  сырой токен, токен без крайних пробелов (`TrimSpace`), форма `strconv.Quote`
  и `strconv.QuoteToASCII` без кавычек (её и печатает `net/url` через `%q`),
  `url.QueryEscape` / `url.PathEscape`. Экранированные формы заменяются
  раньше сырых. Префиксы ошибок, логика повторов (429/5xx/сеть, `retry_after`,
  1/3/9 с), успешный путь и сигнатуры не менялись; новых зависимостей нет
  (`strconv` — stdlib). Комментарии русские.

Точки применения `redact` в `do` (без изменений, все ветки — ошибки):
ошибка сборки тела (`body()`), ошибка `http.NewRequestWithContext`
(эта и течёт), ошибка `HTTP.Do` после исчерпания повторов, ошибка чтения
ответа, `description`/тело ответа при HTTP != 200 и не-OK JSON.

## TDD-доказательства

RED (тест добавлен, фикс ещё не сделан):

```
$ cd parser/v2 && go test -count=1 -run 'TestTelegramParseErrorNoToken' -v ./internal/notify/
=== RUN   TestTelegramParseErrorNoToken
    telegram_test.go:264: SendMessage: в ошибке экранированный токен: "telegram: sendMessage: parse \"https://api.telegram.org/botSECRET\\rTOKEN/sendMessage\": net/url: invalid control character in URL"
    telegram_test.go:264: SendMessage: в ошибке URL с токеном: "telegram: sendMessage: parse \"https://api.telegram.org/botSECRET\\rTOKEN/sendMessage\": net/url: invalid control character in URL"
    telegram_test.go:264: SendMessage: в ошибке экранированный токен: "notify: документ не отправлен: telegram: sendMessage: parse \"https://api.telegram.org/botSECRET\\rTOKEN/sendMessage\": net/url: invalid control character in URL"
    telegram_test.go:264: SendMessage: в ошибке URL с токеном: "notify: документ не отправлен: telegram: sendMessage: parse \"...botSECRET\\rTOKEN/sendMessage\": ..."
    telegram_test.go:264: SendMessage: в ошибке нет <redacted>: "telegram: sendMessage: parse \"https://api.telegram.org/botSECRET\\rTOKEN/sendMessage\": net/url: invalid control character in URL"
    telegram_test.go:270: SendDocument: в ошибке экранированный токен: "telegram: sendDocument: parse \"https://api.telegram.org/botSECRET\\rTOKEN/sendDocument\": net/url: invalid control character in URL"
    telegram_test.go:270: SendDocument: в ошибке URL с токеном: "telegram: sendDocument: parse \"https://api.telegram.org/botSECRET\\rTOKEN/sendDocument\": net/url: invalid control character in URL"
    telegram_test.go:270: SendDocument: в ошибке экранированный токен: "notify: документ не отправлен: telegram: sendDocument: parse \"...botSECRET\\rTOKEN/sendDocument\": ..."
    telegram_test.go:270: SendDocument: в ошибке URL с токеном: "notify: документ не отправлен: telegram: sendDocument: parse \"...botSECRET\\rTOKEN/sendDocument\": ..."
    telegram_test.go:270: SendDocument: в ошибке нет <redacted>: "telegram: sendDocument: parse \"https://api.telegram.org/botSECRET\\rTOKEN/sendDocument\": net/url: invalid control character in URL"
--- FAIL: TestTelegramParseErrorNoToken (0.01s)
FAIL	evanora/parser/v2/internal/notify	0.121s
```

RED воспроизводит живую ошибку дословно (escape `\r` в URL) — значит тест
попадает в ту же ветку `url.Parse`, что и на VPS.

GREEN (после фикса), telegram-тесты целиком:

```
$ go test -count=1 -run 'TestTelegram' -v ./internal/notify/
--- PASS: TestTelegramSendMessage (0.02s)
--- PASS: TestTelegramSendDocument (0.00s)
--- PASS: TestTelegramRetry429 (0.00s)
--- PASS: TestTelegramNoRetry400 (0.00s)
--- PASS: TestTelegramParseErrorNoToken (0.00s)
PASS
ok  	evanora/parser/v2/internal/notify	0.140s
```

Полный набор из `parser/v2`:

```
$ go test -count=1 ./...
ok  	evanora/parser/v2/cmd/notifier	1.379s
ok  	evanora/parser/v2/internal/cli	6.834s
ok  	evanora/parser/v2/internal/config	1.190s
ok  	evanora/parser/v2/internal/dedup	0.489s
ok  	evanora/parser/v2/internal/export	8.015s
ok  	evanora/parser/v2/internal/fetch	1.171s
ok  	evanora/parser/v2/internal/match	0.972s
ok  	evanora/parser/v2/internal/normalize	0.858s
ok  	evanora/parser/v2/internal/notify	2.119s
ok  	evanora/parser/v2/internal/score	0.625s
ok  	evanora/parser/v2/internal/solvency	0.525s
ok  	evanora/parser/v2/internal/sources/cardjson	0.493s
ok  	evanora/parser/v2/internal/sources/dom	0.510s
ok  	evanora/parser/v2/internal/sources/twogis	0.537s
ok  	evanora/parser/v2/internal/sources/yandex	0.494s
ok  	evanora/parser/v2/internal/store	3.861s
ok  	evanora/parser/v2/internal/threshold	0.413s
ok  	evanora/parser/v2/internal/verify	1.889s
(no test files: v2, internal/sources)
```

```
$ go vet ./...        -> exit 0 (вывода нет)
$ gofmt -l .          -> пусто
$ go test -count=1 -v ./internal/notify/ | Select-String 'TESTTOKEN|SECRET|bot[0-9]{6,}|Bearer'
TOKEN-GREP: no matches
```

## Изменённые файлы

- `parser/v2/internal/notify/telegram.go` — `redact` + `tokenForms`,
  `quotedForm`, `quotedASCIIForm`; импорт `strconv`.
- `parser/v2/internal/notify/telegram_test.go` — `TestTelegramParseErrorNoToken`;
  импорт `fmt`.

Не тронуты: чужие изменения дерева (`CONTRACT.md`, `scripts/deploy-demo.sh`,
`docs/sdd/telegram-delivery/progress.md`, `agents_n8n/`, `.opencode/`),
`.env` не читался; в коммит вошли только два файла.

## Коммит

```
f46c4fd fix(v2): редакция токена в ошибках telegram-клиента
 parser/v2/internal/notify/telegram.go      | 50 ++++++++++++++++---
 parser/v2/internal/notify/telegram_test.go | 54 ++++++++++++++++++++++
 2 files changed, 100 insertions(+), 4 deletions(-)
```

## Риски / на что смотреть ревьюеру

1. Редакция — по формам записи токена, а не по «универсальному» шаблону
   `bot\S+`: percent-encoding и `%q` покрыты, но экзотическая перекодировка
   (например URL-escape с другим регистром hex, или токен, разрезанный
   переносом строки в тексте ошибки) теоретически может остаться. Для реальных
   путей `net/http`/`net/url` форм исчерпывающе мало.
2. Фикс не устраняет причину `\r` в `.env` (это вне кода, адресовано):
   клиент по-прежнему не отправит с таким токеном, но теперь не печатает
   его. Пользователь видит `bot<redacted>` и `invalid control character in URL`.
3. Пустой токен по-прежнему не редактируется (`redact` — no-op), а
   whitespace-only токен заменит все такие пробелы в тексте ошибки на
   `<redacted>` (деградация читаемости, не утечка). Реальный токен Bot API
   этому не соответствует.
4. Ошибки по-прежнему собираются строкой (`%s` от `err.Error()`), цепочка
   `errors.Is/As` для ошибки конструирования запроса не сохраняется —
   поведение M4 не менялось намеренно; при желании отдельный шаг на `%w`.
