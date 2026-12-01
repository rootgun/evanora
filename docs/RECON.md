# RECON — реконструкция парсера v1 из данных и бинарника (Ф0)

Дата: 2026-12-01. Цель: полное документированное описание поведения v1 как
эталона для v2. Каждый вывод помечен: **ФАКТ** (с доказательством),
**ПРЕДПОЛОЖЕНИЕ** (согласуется с данными, но не доказано), **НЕИЗВЕСТНО**.

Источники реконструкции:
1. `parser/config.yaml` (+ `config.yaml.bak-20261101` — показал дату смены
   поведения).
2. `parser/data/scraper.db` — эталонная БД (SQLite, 153 МБ).
3. `parser/data/export/*` — эталонные выгрузки (прогон 24, 2026-11-15).
4. `parser/postproc/` — наш код (читается целиком).
5. `score.yaml` — веса solvency v0.
6. Бинарник `parser/scraper` — Linux ELF amd64, Go 1.27.3, **не запускался**
   (нет WSL; разбор только статический: строки, pclntab, дизассемблирование
   capstone; символы восстановлены из pclntab — имена всех функций известны).
7. `.env` — только имена ключей (значения не читались и не печатались).

---

## 1. Схема БД (`data/scraper.db`)

**ФАКТ** (pragma table_info + PRAGMA index_list; счётчики строк на 2026-12-01):

| Таблица | Строк | Назначение |
|---|---|---|
| runs | 24 | по одному на дневной прогон |
| jobs | 109515 | очередь задач (list/detail) |
| orgs | 217667 | сырые организации (91799 yandex + 125868 2gis) |
| matches | 8369 | склейка яндекс↔2ГИС |
| leads | 11528 | лиды по прогонам (kind single/both) |
| leads_quarantine | 1562 | карантин ниже порога (наш слой postproc) |
| errors | 8 | ошибки fetch после ретраев |
| site_checks | 938 | кэш проверки «нет своего сайта» |
| outcomes | 0 | артефакт v1 (feedback), пустая |
| sent_phones | 1571 | телефоны, ушедшие в TG (артефакт v1) |
| sqlite_sequence | 6 | автоинкременты |

### runs
```sql
id INTEGER PK; city TEXT; status TEXT DEFAULT 'running';
details_prepared INTEGER DEFAULT 0;
started_at TEXT; finished_at TEXT; error TEXT
```
ФАКТ: 24 прогона 2026-10-28..2026-11-15, все «finished», city=«Казань»,
details_prepared=1. Прогоны ежедневные (по времени ≈ каждые 18–26 ч) —
worker с `-interval 24h` (ФАКТ из usage).

### jobs
```sql
id INTEGER PK; run_id INTEGER; kind TEXT; source TEXT; ref TEXT;
payload TEXT DEFAULT '{}'; state TEXT DEFAULT 'pending';
attempts INTEGER DEFAULT 0; error TEXT; updated_at TEXT
-- UNIQUE(run_id, kind, source, ref)  (sqlite_autoindex_jobs_1)
-- INDEX idx_jobs_claim (run_id, state, id)   -- «очередь с claim-индексом»
```
ФАКТ (данные): kinds — `list` (yandex 41012, 2gis 15899), `detail`
(yandex 36313, 2gis 16290); states — done (109514), failed (1).
SQL из бинарника (ФАКТ, строки):
- claim: `UPDATE jobs SET state='running', attempts=attempts+1, updated_at=? WHERE id=?`
- сброс зависших: `UPDATE jobs SET state='pending', updated_at=? WHERE run_id=? AND state='running'`
- done: `UPDATE jobs SET state='done', error=NULL, updated_at=? WHERE id=?`

ref-форматы (ФАКТ из данных):
- yandex list: `rubric@query#page`, payload `{"rubric":R,"query":Q,"page":N}`,
  где `Q = R + " " + district`. До прогона 9 district нет: payload
  `{"rubric":R,"page":N}` (districts добавлены в config 2026-11-01 — ФАКТ diff).
- 2gis list: `rubric#page`, payload `{"rubric":R,"page":N}`.
- detail (оба): `source_id`, payload `{"source_id":"..."}`.

