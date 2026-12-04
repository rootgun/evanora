# Ф7 — приёмка парсера v2 (живые прогоны) — план

> Для исполнителя: SDD-батчами по 2 задачи; TDD там, где есть код; гейты и коммиты — на диспетчере.

**Goal:** закрыть §13 приёмки v2: живые прогоны на VPS, паритет fingerprint 11528/11528 и 49/11528, поимённая живая сверка PARITY §9, отчёт в DECISIONS без изменений сети без подтверждённого факта.

**Architecture:** код Ф2–Ф6 не переписывается. Добавляются: (1) регрессионный тест паритета по эталонной БД (локально, без сети); (2) acceptance-профиль конфига и release-раскладка на VPS; (3) живые прогоны с evidence в леджере; (4) точечные фиксы только по подтверждённым живым фактам, каждый — с тестом и записью в PARITY.

**Tech Stack:** Go 1.27.4 (локально), кросс-сборка linux/amd64 `CGO_ENABLED=0`, modernc.org/sqlite, SSH/SCP на `root@48.103.144.96`.

**Spec:** `docs/V2-SPEC.md` §13 (приёмка), §12 (тесты), §11/§11a, §3, §7; `docs/PARITY.md` §9; `docs/DECISIONS.md` (Ф6 закрыт), леджеры Ф3–Ф6.

## Global Constraints

- BASE = `1cdce59` (== origin/main). Ветка — локальный `main`, worktree не создаётся. Push — только по явному решению человека.
- Стек не менять; новые зависимости запрещены; `parser/data/*` — read-only эталоны (открывать только `mode=ro`).
- Golden §12c остаются зелёными; `go test -count=1 ./...` — 18 пакетов ok.
- Сеть v2 (fetch/verify/sources) не менять без подтверждённого живого факта; любое изменение формата парсинга = ruling + запись в PARITY.
- Секреты — только `.env`/память процесса. Пароль VPS из чата не попадает ни в план, ни в леджер, ни в PARITY, ни в коммит, ни в лог. Askpass-файл создаётся в `%TEMP%` и удаляется в той же команде.
- Ни одного запроса к `api.telegram.org`: проверка по коду (`git grep`), по бинарнику (`strings`) и по логу прогона.
- Эконом-режим: builder `glm-5.3-flash#high`, critic `hy4-flash#high`; модели не переопределять; один имплементатор на батч, фикс-раунды — резюмом той же сессии; TDD/гейты — диспетчер.
- Чужие изменения (`.opencode/*`, `archive/`, `.superpowers/`) не трогать.

## Preflight (identity, заполняется до батча 1)

| Поле | Значение |
|---|---|
| BASE | `1cdce59` |
| Локальный Go | `go1.27.4 windows/amd64` |
| Эталон | `parser/data/scraper.db`, 154 226 688 B, 11528 лидов, 24 прогона; fingerprint в схеме есть |
| Эталонный экспорт | `parser/data/export/` — 13 файлов run 24 |
| VPS | `root@48.103.144.96`, x86_64, Go НЕТ, `/opt` пуст, 35G free |
| Доступ | `~/.ssh/id_ed25519` + парольная фраза (передана человеком), через временный `SSH_ASKPASS` |
| Раскладка release | `/opt/scraper-v2/{scraper2,score.yaml,parser/v2/config.yaml}`, данные — `parser/data/{v2.db,export-v2}` |
| Прогон | районы Вахитовский + Приволжский, ниша «Красота и уход», `-max-pages 3`, verify on (бюджет 100) |
| Окно | по готовности плана; v1 на VPS не живёт (Ф0), параллельности нет |
| Леджер | `.superpowers/sdd/parser-v2-acceptance/progress.md` |

---

### Task 1: Паритет fingerprint по эталонной БД (§12a/§12b)

**Files:**
- Create: `parser/v2/internal/normalize/refdb_test.go`
- Test: он же

**Interfaces:**
- Consumes: `normalize.FingerprintV1(name, address, firstPhoneRaw string) string`, `normalize.Fingerprint(name, address string, phones []string) string`, `normalize.Phones(raw string) []string`
- Produces: гейт-тест `TestReferenceDBFingerprintParity`, запускаемый только при `PARSER_REF_DB`

