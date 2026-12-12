# Бриф M4 — Telegram, карточки и алерты

Источник: PLAN.md, веха M4. Текст вехи — дословно; «Контекст» — интерфейсы от M2/M3 и существующего кода; «Ruling» — решения диспетчера и требования спеки.

## Файлы

- Создать: `parser/v2/internal/notify/telegram.go`
- Создать: `parser/v2/internal/notify/format.go`
- Изменить: `parser/v2/internal/notify/run.go`
- Изменить: `parser/v2/cmd/notifier/main.go`
- Тест: `parser/v2/internal/notify/telegram_test.go`, `format_test.go`, `run_test.go`

## Интерфейсы (из плана, дословно)

```go
type Sender interface { SendMessage(ctx context.Context, text string) (int64, error); SendDocument(ctx context.Context, path, caption string) (int64, error) }
type Telegram struct { BaseURL, Token, ChatID string; HTTP *http.Client; Sleep func(time.Duration) }
func NewTelegram(token, chatID string) *Telegram
func EscapeHTML(s string) string
func Card(l store.Lead, slug string) string
func Digest(leads []store.Lead, slugs map[string]string, remaining int, run *store.Run) string
func Alert(text string) string
```

`Options` получает `Sender Sender`.

## Шаги (TDD, порядок не менять)

- [ ] 1. `telegram_test.go`: `TestTelegramSendMessage`. `httptest.Server` проверяет путь `/bot<token>/sendMessage`, поля `chat_id`, `text`, `parse_mode=HTML`. Ожидание: PASS после реализации.
- [ ] 2. `TestTelegramSendDocument`: multipart содержит `chat_id`, `caption`, файл с байтами zip; ответ `{"ok":true,"result":{"message_id":42}}`.
- [ ] 3. `TestTelegramRetry429`: первый ответ 429 с `retry_after`, второй 200; `Sleep` подменён, проверено 2 запроса. `TestTelegramNoRetry400`: 400 → одна попытка, ошибка содержит `description`, но не токен.
- [ ] 4. Реализовать `Telegram`: POST form/multipart, таймаут 30 с, 3 попытки на 429/5xx/сетевые ошибки с паузами 1/3/9 с, 4xx кроме 429 без повтора. В ошибках не печатать URL с токеном.
- [ ] 5. `format_test.go`: `TestCardEscapesHTML` (имя с `<`, `&`), карточка содержит `leads/<slug>.json`, телефон, рейтинг, отзывы, ссылки; `TestDigestRemaining` содержит «осталось N»; `TestAlert` не пустой.
- [ ] 6. Реализовать `format.go`: HTML-экранирование, карточка по образцу спеки, ссылки «Яндекс»/«2ГИС» только при непустом URL, `parse_mode=HTML`.
- [ ] 7. `run_test.go`: `TestRunMarksSentOnlyAfterBoth` с фейковым `Sender`, который считает вызовы; `TestRunPartialSendDoesNotMark` (документ ок, сообщение ошибка) — `sent` пуст; `TestRunEmptyQueueSendsAlert` — 0 кандидатов, отправлен только алерт, `sent` пуст. `TestRunLowQueueAddsLine` — 1–2 лида, дайджест и «осталось N».
- [ ] 8. Дописать `Run`: собрать batch, отправить документ, отправить сообщение, только после обоих `MarkSent`. Если выбрано 0 — алерт. Если последний прогон упал или новых лидов 0 (считать `CountLeadsCreatedAfter(lastRun.StartedAt)`) — строка в дайджесте. Если очередь меньше 3 после отправки — строка, без второго алерта. При ошибке отправки — exit 1 и запись в stderr; повтор на следующем запуске.
- [ ] 9. `cmd/notifier/main.go`: без `-dry-run` читать `TELEGRAM_BOT_TOKEN` и `TELEGRAM_CHAT_ID`; если пусто — ошибка. `-dry-run` работает без них.
- [ ] 10. `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .`; проверка, что в логах/ошибках нет токена (grep по тестовым строкам).
- [ ] 11. Коммит: `feat(v2): notifier — Telegram, карточки и алерты`.