### orgs
```sql
id INTEGER PK; run_id INTEGER; source TEXT; source_id TEXT;
name TEXT; name_norm TEXT DEFAULT ''; address TEXT DEFAULT '';
address_norm TEXT DEFAULT ''; district TEXT DEFAULT '';
lat REAL DEFAULT 0; lon REAL DEFAULT 0; phones TEXT DEFAULT '[]';
rubrics TEXT DEFAULT '[]'; rating REAL DEFAULT 0; reviews INTEGER DEFAULT 0;
has_site INTEGER DEFAULT 0; site_url TEXT DEFAULT ''; card_url TEXT DEFAULT '';
details_fetched INTEGER DEFAULT 0; fetched_at TEXT;
socials TEXT DEFAULT '[]'; bookings TEXT DEFAULT '[]'
-- UNIQUE(run_id, source, source_id)
```
ФАКТ: phones/socials/bookings/rubrics — JSON-массивы строк; телефоны
нормализованы к 11-значному `7XXXXXXXXXX`. Поля last_review_at/branch_count
в v1 **отсутствуют** (ФАКТ — схема; для v2 это новые поля).

### matches
```sql
id INTEGER PK; run_id INTEGER; yandex_org_id INTEGER; twogis_org_id INTEGER;
confidence REAL; method TEXT; status TEXT
-- INDEX idx_matches_run (run_id)
```
ФАКТ (группировка данных) — method/status/confidence:

| method | status | confidence | строк |
|---|---|---|---|
| phone | matched/has_site | 0.98 | 5124 |
| phone+near | matched/has_site | 0.85 | 21 |
| phone+far | ambiguous | 0.60 | 353 |
| coords+name | matched/has_site | 0.93 | 2726 |
| coords+weakname | has_site | 0.84 | 128 |
| name+near | ambiguous | 0.72 | 14 |
| address+name | has_site | 0.95 и 0.80 | 3 |

ФАКТ (бинарник, константы match.score): 0.98 «phone», 0.93 «coords+name»,
0.84 «coords+weakname», 0.85 «phone+near», 0.72 «name+near», 0.95 «address+name»,
0.60 — phone+far (ПРЕДПОЛОЖЕНИЕ по константе; в данных подтверждено).
Пороги (константы в match.score): 500 м и 2000 м; 0.5 / 0.6 / 0.65;
`config.matching`: coord_meters=40, name_threshold=0.8 (ФАКТ config).

### leads
Полная схема — CREATE TABLE в бинарнике (ФАКТ, ниже v1-поля; solvency,
solvency_why, categories, why, value, socials, bookings добавлены ALTER-ами
в процессе жизни v1):
```sql
id INTEGER PK AUTOINCREMENT; run_id INTEGER; kind TEXT; name TEXT;
niche TEXT DEFAULT ''; categories TEXT DEFAULT '[]'; address TEXT DEFAULT '';
district TEXT DEFAULT ''; phone TEXT DEFAULT ''; socials/bookings TEXT DEFAULT '[]';
rating REAL; reviews INTEGER; site_yandex/site_2gis INTEGER;
yandex_url TEXT; twogis_url TEXT; confidence REAL; score REAL; value REAL;
tier TEXT; why TEXT; has_phone INTEGER; fingerprint TEXT;
sent_to_tg INTEGER; sent_at TEXT; created_at TEXT;
solvency REAL DEFAULT -1; solvency_why TEXT DEFAULT ''
-- INDEX idx_leads_tier (run_id, tier, score)
-- INDEX idx_leads_tg (fingerprint, sent_to_tg)
-- INDEX idx_leads_run (run_id, kind, has_phone)
```
ФАКТ: kind — single (10395) / both (1133); district всегда '' (0 строк);
phone — «7…», несколько через `, `. leads.id — автоинкремент 1..13979 при
11528 строках (карантин выносил строки) — **нестабилен между прогонами**.

### leads_quarantine
**ФАКТ**: структура = leads (без PK-ограничений, все NULL-допустимо), 1562
строки — наш слой postproc (команда `postproc quarantine`). Переносится в v2.

### errors
```sql
id INTEGER PK; run_id INTEGER; stage TEXT; source TEXT; ref TEXT;
message TEXT; created_at TEXT
```
ФАКТ: stage = `list`/`detail`; source = `yandex`/`2gis`;
message-форматы: `fetch <url> after retries: http 502 for <url>` — 2gis;
для яндекс-капчи — `visit https://yandex.ru/maps/43/kazan/...` (обрезано в
данных; содержало «подтвердите, что вы не робот» — строка есть в бинарнике).
Всего 8 ошибок за 24 прогона → почти всё доставляется ретраями (ФАКТ config
retries=3, delay 1100+400).

