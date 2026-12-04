# Task 7 — store: схема §8 + upsert-ы — отчёт

## СТАТУС

done

## СДЕЛАНО

Создан пакет `parser/v2/internal/store` — первый реальный импорт `modernc.org/sqlite` (без CGO, зависимость уже была в go.mod от Task 1, `go mod tidy` не гонялся).

**Схема §8** (`schema.go`, один const-блок `schemaSQL`, исполняется при каждом `Open`, всё `IF NOT EXISTS` — идемпотентно):
- 9 таблиц: `runs, jobs, orgs, matches, leads, leads_quarantine, errors, site_checks, social_checks`; `outcomes`/`sent_phones` не переносятся (RECON §1).
- Схемы v1 — точно по RECON §1: `jobs` с `UNIQUE(run_id, kind, source, ref)` + `idx_jobs_claim`; `orgs` с JSON-дефолтами `[]`; `matches` + `idx_matches_run`; `leads` + три индекса (`idx_leads_tier`, `idx_leads_tg`, `idx_leads_run`); `errors`; `site_checks` (key TEXT PK).
- Изменения v2: `orgs` — `UNIQUE(source, source_id)` глобально + `last_review_at TEXT NULL`, `branch_count INTEGER NULL`; `leads` — `UNIQUE(fingerprint)`, `solvency REAL NOT NULL DEFAULT 0`, `solvency_why`, `last_review_at`, `branch_count`, `socials_live`, `socials_checked`, `sent_to_tg`/`sent_at` остаются в схеме (не заполняются, R11); `matches` — `UNIQUE(yandex_org_id, twogis_org_id)`; `social_checks` — НОВАЯ (R12): key TEXT PK, status ('alive'|'dead'|'unchecked'), checked_at; `leads_quarantine` — точная копия колонок `leads` (проверено тестом побайтово по `pragma table_info`).
- `PRAGMA busy_timeout = 5000` при открытии.

**API** (`store.go`) — ровно интерфейс брифа: `Open(path) (*Store, error)`, `Close`, `UpsertOrg` (конфликт по `(source, source_id)` → полное обновление, `fetched_at` новее), `UpsertLead` (конфликт по `fingerprint` → обновление данных + `run_id` последнего прогона; `id` и `created_at` при повторе не трогаются), `UpsertMatch` (конфликт по паре id), `AddError(stage, source, ref, msg)`, `SiteCheck`/`PutSiteCheck`, `SocialCheck`/`PutSocialCheck` (кэш по key, отсутствие → `(nil, false, nil)`). JSON-массивы (phones/rubrics/socials/bookings/categories) — через `encoding/json`, nil/пустой → `[]`. Время в БД — RFC3339 UTC «Z» (формат эталона); nullable-поля (`LastReviewAt *time.Time`, `BranchCount *int`) → SQL NULL.

**Именованные решения (не специфицированы брифом, см. РИСКИ):**
- `UpsertMatch`/`AddError` не получают `run_id` в сигнатуре — он берётся как `(SELECT COALESCE(MAX(id), 0) FROM runs)` (текущий/последний прогон; 0, если прогонов ещё нет). Создание строки `runs` — вне API задачи (нет в брифе).
- `created_at` лида при повторном апсерте не обновляется (время первой вставки), нулевое `CreatedAt`/`FetchedAt` → `now()`.
- `SentToTg` пишется как передано (контракт «всегда false» — на вызывающем коде, R11); `sent_at` не пишется никогда → всегда NULL.

## ФАЙЛЫ

- Создано: `parser/v2/internal/store/schema.go`
- Создано: `parser/v2/internal/store/store.go`
- Создано: `parser/v2/internal/store/store_test.go`

## ПРОВЕРКА

TDD: тест-файл написан первым; прогон — **RED** (компиляция: `undefined: Store/Org/Lead/Open/formatTime`), затем реализация — **GREEN** с первого прогона после реализации.

