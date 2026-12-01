# V2-SPEC — спека парсера лидов v2 (Ф1)

Дата: 2026-12-01. Основа: `docs/RECON.md` (Ф0). Код начинается только с Ф2.
Эталоны, по которым сверяется всё ниже: `parser/config.yaml`, `parser/data/scraper.db`,
`parser/data/export/*`, `parser/postproc/`, `score.yaml`, бинарник `parser/scraper`.

Принятые решения человека (Ф1), зафиксированные здесь и меняющие поведение v1:

| # | Решение |
|---|---|
| R1 | `site_checks.key` = `sha256(query)[:32 hex]`, кэш с нуля; совместимость ключей с v1 не нужна. Движок — DuckDuckGo Lite, как v1 |
| R2 | Формула score/value v1 НЕ дизассемблируется. Единственная формула — solvency по score.yaml; `score = solvency`, `value = solvency`; tier: A ≥60, B [45, 60), C <45 или нет телефона; пороги из `score.yaml.thresholds` (work=60, queue=45). Отклонение от v1-значений — в PARITY.md (Ф7) |
| R3 | robots.txt уважать как v1; флаг `rate.robots` (default true) в config |
| R4 | fingerprint v1 проверен независимо (11528/11528 по полной эталонной БД). v2: перед расчётом телефоны канонизируются — `sortedPhones[0]` (лексико-графическая сортировка нормализованных телефонов); отклонение от v1 задокументировано в §4 |
| R5 | Порог min_reviews/min_rating в двух точках: (а) при постановке detail в очередь, (б) финально при создании лида и во всех экспортах. Доказательство необходимости (б): в v1 3513 детализированных orgs оказались ниже порога |
| R6 | Яндекс list: оба вида list-джобов — базовые (`rubric#page`, payload без query) и районные (`rubric@query#page`, query=`rubric+" "+district`). В эталоне run≥10: базовых 9308, районных 27831 |
| R7 | summary.json: пути файлов относительно `storage.export_dir`, без хардкода `/opt` |
| R8 | CLI `status`: JSON-вывод по образцу stats из summary.json |
| R9 | Множитель no_own_site — строго по флагам источников: site_yandex=0 && site_2gis=0 → ×1.15. Результат site_checks В УСЛОВИЕ НЕ ВХОДИТ (site_checks — только отчёт/status; на solvency и why не влияет) |
| R10 | Старые поля — без изменений: `phone` — в порядке источника (v1); `district` — всегда `''` (как v1: во всех 11528 лидах пусто). Сортировка телефонов — ТОЛЬКО внутри fingerprint (R4) и verify-query (§11a); в поле phone лида — порядок источника (v1). Вопрос приоритета района отпадает (район никуда не пишется) |
| R11 | `sent_to_tg` — поле остаётся в JSON-экспортах и схеме БД со значением всегда false/0; `sent_at` — всегда пусто/NULL; слово «байт-совместимость» для этого не используется: эталонные 623 true — известное отклонение v2, фиксируется в PARITY. Поле существует ради 1:1-структуры экспортов, а не значений |
| R12 | socials — строго score.yaml (подтверждено человеком 2026-12-01): живость проверяется HTTP в verify; есть ≥1 живая (2xx/3xx) → 1.0; есть проверенные и все мёртвые (404/410/NXDOMAIN) → 0.4; ссылок нет → 0; не проверены (403/429/timeout — анти-бот/сеть; лимит; verify.enabled=false) → 0 + предупреждение. Результат хранится в leads (socials_live, socials_checked) для recompute и в кэше social_checks |
| R13 | why: шаблон «потенциал N/100» заменён на «solvency X/{max}», где X = solvency как есть, max = scale × multiplier.no_own_site × Σ(весов), если нет своего сайта; иначе scale × Σ(весов); при текущем score.yaml это 115/100, но значения считаются из файла, не хардкодятся |
| R14 | Порядок пайплайна: tier/solvency/why считаются ОДИН раз, в фазе solvency, ПОСЛЕ verify (verify поставляет живость socials (влияет на why) и site_checks (только отчёт/status)). Пересчётов и второго прохода нет |

R9–R14 подтверждены человеком 2026-12-01 в редакции ревью Ф1 (волна 2,
§6 V2-SPEC-REVIEW.md); R12 — вариант «строго score.yaml» с хранением живости
(social_checks + leads.socials_live/socials_checked). Журнал решений —
docs/DECISIONS.md.

---

## 1. Цели и границы

- v2 — единственный код: сбор, фильтры, матчинг, лиды, solvency, экспорты.
  postproc после приёмки уходит (его логика перенесена).
- Только HTTP (net/http). **Никаких** браузеров/Playwright/chromium/colly.
- **Telegram отсутствует полностью** (нет ни кода, ни вызовов). Таблицы
  `outcomes`, `sent_phones` не переносятся (артефакты v1, см. RECON §1).