### site_checks
```sql
key TEXT PK; query TEXT DEFAULT ''; status TEXT; url TEXT DEFAULT ''; checked_at TEXT
```
ФАКТ: 938 строк; status: found 50, not_found 884, inconclusive 4.
ФАКТ: query = `"<name> +7 843 291-10-16"` (имя + телефон в формате `+7 XXX XXX-XX-XX`).
НЕИЗВЕСТНО: точная формула `key` (перебор md5(query), md5(name+phone…)
не совпал — см. §8, открытый вопрос).
ФАКТ: движок проверки — DuckDuckGo (строки `https://lite.duckduckgo.com/lite/`,
`https://duckduckgo.com/`); found-URL — первый «свой» домен из выдачи
(классификация LinkKind, §6).

### sent_phones / outcomes
ФАКТ: sent_phones(phone PK, lead_id, sent_at) — 1571 строка, заполнялась
Telegram-пайплайном v1 (notify/bot/feedback). outcomes пуста.
РЕШЕНИЕ v2 (бриф): обе таблицы **не переносить**, задокументированы здесь.

---

## 2. Ключи идемпотентности

### leads.id
ФАКТ: автоинкремент, не стабилен между прогонами (один и тот же лид получает
новый id в каждом прогоне; 1..13979 при 11528 живых строках).
**В v2 id не использовать как ключ** — только fingerprint/(source, source_id).

### fingerprint — ПОЛНОСТЬЮ ВОССТАНОВЛЕН
Функция `scraper/internal/normalize.Fingerprint` (дизассемблирована). ФАКТ:

```
fp_source = strings.Join([Name(name), Address(address), Phone(firstPhone)], "|")
fp = hex( sha256(fp_source) [0:16] )          // 32 hex-символа
где firstPhone = strings.Split(phonesRaw, ",")[0]   // первый телефон из строки лидa
```
(ранее в брифе предполагался md5 — на самом деле SHA-256, обрезка до 16 байт;
длина строки совпадает с md5, отсюда путаница).

Нормализаторы (все дизассемблированы, поведение точно):

**Name(s)**: TrimSpace → lower → ё→е → Replacer(`«`,`»`,`"`,`'`,`\``→" ") →
посимвольно: буква/цифра (unicode) — оставить, иначе пробел → strings.Fields →
удалить стоп-слова → Join(" ") → `\s+`→" ".
Стоп-слова (ФАКТ, слайс в бинарнике): `ооо оао зао пао ао ип нко фгуп муп гуп`.

**Address(s)**: TrimSpace → lower → ё→е → Replacer (24 пары → " "):
```
республика татарстан, казань, г., ул., улица, пр., проспект, пер., переулок,
б-р, бульвар, ш., шоссе, наб., набережная, пл., площадь, проезд, тупик,
аллея, д., корп., стр., литер
```
→ посимвольно как в Name → TrimSpace → `\s+`→" ".
(Именно поэтому в данных `address_norm` = `салиха батыева 17 офис 1007`.)

**Phone(s)**: `\D+`→"" ; 11 цифр и первая 7|8 → «7»+хвост10; 12 цифр и первые
две «77» → срез первой «7»; 10 цифр → «7»+номер; иначе пустая строка.

**Доказательство**: Python-реализация воспроизвела fingerprint для
3000/3000 лидов из leads (включая краевые: смена регистра имени, вставка
«Казань» в адрес, изменение списка телефонов между прогонами меняет fp —
согласуется со сменой fp у Aitan Babayeva в run4→run6). Полная независимая
сверка по всей эталонной БД — 11528/11528 (ревью Ф1, волна 2, 2026-12-01).
**СТАТУС: готово к фиксации в v2 (тест — fixture с этими тремя лидами).**

Стабильность fp между прогонами ФАКТ: группы по 24 прогона.
Важно (ФАКТ): fp чувствителен к первому телефону → если источник меняет
порядок телефонов, fp меняется. Это поведение v1, переносим 1:1.

### orgs (source, source_id)
ФАКТ: UNIQUE(run_id, source, source_id). Для v2 глобальный дедуп
`(source, source_id)` — согласно брифу.

---

## 3. Конфиг → поведение (map)