- [ ] **Step 1: Написать тест** — `TestReferenceDBFingerprintParity`:
  - `db := os.Getenv("PARSER_REF_DB")`; пусто → `t.Skip("PARSER_REF_DB не задан")`;
  - открыть read-only: `sql.Open("sqlite", "file:"+db+"?mode=ro")` (modernc-драйвер уже в go.mod);
  - `SELECT name, address, phone, fingerprint FROM leads` (все 11528);
  - v1: `first := strings.Split(phone, ",")[0]`, сравнить `FingerprintV1(name, address, first)` с эталонным `fingerprint` → счётчик `mismatches`, ожидание `0`, проверенных `11528`;
  - v2: `fp2 := Fingerprint(name, address, strings.Split(phone, ","))`, посчитать `diverged` (fp2 != эталон) — ожидание ровно `49`;
  - инвариант §12b: для лидов с ≥2 телефонами — перестановка списка (reverse) не меняет `Fingerprint`; число таких лидов вывести в `t.Logf` (ожидаемо 59, не ассерт).
- [ ] **Step 2: Прогнать и убедиться, что тест скипается без env, а с env — падает/проходит осмысленно**

Run: `$env:PARSER_REF_DB='C:\project-evanora\parser\data\scraper.db'; go test ./internal/normalize -run TestReferenceDBFingerprintParity -count=1 -v`
Expected: PASS с логом `проверено 11528, расхождений v1 0, расхождений v2 49`.

- [ ] **Step 3: Если числа не совпали — не подгонять тест.** Зафиксировать фактическое число, причину (правило нормализации, формат `phone` в эталоне) и ruling диспетчера; расхождение с §12 — блокер, а не «новый ожидаемый».
- [ ] **Step 4: Гейты и коммит**

Run: `go test -count=1 ./...` → 18 ok / 0 FAIL; `go vet ./...`; `gofmt -l .` пусто.
Commit: `test: §12a/§12b паритет fingerprint по эталонной БД`.

---

### Task 2: Acceptance-профиль конфига и release-раскладка

**Files:**
- Create: `parser/v2/config.acceptance.yaml` (копия `config.yaml` с тремя отличиями: `districts` = Вахитовский, Приволжский; `filters.max_pages: 3`; шапка-комментарий «release-профиль Ф7, пути как у config.yaml»)
- Create: `parser/v2/internal/config/acceptance_test.go`
- Modify: `.gitignore` (+`parser/data/v2.db`, `+parser/data/export-v2/`)

**Interfaces:**
- Consumes: `config.Load(path string) (*Config, error)` (существующая)
- Produces: файл профиля, который грузится без правок и в репозитории, и в `/opt/scraper-v2/parser/v2/`

- [ ] **Step 1: Тест** — `TestAcceptanceConfigLoads`: `Load("../../config.acceptance.yaml")`; ассерты: `len(Districts)==2` и значения `Вахитовский`,`Приволжский`; `Filters.MaxPages==3`; `Sources.Yandex && Sources.Twogis`; `Filters.MinReviews==50 && Filters.MinRating==4.0`; `Verify.Enabled && Verify.MaxPerRun==100`; `ScorePath` резолвится в существующий файл (репозиторный `score.yaml`).
- [ ] **Step 2: Прогнать — FAIL (файла нет)**
- [ ] **Step 3: Создать `config.acceptance.yaml`** — полная копия `config.yaml`, отличия только в `districts` и `filters.max_pages`; относительные пути (`score_path: ../../score.yaml`, `storage.db: ../data/v2.db`, `storage.export_dir: ../data/export-v2`) НЕ менять — они работают в раскладке `/opt/scraper-v2/parser/v2/`.
- [ ] **Step 4: Прогнать — PASS**
- [ ] **Step 5: Гейты и коммит**

Run: `go test -count=1 ./...`; `go vet ./...`; `gofmt -l .`.
Commit: `feat: acceptance-профиль конфига Ф7 + ignore рантайм-данных v2`.

---

### Task 3: Живой прогон на VPS + evidence (диспетчер, без сабагента)

