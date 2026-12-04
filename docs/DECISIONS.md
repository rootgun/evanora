# DECISIONS.md — журнал решений и проверок

Правило: новые решения и результаты проверок отчётов пишутся сюда, чтобы новые сессии не теряли контекст.
Перед работой по парсеру читать этот файл. Отчёты фаз проверяются против него и против данных в `parser/` — на слово не принимать.

## Статус фаз

| Фаза | Артефакт | Статус |
|---|---|---|
| Ф0 Рекон | `docs/RECON.md` | принят с поправками (проверено 2026-12-01) |
| Ф1 Спека | `docs/V2-SPEC.md` | создан, ревью 2026-12-01: с правками (см. ниже) |
| Ф2+ Код | `parser/v2/` | не начинать до «ок» по Ф1 |

## 2026-12-01 — парсер v2: переписывание с нуля

Решение человека: v2 на Go, без браузера, без Telegram; старый бинарник `parser/scraper` — временный чёрный ящик до паритета; `parser/postproc/` остаётся активным слоем до v2.
Причина: исходники v1 утеряны; postproc поверх чёрного ящика — временно, v2 — чистый код.

Контракт v2: схема БД (`orgs, matches, leads, runs, jobs, errors, site_checks` + наш `leads_quarantine`); экспорты 1:1 (CSV 22 колонки, ';', LF; JSON-ключи как есть — в JSON `2gis_url`, в БД `twogis_url`); новые поля `last_review_at`, `branch_count`; solvency строго score.yaml (без нормализации и клэмпа, диапазон 0..115); порог min_reviews/min_rating в двух точках; ключ идемпотентности — fingerprint.

## 2026-12-01 — Ф0: что проверено независимо

- `fingerprint = sha256(Name|Address|firstPhone)[:32]` — реализация с нуля, **2000/2000** совпало.
- Совпало: orgs 91 799 yandex + 125 868 2gis; passing 49 090, passing-but-not-detailed 0; leads single 10 395 / both 1 133; district пуст у всех; 135 без телефона — все tier C; run 24 has_phone 561; score=value в прогонах 1–4, с 5 расходятся; BOM только в errors.csv/ambiguous.csv; 22 колонки; phone через «, ».
- Поправки к RECON:
  - «100% orgs с details_fetched проходят порог» — неверно: 3 513 детализированных ниже порога; верно: все проходящие порог детализированы. Порог — в двух точках.
  - Яндекс list в run≥10: сосуществуют базовые (`rubric#page`) и районные (`rubric@rubric district#page`) джобы.
- `site_checks.key` не вскрыт (не md5/sha1/sha256(query)) — совместимость не нужна, вопрос снят.

## 2026-12-01 — решения для Ф1 (проверять спеку против них)

1. `site_checks.key`: v2 = `sha256(query)[:32]`, кэш с нуля; проверка сайта — DuckDuckGo Lite как v1.
2. score/value/tier: формулу v1 не восстанавливать. v2: `solvency` — единственная формула; `score = solvency`; `value = solvency`; tier: A ≥60, B 45–59.9, C <45 или без телефона; пороги из score.yaml.
3. robots.txt: уважать как v1; флаг `rate.robots` (default true).
4. fingerprint: канонизировать порядок телефонов (`sortedPhones[0]`) — стабильный ключ; отклонение от v1 задокументировать.
5. Порог min_reviews/min_rating — при постановке detail в очередь и финально при создании лида/во всех экспортах.
6. Яндекс list — оба вида джобов (базовые + районные).
7. summary.json — пути относительно `storage.export_dir`, без хардкода `/opt`.
8. status CLI — JSON по образцу summary stats.

## 2026-12-01 — временный postproc (до паритета v2)

Solvency в postproc остаётся как есть: нормализация на сумму известных весов + клэмп 0..100. Это осознанно временно; в v2 — строгая формула score.yaml. Вопросы A/B по постпроцессу этим закрыты.

## Открытые действия (за человеком)

