# M5 — отчёт: parser-run.sh, systemd-таймеры, деплой

Статус: выполнено (live-проверка systemd/timedatectl — за M6).
База: 11f5f1c. Go-код не менялся.

## Что сделано

- `scripts/parser-run.sh` — POSIX sh, `set -eu`:
  - `ROOT=${EVANORA_ROOT:-/opt/evanora}`;
  - день: `DOW_OVERRIDE` или `date +%u`; ниша: Пн «Красота и уход», Ср «Медицина», Пт «Ремонт и стройка»;
  - в остальные дни печатает причину и выходит 0 (R2), парсер не запускается;
  - неделя: `WEEK_OVERRIDE` или `date +%V`; район: индекс `(неделя - 1) % 7` по списку Вахитовский → … → Московский (R12, неделя 1 = Вахитовский);
  - `DRY_RUN=1` печатает exec-строку и выходит 0 (R13); иначе — лог-строка в stdout и `exec "$ROOT/bin/scraper2" run -config "$ROOT/parser/v2/config.yaml" -niche "$NICHE" -district "$DISTRICT" -max-pages 3`;
  - ведущие нули `date +%V` (`01`..`09`) снимаются до арифметики: в POSIX sh `08`/`09` — невосьмеричные литералы, `$((08))` падает;
  - DOW вне 1..7 или WEEK не число/0 — ошибка exit 2 (опечатка в override не должна выглядеть как «не наш день»).
- `deploy/systemd/parser-run.service` — `Type=oneshot`, `WorkingDirectory=/opt/evanora`, `EnvironmentFile=-/opt/evanora/.env` (с `-`, R15), `ExecStart=/opt/evanora/scripts/parser-run.sh`, `TimeoutStartSec=2h`.
- `deploy/systemd/parser-run.timer` — `OnCalendar=Mon,Wed,Fri *-*-* 01:00:00`, `Persistent=true`, `Unit=parser-run.service`, `WantedBy=timers.target`.
- `deploy/systemd/notifier.service` — `Type=oneshot`, `EnvironmentFile=/opt/evanora/.env` (без `-`, R15), `ExecStart=/opt/evanora/bin/notifier -config /opt/evanora/parser/v2/config.yaml -state /opt/evanora/state/notifier.db -limit 3`, `TimeoutStartSec=5min`.
- `deploy/systemd/notifier.timer` — `OnCalendar=Mon..Fri *-*-* 06:00:00`, `Persistent=true`, `Unit=notifier.service`, `WantedBy=timers.target`.
- `scripts/parser-run.sh` закоммичен с режимом 100755: systemd запускает файл напрямую, бит исполнения обязателен (у `deploy-demo.sh`/`llm.sh` в репо 100644, но их вызывают через `sh`).

## Проверки шага 2

Среда: `C:\Program Files\Git\bin\sh.exe` (R14) и `C:\Program Files\Git\usr\bin\dash.exe` (строгий POSIX-парсер).

```
& 'C:\Program Files\Git\bin\sh.exe' -n scripts/parser-run.sh   # exit 0
& 'C:\Program Files\Git\usr\bin\dash.exe' -n scripts/parser-run.sh  # exit 0
DRY_RUN=1 DOW_OVERRIDE=1 WEEK_OVERRIDE=1 sh scripts/parser-run.sh
# /opt/evanora/bin/scraper2 run -config /opt/evanora/parser/v2/config.yaml -niche 'Красота и уход' -district 'Вахитовский' -max-pages 3
```

Полная матрица: 49 запусков (DOW 1..7 × WEEK 1..7), `DRY_RUN=1`. Во всех строках exit 0.

| WEEK | Пн (1) | Вт (2) | Ср (3) | Чт (4) | Пт (5) | Сб (6) | Вс (7) |
|---|---|---|---|---|---|---|---|
| 1 | Красота и уход / Вахитовский | отказ | Медицина / Вахитовский | отказ | Ремонт и стройка / Вахитовский | отказ | отказ |
| 2 | Красота и уход / Приволжский | отказ | Медицина / Приволжский | отказ | Ремонт и стройка / Приволжский | отказ | отказ |
| 3 | Красота и уход / Советский | отказ | Медицина / Советский | отказ | Ремонт и стройка / Советский | отказ | отказ |
| 4 | Красота и уход / Ново-Савиновский | отказ | Медицина / Ново-Савиновский | отказ | Ремонт и стройка / Ново-Савиновский | отказ | отказ |
| 5 | Красота и уход / Авиастроительный | отказ | Медицина / Авиастроительный | отказ | Ремонт и стройка / Авиастроительный | отказ | отказ |
| 6 | Красота и уход / Кировский | отказ | Медицина / Кировский | отказ | Ремонт и стройка / Кировский | отказ | отказ |
| 7 | Красота и уход / Московский | отказ | Медицина / Московский | отказ | Ремонт и стройка / Московский | отказ | отказ |

