# M4 report — Telegram, карточки и алерты

Дата: 2026-12-12. BASE: b2df8e3. Веха M4 плана «Доставка лидов в Telegram»
(PLAN.md, шаги 1–11), бриф `m4-brief.md`, спека §7.3/§7.4/§7.6, ruling R8–R11.

## Что реализовано

- `internal/notify/telegram.go` — `Sender`, `Telegram{BaseURL, Token, ChatID,
  HTTP, Sleep}`, `NewTelegram` (api.telegram.org, таймаут 30 с).
  `SendMessage`: POST form `chat_id`/`text`/`parse_mode=HTML` на
  `/bot<token>/sendMessage`. `SendDocument`: POST multipart `chat_id`,
  `caption`, файл `document` (имя = base zip) на `/bot<token>/sendDocument`,
  тело пересобирается на каждую попытку. Повторы 429/5xx/сеть с паузами
  1/3/9 с (три повтора, до четырёх запросов), 429 использует `retry_after`,
  если он больше нуля; 4xx кроме 429 — без повтора. Все ошибки проходят
  `redact` — токен в тексте ошибки заменяется на `<redacted>`.
- `internal/notify/format.go` — `EscapeHTML` (&, <, >, кавычки), `Card`
  (эмодзи tier, score, имя, ниша · адрес, рейтинг/отзывы/филиалы с русскими
  формами, телефон, «своего сайта нет», «Почему», обязательная строка
  `📄 leads/<slug>.json`, ссылки `<a href>` «Яндекс»/«2ГИС» только при
  непустом URL), `Digest` (карточки + «последний прогон упал: <error>» +
  «В очереди осталось N» при N < 3), `Alert` (`⚠️ <b>…</b>`).
- `internal/notify/run.go` — `Options.Sender`, реальная отправка вместо
  заглушки M3: `LastRun` → `NotifyCandidates(500)` → `SentSet` → `Pick` →
  `BuildBatch` → **документ → сообщение** → `MarkSent` только после успеха
  обоих. Прогонов нет — алерт «парсер ещё не запускался» (R8). Очередь
  пуста — один алерт (причина: упавший прогон / «прогон не дал новых
  лидов» / пустая очередь), без пустого zip. Новые лиды считаются
  `CountLeadsCreatedAfter(lastRun.StartedAt)`. Строки «прогон не дал новых
  лидов», «осталось N» и имя архива — в дайджесте; очередь < 3 после
  отправки — только строка, без второго алерта. Ошибка отправки — error →
  main печатает в stderr и выходит 1; sent не меняется, следующий запуск
  повторит. Dry-run (R11) не изменился: zip + slugs, exit 0, `Sender` не
  нужен.
- `cmd/notifier/main.go` — без `-dry-run` обязательны
  `TELEGRAM_BOT_TOKEN`/`TELEGRAM_CHAT_ID` (иначе ошибка и exit 1); с
  `-dry-run` env не читаются. `senderFromEnv` выделен для теста.
- Страховка slug-коллизии (m3-minor-2): до сборки zip проверяются имена
  `leads/<slug>.json` по выбранным лидам; при совпадении — ошибка
  `notify: коллизия slug …`, отправок и записей нет.

## TDD-доказательства

Шаг 1–3 (Telegram), RED:

```
$ go test -count=1 -run 'TestTelegram' ./internal/notify/
FAIL    evanora/parser/v2/internal/notify [build failed]
internal\notify\telegram_test.go:27:84: undefined: Telegram
internal\notify\telegram_test.go:30:10: undefined: Telegram
```

Реализация `telegram.go`, GREEN:

```
$ go test -count=1 -run 'TestTelegram' -v ./internal/notify/
--- PASS: TestTelegramSendMessage (0.00s)
--- PASS: TestTelegramSendDocument (0.01s)
--- PASS: TestTelegramRetry429 (0.00s)
--- PASS: TestTelegramNoRetry400 (0.00s)
ok      evanora/parser/v2/internal/notify   0.132s
```

Шаг 5 (формат), RED:

```
$ go test -count=1 -run 'TestCard|TestDigest|TestAlert' ./internal/notify/
internal\notify\format_test.go:34:10: undefined: Card
internal\notify\format_test.go:102:12: undefined: Digest
internal\notify\format_test.go:131:9: undefined: Alert
FAIL    evanora/parser/v2/internal/notify [build failed]
```

`format.go`, GREEN: все 6 тестов (CardContainsFields, CardEscapesHTML,
CardLinksOnlyWhenURL, DigestRemaining, DigestFailedRun, Alert) PASS.

Шаг 7 (поведение Run), RED:

```
$ go test -count=1 -run 'TestRun' ./internal/notify/
internal\notify\run_test.go:245:3: unknown field Sender in struct literal of type Options
FAIL    evanora/parser/v2/internal/notify [build failed]
```