| config | Поведение в v1 | Отметка |
|---|---|---|
| city / city_slug / yandex_region | URL-шаблоны: `https://yandex.ru/maps/%s/%s/search/%s/?page=%d` (region, city_slug, query, page); 2ГИС: `https://2gis.ru/%s/search/%s` (+`%s/page/%d` при page>1); 2ГИС detail: `https://2gis.ru/%s/firm/%s` | ФАКТ (шаблоны в бинарнике) |
| districts | yandex list query = `rubric + " " + district` (с run10); 2ГИС — без районов | ФАКТ (jobs) |
| niches+rubrics | список list-джобов = rubrics × districts (yandex) / rubrics (2gis) | ФАКТ |
| sources | флаги включения; `-source` CLI переопределяет | ФАКТ (usage) |
| filters.min_reviews/min_rating | единый порог: enqueue detail-джобов и создание лидов; границы ≥ | ФАКТ, уточнено по ревью Ф1 (волна 2) 2026-12-01: все orgs, проходящие порог, детализированы — «passing but not detailed»=0 (проходят 49090 = 34473+14617); 3513 детализированных orgs — ниже порога (yandex 1840 + 2gis 1673; SQL: details_fetched=1 AND (reviews<50 OR rating<4.0)) |
| filters.max_pages | капа страниц list-джобов: в jobs max page=80 | ФАКТ |
| filters.ignore_booking_sites | LinkKind: домены бука-сервисов не считаются «своим сайтом» | ФАКТ (список §6) |
| quality.tier_a_score/tier_b_score | tier: A score≥70, B 45≤score<70, C <45 или нет телефона | ФАКТ (данные: A 70..100, B 47.5..69.9, C 39.8..76.8 без телефона) |
| quality.telegram_limit / max_shared_phone | лимиты TG-рассылки v1 | ФАКТ-строки; **в v2 не переносится (TG нет)** |
| quality.niche_value | используется в score/value (см. §7) | ПРЕДПОЛОЖЕНИЕ |
| verify.* | site_checks через DuckDuckGo Lite, max_per_run=100 (строка «site verification limit reached»), cache (checked_at), delay/timeout | ФАКТ-строки/ПРЕДПОЛОЖЕНИЕ (точные параметры не дизассемблированы) |
| rate.delay_ms/jitter_ms/timeout_ms/retries | HTTP-клиент: между запросами пауза delay±jitter, timeout, до retries попыток; после retries — запись в errors | ФАКТ (сообщения «after retries»; интервалы ретраев в errors ≈65 с) |
| storage.db / export_dir / raw_jsonl | пути БД и экспортов | ФАКТ. raw_jsonl: **НЕИЗВЕСТНО** — отдельного data/raw в бинарнике нет; единственный jsonl — leads.jsonl. ПРЕДПОЛОЖЕНИЕ: флаг управлял записью leads.jsonl в экспорт |
| browser.* | chromium fallback v1 (`/usr/bin/google-chrome`, `/usr/bin/chromium-browser`, `--disable-gpu`, `--user-agent=`, `browser hit a captcha`, `browser timeout: %w`) | ФАКТ-строки. **В v2 УДАЛЕНО** (бриф) |
| matching.coord_meters/name_threshold | матчинг (§4) | ФАКТ |
| telegram.* | TG v1 | не переносится |
| score_path | путь к score.yaml | ФАКТ |

---

## 4. Источники

### Яндекс
- **ListURL**: `https://yandex.ru/maps/{region}/{city_slug}/search/{query}/?page={n}`
  (ФАКТ, шаблон + дизассемблер: query = payload.query если не пуст, иначе rubric).
- **Список** (goquery): селектор `li.search-snippet-view`; для сниппета
  `[data-object="search-list-item"]`:
  - `source_id` = атрибут `data-id` сниппета;
  - имя: `.search-business-snippet-view__title`;
  - адрес: `.search-business-snippet-view__address`;
  - рейтинг: `.business-rating-badge-view__rating-text`;
  - отзывы: `.business-rating-with-text-view__count`;
  - категории: дочерние элементы `.search-business-snippet-view__category`
    (по одному тексту на ребёнка → rubrics);
  - координаты: атрибут `data-coordinates="lat,lon"` (разбиение по `,`);
  - card_url: `a.link-overlay[href]`; если href начинается с `/maps/org/` —
    префикс `https://yandex.ru` + href;
  - бейдж верификации: `.business-verified-badge` (ФАКТ-селектор; назначение
    поля — ПРЕДПОЛОЖЕНИЕ: признак verified, в схеме orgs не сохраняется).