**Files:**
- Create (локально, не в git): `.superpowers/sdd/parser-v2-acceptance/run-01/` — `scraper2`, `config.yaml`, `v2.db`, `export-v2/`, `run.log`, `run.err`, `meta.txt`
- Modify: `.superpowers/sdd/parser-v2-acceptance/progress.md`

**Interfaces:**
- Consumes: Task 2 профиль; бинарник `parser/v2`
- Produces: run_id, 13 файлов экспорта, лог с exit-кодом — вход для Task 4

- [ ] **Step 1: Кросс-сборка** (диспетчер, PowerShell):
  `cd parser/v2; $env:GOOS='linux'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'; go build -trimpath -o ..\..\.superpowers\sdd\parser-v2-acceptance\run-01\scraper2 .`
  Expected: файл ELF, `go version -m` без CGO.
- [ ] **Step 2: Проверка «нет Telegram» в бинарнике и коде**:
  `git grep -n "api.telegram.org"` → 0; `strings scraper2 | Select-String -Pattern "telegram|t.me/bot"` → только домены socials из конфига, не API.
- [ ] **Step 3: Залить release** (scp): `scraper2`, `score.yaml` → `/opt/scraper-v2/`; `config.acceptance.yaml` → `/opt/scraper-v2/parser/v2/config.yaml`.
- [ ] **Step 4: Smoke**: `cd /opt/scraper-v2 && ./scraper2 status -config parser/v2/config.yaml` — записать фактический вывод (JSON или «нет прогонов»), это же проверка загрузки конфига.
- [ ] **Step 5: Прогон**: `cd /opt/scraper-v2 && ./scraper2 run -config parser/v2/config.yaml > run.log 2> run.err; echo EXIT=$?` (фоном с PID-файлом; опрос завершения отдельной ssh-командой, без sleep-циклов в диспетчере дольше 30 мин).
- [ ] **Step 6: Снять evidence**: `tar czf evidence.tgz parser/data/v2.db parser/data/export-v2 run.log run.err` → scp в `run-01/`; записать в `meta.txt`: дата, run_id, длительность, exit-код, число list/detail джобов, failed_jobs, счётчики site_checks/social_checks.
- [ ] **Step 7: Критерии §13 по всем 13 выходам** (локальный python/sqlite по `v2.db` + файлам): min(reviews)≥50, min(rating)≥4.0, 0 исключений; solvency в 0..115; `last_review_at`/`branch_count` — заполнены или NULL, у каждого NULL — причина из лога/факта страницы.
- [ ] **Step 8: Коммит** — только `progress.md` + evidence-манифест (без секретов, без `.db`/`.tgz` в git):
  Commit: `docs(sdd): Ф7 живой прогон 1 — evidence и счётчики`.

---

### Task 4: Поимённая живая сверка PARITY §9 и передач Ф3–Ф6 (диспетчер + critic на дифф)

**Files:**
- Modify: `docs/PARITY.md` (статусы пунктов: «закрыто живой сверкой 2026-12-04» / «расхождение подтверждено» / «не закрыто, причина»)
- Modify: `.superpowers/sdd/parser-v2-acceptance/progress.md`

**Interfaces:**
- Consumes: `run-01/v2.db`, `run-01/run.err`, `run-01/export-v2`
- Produces: закрытые/подтверждённые пункты PARITY — вход для Task 5 и §13-отчёта

- [ ] **Step 1: Проверить поимённо** (SQL/лог, каждый пункт — факт, не суждение):
  `orgs.site_url` = ClassifyURLs (KindOwn только); both: reviews/rating = max(y,t), остальные поля от Яндекса; merge-правило detail (ненулевое перезаписывает); niche «Прочее» (0 или перечень причин); мессенджеры {wa.me, whatsapp.com, t.me, telegram.me, max.ru} в reachability; сигнал `list <url>: 0 организаций` в `run.err`; базовый Yandex-джоб с `query=рубрика`; skipped-формула статуса на реальном кэше; FinishRun до WriteAll, `summary.status=finished`, `finished_at` не null.
