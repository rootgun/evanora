#!/bin/sh
# Выбор ниши/района дня и запуск парсера v2.
#
# Расписание (parser-run.timer): Пн/Ср/Пт 01:00 UTC.
#   Пн — «Красота и уход», Ср — «Медицина», Пт — «Ремонт и стройка».
# Район недели (R12): неделя 1 — Вахитовский, далее по кругу из семи районов;
#   индекс района — (номер ISO-недели - 1) % 7.
#
# Переменные:
#   EVANORA_ROOT  — корень раскладки (по умолчанию /opt/evanora);
#   DOW_OVERRIDE  — подмена дня недели 1..7 (date +%u) для проверок;
#   WEEK_OVERRIDE — подмена номера ISO-недели (date +%V) для проверок;
#   DRY_RUN=1     — напечатать команду и выйти 0, не запуская парсер.
set -eu

ROOT="${EVANORA_ROOT:-/opt/evanora}"

DOW="${DOW_OVERRIDE:-$(date +%u)}"
WEEK="${WEEK_OVERRIDE:-$(date +%V)}"

case "$DOW" in
    1|2|3|4|5|6|7) ;;
    *)
        printf 'parser-run: DOW=%s — не день недели 1..7\n' "$DOW" >&2
        exit 2
        ;;
esac

# date +%V отдаёт номер недели с ведущим нулём (01..53); восьмеричная
# арифметика POSIX sh на «08»/«09» падает, поэтому нули снимаем заранее.
while [ "${WEEK#0}" != "$WEEK" ] && [ -n "${WEEK#0}" ]; do
    WEEK="${WEEK#0}"
done
case "$WEEK" in
    ''|*[!0-9]*)
        printf 'parser-run: WEEK=%s — не номер ISO-недели\n' "$WEEK" >&2
        exit 2
        ;;
    0)
        printf 'parser-run: WEEK=0 — номер ISO-недели начинается с 1\n' >&2
        exit 2
        ;;
esac

# R2: вторник, четверг, суббота и воскресенье — не наш день, выходим 0.
case "$DOW" in
    1) NICHE='Красота и уход' ;;
    3) NICHE='Медицина' ;;
    5) NICHE='Ремонт и стройка' ;;
    *)
        printf 'parser-run: DOW=%s — не Пн/Ср/Пт, слайс не запускается\n' "$DOW"
        exit 0
        ;;
esac

IDX=$(( (WEEK - 1) % 7 ))
case "$IDX" in
    0) DISTRICT='Вахитовский' ;;
    1) DISTRICT='Приволжский' ;;
    2) DISTRICT='Советский' ;;
    3) DISTRICT='Ново-Савиновский' ;;
    4) DISTRICT='Авиастроительный' ;;
    5) DISTRICT='Кировский' ;;
    6) DISTRICT='Московский' ;;
    *)
        printf 'parser-run: индекс района %s вне 0..6\n' "$IDX" >&2
        exit 2
        ;;
esac

if [ "${DRY_RUN:-}" = 1 ]; then
    printf '%s\n' "$ROOT/bin/scraper2 run -config $ROOT/parser/v2/config.yaml -niche '$NICHE' -district '$DISTRICT' -max-pages 3"
    exit 0
fi

printf 'parser-run: ниша «%s», район «%s» (DOW=%s, ISO-неделя %s)\n' \
    "$NICHE" "$DISTRICT" "$DOW" "$WEEK"
exec "$ROOT/bin/scraper2" run -config "$ROOT/parser/v2/config.yaml" \
    -niche "$NICHE" -district "$DISTRICT" -max-pages 3