- Выключить `scraper-bot` v1 на VPS: `systemctl disable --now scraper-bot` (в v2 Telegram нет; отчёт шлёт конвейер). Статус: закрыто 2026-12-02 — юнит не существует, подтверждено человеком (см. запись 2026-12-01 «scraper-bot: на достижимом VPS не существует» ниже).
- Заполнить `niches:` в score.yaml. Статус: закрыто 2026-12-02 — значения внесены (Красота и уход 0.6, Медицина 0.75, Ремонт и стройка 0.85).
- `.env`: ключей источников нет (источники без ключей); TELEGRAM_* не переносятся.

## Как ревьюить отчёт фазы

1. Прочитай AGENTS.md, этот файл, `docs/RECON.md` и отчёт фазы.
2. Всё, что можно проверить по данным/файлам/БД — проверь сам; на слово не принимать.
3. Вердикт: «принято» / «с правками» + список, со ссылкой на доказательства.

## 2026-12-01 — ревью Ф1 (V2-SPEC): с правками

Ф2 не начинать до правок. Проверено по файлам/БД, не по отчёту.

Сошлось:
- `docs/V2-SPEC.md` — 27 672 Б, UTF-8, R1–R8, §1–13; `parser/v2/` отсутствует.
- R5: detailed 52 603; passing 49 090; passing-not-detailed 0; detailed ниже порога 3 513 (yandex 1 840 + 2gis 1 673).
- R6: yandex list run≥10 — базовых 9 308, районных 27 831.
- fingerprint v1: независимая реализация — 11 528/11 528 (не только 2 000); v2 `sortedPhones[0]` меняет 49/11 528 — следствие R4, тест надо уточнить.
- run24: 568 passing / 561 has_phone / 7 incomplete / 517 single; 22 колонки; LF; BOM только errors/ambiguous; site_briefs 561; summary `files` — абсолютные `/opt`.

Блокеры:
1. §7 (стр. 222): confidence `%.1f` — ошибка; эталон `%.2f` (export.go:156 `fmtF2`; leads.csv 0.93).
2. §2 (стр. 43): 2ГИС page URL `/{rubric}/page/{n}` — лишний rubric; в бинарнике `https://2gis.ru/%s/search/%s` + `%s/page/%d`; рабочий URL `.../search/барбершоп/page/2`.
3. §2 (стр. 49) ссылается на `domains.booking`, но §9 (стр. 269–275) не добавляет секцию `domains`; RECON §5 требует вынести 66 ignore + 7 booking + 15 socials.
4. §6 (стр. 196): множитель `no_own_site` требует `site_checks not_found`; в score.yaml и v1 postproc (solvency.go:143–150) условие только `site_yandex=0 && site_2gis=0`. Убрать или зафиксировать отдельным решением.
5. §5 (стр. 143–144): `phone` в порядке sortedPhones и заполнение `district` — изменения старых полей сверх R4/R6, в решениях человека их нет. Подтвердить или вернуть v1 (phone — порядок источника, district — '').
6. §7 (стр. 233): `sent_to_tg` «всегда false для байт-совместимости» — неверно: run24 4 true, всего 623 true; `sent_at` в §5 не описан. Определить семантику; byte-compat не обещать.
7. §7 (стр. 217–226, 237–241): не задан состав `single_source.csv` (has_phone && kind=single; 510) и `site_briefs.jsonl` (has_phone; 561).
8. §12 (стр. 329–335): golden «старые колонки байт-в-байт» невозможен — score/value/tier/why/solvency/solvency_why меняются по R2/R4; сравнивать стабильные колонки/структуру. Тест fingerprint: v1 2 000/2 000 против эталона + отдельный тест v2-канонизации (49 отличий).
9. §5/§6 (стр. 157, 181, 195): `solvency` null при 0 признаков противоречит «всегда 0»; `socials` 1.0 для всех непустых противоречит score.yaml «мёртвые 0.4»; `why` «потенциал N/100» при max 115 не определён. После verify solvency пересчитывается, tier/why — нет (§3, стр. 79–84).
10. §2/§3 (стр. 53, 82): verify не описывает query (`name + " " + +7 XXX XXX-XX-XX`, RECON §1) и статусы found/not_found/inconclusive.