- Секреты — только `.env`; в v2 источники не требуют ключей (HTTP-скрапинг).
- rate/retries/timeouts/max_pages — строго из config.yaml.
- Живые прогоны — только на VPS и не параллельно с v1 (окно согласуется).
- До приёмки v2 пишет в `data/v2.db` и экспорты — в отдельный каталог
  (в конфиге v2, `storage.export_dir`), эталонные `data/scraper.db` и
  `data/export/*` не трогаются.

## 2. config → поведение (v2)

Используется существующий `parser/config.yaml` + добавления (без которых v2 не
работает), перечисленные в §9. Ключевые привязки:

| config | Поведение v2 |
|---|---|
| city, city_slug, yandex_region | URL-шаблоны: яндекс `https://yandex.ru/maps/{region}/{city_slug}/search/{query}/?page={n}`; 2ГИС `https://2gis.ru/{city_slug}/search/{rubric}` (+`/page/{n}` в конец URL при n>1: `https://2gis.ru/{city_slug}/search/{rubric}/page/{n}`); 2ГИС деталь `https://2gis.ru/{city_slug}/firm/{source_id}` |
| districts | только яндекс: к каждому rubric добавляются районные джобы (R6); базовые тоже всегда. Район влияет только на query — в orgs/leads НЕ пишется (R10) |
| niches.rubrics | перечень list-запросов; name → leads.niche |
| sources.yandex / 2gis | флаги включения |
| filters.min_reviews / min_rating | единая функция `threshold.Pass` (≥, включительно), применяется в точках R5: (а) enqueue detail, (б) создание лида + все экспорты |
| filters.max_pages | капа страниц list-джобов (в эталоне джобы до page=80) |
| filters.ignore_booking_sites | true → бронирующие сервисы (`domains.booking`) не попадают в site_url/has_site; «свой сайт» определяется и списком `domains.ignore_site` |
| quality.tier_a_score / tier_b_score | **не используются** (R2: tier по score.yaml.thresholds); поля остаются в config для совместимости, игнорируются с предупреждением при старте |
| quality.niche_value | **не используется** для solvency (R2: строго score.yaml niches). В v2 при старте — предупреждение, если заполнено |
| domains (НОВОЕ, §9) | три списка для LinkKind/has_site: `booking`, `socials`, `ignore_site` — точное совпадение хоста или суффикс-домен `*.{домен}` |
| quality.telegram_limit / max_shared_phone | не переносятся (Telegram отсутствует) |
| verify.enabled/delay_ms/timeout_ms/max_per_run/cache_days | site_checks: DDG Lite + живость socials (§11a); пауза 2000 мс; timeout 12 с; не более 100 новых проверок суммарно за прогон (site_checks + socials); кэш по key с TTL cache_days (свежесть по checked_at) |
| rate.delay_ms / jitter_ms / timeout_ms / retries | HTTP: пауза delay±jitter между запросами источника; timeout на запрос; до retries попыток с бэкоффом; после retries — запись в errors и джоб в failed |
| rate.robots (НОВОЕ, R3) | default true; уважать robots.txt (Disallow для нашего UA; кэш robots на время прогона). false — не проверять |
| score_path | путь к score.yaml (относительно каталога config) |
| storage.db / export_dir / raw_jsonl | v2: `data/v2.db` до приёмки; export_dir для выгрузок; raw_jsonl — игнорируется с предупреждением (в v1 фактически не имел отдельного raw-потока) |
| browser.* | игнорируется с предупреждением (в v2 удалено) |
| matching.coord_meters / name_threshold | матчинг: ≤40 м и Similarity ≥0.8 (RECON §6) |
| user_agent | строка UA из config во всех запросах |
| telegram.* | игнорируется (нет Telegram) |

## 3. Пайплайн

```
run init (runs.status=running, started_at)
  → prepareListJobs     (R6: yandex base + district; 2gis base; page ≤ max_pages)
  → handleList          (fetch по rate; парсинг; upsert orgs по (source,source_id);
                         threshold.Pass → enqueue detail-джоб, уникальный по (source,source_id))
  → prepareDetailJobs   (runs.details_prepared=1)
  → handleDetail        (fetch карточки; phones/urls/socials/bookings/rating/reviews/
                         coords; NEW: last_review_at, branch_count; update orgs,
                         details_fetched=1)
  → match               (yandex ↔ 2gis: phone / coords+name / coords+weakname /
                         address+name / phone+near / name+near; статусы
                         matched|has_site|ambiguous; upsert matches)
  → dedup               (склейка matched-пар в сущности; ключ (source,source_id)
                         + fingerprint, см. §4)
  → lead                (создание строки лида: kind single|both, has_phone, поля;
                         ФИНАЛЬНЫЙ threshold.Pass — иначе лид не создаётся (R5);
                         БЕЗ tier/solvency/why — они считаются позже (R14))
  → verify              (для passing-лидов без своего сайта: site_checks через
                         DDG Lite (§11a, R1); для passing-лидов с социальными
                         ссылками: проверка живости socials (R12))
  → solvency            (строго score.yaml, §6; ЕДИНСТВЕННАЯ точка расчёта
                         solvency + tier + why — уже с учётом verify, R14;
                         результат в leads)
  → export              (§7, все файлы, фильтр порога единый)
  → summary.json + runs.status=finished
```