- **DetailURL**: `https://yandex.ru/maps/org/{slug}/{id}/` (card_url).
- **Карточка** (regex по HTML): рейтинг/отзывы
  `"reviews"\s*:\s*\{\s*"general_rating"\s*:\s*([0-9.]+)\s*,\s*"general_review_count"\s*:\s*(\d+)(?:\s*,\s*"general_review_count_with_stars"\s*:\s*(\d+))?`;
  адрес `"address"\s*:\s*"([^"]+)"`; телефоны `(?s)"phones"\s*:\s*\[(.*?)\]`
  + `"value"\s*:\s*"([^"]+)"`; urls `(?s)"urls"\s*:\s*\[((?:\s*"[^"]*"\s*,?)*)\]`
  + `"([^"]+)"`; сайт `"url"\s*:\s*"(https?://[^"]+)"`;
  `href="tel:([^"]+)"`; (привязка части регэкспов к источнику — ПРЕДПОЛОЖЕНИЕ,
  все регэкспы — ФАКТ из init).
- **Анти-бот**: маркеры `unusual traffic`, `are you a robot`,
  `подтвердите, что вы не робот` → ошибка → ретраи по rate. В v1 был
  chromium-fallback — в v2 удалён (бриф).
- Ожидание брифа «~75 организаций на запрос» — подтверждено комментарием
  конфига (ФАКТ-comment), численно не проверялось.

### 2ГИС
- **ListURL**: `https://2gis.ru/{city_slug}/search/{rubric}` (+ `/page/{n}`).
- **Список**: ссылки `a[href*='/search/']` (строка в бинарнике) и
  `a[href^="/{city_slug}/firm/"]` (шаблон `'a[href^="/%s/firm/"]'`);
  source_id из href регэкспом `/firm/(\d+)`; имя — текст ссылки
  (TrimSpace; скип пустых и >160 символов); рейтинг — регэксп
  `^[0-5](?:[.,]\d)?$` из текста (замена `,`→`.`); отзывы — регэксп
  `^(\d[\d\s\x{00a0}]*)\s*(?:оценк|отзыв)`; имя чистится регэкспом с заменой на ""
  (ПРЕДПОЛОЖЕНИЕ — вероятно `\s+\d+\s+филиал.*$` и прочее — наименование филиала
  вырезается; «филиал»-регэксп ФАКТ есть в init).
- **Карточка**: `(?s)"point"\s*:\s*\{\s*"lat"\s*:\s*([0-9.]+)\s*,\s*"lon"\s*:\s*([0-9.]+)`
  (координаты); `(?s)"phones"\s*:\s*\[(.*?)\]` + `"text"\s*:\s*"([^"]+)"` в
  блоке `"type"\s*:\s*"phone"` — телефоны из встроенного JSON (совпадает с брифом);
  urls; `"ratingData"...` / `"reviews"...` (общие с яндексом, привязка —
  ПРЕДПОЛОЖЕНИЕ); `"contact_groups"` — маркер контактного JSON (ФАКТ-строка).
- **Анти-бот**: http 502 на fetch → ретраи; капча-строк для 2ГИС не найдено.

### Анти-бот и HTTP
- ФАКТ: библиотеки v1 — colly v2 (+robotstxt, chardet), goquery/cascadia,
  xpath, modernc.org/sqlite (CGO-free SQLite). Строки «URL blocked by
  robots.txt», «IGNORE_ROBOTSTXT» — robots.txt учитывался.
- ФАКТ: маркеры капчи (см. выше). Ретраи 3, пауза 1100±400 мс, timeout 30 с.

---

## 5. Классификация ссылок (normalize.LinkKind + hostOf) — ФАКТ

Хост ссылки (hostOf) сравнивается со списками: точное равенство хоста ИЛИ
хост = `*.`+домен (суффикс-домен).

**booking (7)**: yclients.com, yclients.ru, dikidi.ru, dikidi.net,
navse360.ru, beautypro.ru, sberhealth.ru → LinkKind «booking».

**socials (15)**: vk.com, vk.ru, t.me, telegram.me, wa.me, whatsapp.com,
max.ru, instagram.com, facebook.com, ok.ru, youtube.com, youtu.be,
tiktok.com, taplink.cc, linktr.ee.

