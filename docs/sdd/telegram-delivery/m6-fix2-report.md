# M6 fix2 report — dry-run печатает алерт вместо отправки

Дата: 2026-12-13. BASE: f46c4fd. Веха M6 плана «Доставка лидов в Telegram»,
шаг 7 (живая приёмка) и R21/R25: «dry-run печатает сообщение, которое было бы
отправлено: дайджест/алерт, без отправки». Скоуп R25: только АЛЕРТ-ветки
`Run`; дайджест при непустой очереди в dry-run не добавлялся, контракт M3
(zip + slugs) не менялся.

## Находка

Живой `notifier ... -dry-run` на VPS при временной БД (последний прогон
`finished` с непустым `error`, 0 лидов) напечатал только `dry-run: zip ...`
и вышел 0 — алерта нет. Причина в коде: ветка `opts.DryRun` возвращала
`nil` сразу после печати zip и slugs, до всех алерт-ветвей (`!found` и
`len(picked) == 0`), поэтому текст, который был бы отправлен, не выводился.

## Что сделано

- `internal/notify/run.go`:
  - Решение «нужен ли алерт и какой» вынесено в `queueAlert(db, run, found,
    picked) (text string, newLeads int, err error)`: `!found` → «парсер ещё не
    запускался» (R8); пустая очередь → `emptyQueueText` (упавший прогон /
    «прогон не дал новых лидов» / «очередь пуста»); иначе — пустой текст.
    Число новых лидов (`CountLeadsCreatedAfter`) считается только при чистом
    завершённом прогоне — как и раньше, но теперь в одном месте.
  - Dry-run: после печати `dry-run: zip <path>` и slug'ов печатает в тот же
    stdout ровно то сообщение, которое ушло бы:
    `dry-run: алерт (не отправлен):` + `Alert(text)` (т.е. `⚠️ <b>…</b>`,
    с тем же HTML-эскейпингом, что у реальной отправки). `Sender` не
    вызывается (в dry-run он `nil`, как в `main.go`), `notifier.db` не
    меняется.
  - Не-dry-run: поведение прежнее — один алерт через `sendAlert` вместо
    дайджеста при `!found` или пустой очереди; порядок «алерт → BuildBatch →
    документ → сообщение → MarkSent» сохранён. Дайджест, `digestExtras`
    (`noNew`, `archive`), zip-сборка и сигнатуры не менялись.
  - Печать — тем же механизмом, что и dry-run-строка zip (`fmt.Printf` в
    stdout); новых зависимостей и параметров нет.
- `internal/notify/run_test.go` — `TestRunDryRunPrintsAlert` (три подкейса:
  упавший прогон, прогонов нет, прогон без новых лидов) + хелпер
  `captureStdout` (временный файл в `t.TempDir()`, `os.Stdout` подменяется и
  восстанавливается через `defer`). Проверки: текст алерта напечатан, строка
  `dry-run: zip ` на месте, `sent` пуст, ошибки нет (exit 0), `Sender` nil.

Zip-поведение не менялось: пустая очередь в dry-run по-прежнему собирает
(пустой) архив и печатает путь — как на VPS до фикса.

## TDD-доказательства

RED (тест добавлен, фикс ещё не сделан):

```
$ cd parser/v2 && go test -count=1 -run 'TestRunDryRunPrintsAlert' -v ./internal/notify/
=== RUN   TestRunDryRunPrintsAlert/упавший_прогон
    run_test.go:201: dry-run не напечатал алерт "⚠️ <b>последний прогон упал: источник недоступен</b>", вывод:
        dry-run: zip C:\...\batches\leads-2026-12-12-20261212-060000-13bb.zip
=== RUN   TestRunDryRunPrintsAlert/прогонов_нет
    run_test.go:201: dry-run не напечатал алерт "⚠️ <b>парсер ещё не запускался</b>", вывод:
        dry-run: zip C:\...\leads-2026-12-12-20261212-060000-ffc1.zip
          barbershop-tip-top-aaaaaaaa
=== RUN   TestRunDryRunPrintsAlert/прогон_без_новых_лидов
    run_test.go:201: dry-run не напечатал алерт "⚠️ <b>прогон не дал новых лидов</b>", вывод:
        dry-run: zip C:\...\leads-2026-12-12-20261212-060000-869f.zip
--- FAIL: TestRunDryRunPrintsAlert (0.27s)
    --- FAIL: TestRunDryRunPrintsAlert/упавший_прогон (0.09s)
    --- FAIL: TestRunDryRunPrintsAlert/прогонов_нет (0.09s)
    --- FAIL: TestRunDryRunPrintsAlert/прогон_без_новых_лидов (0.09s)
FAIL	evanora/parser/v2/internal/notify	0.390s
```

RED воспроизводит симптом приёмки дословно: печатается только `dry-run: zip`.

GREEN (после фикса), все `TestRun*`:

```
$ go test -count=1 -run 'TestRun' -v ./internal/notify/
=== RUN   TestRunDryRunWritesZipNoState
dry-run: zip C:\...\leads-2026-12-12-20261212-060000-941a.zip
  barbershop-tip-top-aaaaaaaa
  kofeynya-bbbbbbbb
  stomatologiya-cccccccc
dry-run: алерт (не отправлен):
⚠️ <b>парсер ещё не запускался</b>
... (второй dry-run — то же)
--- PASS: TestRunDryRunWritesZipNoState (0.12s)
=== RUN   TestRunDryRunPrintsAlert
=== RUN   TestRunDryRunPrintsAlert/упавший_прогон
=== RUN   TestRunDryRunPrintsAlert/прогонов_нет
=== RUN   TestRunDryRunPrintsAlert/прогон_без_новых_лидов
--- PASS: TestRunDryRunPrintsAlert (0.26s)
=== RUN   TestRunMarksSentOnlyAfterBoth
--- PASS: TestRunMarksSentOnlyAfterBoth (0.11s)
=== RUN   TestRunPartialSendDoesNotMark
--- PASS: TestRunPartialSendDoesNotMark (0.09s)
=== RUN   TestRunEmptyQueueSendsAlert
--- PASS: TestRunEmptyQueueSendsAlert (0.07s)
=== RUN   TestRunNoRunSendsAlert
--- PASS: TestRunNoRunSendsAlert (0.07s)
=== RUN   TestRunLowQueueAddsLine
--- PASS: TestRunLowQueueAddsLine (0.11s)
=== RUN   TestRunFailedRunAlertInDigest
--- PASS: TestRunFailedRunAlertInDigest (0.10s)
=== RUN   TestRunSlugCollisionFails
--- PASS: TestRunSlugCollisionFails (0.09s)
PASS
ok  	evanora/parser/v2/internal/notify	1.164s
```

Замечание по M3-тесту: `TestRunDryRunWritesZipNoState` работает на фикстуре
без прогонов, поэтому теперь в его выводе появилась строка алерта R8
(«парсер ещё не запускался») — ровно то, что было бы отправлено. Утверждения
M3 (один zip, 3 карточки, `sent` пуст) не менялись и проходят.

Полный набор из `parser/v2`:

```
$ go test -count=1 ./...
ok  	evanora/parser/v2/cmd/notifier	1.195s
ok  	evanora/parser/v2/internal/cli	7.576s
ok  	evanora/parser/v2/internal/config	1.683s
ok  	evanora/parser/v2/internal/dedup	0.656s
ok  	evanora/parser/v2/internal/export	8.761s
ok  	evanora/parser/v2/internal/fetch	1.619s
ok  	evanora/parser/v2/internal/match	1.300s
ok  	evanora/parser/v2/internal/normalize	1.262s
ok  	evanora/parser/v2/internal/notify	2.997s
ok  	evanora/parser/v2/internal/score	0.807s
ok  	evanora/parser/v2/internal/solvency	0.769s
ok  	evanora/parser/v2/internal/sources/cardjson	0.696s
ok  	evanora/parser/v2/internal/sources/dom	0.565s
ok  	evanora/parser/v2/internal/sources/twogis	0.501s
ok  	evanora/parser/v2/internal/sources/yandex	0.513s
ok  	evanora/parser/v2/internal/store	4.346s
ok  	evanora/parser/v2/internal/threshold	0.479s
ok  	evanora/parser/v2/internal/verify	2.098s
(no test files: v2, internal/sources)
```

```
$ go vet ./...    -> exit 0 (вывода нет)
$ gofmt -l .      -> пусто
```

## Изменённые файлы

- `parser/v2/internal/notify/run.go` — `queueAlert`, dry-run печать алерта,
  комментарий `Run`; удалены дублирующие ветки `!found` / `len(picked)==0`.
- `parser/v2/internal/notify/run_test.go` — `TestRunDryRunPrintsAlert`,
  `captureStdout`.

Не тронуты: `format.go`, `telegram.go`, `batch.go`, `select.go`, `state.go`,
`cmd/notifier`; чужие изменения дерева (`CONTRACT.md`,
`scripts/deploy-demo.sh`, `docs/sdd/...`, `agents_n8n/`, `.opencode/`) не
индексировались; `.env` не читался.

## Коммит

```
6457937 fix(v2): dry-run печатает алерт вместо отправки
 parser/v2/internal/notify/run.go      | 55 ++++++++++++++++-------
 parser/v2/internal/notify/run_test.go | 82 +++++++++++++++++++++++++
 2 files changed, 120 insertions(+), 17 deletions(-)
```

## Риски / на что смотреть ревьюеру

1. Формат печати выбран мной: маркер `dry-run: алерт (не отправлен):` и на
   следующей строке ровно `Alert(text)` (`⚠️ <b>…</b>`), чтобы в stdout было
   видно и то, что это dry-run, и точный текст сообщения. Если приёмка ждёт
   строку без маркера — правка одной строки `fmt.Printf`.
2. Алерт печатается после строки `dry-run: zip`, чтобы не менять порядок
   вывода M3 (zip первым). При желании «алерт первым» — перестановка двух
   блоков.
3. Дайджест при непустой очереди в dry-run не печатается (скоуп R25) — dry-run
   по-прежнему показывает только zip и slugs; если приёмка захочет и дайджест,
   это отдельная правка (потребует собрать `digest` до отправки).
4. `queueAlert` считает `CountLeadsCreatedAfter` и в dry-run (только при чистом
   завершённом прогоне) — дополнительный read-only запрос; на результат
   dry-run не влияет, ошибка запроса вернётся как `notify: новые лиды: …`.
5. `captureStdout` подменяет глобальный `os.Stdout` — тест не `t.Parallel()`;
   при будущей параллелизации `notify`-тестов это нужно учесть.