R14: после verify пересчёта нет — why/tier/solvency не могут быть устаревшими.

Ошибки fetch после retries → `errors(stage, source, ref, message)`; джоб → failed;
прогон продолжает остальные джобы. Стадии: `list`, `detail`.

Анти-бот: маркеры `unusual traffic`, `are you a robot`,
`подтвердите, что вы не робот` → это ошибка источника → ретраи по rate.
Браузерного fallback НЕТ.

## 4. Ключи идемпотентности и fingerprint

- **orgs**: `UNIQUE(source, source_id)` — глобальный дедуп между прогонами
  (deviation от v1, где уникальность была per-run; повторный прогон обновляет
  существующую строку, а не плодит). `fetched_at` обновляется.
- **matches**: `UNIQUE(yandex_org_id, twogis_org_id)` — upsert.
- **leads**: `UNIQUE(fingerprint)` — upsert (обновление данных + run_id
  последнего прогона). Deviation от v1 (per-run строки): повторный прогон
  не создаёт дублей. id — автоинкремент, только для сортировки/ссылок,
  НЕ ключ идемпотентности.
- **site_checks**: `key = sha256(query)[:32 hex]` (R1), `UNIQUE(key)`, кэш с нуля.

### Формула fingerprint (каноническая для v2)

```
phones := normalize.Phones(org.phones)          // нормализация как в v1
firstPhone := sortedPhones[0]                    // R4: сортировка []string лексико-графически
fpSource := Name(name) + "|" + Address(address) + "|" + Phone(firstPhone)
fingerprint = hex( sha256(fpSource)[0:16] )      // 32 hex-символа
```

Нормализаторы — ровно как восстановлено в RECON §2 (Name: lower, ё→е,
`«»"' \``→пробел, не-буква/цифра→пробел, Fields, удаление стоп-слов
`ооо оао зао пао ао ип нко фгуп муп гуп`, Join " ", `\s+`→" ";
Address: 24 пары-синонима → пробел, затем посимвольно, `\s+`→" ";
Phone: `\D+`→"", ветки 11/12/10 цифр). Тест-фикстуры — три эталонных лида
из RECON (Шоколад, Aitan run6, Aitan run4) + полная сверка по эталонной БД
(11528/11528).

**Отклонение от v1 (документировано, R4):** v1 брал первый телефон из
`strings.Split(phonesRaw, ",")[0]` в порядке источника. v2 берёт
`sortedPhones[0]` — лексико-графически минимальный нормализованный телефон.
Следствия: (а) fp стабилен между прогонами даже при смене порядка телефонов
источником; (б) fp значений v2 может отличаться от fp v1 для тех же сущностей,
если первый телефон источника не минимальный — это видно в PARITY, склейка
между v1/v2 по fp НЕ выполняется (каждый этап приёмки сравнивает покрытие,
а не сращивает идентификаторы).

## 5. Контракт полей

### leads (БД + все выходы) — старые поля как в v1 (см. RECON §1/§9),
новые — только в конец.