**not-own-site / игнор-домены (66, «свой сайт» — только НЕ из списка)**:
```
yclients.com, yclients.ru, navse360.ru, dikidi.ru, dikidi.net, beautypro.ru,
vk.com, vk.ru, t.me, telegram.me, wa.me, whatsapp.com, max.ru, instagram.com,
facebook.com, ok.ru, youtube.com, youtu.be, tiktok.com, 2gis.ru, flamp.ru,
yandex.ru, ya.ru, google.com, goo.gl, zoon.ru, prodoctorov.ru, napopravku.ru,
docdoc.ru, sberhealth.ru, yell.ru, otzovik.com, avito.ru, youla.ru,
taplink.cc, linktr.ee, link.2gis.ru, rubri.co, mydash.ru, spr.ru,
orgpage.ru, orgportal.ru, wikimapia.org, wikipedia.org, tripadvisor.ru,
tripadvisor.com, hh.ru, rabota.ru, dzen.ru, mail.ru, livejournal.com,
pinterest.com, tumblr.com, viber.com, telegram.org, medportal.ru, kp.ru,
ria.ru, rbc.ru, whocalls.me, spravportal.ru, zvonili.com, kto-zvonil.com,
phonebook.ru, telpoisk.ru, nums.ru
```
По брифу эти списки выносятся в config v2 (секция, ПРЕДПОЛОЖЕНИЕ имя —
`domains:` / `ignore_sites:`; предложить в спеке).

has_site/site_url: из urls карточки берётся первый хост, не попавший в
игнор-список (ПРЕДПОЛОЖЕНИЕ, согласуется: ParseDetail классифицирует urls на
«own»/«social» — ФАКТ-строки кода; has_site в данных согласован).

---

## 6. Матчинг (match.Find / candidatePairs / brandKeys / score)

- brandKeys (ФАКТ, map в бинарнике, 28 слов): `салон студия центр клиника
  барбершоп медицинский красоты красота сервис кабинет мастерская школа
  магазин компания сеть филиал beauty studio salon clinic center barbershop
  barber spa medical service group company` — ключевые слова бренда для
  слабого сравнения имён (weakname).
- score(a,b) = пара (confidence, method) по правилам §1. Уверенности —
  таблица §1. Дополнительные правила из дизассемблера (ПРЕДПОЛОЖЕНИЕ по
  точной логике порогов, константы ФАКТ): phone-eq; 500 м / 2000 м;
  0.5/0.6/0.8; coords 40 м ×1 и ×2 (coords+name 0.93 / coords+weakname 0.84);
  address+name 0.95/0.80; name+near 0.72 → ambiguous.
- Статусы: `matched` (взят в лид both), `has_site`, `ambiguous`.
- Порядок приоритета методов — НЕИЗВЕСТНО точно; в спеке Ф1 предложить
  детерминированный порядок: phone > coords+name > coords+weakname >
  address+name > phone+near > name+near, с пиком по confidence (нужно
  решение человека или вывод по данным).

---

## 7. Лиды: score/value/tier/why

- value = «потенциал X/100» — показывается в why (ФАКТ текстов).
- score — отдельная величина (used для tier и сортировки). ФАКТ: в прогонах
  1–4 score=value; с прогона 5 расходятся (Шоколад: value 61.9, score 60.1;
  DM Barbershop value 63.4, score 54.4). Причина — правка config 2026-11-01
  (добавлены quality.niche_value, districts; diff ФАКТ). Формула score —
  **НЕИЗВЕСТНО** (не дизассемблирована finalizeRun/handleDetail).
  ПРЕДПОЛОЖЕНИЕ для Ф1: score ≈ value с модификаторами (нет телефона ≈ −9,
  разное для single/both); ТРЕБУЕТСЯ дизассемблеризация в Ф1 или решение
  человека принять формулу из score.yaml-логики.
- why-шаблоны (ФАКТ, бинарник + данные):
  - `нет сайта на Яндексе и в 2ГИС`
  - `нет сайта на Яндексе, 2ГИС не подтвердил`
  - `нет сайта в 2ГИС, Яндекс не подтвердил`
  - `· {N} отзывов · рейтинг {R:.1f} · телефон прямой`
  - `· есть соцсети или онлайн-запись`
  - `· потенциал {N}/100`
  (собиратель: части через ` · `).
- tier: A/B/C по score 70/45; C также для лидов без телефона (ФАКТ данные:
  135 no-phone лидов — все tier C, score 39.8..76.8).
- Экспорт: только has_phone попадают в leads.csv/tier_a/b/single_source;
  incomplete.csv — passing без телефона; all_leads — все passing (ФАКТ
  postproc/данные).

---

## 8. Solvency (v1-binary recompute vs postproc vs v2)