Тесты (7, все на `t.TempDir()`, эталонный `parser/data/scraper.db` не затрагивается):
- `TestOpenCreatesSchema` — 9 таблиц в sqlite_master; новые колонки orgs/leads; `leads_quarantine` — колонки 1:1 с leads; индекс `idx_jobs_claim`.
- `TestUpsertOrgIdempotent` — двойной апсерт одного `(source, source_id)`: COUNT=1, `fetched_at` = второй (новее), обновились rating/last_review_at/branch_count, phones — JSON-массив.
- `TestUpsertLeadIdempotent` — двойной апсерт одного fingerprint: COUNT=1, run_id=7 (последний прогон), solvency обновился, created_at первой вставки; вставка без solvency → в БД ровно 0 (NOT NULL DEFAULT 0, не NULL).
- `TestUpsertMatchIdempotent` — двойной апсерт одной пары: COUNT=1, method/confidence обновились.
- `TestSiteCheckRoundtrip` / `TestSocialCheckRoundtrip` — Put→Get совпадает по всем полям, повтор — обновление (UNIQUE), отсутствующий key → `(nil, false, nil)`.
- `TestAddError` — строка в errors с непустым created_at.

Команды:
- `go test -count=1 -v ./internal/store/` → 7/7 PASS.
- `go test -count=1 ./...` (модуль parser/v2) → все 10 пакетов ok (cli, config, dedup, normalize, score, solvency, store, threshold, main).
- `go vet ./...` → exit 0, без вывода.
- `gofmt -l .` → пусто.

## НЕ УДАЛОСЬ

— (в рамках задачи препятствий не было; `go mod tidy` не гонялся по требованию; новых зависимостей нет).

## РИСКИ

- **run_id для matches/errors** выводится как MAX(id) FROM runs в момент записи — корректно, пока матчинг/ошибки пишутся в пределах текущего прогона (пайплайн §3 так и работает). Если позже понадобится писать матч исторического прогона — потребуется параметр (сейчас API брифа его не имеет).
- **API не создаёт строки `runs`/`jobs`** — их нет в интерфейсе брифа; прогон (runs) должен создаваться вызывающим кодом (вероятно, задача пайплайна/cli). До этого `run_id` матчей/ошибок будет 0.
- **`created_at` лида не обновляется при повторе** — трактовка «обновление данных + run_id последнего прогона»; если expecting «created_at последнего прогона» — правка одной строки в `UpsertLead`.
- **`SentToTg` пишется как передано** — R11 «всегда false» обеспечивается вызывающим кодом; если нужна принудительная гарантия на уровне store — заменить `b2i(l.SentToTg)` на 0.
- ON CONFLICT-обновления требуют ненулевые ключи (source/source_id, fingerprint, пара id): NULL-ключ в SQLite уникальность не триггерит — вызывающий код обязан заполнять ключи.

## Коммиты

- `9c0710e` feat(v2): store — схема §8, UNIQUE-идемпотентность, кэши проверок

---

# Фикс-отчёт round 1 (ревью Task 7)

## СТАТУС

done

## Что изменено

Продакшн-код НЕ менялся (схема была верна — finding подтверждён только по тесту). В `parser/v2/internal/store/store_test.go` добавлен тест `TestLeadsSolvencySchemaDefault`, пинящий САМУ ДДЛ `leads.solvency NOT NULL DEFAULT 0` (§8) двумя способами:

1. `PRAGMA table_info(leads)`: для колонки `solvency` — `notnull == 1` и `dflt_value == '0'`;
2. сырой `INSERT INTO leads (fingerprint, run_id, kind, name)` БЕЗ колонки solvency → прочитанное значение ровно 0 (не NULL), т.е. реально задействован DEFAULT.

Это закрывает ложноположительный тест: прежняя проверка «вставки без значения» шла через `UpsertLead`, который всегда передаёт solvency явным параметром, и прошла бы и при `DEFAULT -1`, и без `NOT NULL`. Новый тест при такой регрессии падает по обоим пунктам.

## Покрывающий тест

- `TestLeadsSolvencySchemaDefault` (store_test.go) — PASS.

## Команда и вывод

`go test -count=1 -run TestLeadsSolvencySchemaDefault -v ./internal/store/` → `--- PASS: TestLeadsSolvencySchemaDefault (0.06s)`, `ok evanora/parser/v2/internal/store`.

`gofmt -l .` → пусто; `go vet ./...` → exit 0; `go test -count=1 ./...` → все пакеты ok (8 пакетов с тестами: cli, config, dedup, normalize, score, solvency, store — теперь 8 тестов, threshold).

## Коммиты

- `9d6b8ea` test(v2): pin leads.solvency NOT NULL DEFAULT 0 (ревью Task 7)
