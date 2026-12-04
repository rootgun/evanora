## Commits
9c0710e feat(v2): store ΓÇö ╤ü╤à╨╡╨╝╨░ ┬º8, UNIQUE-╨╕╨┤╨╡╨╝╨┐╨╛╤é╨╡╨╜╤é╨╜╨╛╤ü╤é╤î, ╨║╤ì╤ê╨╕ ╨┐╤Ç╨╛╨▓╨╡╤Ç╨╛╨║

## Stat
 parser/v2/internal/store/schema.go     | 187 ++++++++++++++++
 parser/v2/internal/store/store.go      | 390 +++++++++++++++++++++++++++++++++
 parser/v2/internal/store/store_test.go | 350 +++++++++++++++++++++++++++++
 3 files changed, 927 insertions(+)

## Diff
diff --git a/parser/v2/internal/store/schema.go b/parser/v2/internal/store/schema.go
new file mode 100644
index 0000000..0c813a6
--- /dev/null
+++ b/parser/v2/internal/store/schema.go
@@ -0,0 +1,187 @@
+// Схема БД v2 (data/v2.db) — V2-SPEC §8.
+// Базы v1 — docs/RECON §1: runs, jobs, orgs, matches, leads, errors,
+// site_checks (как там); таблицы outcomes/sent_phones не переносятся.
+// Изменения v2:
+//   - orgs: UNIQUE(source, source_id) глобально (не per-run, §4) +
+//     last_review_at TEXT NULL, branch_count INTEGER NULL;
+//   - leads: UNIQUE(fingerprint) (§4) + last_review_at/branch_count/
+//     socials_live/socials_checked; solvency REAL NOT NULL DEFAULT 0;
+//     sent_to_tg/sent_at остаются в схеме, не заполняются (R11);
+//   - matches: UNIQUE(yandex_org_id, twogis_org_id);
+//   - jobs: схема v1 — UNIQUE(run_id, kind, source, ref) + idx_jobs_claim;
+//   - site_checks: key TEXT PK (sha256(query)[:32], R1);
+//   - social_checks: НОВАЯ (R12) — key TEXT PK = sha256(url)[:32],
+//     status 'alive'|'dead'|'unchecked', checked_at TEXT;
+//   - leads_quarantine: наш слой, схема = leads (включая новые поля).
+package store
+
+// schemaSQL — вся схема одним блоком; исполняется при каждом Open,
+// все объекты IF NOT EXISTS — повторный Open идемпотентен.
+const schemaSQL = `
+CREATE TABLE IF NOT EXISTS runs (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    city TEXT,
+    status TEXT DEFAULT 'running',
+    details_prepared INTEGER DEFAULT 0,
+    started_at TEXT,
+    finished_at TEXT,
+    error TEXT
+);
+
+CREATE TABLE IF NOT EXISTS jobs (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    kind TEXT,
+    source TEXT,
+    ref TEXT,
+    payload TEXT DEFAULT '{}',
+    state TEXT DEFAULT 'pending',
+    attempts INTEGER DEFAULT 0,
+    error TEXT,
+    updated_at TEXT,
+    UNIQUE(run_id, kind, source, ref)
+);
+CREATE INDEX IF NOT EXISTS idx_jobs_claim ON jobs(run_id, state, id);
+
+CREATE TABLE IF NOT EXISTS orgs (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    source TEXT,
+    source_id TEXT,
+    name TEXT,
+    name_norm TEXT DEFAULT '',
+    address TEXT DEFAULT '',
+    address_norm TEXT DEFAULT '',
+    district TEXT DEFAULT '',
+    lat REAL DEFAULT 0,
+    lon REAL DEFAULT 0,
+    phones TEXT DEFAULT '[]',
+    rubrics TEXT DEFAULT '[]',
+    rating REAL DEFAULT 0,
+    reviews INTEGER DEFAULT 0,
+    has_site INTEGER DEFAULT 0,
+    site_url TEXT DEFAULT '',
+    card_url TEXT DEFAULT '',
+    details_fetched INTEGER DEFAULT 0,
+    fetched_at TEXT,
+    socials TEXT DEFAULT '[]',
+    bookings TEXT DEFAULT '[]',
+    last_review_at TEXT,
+    branch_count INTEGER,
+    UNIQUE(source, source_id)
+);
+
+CREATE TABLE IF NOT EXISTS matches (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    yandex_org_id INTEGER,
+    twogis_org_id INTEGER,
+    confidence REAL,
+    method TEXT,
+    status TEXT,
+    UNIQUE(yandex_org_id, twogis_org_id)
+);
+CREATE INDEX IF NOT EXISTS idx_matches_run ON matches(run_id);
+
+CREATE TABLE IF NOT EXISTS leads (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    kind TEXT,
+    name TEXT,
+    niche TEXT DEFAULT '',
+    categories TEXT DEFAULT '[]',
+    address TEXT DEFAULT '',
+    district TEXT DEFAULT '',
+    phone TEXT DEFAULT '',
+    socials TEXT DEFAULT '[]',
+    bookings TEXT DEFAULT '[]',
+    rating REAL,
+    reviews INTEGER,
+    site_yandex INTEGER,
+    site_2gis INTEGER,
+    yandex_url TEXT,
+    twogis_url TEXT,
+    confidence REAL,
+    score REAL,
+    value REAL,
+    tier TEXT,
+    why TEXT,
+    has_phone INTEGER,
+    fingerprint TEXT,
+    sent_to_tg INTEGER,
+    sent_at TEXT,
+    created_at TEXT,
+    solvency REAL NOT NULL DEFAULT 0,
+    solvency_why TEXT DEFAULT '',
+    last_review_at TEXT,
+    branch_count INTEGER,
+    socials_live INTEGER,
+    socials_checked INTEGER,
+    UNIQUE(fingerprint)
+);
+CREATE INDEX IF NOT EXISTS idx_leads_tier ON leads(run_id, tier, score);
+CREATE INDEX IF NOT EXISTS idx_leads_tg ON leads(fingerprint, sent_to_tg);
+CREATE INDEX IF NOT EXISTS idx_leads_run ON leads(run_id, kind, has_phone);
+
+-- Карантин: наш слой (RECON §1), схема = leads включая новые поля v2 (§8).
+CREATE TABLE IF NOT EXISTS leads_quarantine (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    kind TEXT,
+    name TEXT,
+    niche TEXT DEFAULT '',
+    categories TEXT DEFAULT '[]',
+    address TEXT DEFAULT '',
+    district TEXT DEFAULT '',
+    phone TEXT DEFAULT '',
+    socials TEXT DEFAULT '[]',
+    bookings TEXT DEFAULT '[]',
+    rating REAL,
+    reviews INTEGER,
+    site_yandex INTEGER,
+    site_2gis INTEGER,
+    yandex_url TEXT,
+    twogis_url TEXT,
+    confidence REAL,
+    score REAL,
+    value REAL,
+    tier TEXT,
+    why TEXT,
+    has_phone INTEGER,
+    fingerprint TEXT,
+    sent_to_tg INTEGER,
+    sent_at TEXT,
+    created_at TEXT,
+    solvency REAL NOT NULL DEFAULT 0,
+    solvency_why TEXT DEFAULT '',
+    last_review_at TEXT,
+    branch_count INTEGER,
+    socials_live INTEGER,
+    socials_checked INTEGER,
+    UNIQUE(fingerprint)
+);
+
+CREATE TABLE IF NOT EXISTS errors (
+    id INTEGER PRIMARY KEY AUTOINCREMENT,
+    run_id INTEGER,
+    stage TEXT,
+    source TEXT,
+    ref TEXT,
+    message TEXT,
+    created_at TEXT
+);
+
+CREATE TABLE IF NOT EXISTS site_checks (
+    key TEXT PRIMARY KEY,
+    query TEXT DEFAULT '',
+    status TEXT,
+    url TEXT DEFAULT '',
+    checked_at TEXT
+);
+
+CREATE TABLE IF NOT EXISTS social_checks (
+    key TEXT PRIMARY KEY,
+    status TEXT,
+    checked_at TEXT
+);
+`
diff --git a/parser/v2/internal/store/store.go b/parser/v2/internal/store/store.go
new file mode 100644
index 0000000..aa88c0d
--- /dev/null
+++ b/parser/v2/internal/store/store.go
@@ -0,0 +1,390 @@
+// Package store — слой хранения v2: схема V2-SPEC §8 и идемпотентные
+// upsert-ы. Драйвер modernc.org/sqlite (без CGO); в тестах — только
+// временные БД, эталонный parser/data/scraper.db не используется.
+// Ключи идемпотентности (§4): orgs — (source, source_id) глобально,
+// leads — fingerprint, matches — (yandex_org_id, twogis_org_id),
+// site_checks/social_checks — key. Время в БД — RFC3339 UTC («Z»).
+package store
+
+import (
+	"database/sql"
+	"encoding/json"
+	"errors"
+	"time"
+
+	_ "modernc.org/sqlite" // драйвер "sqlite", без CGO (§8)
+)
+
+// Org — строка orgs (§8); phones/rubrics/socials/bookings — JSON-массивы TEXT.
+// last_review_at/branch_count — NULL, если источник не отдаёт (§5).
+type Org struct {
+	ID             int64
+	RunID          int64
+	Source         string
+	SourceID       string
+	Name           string
+	NameNorm       string
+	Address        string
+	AddressNorm    string
+	District       string
+	Lat            float64
+	Lon            float64
+	Phones         []string // в БД — JSON-массив TEXT
+	Rubrics        []string // в БД — JSON-массив TEXT
+	Socials        []string // в БД — JSON-массив TEXT
+	Bookings       []string // в БД — JSON-массив TEXT
+	Rating         float64
+	Reviews        int
+	HasSite        bool
+	SiteURL        string
+	CardURL        string
+	DetailsFetched bool
+	FetchedAt      time.Time
+	LastReviewAt   *time.Time
+	BranchCount    *int
+}
+
+// Lead — строка leads (§5/§8). District всегда ” (R10); Score/Value = solvency
+// (R2); SentToTg всегда false (R11), sent_at в БД остаётся NULL (поля в
+// структуре нет); SocialsLive/SocialsChecked — только БД (R12), в экспорты
+// не входят.
+type Lead struct {
+	ID             int64
+	RunID          int64
+	Kind           string
+	Name           string
+	Niche          string
+	Categories     []string
+	Socials        []string
+	Bookings       []string
+	Address        string
+	District       string // всегда '' (R10)
+	Phone          string
+	Rating         float64
+	Reviews        int
+	SiteYandex     bool
+	Site2gis       bool
+	YandexURL      string
+	TwogisURL      string
+	Confidence     float64
+	Score          float64 // = solvency (R2)
+	Value          float64 // = solvency (R2)
+	Tier           string
+	Why            string
+	HasPhone       bool
+	SentToTg       bool // всегда false (R11)
+	Fingerprint    string
+	CreatedAt      time.Time
+	Solvency       float64 // NOT NULL DEFAULT 0 в схеме (§8)
+	SolvencyWhy    string
+	SocialsLive    int // только БД (R12), в экспорты не входят
+	SocialsChecked int // только БД (R12), в экспорты не входят
+	LastReviewAt   *time.Time
+	BranchCount    *int
+}
+
+// Match — запись matches (без id/run_id: id автоинкремент, run_id берётся
+// текущий — см. currentRunIDExpr).
+type Match struct {
+	YandexOrgID int64
+	TwogisOrgID int64
+	Confidence  float64
+	Method      string
+	Status      string
+}
+
+// SiteCheck — запись site_checks; key = sha256(query)[:32 hex] (R1).
+type SiteCheck struct {
+	Key       string
+	Query     string
+	Status    string // found|not_found|inconclusive
+	URL       string
+	CheckedAt time.Time
+}
+
+// SocialCheck — запись social_checks (R12); key = sha256(url)[:32 hex].
+type SocialCheck struct {
+	Key       string
+	Status    string // alive|dead|unchecked
+	CheckedAt time.Time
+}
+
+// Store — открытая БД со схемой §8.
+type Store struct {
+	db *sql.DB
+}
+
+// currentRunIDExpr — run_id для записей, у которых прогон не передаётся
+// явно (matches, errors): текущий (последний созданный) прогон; 0, если
+// прогонов ещё нет.
+const currentRunIDExpr = `(SELECT COALESCE(MAX(id), 0) FROM runs)`
+
+// Open открывает БД по пути и создаёт схему §8 (идемпотентно).
+// Для тестов путь должен указывать в t.TempDir().
+func Open(path string) (*Store, error) {
+	db, err := sql.Open("sqlite", path)
+	if err != nil {
+		return nil, err
+	}
+	// Ждать блокировку записи до 5 с (два писателя в один момент — не ошибка).
+	if _, err := db.Exec(`PRAGMA busy_timeout = 5000`); err != nil {
+		db.Close()
+		return nil, err
+	}
+	if _, err := db.Exec(schemaSQL); err != nil {
+		db.Close()
+		return nil, err
+	}
+	return &Store{db: db}, nil
+}
+
+// Close закрывает БД.
+func (s *Store) Close() error {
+	return s.db.Close()
+}
+
+// formatTime — RFC3339 UTC («Z»), формат created_at/checked_at эталона (§5).
+func formatTime(t time.Time) string {
+	return t.UTC().Format(time.RFC3339)
+}
+
+// timeOrNull — nil → SQL NULL, иначе RFC3339-строка.
+func timeOrNull(t *time.Time) any {
+	if t == nil {
+		return nil
+	}
+	return formatTime(*t)
+}
+
+// marshalStrings — JSON-массив строк; пустой/nil → '[]' (дефолт колонок).
+func marshalStrings(v []string) string {
+	if len(v) == 0 {
+		return "[]"
+	}
+	b, err := json.Marshal(v)
+	if err != nil {
+		// []string не может дать ошибку маршалинга; защищаемся дефолтом.
+		return "[]"
+	}
+	return string(b)
+}
+
+// parseTime — чтение RFC3339 из БД; пустая строка → нулевое время.
+func parseTime(s string) (time.Time, error) {
+	if s == "" {
+		return time.Time{}, nil
+	}
+	return time.Parse(time.RFC3339, s)
+}
+
+// UpsertOrg вставляет организацию; повтор по UNIQUE(source, source_id) —
+// обновление строки, fetched_at берётся из записи (у повторов он новее, §4).
+func (s *Store) UpsertOrg(o Org) error {
+	fetchedAt := o.FetchedAt
+	if fetchedAt.IsZero() {
+		fetchedAt = time.Now()
+	}
+	const q = `INSERT INTO orgs (
+		run_id, source, source_id, name, name_norm, address, address_norm,
+		district, lat, lon, phones, rubrics, socials, bookings, rating,
+		reviews, has_site, site_url, card_url, details_fetched, fetched_at,
+		last_review_at, branch_count
+	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
+	ON CONFLICT(source, source_id) DO UPDATE SET
+		run_id = excluded.run_id,
+		name = excluded.name,
+		name_norm = excluded.name_norm,
+		address = excluded.address,
+		address_norm = excluded.address_norm,
+		district = excluded.district,
+		lat = excluded.lat,
+		lon = excluded.lon,
+		phones = excluded.phones,
+		rubrics = excluded.rubrics,
+		socials = excluded.socials,
+		bookings = excluded.bookings,
+		rating = excluded.rating,
+		reviews = excluded.reviews,
+		has_site = excluded.has_site,
+		site_url = excluded.site_url,
+		card_url = excluded.card_url,
+		details_fetched = excluded.details_fetched,
+		fetched_at = excluded.fetched_at,
+		last_review_at = excluded.last_review_at,
+		branch_count = excluded.branch_count`
+	_, err := s.db.Exec(q,
+		o.RunID, o.Source, o.SourceID, o.Name, o.NameNorm, o.Address, o.AddressNorm,
+		o.District, o.Lat, o.Lon, marshalStrings(o.Phones), marshalStrings(o.Rubrics),
+		marshalStrings(o.Socials), marshalStrings(o.Bookings), o.Rating,
+		o.Reviews, b2i(o.HasSite), o.SiteURL, o.CardURL, b2i(o.DetailsFetched),
+		formatTime(fetchedAt), timeOrNull(o.LastReviewAt), intOrNull(o.BranchCount),
+	)
+	return err
+}
+
+// UpsertLead вставляет лид; повтор по UNIQUE(fingerprint) — обновление данных
+// и run_id последнего прогона (§4). id и created_at при этом не меняются
+// (created_at — время первой вставки); sent_at не пишется вовсе (R11: NULL).
+func (s *Store) UpsertLead(l Lead) error {
+	createdAt := l.CreatedAt
+	if createdAt.IsZero() {
+		createdAt = time.Now()
+	}
+	const q = `INSERT INTO leads (
+		run_id, kind, name, niche, categories, address, district, phone,
+		socials, bookings, rating, reviews, site_yandex, site_2gis,
+		yandex_url, twogis_url, confidence, score, value, tier, why,
+		has_phone, sent_to_tg, fingerprint, created_at, solvency,
+		solvency_why, last_review_at, branch_count, socials_live,
+		socials_checked
+	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
+	ON CONFLICT(fingerprint) DO UPDATE SET
+		run_id = excluded.run_id,
+		kind = excluded.kind,
+		name = excluded.name,
+		niche = excluded.niche,
+		categories = excluded.categories,
+		address = excluded.address,
+		district = excluded.district,
+		phone = excluded.phone,
+		socials = excluded.socials,
+		bookings = excluded.bookings,
+		rating = excluded.rating,
+		reviews = excluded.reviews,
+		site_yandex = excluded.site_yandex,
+		site_2gis = excluded.site_2gis,
+		yandex_url = excluded.yandex_url,
+		twogis_url = excluded.twogis_url,
+		confidence = excluded.confidence,
+		score = excluded.score,
+		value = excluded.value,
+		tier = excluded.tier,
+		why = excluded.why,
+		has_phone = excluded.has_phone,
+		sent_to_tg = excluded.sent_to_tg,
+		solvency = excluded.solvency,
+		solvency_why = excluded.solvency_why,
+		last_review_at = excluded.last_review_at,
+		branch_count = excluded.branch_count,
+		socials_live = excluded.socials_live,
+		socials_checked = excluded.socials_checked`
+	_, err := s.db.Exec(q,
+		l.RunID, l.Kind, l.Name, l.Niche, marshalStrings(l.Categories),
+		l.Address, l.District, l.Phone,
+		marshalStrings(l.Socials), marshalStrings(l.Bookings),
+		l.Rating, l.Reviews, b2i(l.SiteYandex), b2i(l.Site2gis),
+		l.YandexURL, l.TwogisURL, l.Confidence, l.Score, l.Value,
+		l.Tier, l.Why, b2i(l.HasPhone), b2i(l.SentToTg),
+		l.Fingerprint, formatTime(createdAt), l.Solvency,
+		l.SolvencyWhy, timeOrNull(l.LastReviewAt), intOrNull(l.BranchCount),
+		l.SocialsLive, l.SocialsChecked,
+	)
+	return err
+}
+
+// UpsertMatch вставляет пару матчинга; повтор по
+// UNIQUE(yandex_org_id, twogis_org_id) — обновление (§4). run_id — текущий
+// прогон (currentRunIDExpr).
+func (s *Store) UpsertMatch(m Match) error {
+	const q = `INSERT INTO matches
+		(run_id, yandex_org_id, twogis_org_id, confidence, method, status)
+	VALUES (` + currentRunIDExpr + `, ?, ?, ?, ?, ?)
+	ON CONFLICT(yandex_org_id, twogis_org_id) DO UPDATE SET
+		run_id = excluded.run_id,
+		confidence = excluded.confidence,
+		method = excluded.method,
+		status = excluded.status`
+	_, err := s.db.Exec(q, m.YandexOrgID, m.TwogisOrgID, m.Confidence, m.Method, m.Status)
+	return err
+}
+
+// AddError пишет ошибку fetch после ретраев (стадии list/detail, §3);
+// run_id — текущий прогон, created_at — сейчас.
+func (s *Store) AddError(stage, source, ref, msg string) error {
+	const q = `INSERT INTO errors (run_id, stage, source, ref, message, created_at)
+		VALUES (` + currentRunIDExpr + `, ?, ?, ?, ?, ?)`
+	_, err := s.db.Exec(q, stage, source, ref, msg, formatTime(time.Now()))
+	return err
+}
+
+// SiteCheck возвращает запись кэша site_checks по key; found=false, если нет.
+func (s *Store) SiteCheck(key string) (*SiteCheck, bool, error) {
+	const q = `SELECT query, status, url, checked_at FROM site_checks WHERE key = ?`
+	var c SiteCheck
+	c.Key = key
+	var checkedAt string
+	err := s.db.QueryRow(q, key).Scan(&c.Query, &c.Status, &c.URL, &checkedAt)
+	if errors.Is(err, sql.ErrNoRows) {
+		return nil, false, nil
+	}
+	if err != nil {
+		return nil, false, err
+	}
+	t, err := parseTime(checkedAt)
+	if err != nil {
+		return nil, false, err
+	}
+	c.CheckedAt = t
+	return &c, true, nil
+}
+
+// PutSiteCheck пишет/обновляет запись кэша site_checks (UNIQUE(key)).
+func (s *Store) PutSiteCheck(c SiteCheck) error {
+	const q = `INSERT INTO site_checks (key, query, status, url, checked_at)
+		VALUES (?, ?, ?, ?, ?)
+	ON CONFLICT(key) DO UPDATE SET
+		query = excluded.query,
+		status = excluded.status,
+		url = excluded.url,
+		checked_at = excluded.checked_at`
+	_, err := s.db.Exec(q, c.Key, c.Query, c.Status, c.URL, formatTime(c.CheckedAt))
+	return err
+}
+
+// SocialCheck возвращает запись кэша social_checks по key; found=false, если нет.
+func (s *Store) SocialCheck(key string) (*SocialCheck, bool, error) {
+	const q = `SELECT status, checked_at FROM social_checks WHERE key = ?`
+	var c SocialCheck
+	c.Key = key
+	var checkedAt string
+	err := s.db.QueryRow(q, key).Scan(&c.Status, &checkedAt)
+	if errors.Is(err, sql.ErrNoRows) {
+		return nil, false, nil
+	}
+	if err != nil {
+		return nil, false, err
+	}
+	t, err := parseTime(checkedAt)
+	if err != nil {
+		return nil, false, err
+	}
+	c.CheckedAt = t
+	return &c, true, nil
+}
+
+// PutSocialCheck пишет/обновляет запись кэша social_checks (UNIQUE(key)).
+func (s *Store) PutSocialCheck(c SocialCheck) error {
+	const q = `INSERT INTO social_checks (key, status, checked_at)
+		VALUES (?, ?, ?)
+	ON CONFLICT(key) DO UPDATE SET
+		status = excluded.status,
+		checked_at = excluded.checked_at`
+	_, err := s.db.Exec(q, c.Key, c.Status, formatTime(c.CheckedAt))
+	return err
+}
+
+// b2i — bool в 0/1 для INTEGER-колонок (has_site, sent_to_tg, …).
+func b2i(b bool) int {
+	if b {
+		return 1
+	}
+	return 0
+}
+
+// intOrNull — nil → SQL NULL (branch_count не определяется источником, §5).
+func intOrNull(v *int) any {
+	if v == nil {
+		return nil
+	}
+	return *v
+}
diff --git a/parser/v2/internal/store/store_test.go b/parser/v2/internal/store/store_test.go
new file mode 100644
index 0000000..d906a72
--- /dev/null
+++ b/parser/v2/internal/store/store_test.go
@@ -0,0 +1,350 @@
+// Тесты пакета store: схема §8 создаётся, upsert-ы идемпотентны,
+// кэши проверок читаются/пишутся. Только временные БД (t.TempDir()),
+// эталонный scraper.db тестами не затрагивается.
+package store
+
+import (
+	"database/sql"
+	"testing"
+	"time"
+)
+
+// openTemp открывает БД во временном каталоге и закрывает её по завершении теста.
+func openTemp(t *testing.T) *Store {
+	t.Helper()
+	s, err := Open(t.TempDir() + "/test.db")
+	if err != nil {
+		t.Fatalf("Open: %v", err)
+	}
+	t.Cleanup(func() { s.Close() })
+	return s
+}
+
+// tableColumns возвращает набор колонок таблицы через pragma table_info.
+func tableColumns(t *testing.T, db *sql.DB, table string) map[string]bool {
+	t.Helper()
+	rows, err := db.Query("PRAGMA table_info(" + table + ")")
+	if err != nil {
+		t.Fatalf("PRAGMA table_info(%s): %v", table, err)
+	}
+	defer rows.Close()
+	cols := map[string]bool{}
+	for rows.Next() {
+		var cid int
+		var name, typ string
+		var notNull, pk int
+		var dflt sql.NullString
+		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
+			t.Fatalf("scan table_info(%s): %v", table, err)
+		}
+		cols[name] = true
+	}
+	if err := rows.Err(); err != nil {
+		t.Fatalf("table_info(%s): %v", table, err)
+	}
+	return cols
+}
+
+func TestOpenCreatesSchema(t *testing.T) {
+	s := openTemp(t)
+
+	// Все 9 таблиц §8 должны существовать.
+	for _, table := range []string{
+		"runs", "jobs", "orgs", "matches", "leads",
+		"leads_quarantine", "errors", "site_checks", "social_checks",
+	} {
+		var name string
+		err := s.db.QueryRow(
+			`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table,
+		).Scan(&name)
+		if err != nil {
+			t.Fatalf("таблица %s не создана: %v", table, err)
+		}
+	}
+
+	// Новые колонки v2 в orgs.
+	orgsCols := tableColumns(t, s.db, "orgs")
+	for _, c := range []string{"last_review_at", "branch_count", "source", "source_id", "phones", "socials", "bookings"} {
+		if !orgsCols[c] {
+			t.Errorf("orgs: нет колонки %s", c)
+		}
+	}
+
+	// Новые колонки v2 в leads (+ поля v1).
+	leadsCols := tableColumns(t, s.db, "leads")
+	for _, c := range []string{
+		"solvency", "solvency_why", "last_review_at", "branch_count",
+		"socials_live", "socials_checked", "fingerprint", "sent_to_tg", "sent_at",
+	} {
+		if !leadsCols[c] {
+			t.Errorf("leads: нет колонки %s", c)
+		}
+	}
+
+	// leads_quarantine: схема = leads (§8).
+	qCols := tableColumns(t, s.db, "leads_quarantine")
+	for c := range leadsCols {
+		if !qCols[c] {
+			t.Errorf("leads_quarantine: нет колонки %s из leads", c)
+		}
+	}
+	for c := range qCols {
+		if !leadsCols[c] {
+			t.Errorf("leads_quarantine: лишняя колонка %s", c)
+		}
+	}
+
+	// Индекс claim-очереди jobs (RECON §1).
+	var idx string
+	if err := s.db.QueryRow(
+		`SELECT name FROM sqlite_master WHERE type='index' AND name='idx_jobs_claim'`,
+	).Scan(&idx); err != nil {
+		t.Errorf("индекс idx_jobs_claim не создан: %v", err)
+	}
+}
+
+func TestUpsertOrgIdempotent(t *testing.T) {
+	s := openTemp(t)
+
+	first := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
+	second := first.Add(time.Hour)
+	org := Org{
+		RunID: 1, Source: "yandex", SourceID: "123", Name: "Шоколад",
+		NameNorm: "шоколад", Address: "ул. Баумана, 1", AddressNorm: "ул баумана 1",
+		District: "", Lat: 55.79, Lon: 49.11,
+		Phones: []string{"78432911016"}, Rubrics: []string{"кафе"}, Socials: []string{},
+		Bookings: nil, Rating: 4.9, Reviews: 59,
+		HasSite: false, SiteURL: "", CardURL: "https://yandex.ru/maps/org/123",
+		DetailsFetched: true, FetchedAt: first,
+		LastReviewAt: nil, BranchCount: nil,
+	}
+	if err := s.UpsertOrg(org); err != nil {
+		t.Fatalf("UpsertOrg 1: %v", err)
+	}
+
+	// Повтор того же (source, source_id) с более свежим fetched_at — обновление, не дубль.
+	org.FetchedAt = second
+	org.Rating = 4.8
+	org.LastReviewAt = &second
+	branches := 2
+	org.BranchCount = &branches
+	if err := s.UpsertOrg(org); err != nil {
+		t.Fatalf("UpsertOrg 2: %v", err)
+	}
+
+	var count int
+	if err := s.db.QueryRow(`SELECT COUNT(*) FROM orgs`).Scan(&count); err != nil {
+		t.Fatalf("COUNT: %v", err)
+	}
+	if count != 1 {
+		t.Fatalf("orgs строк = %d, хочу 1", count)
+	}
+
+	var fetchedAt string
+	var rating float64
+	var lastReviewAt sql.NullString
+	var branchCount sql.NullInt64
+	var phones string
+	err := s.db.QueryRow(
+		`SELECT fetched_at, rating, last_review_at, branch_count, phones FROM orgs WHERE source='yandex' AND source_id='123'`,
+	).Scan(&fetchedAt, &rating, &lastReviewAt, &branchCount, &phones)
+	if err != nil {
+		t.Fatalf("select orgs: %v", err)
+	}
+	if fetchedAt != formatTime(second) {
+		t.Errorf("fetched_at = %q, хочу время второго апсерта %q", fetchedAt, formatTime(second))
+	}
+	if rating != 4.8 {
+		t.Errorf("rating = %v, хочу обновлённое 4.8", rating)
+	}
+	if !lastReviewAt.Valid || lastReviewAt.String != formatTime(second) {
+		t.Errorf("last_review_at = %v, хочу %q", lastReviewAt, formatTime(second))
+	}
+	if !branchCount.Valid || branchCount.Int64 != 2 {
+		t.Errorf("branch_count = %v, хочу 2", branchCount)
+	}
+	if phones != `["78432911016"]` {
+		t.Errorf("phones = %q, хочу JSON-массив", phones)
+	}
+}
+
+func TestUpsertLeadIdempotent(t *testing.T) {
+	s := openTemp(t)
+
+	created := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
+	lead := Lead{
+		RunID: 1, Kind: "single", Name: "Шоколад", Niche: "кофейни",
+		Categories: []string{"кофе"}, Socials: []string{"https://t.me/x"},
+		Bookings: []string{},
+		Address:  "ул. Баумана, 1", District: "", Phone: "78432911016",
+		Rating: 4.9, Reviews: 59,
+		SiteYandex: false, Site2gis: false,
+		YandexURL: "https://yandex.ru/maps/org/1", TwogisURL: "",
+		Confidence: 0, Score: 61.8, Value: 61.8,
+		Tier: "A", Why: "solvency 61.8/115",
+		HasPhone: true, SentToTg: false,
+		Fingerprint: "abcdef0123456789", CreatedAt: created,
+		Solvency: 61.8, SolvencyWhy: "итог",
+		SocialsLive: 1, SocialsChecked: 1,
+		LastReviewAt: nil, BranchCount: nil,
+	}
+	if err := s.UpsertLead(lead); err != nil {
+		t.Fatalf("UpsertLead 1: %v", err)
+	}
+
+	// Повтор того же fingerprint — обновление данных + run_id последнего прогона.
+	lead.RunID = 7
+	lead.Solvency = 70.5
+	lead.Tier = "A"
+	if err := s.UpsertLead(lead); err != nil {
+		t.Fatalf("UpsertLead 2: %v", err)
+	}
+
+	var count int
+	var runID int64
+	var solvency float64
+	var createdAt string
+	err := s.db.QueryRow(
+		`SELECT COUNT(*), run_id, solvency, created_at FROM leads WHERE fingerprint='abcdef0123456789'`,
+	).Scan(&count, &runID, &solvency, &createdAt)
+	if err != nil {
+		t.Fatalf("select leads: %v", err)
+	}
+	if count != 1 {
+		t.Fatalf("leads строк = %d, хочу 1", count)
+	}
+	if runID != 7 {
+		t.Errorf("run_id = %d, хочу 7 (последний прогон)", runID)
+	}
+	if solvency != 70.5 {
+		t.Errorf("solvency = %v, хочу обновлённое 70.5", solvency)
+	}
+	if createdAt != formatTime(created) {
+		t.Errorf("created_at = %q, хочу %q (время первой вставки)", createdAt, formatTime(created))
+	}
+
+	// Вставка без значения: solvency NOT NULL DEFAULT 0 → в БД ровно 0, не NULL.
+	noSolvency := lead
+	noSolvency.Fingerprint = "fedcba9876543210"
+	noSolvency.Solvency = 0
+	if err := s.UpsertLead(noSolvency); err != nil {
+		t.Fatalf("UpsertLead без solvency: %v", err)
+	}
+	var zero sql.NullFloat64
+	if err := s.db.QueryRow(
+		`SELECT solvency FROM leads WHERE fingerprint='fedcba9876543210'`,
+	).Scan(&zero); err != nil {
+		t.Fatalf("select solvency: %v", err)
+	}
+	if !zero.Valid || zero.Float64 != 0 {
+		t.Errorf("solvency = %v, хочу 0 (NOT NULL DEFAULT 0)", zero)
+	}
+}
+
+func TestUpsertMatchIdempotent(t *testing.T) {
+	s := openTemp(t)
+
+	m := Match{YandexOrgID: 10, TwogisOrgID: 20, Confidence: 0.98, Method: "phone", Status: "matched"}
+	if err := s.UpsertMatch(m); err != nil {
+		t.Fatalf("UpsertMatch 1: %v", err)
+	}
+	m.Confidence = 0.93
+	m.Method = "coords+name"
+	if err := s.UpsertMatch(m); err != nil {
+		t.Fatalf("UpsertMatch 2: %v", err)
+	}
+
+	var count int
+	var confidence float64
+	var method string
+	if err := s.db.QueryRow(
+		`SELECT COUNT(*), confidence, method FROM matches WHERE yandex_org_id=10 AND twogis_org_id=20`,
+	).Scan(&count, &confidence, &method); err != nil {
+		t.Fatalf("select matches: %v", err)
+	}
+	if count != 1 {
+		t.Fatalf("matches строк = %d, хочу 1", count)
+	}
+	if confidence != 0.93 || method != "coords+name" {
+		t.Errorf("confidence/method = %v/%q, хочу обновлённые 0.93/coords+name", confidence, method)
+	}
+}
+
+func TestSiteCheckRoundtrip(t *testing.T) {
+	s := openTemp(t)
+
+	if c, found, err := s.SiteCheck("missing"); err != nil || found || c != nil {
+		t.Fatalf("отсутствующий ключ: got (%v, %v, %v), хочу (nil, false, nil)", c, found, err)
+	}
+
+	checked := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
+	want := SiteCheck{Key: "0123456789abcdef0123456789abcdef", Query: "\"Шоколад +7 843 291-10-16\"", Status: "found", URL: "https://chocolad.ru", CheckedAt: checked}
+	if err := s.PutSiteCheck(want); err != nil {
+		t.Fatalf("PutSiteCheck: %v", err)
+	}
+
+	// Повтор с тем же key — обновление (UNIQUE(key)).
+	want.Status = "not_found"
+	if err := s.PutSiteCheck(want); err != nil {
+		t.Fatalf("PutSiteCheck повтор: %v", err)
+	}
+
+	got, found, err := s.SiteCheck(want.Key)
+	if err != nil || !found {
+		t.Fatalf("SiteCheck: got (%v, %v, %v), хочу запись без ошибки", got, found, err)
+	}
+	if got.Key != want.Key || got.Query != want.Query || got.Status != "not_found" || got.URL != want.URL {
+		t.Errorf("SiteCheck = %+v, хочу %+v", got, want)
+	}
+	if !got.CheckedAt.Equal(checked) {
+		t.Errorf("CheckedAt = %v, хочу %v", got.CheckedAt, checked)
+	}
+}
+
+func TestSocialCheckRoundtrip(t *testing.T) {
+	s := openTemp(t)
+
+	if c, found, err := s.SocialCheck("missing"); err != nil || found || c != nil {
+		t.Fatalf("отсутствующий ключ: got (%v, %v, %v), хочу (nil, false, nil)", c, found, err)
+	}
+
+	checked := time.Date(2026, 12, 1, 9, 40, 0, 0, time.UTC)
+	want := SocialCheck{Key: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Status: "dead", CheckedAt: checked}
+	if err := s.PutSocialCheck(want); err != nil {
+		t.Fatalf("PutSocialCheck: %v", err)
+	}
+	// Повтор — обновление (UNIQUE(key)).
+	want.Status = "alive"
+	if err := s.PutSocialCheck(want); err != nil {
+		t.Fatalf("PutSocialCheck повтор: %v", err)
+	}
+
+	got, found, err := s.SocialCheck(want.Key)
+	if err != nil || !found {
+		t.Fatalf("SocialCheck: got (%v, %v, %v), хочу запись без ошибки", got, found, err)
+	}
+	if got.Key != want.Key || got.Status != "alive" || !got.CheckedAt.Equal(checked) {
+		t.Errorf("SocialCheck = %+v, хочу %+v", got, want)
+	}
+}
+
+func TestAddError(t *testing.T) {
+	s := openTemp(t)
+
+	if err := s.AddError("list", "yandex", "кафе@район#3", "fetch after retries: http 502"); err != nil {
+		t.Fatalf("AddError: %v", err)
+	}
+
+	var stage, source, ref, msg, createdAt string
+	if err := s.db.QueryRow(
+		`SELECT stage, source, ref, message, created_at FROM errors LIMIT 1`,
+	).Scan(&stage, &source, &ref, &msg, &createdAt); err != nil {
+		t.Fatalf("select errors: %v", err)
+	}
+	if stage != "list" || source != "yandex" || ref != "кафе@район#3" || msg != "fetch after retries: http 502" {
+		t.Errorf("errors строка = (%q,%q,%q,%q), неожиданно", stage, source, ref, msg)
+	}
+	if createdAt == "" {
+		t.Errorf("created_at пуст")
+	}
+}