| Поле | Тип/формат | Источник v2 |
|---|---|---|
| id | INTEGER PK AI | технический, не ключ |
| run_id | INTEGER | текущий прогон |
| kind | `single` \| `both` | single = один источник; both = matched-пара |
| name, niche, address, district | TEXT | orgs; **district — всегда `''` (R10, как v1)**; районные list-джобы используются только для охвата поиска, район никуда не пишется |
| phone | TEXT | нормализованные телефоны через `, ` **в порядке источника (R10, как v1)**; сортировка — только внутри fingerprint (R4) и verify-query (§11a); в поле phone лида — порядок источника (v1) |
| rating | REAL | карточка/сниппет |
| reviews | INTEGER | карточка/сниппет |
| site_yandex, site_2gis | 0/1 | наличие своего сайта по источнику |
| yandex_url, twogis_url | TEXT | card_url (в JSON экспорта ключ `2gis_url`) |
| confidence | REAL | из matches (таблица RECON §1), 0 для single |
| score, value | REAL | **= solvency** (R2) |
| tier | `A`\|`B`\|`C` | R2: A ≥ work(60), B [45, 60), C <45 или нет телефона |
| why | TEXT | части через ` · ` (RECON §7): `нет сайта на Яндексе и в 2ГИС`, `нет сайта на Яндексе, 2ГИС не подтвердил`, `нет сайта в 2ГИС, Яндекс не подтвердил`, `· N отзывов · рейтинг R · телефон прямой`, `· есть соцсети или онлайн-запись`, финал — **`· solvency X/{max}` (R13)** вместо «потенциал N/100» |
| has_phone | 0/1 | есть нормализованный телефон |
| sent_to_tg | 0/1 | всегда 0 (R11: поле структуры v1, в v2 не заполняется никогда) |
| sent_at | TEXT | только БД (NULL), всегда `''`/NULL (R11: как v1-формат, не заполняется); в JSON/CSV-экспорты не входит (в v1 ключа не было — RECON §9) |
| fingerprint | TEXT 32 hex | §4 |
| socials, bookings, categories | JSON-массивы TEXT | классификация LinkKind (RECON §5) |
| created_at | RFC3339 UTC `Z` | |
| solvency | REAL | §6. В v2 считается всегда: все 7 признаков имеют значения (отсутствующие данные = 0 с предупреждением в why), null невозможен |
| solvency_why | TEXT | формулировки §6 |
| **last_review_at** | TEXT RFC3339 или NULL | NEW: дата последнего отзыва из карточки источника, если источник отдаёт; иначе NULL + предупреждение в solvency_why («нет данных о свежести») |
| **branch_count** | INTEGER или NULL | NEW: число точек/филиалов, если определяется из данных источника (напр. регэксп «филиал» у 2ГИС, счётчик адресов сети у Яндекса); NULL, если не определяется |
| **socials_live** | INTEGER | NEW (R12): число живых ссылок из verify (кэш — social_checks, §8); только БД, в экспорты не входит |
| **socials_checked** | INTEGER | NEW (R12): число проверенных ссылок; только БД, в экспорты не входит |

### orgs: схема v1 + `last_review_at TEXT` и `branch_count INTEGER` (NULL).
Поля заполняются из карточек; если источник не отдаёт — NULL (не выдумывать).
Требование брифа «заполнены или null с причиной» — причина фиксируется в
solvency_why лида и в отчёте прогона.

### Фильтр (одна функция)
`threshold.Pass(reviews, rating) = reviews ≥ min_reviews && rating ≥ min_rating`
(границы включительные). Применяется ровно в двух точках R5; экспорты не
дублируют логику — используют результат точки (б), записанный в leads.
Обоснование точки (б): 3513 детализированных orgs в БД v1 ниже порога — данные
карточки отличаются от сниппета, по которому джоб ставился в очередь (SQL:
details_fetched=1 AND (reviews<50 OR rating<4.0)). Дополнительно: в прогонах
1–4 (порог 10/0, config.yaml.bak-20261101) создано
1562 лида ниже текущего порога — 1548 с reviews<50 (1501 single + 47 both),
вынесены postproc в карантин; с прогона 5 (порог 50/4.0) фильтр при создании
лида работал: 188 безсайтовых оргов ниже порога → 0 лидов. Источник:
parser/postproc/internal/threshold/threshold.go и SQL по
leads_quarantine/orgs.

## 6. Solvency — строго score.yaml (R2)

```
solvency = Σ(признак × вес) × multiplier.no_own_site × scale
```
- БЕЗ нормализации на известные веса, БЕЗ клэмпа. Диапазон 0..115
  (Σвесов = 0.25+0.15+0.15+0.15+0.10+0.10+0.10 = 1.00; ×1.15×100 = 115).
- Признак без данных = 0 + предупреждение в why (формулировки ниже).
- Ничего не хардкодится: веса/множитель/scale/пороги — только из score.yaml
  (`score.Load`, веса по имени признака; отсутствие признака в features → вес 0).

Признаки:

| признак | формула | если данных нет |
|---|---|---|
| reviews | `log10(n)/2.5`, потолок 1.0; n=0 → 0 | (n всегда есть) |
| rating | `(r − 3.5)/1.5` — без клэмпа (min_rating=4.0 гарантирует >0) | — |
| freshness | last_review_at: ≤30 дн = 1.0; ≤90 = 0.6; ≤180 = 0.3; иначе 0 | NULL → 0 + `свежесть — нет данных о дате последнего отзыва (0)` |
| niche | значение `score.yaml niches[niche]` | нет значения (в т.ч. пустая секция) → 0 + `ниша «X» отсутствует в score.yaml — 0` |
| size | branch_count: 1 = 0.3; 2–3 = 0.6; ≥4 = 1.0; 0 = 0 | NULL → 0 + `точки — нет данных о числе точек (0)` |
| reachability | телефон+мессенджер = 1.0; только телефон = 0.6; только мессенджер = 0.6 (документированное дополнение, у score.yaml не специфицировано); нет ни того ни другого = 0 | — |
| socials | R12, строго score.yaml (подтверждено человеком 2026-12-01): живость проверяется HTTP в verify; есть ≥1 живая (2xx/3xx) → 1.0; есть проверенные и все мёртвые (404/410/NXDOMAIN) → 0.4; ссылок нет → 0; не проверены (403/429/timeout — анти-бот/сеть; лимит; verify.enabled=false) → 0 + предупреждение в why. Результат хранится в leads (socials_live, socials_checked) для recompute и в кэше social_checks |
| множитель | нет своего сайта → ×1.15 (R9: строго site_yandex=0 && site_2gis=0; site_checks в условие не входит) | — |