Мелочи:
- tier B писать `[45, 60)`, а не «45–59.9» (REAL).
- `leads_quarantine`: не описаны новые поля/solvency.
- `run`: не описано new/resume; `-run N` при глобальных UNIQUE(fingerprint)/orgs — статистика прогонов.
- RECON §3 (стр. 228) всё ещё «100% detailed проходят порог» — противоречит 3 513; в RECON §2 3000/3000, в DECISIONS 2000/2000. Обновить RECON.
- `go` в PATH не найден — Ф2 локально не собрать без установки.

## 2026-12-01 — ревью Ф1, волна 1: принято частично

Проверено по обновлённой спеке (30 901 Б, 17:41) и БД.
Закрыто: confidence `%.2f` (§7), 2ГИС `/page/{n}` (§2), `domains` 7/15/66 (§9), R9-множитель (§6), правило состава `single_source.csv`/`site_briefs.jsonl` (§7), solvency-null (§5).
Новая ошибка: §7 говорит «single_source 517 из 568», фактически 510 (517 single, из них 7 без телефона); само правило `has_phone && kind=single` верно.
Остались пункты 5, 6, 8, 9, 10 исходного ревью: phone/district; `sent_to_tg`/`sent_at`; golden/fingerprint; socials/why/порядок tier; verify query/status. Нумерация исполнителя: его «5» — это мой «7».
R9 в спеке есть, в DECISIONS нет — если это решение человека, зафиксировать.
Ф2 не начинать.

## 2026-12-01 — решения R9–R14 (волна 2; восстановление после перезаписи журнала)

| # | Дата | Автор | Решение |
|---|---|---|---|
| R9 | 2026-12-01 | исполнитель (правка по ревью, волна 1) — требует подтверждения человеком | Множитель no_own_site строго site_yandex=0 && site_2gis=0; site_checks в условие не входит |
| R10 | 2026-12-01 | исполнитель (по требованию ревью, волна 2) — **ожидает подтверждения человеком** | Старые поля без изменений: phone — порядок источника (v1); district — всегда '' (v1). Сортировка только внутри fingerprint (R4). Выбран вариант «вернуть v1» из двух предложенных ревью: меньшее отклонение от эталона, golden-тесты проще |
| R11 | 2026-12-01 | исполнитель (по требованию ревью, волна 2) — **ожидает подтверждения человеком** | sent_to_tg/sent_at остаются в структуре экспортов, всегда false/пусто; эталонные 623 true — известное отклонение, фиксируется в PARITY; слово «байт-совместимость» к ним не применяется (структурная совместимость, не значений) |
| R12 | 2026-12-01 | исполнитель (по требованию ревью, волна 2) — **ожидает подтверждения человеком** | socials строго score.yaml: живость проверяется HTTP в фазе verify (2xx/3xx → 1.0; мёртвые → 0.4; нет → 0; не проверены → 0 + предупреждение). Из трёх вариантов ревью выбрана проверка живости — единственный, не требующий явного отклонения от score.yaml |
| R13 | 2026-12-01 | исполнитель (по требованию ревью, волна 2) — **ожидает подтверждения человеком** | why: вместо «потенциал N/100» — «solvency X/{max}», X = solvency как есть, max = scale × (1.15 нет сайта / 1.00 сайт) → /115 или /100 |
| R14 | 2026-12-01 | исполнитель (по требованию ревью, волна 2) — **ожидает подтверждения человеком** | Пайплайн: verify до расчёта; solvency/tier/why считаются один раз после verify; пересчётов нет |

*К R9: критик волны 2 подтвердил только техническое соответствие условия v1 postproc (solvency.go), само решение R9 остаётся за человеком.*

## Правило журнала (append-only)

Журнал append-only — новые записи дописываются, существующие не заменяются. Инцидент перезаписи 17:48 (2026-12-01, исполнитель заменил журнал целиком вместо дописывания) задокументирован в `docs/V2-SPEC-REVIEW.md` §1 и здесь: история выше восстановлена дословно из Приложения A, решения R9–R14 дописаны из Приложения B.

## 2026-12-01 — человек подтвердил R9–R14 (после ревью волны 2)

Человек подтвердил 2026-12-01 в редакции ревью Ф1 (§6 `V2-SPEC-REVIEW.md`). Статусы «требует/ожидает подтверждения» в таблице R9–R14 выше заменяются этой записью (правило append-only: таблица не редактируется).