- postproc/данные (ФАКТ): итог = Σ(признак×вес)_известных / Σвес_известных
  × no_own_site × 100, **с клэмпом** в 0..100 (Aitan: сырые 107.8 → 100.0;
  Шоколад: 72.3 ✓ воспроизведено формулой). Признак без данных — исключался
  с нормализацией (ПРЕДУПРЕЖДЕНИЯ печатались: свежесть/точки/ниша).
- v2 (бриф, решение): формула score.yaml строго:
  `Σ(признак×вес) × no_own_site × scale` БЕЗ нормализации и БЕЗ клэмпа
  (диапазон 0..115); признак без данных = 0 + предупреждение в why.
  Расхождение с эталонными значениями leads.solvency допустимо и
  задокументировано в спеке/приёмке.
- v2 добавляет данные: last_review_at (freshness ≤30/≤90/≤180),
  branch_count (size 1/2–3/4+) — в v1 их не было (ФАКТ: «нет данных о
  свежести/точках» в solvency_why всех строк).

---

## 9. Экспорты (data/export, прогон 24) — ФАКТ (файлы прочитаны)

- Разделитель `;`, кавычирование минимальное (encoding/csv), LF, без BOM —
  кроме errors.csv и ambiguous.csv, которые начинаются с U+FEFF BOM (ФАКТ:
  байты в файлах; ПРЕДПОЛОЖЕНИЕ: эти два файла писались не encoding/csv).
- **leads.csv / tier_a.csv / tier_b.csv / tier_c.csv / single_source.csv /
  incomplete.csv / all_leads.csv** — единая шапка, 22 колонки:
```
name;niche;categories;address;district;phone;socials;bookings;rating;reviews;
tier;why;site_yandex;site_2gis;yandex_url;2gis_url;confidence;score;value;kind;
solvency;solvency_why
```
  (solvency, solvency_why — добавлены postproc в конец; категории — join ", ";
  соцсети/букерсы — join ", "; rating %.1f; confidence %.2f; score/value %.1f;
  site_* — 0/1). До postproc v1 писала 20 колонок (до value+kind) —
  в v2 экспорт байт-совместим с ТЕКУЩИМ состоянием файлов (22 колонки).
- **errors.csv**: `stage;source;ref;message;created_at` (BOM).
- **ambiguous.csv**: `yandex_name;yandex_phone;yandex_url;2gis_name;2gis_phone;2gis_url;confidence;method` (BOM).
- **leads.json** — массив объектов; **leads.jsonl** — по объекту в строку;
  ключи по порядку:
  `id, run_id, kind, name, niche, categories, address, district, phone,
  phones(omitempty), socials(omitempty), bookings(omitempty), rating, reviews,
  site_yandex, site_2gis, yandex_url, 2gis_url, confidence, score, value,
  tier, why, has_phone, fingerprint, sent_to_tg, created_at,
  solvency, solvency_why`.
  ВАЖНО: в JSON ключ `2gis_url`, в БД — `twogis_url` (ФАКТ).
  JSON: SetEscapeHTML(false); leads.json — только has_phone; leads.jsonl — все passing.
- **site_briefs.jsonl**: ключи
  `name, niche, categories, city, language("ru"), address, district,
  phones(omitempty), socials(omitempty), bookings(omitempty), rating, reviews,
  value, tier, why, has_website, sources, source_urls, suggested_prompt,
  solvency, solvency_why`;
  sources/source_urls — по непустым URL: "yandex", "2gis";
  suggested_prompt — шаблон восстановлен postproc (проверен по 561 строке):
```
Сделай современный одностраничный лендинг на русском для «{name}» (ниша: {niche})
в городе {city}. Адрес: {address|"не указан"}.[ Телефон: {phones, ", "}.]
 Рейтинг {rating:.1f}, отзывов: {reviews}.{ Своего сайта у бизнеса нет.| У бизнеса есть сайт.}
 Собери структуру под нишу: первый экран с оффером, услуги, преимущества,
 отзывы, контакты и кнопку связи. Не придумывай факты, которых нет в данных.
```
- **summary.json** (ФАКТ, файл):
```json
{ "city": "...", "status": "finished", "started_at": "...", "finished_at": "...",
  "stats": { orgs, orgs_yandex, orgs_2gis, details, leads, incomplete, single,
             tier_a, tier_b, tier_c, sent_tg, pending_jobs, failed_jobs },
  "files": ["/opt/scraper/data/export/...", ...] }
```
  Пути в files — абсолютные `/opt/scraper/...` (каталог запуска v1 на VPS).
  v2 (ПРЕДПОЛОЖЕНИЕ→решение): воспроизводить path-стиль относительно
  storage.export_dir; точное совпадение абсолютных путей зависит от машины.