why-формулировки — совместимы со стилем v1 (русские подписи: отзывы, рейтинг,
свежесть, ниша, точки, доступность, соцсети). Шаблон «потенциал N/100» v1
заменён (R13): `· solvency X/{max}` — X = solvency как есть, max = scale ×
multiplier.no_own_site × Σ(весов), если нет своего сайта; иначе scale ×
Σ(весов); при текущем score.yaml это 115/100, но значения считаются из файла,
не хардкодятся. Пример разложения:
```
отзывы 0.71×0.25 (отзывов 59) · рейтинг 0.93×0.15 (рейтинг 4.9) ·
свежесть — нет данных о дате последнего отзыва (0) · ниша — отсутствует в
score.yaml (0) · точки 0.6×0.10 (2 точки) · доступность 0.6×0.10 (только
телефон) · соцсети 1.0×0.10 (живые) · нет своего сайта ×1.15 · итог 61.8/115
(при текущем score.yaml)
```
Точное текстовое сходство с v1 не требуется (формула другая), требуется
содержательность: каждый нулевой/нулевой-по-причине признак объяснён.

**Предупреждение при старте**, если `score.yaml.thresholds` или `features`
неполны; если `niches` пуста — предупреждение один раз, не на каждый лид.

## 7. Экспорты — 1:1 с эталоном (прогон 24)

Каталог: `storage.export_dir`. Кодировка UTF-8, LF, CSV-разделитель `;`,
кавычирование как encoding/csv, JSON `SetEscapeHTML(false)`.
Форматы старых полей и порядок — как в RECON §9. Новые поля — только в конец.

- `leads.csv`, `tier_a.csv`, `tier_b.csv`, `tier_c.csv`, `single_source.csv`,
  `incomplete.csv`, `all_leads.csv` — единая шапка, 22 колонки v1 + 2 в конец:
```
...;kind;solvency;solvency_why;last_review_at;branch_count
```
  Форматы: rating/score/value/solvency `%.1f`, **confidence `%.2f`**
  (как v1: postproc fmtF2), site_* `0/1`,
  категории/соцсети/букерсы — join ", ".
  Состав строк (как v1): tier_* — has_phone и tier=X, сортировка score DESC,
  id ASC; leads.csv — has_phone; single_source.csv — has_phone и kind=single
  (в v1: 510 из 568 — 517 single, из них 7 без телефона); incomplete.csv — passing без телефона;
  all_leads.csv — все passing.
- `errors.csv` — `stage;source;ref;message;created_at` (с BOM U+FEFF, как v1).
- `ambiguous.csv` — `yandex_name;yandex_phone;yandex_url;2gis_name;2gis_phone;2gis_url;confidence;method` (с BOM).
- `leads.json` — массив; `leads.jsonl` — объект на строку. Ключи как v1
  (id, run_id, kind, name, niche, categories, address, district, phone,
  phones(omitempty), socials(omitempty), bookings(omitempty), rating, reviews,
  site_yandex, site_2gis, yandex_url, **2gis_url**, confidence, score, value,
  tier, why, has_phone, fingerprint, sent_to_tg(← всегда false, R11),
  created_at, solvency, solvency_why) + в конец
  `last_review_at`, `branch_count`. leads.json — только has_phone;
  leads.jsonl — все passing.
- `site_briefs.jsonl` — состав строк: все has_phone-лиды (те же, что в
  leads.csv, 561 запись в прогоне 24) — one brief per lead. Ключи v1
  (name, niche, categories, city, language="ru",
  address, district, phones/socials/bookings omitempty, rating, reviews, value,
  tier, why, has_website, sources, source_urls, suggested_prompt, solvency,
  solvency_why) + в конец `last_review_at`, `branch_count`.
  suggested_prompt — шаблон RECON §9 дословно.
  Поля source_urls/sources — по непустым URL: "yandex", "2gis";
  has_website = site_yandex || site_2gis.
- `summary.json`:
```json
{ "city": "...", "status": "finished", "started_at": "...", "finished_at": "...",
  "stats": { "orgs":N, "orgs_yandex":N, "orgs_2gis":N, "details":N, "leads":N,
             "incomplete":N, "single":N, "tier_a":N, "tier_b":N, "tier_c":N,
             "sent_tg":0, "pending_jobs":N, "failed_jobs":N },
  "files": ["leads.csv", "tier_a.csv", ...] }   // R7: относительно export_dir
```
  (`sent_tg` всегда 0 — поле остаётся для совместимости).