- **R9 — подтверждён:** site_checks — только отчёт/status; на solvency и why не влияет. (Техническое соответствие условия v1 postproc проверено критиком волны 2.)
- **R10 — подтверждён с правкой:** phone — порядок источника (v1); district — всегда ''; сортировка телефонов — только внутри fingerprint (R4) и verify-query (§11a спеки).
- **R11 — подтверждён с правкой:** sent_to_tg — всегда false/0; sent_at — только БД (NULL), в JSON-экспорты не входит (в v1 ключа не было — RECON §9); эталонные 623 true — известное отклонение, фиксируется в PARITY.
- **R12 — подтверждён в варианте «строго score.yaml»** (выбран человеком из альтернатив ревью): живость socials проверяется HTTP в verify; есть ≥1 живая (2xx/3xx) → 1.0; есть проверенные и все мёртвые (404/410/NXDOMAIN) → 0.4; ссылок нет → 0; 403/429/timeout, лимит, verify.enabled=false → «не проверено» (0 + предупреждение). Результат хранится в leads (`socials_live`, `socials_checked`) для recompute + кэш `social_checks` (key = sha256(url)[:32]). Бюджет: 1 проверка = 1 ссылка, общий с site_checks, приоритет site_checks.
- **R13 — подтверждён с правкой:** max в «solvency X/{max}» считается из score.yaml (не хардкод): scale × multiplier.no_own_site × Σ(весов) без сайта / scale × Σ(весов) с сайтом; при текущем score.yaml — /115 или /100.
- **R14 — подтверждён:** verify → один расчёт solvency/tier/why после verify; пересчётов нет; site_checks на solvency/why не влияет (см. R9).

Соответствующие правки `docs/V2-SPEC.md` внесены 2026-12-01 (блокеры §5.2–5.9 ревью + мелочи §5.10).

## 2026-12-01 — Ф1/Ф2 закрыты (запись от диспетчера SDD)

Ф1 принят (волна 3: «после П1–П5 — принято»), фикс-коммит e1480f2. Ф2 (каркас parser/v2) завершён: коммиты e1480f2..0c09f41 на локальном main (БЕЗ push), 13 пакетов, 77 тестов зелёные, каждая задача прошла ревью, финальное ревью ветки + fix-волна чисты. Ф3 (парсинг HTML) не начат — ждёт «ок» человека. Подробности и все rulings: .superpowers/sdd/parser-v2-fix/progress.md (леджер сохранён решением человека).

## 2026-12-01 — scraper-bot: на достижимом VPS не существует

По поручению человека проверен root@48.103.144.96: юнит scraper-bot.service отсутствует («Failed to disable unit: Unit scraper-bot.service does not exist», is-active=inactive, is-enabled=not-found), cron/процессы по маске scrap пусты, /opt пуст. 192.168.83.129 недоступен (connection timeout). Вывод: v1-бот на достижимом VPS не работает; действие «выключить scraper-bot» считать выполненным-вакуумно, если стек v1 не живёт на отдельной машине (проверить вручную при доступе).

## 2026-12-02 — niches заполнены; открытые действия закрыты

Человек подтвердил значения niches (логика среднего чека): Красота и уход 0.6, Медицина 0.75, Ремонт и стройка 0.85 — внесены в score.yaml. Действие «выключить scraper-bot» закрыто: юнит на достижимом VPS не существует, подтверждено человеком (проверка 2026-12-01 — см. запись выше). Открытым остаётся только пункт про .env (ключей источников нет, TELEGRAM_* не переносятся — информационный).

## 2026-12-02 — Ф3 закрыт (запись от диспетчера SDD)