- Фильтр min_reviews/min_rating применяется в ЕДИНОЙ точке ко ВСЕМ файлам
  (ФАКТ: 0 строк ниже порога во всех выгрузках, гейт postproc).

---

## 10. postproc → v2 (перенос)

ФАКТ (наш код, читается):
- threshold.Limits.Pass — единая функция порога (≥).
- Формат CSV/JSON — как выше (export.go можно переносить почти дословно,
  заменив store на v2 и solvency на формулу score.yaml).
- Solvency-формула v1 (с нормализацией+клэмпом) в v2 ЗАМЕНЯЕТСЯ строго
  score.yaml (бриф). Код solvency.go — справочник why-формулировок.
- score.Load — чтение score.yaml, NichesEmpty-флаг.
- store: schema leads_quarantine переносится; EnsureSolvencyColumns — не нужен
  (в v2 solvency колонки в схеме сразу).

## 11. CLI v1 (полный help из бинарника) — ФАКТ
```
scraper: no-website business leads from Yandex Maps and 2GIS
Usage:
  scraper run     -config config.yaml [-new] [-rubric ...] [-source both] [-telegram]
  scraper worker  -config config.yaml [-once] [-interval 24h]
  scraper export  -config config.yaml [-run N] [-telegram]
  scraper status  -config config.yaml [-run N]
  scraper notify  -config config.yaml [-run N] [-limit N] [-dry-run]
  scraper feedback -config config.yaml -file outcomes.csv [-run N] [-dry-run]
  scraper recompute -config config.yaml [-run N]   # пересобрать лиды без парсинга
  scraper bot     -config config.yaml             # команды /files, /csv, /json, /brief

Feedback CSV columns: phone;status;comment
Statuses: sent_demo, replied, refused, bought, no_contact, wrong_number

Flags common to run and worker:
  -new            start a new run instead of resuming the last one
  -rubric         rubric to crawl, repeatable, overrides niches
  -source         yandex, 2gis or both
  -max-pages      page cap per rubric
  -min-reviews    skip organisations below this review count
  -telegram       send new leads after run/export
  -v              debug logging
```
v2 (бриф): команды run/status/recompute/export (без notify/feedback/bot/worker).
Формат status — НЕИЗВЕСТНО (не прогонялся); ПРЕДПОЛОЖЕНИЕ: сводка прогона
(по аналогии с summary.json stats).

## 12. Окружение и запрещённое
- `.env`: только TELEGRAM_BOT_TOKEN, TELEGRAM_CHAT_ID (ФАКТ имена; значения
  не читались). Секретов источников нет — источники скрапятся HTTP без ключей.
- Telegram в v2 отсутствует полностью; outcomes/sent_phones не переносить.
- Браузер/colly: v2 — только net/http (бриф). robots.txt-поведение v1 —
  НЕИЗВЕСТНО, стоит ли повторять (вопрос ниже).
- user_agent из config (Chrome 140 Win64) — ФАКТ config; использовался
  v1 (строка совпадает) — переносить.

## 13. Открытые вопросы (≤3)

1. **site_checks.key** — md5(query) и очевидные варианты не сошлись. Требуется
   ли байт-точная совместимость key (исторический кэш), или v2 вправе
   определить key = md5(query) и очистить кэш? (Эталонный кэш v2 всё равно
   начинает с нуля.)
2. **score (потенциал/тир)** — формула v1 не восстановлена полностью.
   Дизассемблировать finalizeRun/handleDetail в Ф1, или принять в v2 свою
   документированную формулу (консистентную с tier 70/45)?
3. **robots.txt** — v1 уважал robots.txt (colly). Повторять ли в v2 (это
   срежет часть покрытия яндекса/2ГИС) или игнорировать как v1 с
   IGNORE_ROBOTSTXT-опцией?

## 14. Что ещё нужно дизассемблировать в Ф1 (не блокирует спеку)
- worker.finalizeRun/handleDetail — точный порядок создания лидов и формула
  score/value (вопрос 2).
- match.Find/candidatePairs — точный порядок кандидатов и порогов.
- verifyNoSite — параметры DDG-запроса и разбор выдачи.
- twogis.parseRubrics/contactBlock — детали полей rubrics/socials/bookings.