`run.go` + `main.go`, GREEN (включая M3 dry-run):

```
$ go test -count=1 -run 'TestRun' -v ./internal/notify/
--- PASS: TestRunDryRunWritesZipNoState
--- PASS: TestRunMarksSentOnlyAfterBoth
--- PASS: TestRunPartialSendDoesNotMark
--- PASS: TestRunEmptyQueueSendsAlert
--- PASS: TestRunNoRunSendsAlert
--- PASS: TestRunLowQueueAddsLine
--- PASS: TestRunFailedRunAlertInDigest
--- PASS: TestRunSlugCollisionFails
ok      evanora/parser/v2/internal/notify   0.856s
```

`cmd/notifier`: `TestSenderFromEnv` PASS.

Шаг 10, полный набор (из parser/v2):

```
$ go test -count=1 ./...
ok  evanora/parser/v2/cmd/notifier 1.272s
ok  evanora/parser/v2/internal/notify 1.915s
... все 18 пакетов ok (no test files: v2, sources)
$ go vet ./...                -> exit 0
$ gofmt -l .                  -> пусто
$ go test -count=1 -v ./internal/notify/ ./cmd/notifier/ | select-string 'TESTTOKEN|Bearer|bot[0-9]{6,}'
TOKEN-GREP: no matches
```

## Изменённые файлы

- Созданы: `parser/v2/internal/notify/telegram.go`,
  `parser/v2/internal/notify/format.go`,
  `parser/v2/internal/notify/telegram_test.go`,
  `parser/v2/internal/notify/format_test.go`,
  `parser/v2/cmd/notifier/main_test.go`.
- Изменены: `parser/v2/internal/notify/run.go`,
  `parser/v2/internal/notify/run_test.go`,
  `parser/v2/cmd/notifier/main.go`.
- Не тронуты: `batch.go`, `select.go`, `state.go` и их тесты; чужие
  изменения дерева (CONTRACT.md, scripts/deploy-demo.sh, agents_n8n/,
  .opencode/) не индексировались.

## Находки само-ревью и решения

1. **Коллизия slug (m3-minor-2).** Минимальное решение — ошибка сборки до
   `BuildBatch`: `ensureUniqueSlugs` строит `Slug` по каждому выбранному
   лиду и падает при совпадении (`notify: коллизия slug %q у лидов A и B`).
   Почему не суффикс-2: переназначение имени пришлось бы проводить через
   `batch.go` (вне зоны M4) и синхронно класть в `Batch.Slugs`, иначе
   карточка в сообщении ссылалась бы на несуществующий файл. Ошибка
   воспроизводима и не теряет лид молча; тест
   `TestRunSlugCollisionFails` (нет zip, нет отправок, sent пуст).
2. **Digest и служебные строки.** Экспортируемая `Digest(leads, slugs,
   remaining, run)` дословна, но не знает числа новых лидов и пути zip.
   «Прогон не дал новых лидов» и имя архива добавляет внутренний
   `digest(..., digestExtras{noNew, archive})`, который вызывает Run;
   порядок строк — R10 (прогон / новые лиды / очередь / архив).
3. **Повторы.** «3 попытки с паузами 1/3/9» понято как три повтора (4
   запроса): иначе пауза 9 с не используется. Тесты фиксируют 2 запроса на
   429 и 1 на 400 — обе трактовки совместимы.
4. **Нет прогонов (R8).** Отправляется только алерт «парсер ещё не
   запускался», даже если в очереди есть лиды: без прогона нет метаданных
   партии, а алерт по R8 обязателен при любом состоянии очереди.
5. **`retry_after`** у 429 приоритетнее общего бэкоффа (пауза ровно
   столько, сколько просит Telegram); при отсутствии — 1/3/9.
6. **HTML.** Экранируются все интерполированные строки, включая href и
   `run.Error`; slug — тоже (страховка). `parse_mode=HTML` ставится только
   у сообщения, caption документа — простой текст из Run.
7. **main.** `tg` — `*Telegram`; в `Options.Sender` присваивается только
   при non-nil, чтобы не получить non-nil интерфейс с nil-указателем.

## Сомнения / на что смотреть ревьюеру

- Трактовка «3 попытки / паузы 1/3/9» (п. 3): при желании строго 3
  запросов — убрать последний элемент backoff.
- `Digest` не содержит строк «прогон не дал новых лидов» и имени архива
  при прямом вызове (п. 2) — ограничение дословной сигнатуры.
- PLAN M6 шаг 7 ожидает, что `-dry-run` печатает алерт при упавшем прогоне
  и 0 лидов; в M4 dry-run оставлен по M3/R11 (zip + slugs), алерт в
  dry-run появится в M6 при необходимости.
- Алерт при пустой очереди и упавшем прогоне содержит только строку
  «последний прогон упал: …» (это и есть алерт §7.6), без строки про
  пустую очередь.