Ф3 (парсинг HTML) завершён: `parser/v2` диапазон 061d3b4..69737f7 (18 коммитов), 15 пакетов с тестами, 129 тест-функций, build/vet/gofmt чисто, `go test -count=1 ./...` ноль FAIL (свежий прогон). Состав: dom на golang.org/x/net/html БЕЗ goquery (решение §10 спеки), cardjson — регэкспы RECON §4 дословно, ParseList/ParseDetail Яндекс+2ГИС (RECON §4), sentinel sources.ErrBlocked (контракт для Ф4), store — runs/jobs API (контракт спроектирован в плане до кода, SQL v1 из RECON §1), minors M5/M6/M7/M12, `docs/PARITY.md` — реестр осознанных отклонений v2 от v1. Каждая задача прошла ревью (hy4#high); финальное ревью ветки «With fixes» → одна фикс-волна (3 коммита: NaN/whitespace в validate, регистронезависимые маркеры + табличный тест, дубли rating/reviews не в имя, пин updated_at в TestFailJob, формулировки PARITY) → scoped re-review чист. Полная история, rulings и парковка миноров: `.superpowers/sdd/parser-v2-html-parsing/progress.md` (леджер сохранён до Ф7). GitHub-интеграция: приватный репозиторий github.com/rootgun/scraper, main запушен на 061d3b4; 18 коммитов Ф3 локально, пуш — по решению человека. Урок процесса: `go test` кэширует результаты пакетов, читающих внешние файлы (score.yaml) — все верификационные прогоны только с `-count=1`. Передачи из финального ревью в следующие фазы: Ф4 — сигнал «0 организаций» для 2ГИС-страниц (смена вёрстки иначе молча обнуляет прогон); Ф6 — ClaimNextJob строго однопроцессный (или RETURNING/транзакция — записать выбор), выбрать ОДИН источник orgs.site_url (yandex.Detail.SiteURL vs ClassifyURLs); Ф7 — живая сверка селекторов/href (в т.ч. абсолютные firm-href 2ГИС), last_review_at по живой карточке, rubrics 2ГИС (RECON §14). Ф4 (HTTP-клиент/robots/ретраи) не начат — ждёт «ок» человека.

## 2026-12-02 — Ф4: план сетевого слоя утверждён человеком

Человек дал «ок» на план `docs/superpowers/plans/2026-12-02-parser-v2-network.md` (9 задач, BASE на момент утверждения — `1c11302`); имплементация — по SDD, способом, заданным ранее (политика моделей v4, леджер .superpowers/sdd/parser-v2-network/). Коммит плана 1c11302 и эта запись — локальные, не запушены; пуш — по решению человека (можно объединить с пушем после Ф4).

## 2026-12-02 — Ф4 закрыт (запись от диспетчера SDD)

Ф4 (сетевой слой) завершён: `parser/v2` диапазон 4cc03c9..e6294fd (14 коммитов), все 9 задач плана docs/superpowers/plans/2026-12-02-parser-v2-network.md через SDD (батчи 1+2, 3+4, 5+6, 7+8 + Task 9), каждая задача через ревью; fix-раунды: T1+T2 — таймаут Client.Timeout ретраится (отмена решается по ctx.Err()), T5+T6 — NewRunner строит клиент с UserAgent. Финальное ревью ветки «With fixes» → одна фикс-волна (e6294fd: отмена ctx не кэширует ложный вердикт verify на cache_days и возвращает ошибку, а не успех; валидация verify.timeout_ms>0/delay_ms≥0; PARITY-косметика) → scoped re-review чист. Состав: internal/fetch (Get/Fetch: пауза delay±jitter перед каждым запросом, ретраи 5xx/таймаут/ErrBlocked с бэкоффом timeout_ms×(N−1), формат ошибок v1 `http %d for %s`/`get %s: %w`/`fetch %s after retries: %v`; robots.txt R3: минимальный парсер без colly, кэш scheme://host, ErrRobots «URL blocked by robots.txt», сбой/404/мусор → allow-all), config TrimSpace путевых полей (остаток Ф3), internal/verify (site_checks DDG Lite §11a: classifySite/fetchDDG/fresh; Runner с общим бюджетом новых проверок site+socials, кэш-хиты бесплатны, inconclusive/unchecked кэшируются; socials R12: HEAD/405→GET, dead только 404/410+NXDOMAIN, авто-редиректы выключены), PARITY.md раздел 8. Гейты: build/vet чисто, go test -count=1 16 пакетов ok / 0 FAIL, gofmt -l пусто, сеть не протекла в cli/export, эталоны не тронуты. Эконом-режим (решение человека, критические лимиты): оставшиеся диспатчи Ф4 переведены на deepseek-v4.1-flash. Полная история, rulings и парковка миноров: .superpowers/sdd/parser-v2-network/progress.md (леджер сохранён до Ф7). Пуш 16 коммитов (вкл. план Ф4 и эту запись) — по решению человека. Передачи: Ф6 — RunSiteChecks строго до RunSocials (приоритет бюджета держится на порядке вызова), cancellable ctx (signal.NotifyContext), отмена → `fetch %s: %w` в errors, exhaustion → `fetch %s after retries: %v`, bare-host u.Path="" вне Disallow:/ (нормализовать «»→«/» при случае); Ф7 — живая вёрстка DDG Lite (редирект-href), семантика robots v1 и интервалы бэкоффа, первый -race на VPS, пин-тесты M8. Ф5 (экспорты) не начат — ждёт «ок» человека.

## 2026-12-02 — Ф5 закрыт (запись от диспетчера SDD)

Ф5 (экспорты) завершён: `parser/v2` диапазон d57836b..7f7e95b (7 коммитов: b28a7c2 store read-API, 3f369ba CSV-писатели, ab35d45 JSON-писатели, e513031 WriteAll+summary, e6fd272 golden §12c, b9ee62d PARITY, 7f7e95b фикс-волна ревью), все 6 задач плана docs/superpowers/plans/2026-12-02-parser-v2-export.md через SDD (батчи 1+2, 3+4, 5+6), ревью каждого батча и финальное ревью ветки — «чисто» (сверки: suggested_prompt дословен vs postproc export.go:299-319, эталонные числа run 24, фиксы ADDRESSED, контракты §7 точечно).

Состав: `internal/store/read.go` — LeadsByRun (id ASC), ErrorsByRun, AmbiguousByRun (matches status='ambiguous' JOIN orgs; URL = card_url; телефоны orgs.phones join ", "), OrgCounts (один SELECT с SUM(CASE)); `internal/export` — csv.go (7 лидовых CSV: шапка 24 колонки = 22 v1 + last_review_at/branch_count в конец; %.1f rating/score/value/solvency, %.2f confidence; BOM U+FEFF только errors/ambiguous; LF; encoding/csv), json.go (JSONLead/Brief — ключи RECON §9 дословно + 2 в конец, ключ 2gis_url, sent_to_tg всегда false (R11), sent_at не входит, phones = split(phone, ", "), suggested_prompt — дословный перенос postproc), writeall.go (WriteAll — ЕДИНАЯ точка threshold.Pass/RejectReason; наборы как postproc.WriteAll; tier score DESC/id ASC; 13 файлов), summary.go (12 файлов относительными именами (R7); summary.stats.single = ВСЕ passing kind=single = 517, single_source.csv = has_phone && single = 510 — раздельно; sent_tg 0; finished_at null до закрытия прогона), golden_test.go (§12c: 568 эталонных лидов через WriteAll — byte-eq всех 13 файлов эталона run 24; CSV: строка эталона + `;;`; JSONL/JSON: срез хвоста `,"last_review_at":null,"branch_count":null` + нормализация sent_to_tg эталона (R11); формульные колонки — явные литералы через solvency.Compute на реальном score.yaml; 510/517 раздельно). PARITY.md: M9 решён — leads_quarantine остаётся UNIQUE(fingerprint) (идемпотентность карантинa); §8 п.7 переформулирован (запись кэша читается из БД, short-circuit fresh() при cache_days≤0 отменяет хит); +3 пункта §2 (ambiguous-телефоны join ", " — выбор v2; хвост CSV пустые при NULL; summary.files относительные — R7).

Гейты: build/vet чисто, `go test -count=1 ./...` 18 ok / 0 FAIL, gofmt -l пусто, net/http в export/store — 0 вхождений, internal/cli не тронут (Ф6), эталоны parser/data и RECON не тронуты.

Процесс: субагентные конфиги переехали в `.opencode/agents/` — builder = glm-5.3-flash#high, critic = hy4-flash#high, модели из конфигов (диспетчер не переопределяет; первый диспатч с override deepseek снят поправкой человека). Shell-политика билдера — только go test/vet/build/gofmt: прогоны верификации и коммиты — на диспетчере (новый прецедент). Эконом-режим: по имплементатору на батч (3 сессии, фикс-раунды резюмом), ревью — 4 сессии критика. Леджер: .superpowers/sdd/parser-v2-export/progress.md.

Передачи в Ф6 (CLI): Input-контракт WriteAll (Run/Limits{MinReviews,MinRating}/Leads/Errors/Ambiguous/Orgs/PendingJobs,FailedJobs) — CLI собирает через store read-API + существующий CountJobs(runID, state); Report.Files/Excluded — для лога; `export`/`recompute` только перегенерируют файлы; из передач Ф3: ClaimNextJob однопроцессность, выбрать ОДИН источник orgs.site_url; из передач Ф4: RunSiteChecks строго до RunSocials, cancellable ctx.

Передачи в Ф7: живая golden-сверка на свежем прогоне (приём id-сдвига в golden_test рассчитан на непрерывную вставку; при реальном v2-прогоне id пойдут подряд по определению); R11/R7-отклонения сверить на живых файлах; DDG-маркеры и абсолютные firm-href 2ГИС — из передач Ф4/Ф3.

Пуш 8 коммитов (7 фазы + эта запись) — по решению человека.
## 2026-12-04 — Ф6 закрыт (запись диспетчера SDD)

Диапазон: b4310b5..5f86b7e = 11 коммитов (store db3f478/7d6c294; cli 781a7e7/dd6d4f3/56e94e0/8f776bc/6a67af7/f2464ac/2e4b6c5/a66f028; docs b4310b5/5f86b7e). План: docs/superpowers/plans/2026-12-03-parser-v2-cli.md (6 задач, батчи 1+2, 3+4, 5+6). Леджер: .superpowers/sdd/parser-v2-cli/progress.md.

Сделано: internal/cli — реальные команды run/status/recompute/export (§11; exitStub снят), пайплайн §3 целиком (list→detail→match→лиды→verify→solvency→FinishRun→WriteAll), cancellable ctx, отмена→errors форматом Ф4, порог R5 ровно в двух точках (а)/(б), verify RunSiteChecks строго до RunSocials на одном Runner (общий бюджет), solvency один раз после verify (R14), recompute без сети (кэш social_checks не читается), status JSON R8, WriteAll по 13 файлам, FinishRun/summary согласованы. store: OrgBySourceID/OrgsByRun/MatchesByRun/SiteCheckCounts/SocialCheckCounts/UpdateLeadSocials. Тесты: полный ./... — 18 ok / 0 FAIL (-count=1), vet/build/gofmt чисто; golden §12c остаются зелёными; live-прогоны и сеть — Ф7.

Ревью: каждый батч — ревью critic + scoped re-review фиксов («чисто» после фиксов); финальное ревью ветки — With fixes → 2 фикс-раунда → чисто (последний фикс a66f028 динамическим ревью после ревью не покрывался — прогон диспетчера 18 ok / 0 FAIL).

Rulings I made (исчерпывающе):
- R-Ф6-1 (план-дефект): формулировка Task 4 «confidence/method из match» неверна — колонки method в leads нет (schema.go); method хранится только в matches/ambiguous.csv. План не правился пост-фактум, зафиксировано ревью.
- R-Ф6-2 (план-дефект): Task 5 «WriteAll→FinishRun» против §7/эталона (summary run 24: status finished, finished_at не null) — исправлено на FinishRun ДО WriteAll с перечитыванием Run (фикс a66f028: один FinishRun, при failed-джобах текст «завершено с ошибками: N» до collectExport; exit 1 при failed>0 — выбор v2, §3 exit не задаёт).
- R-Ф6-3: пороги — точка (б) единственная для лидов; verify без третьей фильтрации (§11a «passing-лидов» по построению); collectExport: run-путь — p-пороги (флаг -min-reviews), recompute/export — cfg-порог; перегенерация флагового прогона по -run N с конфиг-порогом может выкинуть лиды под конфиг-порог (PARITY §9; на эталоны не влияет; при потребности — решение человека/Ф7).
- R-Ф6-4: «базовый query = рубрика» (listURL) — обоснование RECON §4, подтверждено критиком.
- R-Ф6-5: single-исключение (орг в любой matched-паре не single); LastReviewAt/BranchCount both — от Яндекса; пустой -source = both; UpsertMatch без RunID (currentRunIDExpr); чужой джоб в фазе → ResetRunningJobs+return; MatchesByRun как третье store-расширение.
- R-Ф6-6: сигнатуры cmd* с io.Writer-инъекциями (консистентность, тесты); предупреждения config/score — os.Stderr при openApp (парк: не в инжектируемый writer).
- R-Ф6-7: «0 организаций» — только 2ГИС, stderr, не errors (передача Ф3); список мессенджеров {wa.me, whatsapp.com, t.me, telegram.me, max.ru} — суффиксный матч; status-skipped формула (см. PARITY §9).
- R-Ф6-8: тест-фикстуры — тест-числа (leads 2→3 в status_test, Confidence 0.98 = match.ConfPhone, «59 отзывов» вместо «59 оценок») — не эталоны; парсер Ф3 не тронут (стем «оценк» не матчит «оценок» — факт для Ф7).
- R-Ф6-9: shell-политика билдера в этом цикле давала только gofmt — прогоны TDD/гейты делал диспетчер (прецедент Ф5 в расширенной форме); MatchesByRun/OrgsByRun/OrgBySourceID добавлены билдером в store/cli.go с тестами.
- R-Ф6-10: PARITY §9 «CLI и пайплайн (Ф6)» — 17 пунктов, все «выбор v2», закрытие Ф7 (коммит 5f86b7e).

Передачи в Ф7:
- Живые прогоны 1–2 районов/ниш (§13): пороги во всех выходах, solvency 0..115, last_review_at/branch_count NULL с причиной; live-сверка PARITY §9 (site_url, both-сборка, «Прочее», мессенджеры, merge, сигнал 0 организаций, базовый query=рубрика).
- 2ГИС может отдавать «N оценок» — регэксп v1 «оценк» не матчит форму «оценок» (факт Ф3, R-Ф6-8) — живая сверка.
- ClaimNextJob однопроцессная модель под нагрузкой; отмена по Ctrl-C в live-режиме; exit 1 при failed-джобах — согласовать с конвейером VPS (cron).
- DDG inconclusive-маркеры, robots, DDG-редиректы — передачи Ф4 в силе.
- status skipped-формула на реальном кэше; перформанс N+1 SELECT skipped (парк — при потребности «key IN»).

Открытые вопросы человеку:
- Пуш b4310b5..5f86b7e (11 коммитов) в origin/main — по решению человека (журнал «Ф5 закрыт» пуш отложен решением человека).
- Ф7 (живые прогоны/приёмка) — не начинать без отдельного «ок».

## 2026-12-04 — хост Яндекса: yandex.com (Ф7)

- Что изменилось: list/detail ходят на yandex.com вместо yandex.ru (RECON §4 — факт v1 yandex.ru); маркер сниппета перенесён на div.search-snippet-view__body (data-object/data-id/data-coordinates), data-coordinates — «lon,lat»; рейтинг/отзывы карточки — из ratingData (ratingCount → reviews, v1-якорь 513≈514), cardjson.ReviewsBlock — двойной (ratingData + фолбэк v1 general_rating, т.к. живая 2ГИС-карточка всё ещё v1-формат).
- Почему: живые факты Ф7 (2026-12-04, VPS и RU-IP): yandex.ru с не-RU IP отдаёт SPA без SSR, yandex.com отдаёт SSR с любого IP, robots /maps/ разрешён, maps.yandex.com редиректит в yandex.com/maps (используется финальный хост); реконструкция v1 «оба условия сниппета на одном li» и порядок «lat,lon» живьём опровергнуты (якорь data-id 1184768154 ↔ эталонная БД). Реестр: PARITY §1/§6; фиксация: yandex.go, parse.go, cardjson.go; леджер .superpowers/sdd/parser-v2-acceptance/.
- Последствие: значения текстовых полей приходят в английской локали хоста («Pavlyukhina Street, 99», «Barber shop»); имена бизнесов без изменений; расхождение значений с эталоном (.ru, русская локаль) осознанное. Решение человека 2026-12-04.