**Проверка вехи:** unit-тесты Telegram зелёные; частичная отправка не помечает лид; карточка содержит имя файла; токен не утекает.

## Контекст: интерфейсы от M2/M3 (уже в коде)

- M3: `notify.Options{ConfigPath, StatePath, OutDir, Limit, DryRun, Now}`, `notify.Run(opts) error`, `BuildBatch`, `Pick`, `OpenState/SentSet/MarkSent`, `Slug`. M4 расширяет Options полем `Sender Sender` (nil в dry-run) и дописывает Run.
- M2: `export.WriteLeadsCSV/JSONL/BriefsJSONL`, `export.LeadJSON/LeadBrief`, `store.OpenReadOnly/NotifyCandidates/CountLeadsCreatedAfter`, `store.LastRun`.
- Карточка — образец спеки §7.3 (HTML, parse_mode=HTML, имя файла `leads/<slug>.json` обязательно, строки «Ещё N в очереди» и имя архива; эмодзи/порядок строк — на усмотрение в пределах образца).

## Требования спеки, обязательные в M4 (§7.4, §7.6 —Authorities при конфликте с планом)

- Порядок: собрать zip → отправить документ → отправить сообщение. Любой шаг упал — лид НЕ помечается; следующий запуск повторит. Дубликат zip при сбое допустим, потеря лида — нет.
- Сообщение и документ шлются только в `TELEGRAM_CHAT_ID`. Входящих команд нет, вебхуков нет.
- Ruling R8 (из pre-flight, спека §7.6): «Нет ни одного прогона» — алерт «парсер ещё не запускался» (LastRun не вернул прогона; очередь пуста или нет — алерт всё равно).
- Последний прогон упал — строка в дайджесте «последний прогон упал: <error>»; очередь пуста при этом — это сообщение и есть алерт.
- Прогон завершён, новых passing-лидов 0 — строка «прогон не дал новых лидов» (счёт через CountLeadsCreatedAfter(lastRun.StartedAt)).
- Очередь 0 — одно сообщение-алерт, без пустого дайджеста. Очередь 1–2 — дайджест с «осталось N». После отправки осталось <3 — та же строка, без второго алерта.
- Telegram 4xx (кроме 429) — запись в stderr/journald и exit 1; 429 — пауза и повтор; недоступен совсем — stderr и exit 1, не молча.

## Rulings

- R9 (2026-12-12): секреты в тестах — фиктивные значения (`TESTTOKEN`, `12345`); grep-проверка шага 10 — по строкам фиктивного токена в выводе ошибок тестов (тест «ошибка не содержит токен» уже покрывает это программно).
- R10 (2026-12-12): `Digest` собирается так: карточки выбранных + служебные строки (упавший прогон / «прогон не дал новых лидов» / «осталось N» / имя архива). Итоговый текст ≤ 4096 символов не проверяем (данные маленькие), но EscapeHTML применяем ко всем интерполированным строкам.
- R11 (2026-12-12): dry-run (M3) не изменился: без Sender — печать пути zip и slug, exit 0; main.go без -dry-run требует env, с -dry-run — нет (шаг 9).

## Ограничения (глобальные, из плана)

- Сторонних зависимостей нет; net/http, httptest — стандартная библиотека.
- Комментарии в коде — по-русски, стиль репо.
- Токен и chat_id не попадают в ошибки, логи, zip, git и сообщения (РЕВЬЮ-ФОКУС №4). Ошибка запроса не содержит URL с токеном.
- Никаких авто-отправок клиентам: бот шлёт только владельцу в TELEGRAM_CHAT_ID; массовых рассылок нет.
- В коммит — только файлы вехи: notify/telegram.go, notify/format.go, notify/run.go, cmd/notifier/main.go + тесты (telegram_test.go, format_test.go, run_test.go). Чужие изменения (CONTRACT.md, scripts/deploy-demo.sh, agents_n8n/, .opencode/) не коммитить.
- Коммит один, сообщение из шага 11.
