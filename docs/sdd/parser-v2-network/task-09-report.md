# Отчёт Task 9 — финальный проход Ф4 + PARITY «8. Сеть (Ф4)»

## Статус

DONE

## Что сделано

1. Прочитаны бриф `task-09-brief.md`, `docs/PARITY.md` целиком, план Ф4 (`docs/superpowers/plans/2026-12-02-parser-v2-network.md`), леджер Ф4 (`progress.md`), а также сверены факты по `docs/RECON.md` §1 (errors: `http 502`, ≈65 с между ретраями, `retries=3, delay 1100+400`) и `docs/V2-SPEC.md` §11a (маркеры inconclusive, кэш/TTL, socials HEAD/405→GET, alive 2xx/3xx).
2. В `docs/PARITY.md` добавлен раздел `## 8. Сеть (Ф4)` с 7 обязательными записями в стиле существующих разделов (суть → причина → зафиксировано → закрывается Ф7).
3. В запись 4 (robots.txt) включено controller-указание: минимальный парсер не поддерживает wildcards `*`/`$` в путях правил — осознанное ограничение минимального парсера v2; семантика v1 неизвестна, закрыть по живым robots в Ф7. Остальной текст пункта 4 (минимальный парсер вместо colly-robotstxt, allow-all при ошибке/битом robots, дословная строка v1 `URL blocked by robots.txt`) сохранён.
4. Выполнены все верификационные прогоны из брифа, все зелёные.
5. Коммит в локальный main: `2ccba4c chore(v2): Ф4 сеть собрана; PARITY — раздел 8` (1 файл, +10 строк; только `docs/PARITY.md`). Push не делался, worktree не создавался, сабагенты не вызывались.

## Верификационные прогоны (из `C:\project-evanora\parser\v2`)

Все команды — с полным путём к Go и `-count=1`.

| Команда | Фактический вывод |
|---|---|
| `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe" build ./...` | пусто, exit 0 |
| `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe" vet ./...` | пусто, exit 0 |
| `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe" test -count=1 ./...` | все пакеты `ok`, FAIL нет: cli 0.506s, config 0.880s, dedup 0.566s, export 0.844s, fetch 0.795s, match 0.970s, normalize 0.446s, score 0.563s, solvency 0.505s, cardjson 0.399s, dom 0.446s, twogis 0.488s, yandex 0.560s, store 1.748s, threshold 0.322s, verify 1.134s; корень и `internal/sources` — `[no test files]` |
| `& "$env:LOCALAPPDATA\Programs\go\bin\gofmt.exe" -l .` | пусто, exit 0 |
| `git grep "net/http" -- internal/cli internal/export` (из `parser/v2`) | совпадений нет (exit 1 → выведено `no matches`) |
| `git diff --stat 74a1f38..HEAD -- parser/data parser/scraper parser/config.yaml parser/postproc` (из корня) | пусто (`empty diff`) — эталоны не тронуты |

Примечание: вариант `go gofmt -l .` не существует (`go gofmt: unknown command`), поэтому использован штатный бинарник `...\go\bin\gofmt.exe`.

## Проверка маркеров

Проверка через `[IO.File]::ReadAllText(...).Contains(...)` (не Select-String), после финальной правки:

- `URL blocked by robots.txt` = True
- `бэкофф` = True
- `anomaly` = True
- `## 8. Сеть (Ф4)` = True
- `` `*`/`$` `` = True
- `cache_days=0` = True
- `была ли она перед первым` = True (проверка опечатки после правки)

## Изменённые файлы

- `docs/PARITY.md` — новый раздел «8. Сеть (Ф4)», +10 строк. Иных изменений в репозитории нет (untracked остаётся только `.superpowers/` с леджерами, как и было).

## Концерны

- В записи 1 формулировка «≈65 с между ретраями» — это ФАКТ из данных errors (RECON §1), но сами интервалы v1 не дизассемблированы; в PARITY это отражено как «не восстановлено».
- Запись 2 фиксирует паузу перед первым запросом как выбор v2: RECON §1 подтверждает паузу «между запросами», но не перед первым — это отмечено прямо в тексте пункта.
- Записи 1–7 закрываются живой сверкой Ф7; отдельного решения Ф5 они не требуют.
- Отложенные миноры ревью Ф4 (из леджера) не входят в Task 9 и остаются на финальное ревью фазы.