- Единая точка фильтра порога перед всеми файлами (как postproc.WriteAll,
  переносится).

## 8. Схема БД v2 (`data/v2.db`)

Обязательные таблицы: `runs, jobs, orgs, matches, leads, errors, site_checks,
social_checks` (схемы v1, см. RECON §1; social_checks — новая, см. ниже) +
`leads_quarantine` (наш слой, переносится; схема = leads, включая новые поля
last_review_at, branch_count, socials_live, socials_checked и
solvency REAL NOT NULL DEFAULT 0 + solvency_why).
Не переносить: `outcomes`, `sent_phones` (задокументированы в RECON).
Изменения схемы v2:
- orgs: UNIQUE(source, source_id) глобально; + `last_review_at TEXT`, `branch_count INTEGER`;
- leads: UNIQUE(fingerprint); + `last_review_at TEXT`, `branch_count INTEGER`,
  `socials_live INTEGER`, `socials_checked INTEGER` (для recompute; в экспорты
  не входят);
  `solvency REAL NOT NULL DEFAULT 0` (в v2 не бывает NULL/−1, см. §5);
  `sent_to_tg/sent_at` остаются в схеме, не заполняются (R11);
- matches: UNIQUE(yandex_org_id, twogis_org_id);
- jobs: схема v1 (UNIQUE(run_id, kind, source, ref), idx_jobs_claim);
- site_checks: key = sha256(query)[:32], UNIQUE(key), кэш с нуля.
- NEW social_checks: key TEXT PK = sha256(url)[:32 hex], status TEXT
  ('alive'|'dead'|'unchecked'), checked_at TEXT; кэш с нуля, TTL
  verify.cache_days (как site_checks).
SQLite без CGO — modernc.org/sqlite (как v1).

## 9. Изменения config.yaml (дополнения v2)

```yaml
rate:
  robots: true        # NEW (R3): уважать robots.txt

# NEW (LinkKind/has_site): классификация хостов. Совпадение — точное имя хоста
# или суффикс-домен (*.{домен}). Списки перенесены из бинарника v1 (RECON §5),
# изменение списка — правкой конфига, без кода.
domains:
  booking:            # онлайн-запись (filters.ignore_booking_sites)
    - yclients.com
    - yclients.ru
    - dikidi.ru
    - dikidi.net
    - navse360.ru
    - beautypro.ru
    - sberhealth.ru
  socials:            # соцсети/мессенджеры → orgs.socials
    - vk.com
    - vk.ru
    - t.me
    - telegram.me
    - wa.me
    - whatsapp.com
    - max.ru
    - instagram.com
    - facebook.com
    - ok.ru
    - youtube.com
    - youtu.be
    - tiktok.com
    - taplink.cc
    - linktr.ee
  ignore_site:        # не «свой сайт» (агрегаторы, справочники, СМИ) — 66 доменов
    - yclients.com
    - yclients.ru
    - navse360.ru
    - dikidi.ru
    - dikidi.net
    - beautypro.ru
    - vk.com
    - vk.ru
    - t.me
    - telegram.me
    - wa.me
    - whatsapp.com
    - max.ru
    - instagram.com
    - facebook.com
    - ok.ru
    - youtube.com
    - youtu.be
    - tiktok.com
    - 2gis.ru
    - flamp.ru
    - yandex.ru
    - ya.ru
    - google.com
    - goo.gl
    - zoon.ru
    - prodoctorov.ru
    - napopravku.ru
    - docdoc.ru
    - sberhealth.ru
    - yell.ru
    - otzovik.com
    - avito.ru
    - youla.ru
    - taplink.cc
    - linktr.ee
    - link.2gis.ru
    - rubri.co
    - mydash.ru
    - spr.ru
    - orgpage.ru
    - orgportal.ru
    - wikimapia.org
    - wikipedia.org
    - tripadvisor.ru
    - tripadvisor.com
    - hh.ru
    - rabota.ru
    - dzen.ru
    - mail.ru
    - livejournal.com
    - pinterest.com
    - tumblr.com
    - viber.com
    - telegram.org
    - medportal.ru
    - kp.ru
    - ria.ru
    - rbc.ru
    - whocalls.me
    - spravportal.ru
    - zvonili.com
    - kto-zvonil.com
    - phonebook.ru
    - telpoisk.ru
    - nums.ru
# quality.tier_a_score/tier_b_score/niche_value — игнорируются с предупреждением
# storage.db → data/v2.db до приёмки; export_dir → новый каталог (не data/export)
```
Остальное — без изменений.

## 10. Пакеты (Ф2, каркас)