- [ ] **Step 2: Передачи Ф3–Ф6 по живым ответам**: 2ГИС «N оценок» (регэксп «оценк» не матчит «оценок») — заполняется ли `reviews`; DDG inconclusive-маркеры и редирект-href; robots на VPS; TTL кэша; 4xx/502-ретраи; absolute/relative firm-href 2ГИС.
- [ ] **Step 3: Записать в PARITY** — по каждому пункту §9: статус + одна строка факта (число/строка лога). Незакрытое — «не закрыто» с причиной, не выдумывать.
- [ ] **Step 4: Ревью диффа PARITY** (critic, узкий бриф: только факты против лога/SQL; список претензий). Правки — резюмом.
- [ ] **Step 5: Коммит**: `docs: PARITY — живая сверка Ф7 (прогон 1)`.

---

### Task 5: Фиксы по подтверждённым живым фактам

**Files:**
- Modify: только те файлы, чей формат подтверждённо расходится (кандидаты: `internal/sources/yandex/*`, `internal/sources/twogis/*`, `internal/verify/sitecheck.go`, `internal/fetch/*`)
- Test: рядом с изменённым пакетом (фикстура = фрагмент живого ответа, сохранённый в `testdata/`)

**Interfaces:**
- Consumes: доказанные расхождения Task 4; неизменные `normalize.FingerprintV1`/`Fingerprint`
- Produces: минимальный дифф + тест на каждый фикс + запись ruling/PARITY

- [ ] **Step 1: Для каждого подтверждённого расхождения — failing-тест на живом фрагменте** (сырой HTML/ответ DDG/robots из `run-01`, без персональных данных; фикстура ≤ 20 КБ).
- [ ] **Step 2: Минимальный фикс**; если фикс меняет формат парсинга — ruling диспетчера + строка в PARITY (до коммита).
- [ ] **Step 3: Гейты**: `go test -count=1 ./...` (golden §12c зелёные), `go vet`, `gofmt -l` пусто; `-race` локально на затронутых пакетах (если доступен cgo — иначе зафиксировать «не проверено»).
- [ ] **Step 4: Перепрогон затронутого участка на VPS** (тот же профиль, `-max-pages 2`), evidence в `run-02/`; сравнить с `run-01` по пунктам фиксов.
- [ ] **Step 5: Коммиты по одному на фикс**: `fix(<pkg>): <живой факт> (Ф7)`.

---

### Task 6: Финальное ревью, §13-отчёт, прод-вопросы

**Files:**
- Modify: `docs/DECISIONS.md` (запись «Ф7 закрыт» / «Ф7 не закрыт: блокеры»)
- Modify: `.superpowers/sdd/parser-v2-acceptance/progress.md`

**Interfaces:**
- Consumes: все предыдущие задачи
- Produces: вердикт приёмки, список прод-решений человеку

- [ ] **Step 1: Финальное ревью ветки** — critic на `git diff 1cdce59..HEAD` (только критичное: контракт §13, тесты, отсутствие сети в cli/export, секреты в диффе, golden).
- [ ] **Step 2: Квитанция «нет Telegram»**: `git grep` + `strings` + `grep -i telegram run-01/run.log run-01/run.err` → 0 совпадений API.
- [ ] **Step 3: Отчёт §13 в DECISIONS**: счётчики прогона, паритет 11528/0/49, solvency-диапазон, статусы PARITY, «Rulings I made», передачи в прод.
- [ ] **Step 4: Прод-варианты человеку** (не решать): судьба `postproc`; пути `v2.db`/экспорта; cron на VPS и обработка exit 1 при failed-джобах; окно следующего прогона.
- [ ] **Step 5: Коммит** `docs: Ф7 — отчёт приёмки`; вопрос о push — человеку.

---

## Review Focus

1. Эталонная БД открыта read-only — тест не должен оставлять `-wal`/`-shm` и не менять эталон.
2. Живой ответ может быть анти-ботом/пустым: «0 организаций», `ErrBlocked` и пустая выдача не должны молча пройти приёмку.
3. `last_review_at` с живой карточки может прийти в неожиданном формате — NULL допустим только с записанной причиной, не «на глаз».
4. Критерии §13 проверяются по всем 13 выходам, а не только по БД.
5. Секреты: пароль VPS, токены и askpass не попадают в план, леджер, PARITY, дифф и коммиты.