«отказ» — вывод `parser-run: DOW=<n> — не Пн/Ср/Пт, слайс не запускается`, exit 0. Полный круг недель 1→7 закрывает все 7 районов; неделя 8 снова Вахитовский (проверено на `08`).

Краевые проверки:

| Вход | Результат |
|---|---|
| `WEEK_OVERRIDE=08` | 8-я неделя → Вахитовский, exit 0 (без octal-падения) |
| `WEEK_OVERRIDE=09` | 9-я неделя → Приволжский, exit 0 |
| `WEEK_OVERRIDE=53` | 53-я неделя → Ново-Савиновский, exit 0 |
| `WEEK_OVERRIDE=0` | `WEEK=0 — номер ISO-недели начинается с 1`, exit 2 |
| `WEEK_OVERRIDE=abc` | `WEEK=abc — не номер ISO-недели`, exit 2 |
| `DOW_OVERRIDE=0/8/x` | `DOW=... — не день недели 1..7`, exit 2 |
| без overrides (2026-12-12, суббота) | `DOW=6 — не Пн/Ср/Пт...`, exit 0 |
| `EVANORA_ROOT=/srv/evanora`, рабочий день | exec-строка с `/srv/evanora` (проверено на фейковом бинарнике) |

Проверка реальной ветки exec (dash, фейковый `$ROOT/bin/scraper2`, временный каталог удалён): получены отдельные аргументы `<run> <-config> <.../config.yaml> <-niche> <Красота и уход> <-district> <Вахитовский> <-max-pages> <3>` — ниша с пробелом не разваливается.

## Статическая проверка шага 8

- `systemd-analyze verify` и `timedatectl` локально (Windows) недоступны — живая проверка остаётся на M6 (VPS).
- `grep -n '/opt/scraper-acc\|/opt/scraper-v2' scripts/parser-run.sh deploy/systemd/*` — 0 совпадений. Все пути — `/opt/evanora`.
- `grep` на `TELEGRAM_BOT_TOKEN|TELEGRAM_CHAT_ID|Authorization|Cookie|DPoP` — 0 совпадений, секретов в файлах нет.
- Все 5 файлов UTF-8 без BOM, LF (CR = 0), кириллица цела.
- Обязательные директивы сверены с планом дословно: `Type=oneshot` (оба service), `EnvironmentFile` с `-`/без (R15), `OnCalendar` Пн/Ср/Пт 01:00 и Пн–Пт 06:00, `Persistent=true`, `Unit=`, `TimeoutStartSec=2h`/`5min`.

## Команды первичного деплоя для M6 (НЕ выполнялись)

Сборка (из корня репозитория, машина с Go):

```sh
cd parser/v2
GOOS=linux GOARCH=amd64 go build -o dist/scraper2 ./
GOOS=linux GOARCH=amd64 go build -o dist/notifier ./cmd/notifier
```

Раскладка на VPS:

```sh
ssh root@48.103.144.96 'install -d -m 0755 /opt/evanora/bin /opt/evanora/scripts /opt/evanora/parser/v2 /opt/evanora/parser/data /opt/evanora/state'
scp parser/v2/dist/scraper2 parser/v2/dist/notifier root@48.103.144.96:/opt/evanora/bin/
scp score.yaml root@48.103.144.96:/opt/evanora/score.yaml
scp parser/v2/config.yaml root@48.103.144.96:/opt/evanora/parser/v2/config.yaml
scp scripts/parser-run.sh root@48.103.144.96:/opt/evanora/scripts/parser-run.sh
scp deploy/systemd/parser-run.service deploy/systemd/parser-run.timer deploy/systemd/notifier.service deploy/systemd/notifier.timer root@48.103.144.96:/etc/systemd/system/
scp .env root@48.103.144.96:/opt/evanora/.env
ssh root@48.103.144.96 'chmod 600 /opt/evanora/.env'
ssh root@48.103.144.96 'chmod 0755 /opt/evanora/bin/scraper2 /opt/evanora/bin/notifier /opt/evanora/scripts/parser-run.sh'
ssh root@48.103.144.96 'systemctl daemon-reload && systemctl enable --now parser-run.timer notifier.timer'
```