```
parser/v2/
  go.mod                      module evanora/parser/v2; go 1.27
  main.go                     тонкая обёртка → cli
  internal/config/            чтение config.yaml (+score_path), валидация,
                              предупреждения об игнорируемых секциях
  internal/sources/yandex/    ListURL/ParseList/DetailURL/ParseDetail (+district jobs, R6)
  internal/sources/twogis/    ListURL/ParseList/DetailURL/ParseDetail
  internal/normalize/         Name/Address/Phone/Phones/Unique/Similarity/
                              Fingerprint(R4)/LinkKind/hostOf/DistanceMeters/Clean
  internal/match/             Find/candidatePairs/brandKeys/score (пороги RECON §6)
  internal/dedup/             склейка сущностей, fingerprint-ключ
  internal/threshold/         единый Pass/RejectReason (R5)
  internal/store/             schema v2 (§8), upsert-ы, ошибки, site_checks
  internal/score/             чтение score.yaml (Spec), веса по имени
  internal/solvency/          формула §6 (строго score.yaml), why
  internal/verify/            DDG Lite site_checks (R1), живость socials (R12), кэш, лимиты
  internal/export/            все файлы §7 (1:1), Report
  internal/cli/               команды §11
```
Зависимости: modernc.org/sqlite, gopkg.in/yaml.v3, golang.org/x/net/html
(или goquery — решается в Ф3; предпочтение stdlib-минимуму).
Запрещены: colly, chromedp/playwright, любые браузеры, Telegram SDK.

## 11. CLI

```
scraper2 run       -config config.yaml [-rubric ...] [-source both] [-max-pages N] [-min-reviews N]
scraper2 status    -config config.yaml [-run N]
scraper2 recompute -config config.yaml [-run N]
scraper2 export    -config config.yaml [-run N]
```
- `run`: полный пайплайн §3; без Telegram.
- `status`: **JSON по образцу stats summary.json (R8)**:
```json
{ "city": "...", "status": "running|finished", "started_at": "...",
  "finished_at": "...|null", "stats": { orgs, orgs_yandex, orgs_2gis, details,
  leads, incomplete, single, tier_a, tier_b, tier_c, sent_tg:0, pending_jobs,
  failed_jobs, site_checks: {found, not_found, inconclusive, skipped},
  "social_checks": { "alive": N, "dead": N, "unchecked": N } } }
```
  (status НЕ содержит files — files только в summary.json (R7/R8); -run N — по
  прогону, без — последний; site_checks и social_checks — только сводка в
  лог/статус, не в summary.json).
- `recompute`: пересчитать solvency/tier/why для лидов прогона (или последнего)
  и перегенерировать все экспорты; без парсинга и без verify (аналог
  postproc recompute); по данным в leads, включая сохранённые
  socials_live/socials_checked (R12); при непустых socials и socials_checked=0
  → признак 0 + предупреждение «соцсети: не проверены»;
  кэш social_checks при recompute НЕ читается (свежесть не гарантирована).
- `export`: только перегенерация экспортов по лидам прогона.
- Флагов `-telegram`, `-once`, `-interval`, `-v` нет (нет TG/демона);
  периодические прогоны — cron на VPS.

## 11a. verify — детальная спецификация (пункт 10 ревью)

Две подфазы, одна очередь с общими параметрами сети:

**Подфаза site_checks** — для passing-лидов без своего сайта
(site_yandex=0 && site_2gis=0):
- **query**: `"{name} {phone}"`, телефон — `sortedPhones[0]` лида в формате
  `+7 XXX XXX-XX-XX` (эталон: `Межрегиональный клинико-диагностический центр
  +7 843 291-10-16`). Без телефона — query = `"{name}"`.
- **endpoint**: `GET https://lite.duckduckgo.com/lite/?q={url-encoded query}`
  (ФАКТ v1: строки `https://lite.duckduckgo.com/lite/`, `https://duckduckgo.com/`).
  UA — из config; timeout — `verify.timeout_ms` (12 с); пауза между
  проверками — `verify.delay_ms` (2000 мс); ретраи НЕ делаются: сбой →
  inconclusive (это не ошибка прогона, в errors не пишется).
- **статусы**:
  - `found` — в выдаче есть хотя бы один хост вне списков
    `domains.ignore_site/booking/socials` (первый такой URL сохраняется в url);
  - `not_found` — выдача получена, но все хосты из списков (или выдача пуста);
  - `inconclusive` — капча/ошибка сети/неожиданный ответ (маркеры: anomaly,
    captcha, challenge — ПРЕДПОЛОЖЕНИЕ, точные маркеры DDG в v1 не
    восстанавливались; уточнить на Ф7 по реальным ответам).
- **кэш**: key = sha256(query)[:32] (R1); не проверять повторно, если есть
  запись свежее `verify.cache_days` (30). inconclusive кэшируется тоже (TTL тот же).