Контроль после деплоя (M6):

```sh
ssh root@48.103.144.96 'timedatectl; systemctl list-timers parser-run.timer notifier.timer --no-pager'
ssh root@48.103.144.96 'DRY_RUN=1 /opt/evanora/scripts/parser-run.sh'
```

`.env` — только на VPS, права 600; значения токена в отчёт и репозиторий не попадают. Локальный `.env` gitignored.

## Само-ревью

Прочитан весь diff (5 файлов).

- Скрипт детерминирован: нет обращений к сети, времени вне `date +%u/%V`, случайности и внешних файлов. Выбор зависит только от DOW/WEEK.
- POSIX: `set -eu`, `case`, `printf`, `[ ]`, `$(( ))`; нет `[[ ]]`, массивов, `local`, `function`, `${var:offset}`, `10#`.
- `dash -n` и прогоны под dash — чисто. `sh -n` под Git sh — чисто.
- Exec-ветка: ровно строка плана, `exec`, по одному аргументу на флаг, `-max-pages 3`.
- Юниты: только `/opt/evanora`; `Persistent=true` у обоих таймеров; нотификатор не досылает пачку (один oneshot-запуск = один дайджест); `Unit=` указывает на корректные service-файлы; `[Install]` есть у таймеров (иначе `enable --now` не сработает).
- Секретов, живых Cookie/DPoP/Authorization в файлах нет; `.env` в репо не добавлен.
- Чужие изменения (`CONTRACT.md`, `scripts/deploy-demo.sh`, `agents_n8n/`, `.opencode/`) не тронуты и не закоммичены.

## Сомнения и риски

1. R12 записан как `WEEK % 7`, но там же ожидается `WEEK_OVERRIDE=1 → Вахитовский`; буквальная формула дала бы Приволжский. Реализовано `(WEEK - 1) % 7`, что совпадает с шагом 2 брифа и «неделя 1 = Вахитовский» из спеки §7.1. Это осознанное уточнение формулы, зафиксировано здесь.
2. Таймеры заданы в UTC. Если на VPS не UTC, а, например, MSK, срабатывание сдвинется на 3 часа; проверка `timedatectl` — M6. При не-UTC на VPS время в `OnCalendar` нужно будет исправить, иначе слайс уйдёт в 04:00 МСК.
3. `systemd-analyze verify` не запускался: юниты проверены статически. Возможны замечания systemd к `OnCalendar` только на живой системе.
4. Описание юнитов на русском в UTF-8: journald/systemd это принимает, но при locale `C` вывод journalctl может показывать экранирование.
5. `Persistent=true` у parser-run досылает один пропущенный запуск после простоя (не все пропущенные), у notifier — один дайджест; это соответствует ограничению плана.
6. `notifier.service` без `WorkingDirectory` (план не требует): все пути абсолютные, `score_path` резолвится от каталога конфига. Если M6 покажет зависимость от cwd — добавить `WorkingDirectory=/opt/evanora`.
7. Права 100755 у скрипта отличаются от других скриптов репо (100644), но нужны для прямого `ExecStart`; команда деплоя дополнительно делает `chmod 0755`.
8. В репо `core.autocrlf=true` и нет `.gitattributes`: в индексе/коммите LF (`git ls-files --eol` → `i/lf w/lf`), но при следующем checkout на Windows git предупреждает о замене LF→CRLF. Для `parser-run.sh` с шебангом это сломает прямой запуск, если файл поедет на VPS из свежего checkout. Сейчас рабочая копия LF и scp кладёт LF; лечение — `.gitattributes` (`*.sh text eol=lf`, `deploy/systemd/* text eol=lf`) отдельным решением диспетчера: в коммит M5 разрешены только 5 файлов.

## Коммит

`b841493` — `feat: systemd-таймеры и parser-run.sh для доставки лидов` (5 файлов, mode 100755 у скрипта).