- **лимит**: не более `verify.max_per_run` (100) НОВЫХ проверок за прогон;
  при исчерпании лиды не проверяются вовсе (в статусе `skipped`) — попадут
  в verify следующего прогона; это НЕ влияет на solvency/why (R9).
- **использование результата**: хранится в site_checks, счётчики — в логе
  прогона и в `status` (см. выше). На solvency и why НЕ влияет (R9).
  Назначение фазы: подтверждение отсутствия сайта для отчёта.

**Подфаза socials (R12 — подтверждено человеком 2026-12-01, строго score.yaml)** — для passing-лидов с непустым socials:
- единица бюджета — ССЫЛКА (не лид): 1 проверка = 1 ссылка; бюджет общий с site_checks (verify.max_per_run, 100), приоритет site_checks, socials — по остатку;
- детерминированный порядок: лиды по id ASC, ссылки в порядке массива socials — результат не зависит от порядка обхода;
- каждая ссылка: HEAD (при 405 → повтор GET тем же клиентом), timeout verify.timeout_ms, пауза verify.delay_ms, без ретраев;
- статусы: alive (HTTP 2xx/3xx); dead — только 404/410 и NXDOMAIN; unchecked — все прочие не-2xx/3xx ответы и сетевые ошибки (403/429/timeout, 400/401, 5xx, DNS-сбои кроме NXDOMAIN), а также лимит и verify.enabled=false;
- признак socials: ссылок нет → 0; есть ≥1 alive → 1.0; есть проверенные, alive=0, unchecked=0 → 0.4 (все мёртвые); alive=0 и unchecked>0 → 0 + предупреждение «соцсети: проверены не все (живых A, мёртвых D, непроверенных U из M)»;
- хранение: кэш social_checks (key = sha256(url)[:32 hex], TTL cache_days) + результат фазы В LEADS: socials_live (число alive), socials_checked = alive + dead (непроверенные ссылки не входят) — для recompute; в экспорты не входят; от этого зависит корректность recompute в смешанном случае;
- verify.enabled=false → все ссылки unchecked → признак 0 + предупреждение; зависимость solvency от флага — задокументированное поведение.

## 12. Тесты (обязательные к Ф7)

Три независимых уровня (см. отклонения R2/R4 — смешивать нельзя):

**a) fingerprint — v1-паритет.** Реализация формулы v1 («первый телефон
источника», без канонизации) должна воспроизвести эталон: **11528/11528**
по полной эталонной БД (проверено на данных). Тест: хотя бы 2000 лидов +
полная сверка на VPS.

**b) fingerprint — v2-канонизация (R4).** Перестановка телефонов НЕ меняет
fingerprint (тест на fixture-лидах с неотсортированными телефонами;
в эталоне таких 59/11528). Ожидаемое расхождение с v1 зафиксировано числом:
**49/11528** — это тест-фикстура (сколько v1-лидов получили бы другой fp).

**c) golden-экспорт.** Сравнение строк по **fingerprint** (НЕ по id — глобальный
дедуп меняет id). Байт-в-байт — только стабильные колонки и структура файлов
(шапки, порядок ключей JSON, форматы, состав файлов). Формульные колонки
(score, value, tier, why, solvency, solvency_why) и исторические
(sent_to_tg/sent_at — в эталоне 623 true, в v2 всегда false/0, R11)
— НЕ байт-в-байт: сверяются через явные ожидаемые значения теста и
поимённо в PARITY.md.

Прочие тесты:
- threshold.Pass/RejectReason — таблица граничных значений.
- matching: пары DistanceMeters/Similarity → method/confidence.
- solvency-арифметика: 3 лида вручную, 0..115, отсутствие данных → 0+why.
- solvency-socials: alive/dead/unchecked → 1.0/0.4/0+предупреждение; детерминизм бюджета и порядка (перестановка лидов не меняет результат).
- LinkKind: списки доменов из config (§9).
- normalize: Name/Address/Phone на fixture-ах RECON §2.

## 13. Приёмка (Ф7) — критерии

- go test ./... зелёный.
- Прогон 1–2 районов/ниш: min(reviews)≥50 и min(rating)≥4.0 во всех выходах
  (0 исключений); solvency в 0..115 строго по формуле; last_review_at /
  branch_count заполнены или NULL с причиной.
- fingerprint: v1-паритет 11528/11528 на эталонной БД; v2-канонизация —
  перестановка телефонов не меняет fp; ожидаемое расхождение v2↔v1 = 49/11528.
- PARITY.md: покрытие vs эталон, отклонения формул (R2, R4, R11, R12, R13)
  поимённо, включая sent_to_tg 623 true → 0; R12 — отклонение от ПОВЕДЕНИЯ v1
  (v1 живость не проверял), но строго по score.yaml.
- Ни одного запроса в Telegram (проверка: отсутствие сетевых обращений к
  api.telegram.org в логе/коде).
