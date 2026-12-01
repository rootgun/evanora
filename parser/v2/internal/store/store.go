// Package store — слой хранения v2: схема V2-SPEC §8 и идемпотентные
// upsert-ы. Драйвер modernc.org/sqlite (без CGO); в тестах — только
// временные БД, эталонный parser/data/scraper.db не используется.
// Ключи идемпотентности (§4): orgs — (source, source_id) глобально,
// leads — fingerprint, matches — (yandex_org_id, twogis_org_id),
// site_checks/social_checks — key. Время в БД — RFC3339 UTC («Z»).
package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	_ "modernc.org/sqlite" // драйвер "sqlite", без CGO (§8)
)

// Org — строка orgs (§8); phones/rubrics/socials/bookings — JSON-массивы TEXT.
// last_review_at/branch_count — NULL, если источник не отдаёт (§5).
type Org struct {
	ID             int64
	RunID          int64
	Source         string
	SourceID       string
	Name           string
	NameNorm       string
	Address        string
	AddressNorm    string
	District       string
	Lat            float64
	Lon            float64
	Phones         []string // в БД — JSON-массив TEXT
	Rubrics        []string // в БД — JSON-массив TEXT
	Socials        []string // в БД — JSON-массив TEXT
	Bookings       []string // в БД — JSON-массив TEXT
	Rating         float64
	Reviews        int
	HasSite        bool
	SiteURL        string
	CardURL        string
	DetailsFetched bool
	FetchedAt      time.Time
	LastReviewAt   *time.Time
	BranchCount    *int
}

// Lead — строка leads (§5/§8). District всегда ” (R10); Score/Value = solvency
// (R2); SentToTg всегда false (R11), sent_at в БД остаётся NULL (поля в
// структуре нет); SocialsLive/SocialsChecked — только БД (R12), в экспорты
// не входят.
type Lead struct {
	ID             int64
	RunID          int64
	Kind           string
	Name           string
	Niche          string
	Categories     []string
	Socials        []string
	Bookings       []string
	Address        string
	District       string // всегда '' (R10)
	Phone          string
	Rating         float64
	Reviews        int
	SiteYandex     bool
	Site2gis       bool
	YandexURL      string
	TwogisURL      string
	Confidence     float64
	Score          float64 // = solvency (R2)
	Value          float64 // = solvency (R2)
	Tier           string
	Why            string
	HasPhone       bool
	SentToTg       bool // всегда false (R11)
	Fingerprint    string
	CreatedAt      time.Time
	Solvency       float64 // NOT NULL DEFAULT 0 в схеме (§8)
	SolvencyWhy    string
	SocialsLive    int // только БД (R12), в экспорты не входят
	SocialsChecked int // только БД (R12), в экспорты не входят
	LastReviewAt   *time.Time
	BranchCount    *int
}

// Match — запись matches (без id/run_id: id автоинкремент, run_id берётся
// текущий — см. currentRunIDExpr).
type Match struct {
	YandexOrgID int64
	TwogisOrgID int64
	Confidence  float64
	Method      string
	Status      string
}

// SiteCheck — запись site_checks; key = sha256(query)[:32 hex] (R1).
type SiteCheck struct {
	Key       string
	Query     string
	Status    string // found|not_found|inconclusive
	URL       string
	CheckedAt time.Time
}

// SocialCheck — запись social_checks (R12); key = sha256(url)[:32 hex].
type SocialCheck struct {
	Key       string
	Status    string // alive|dead|unchecked
	CheckedAt time.Time
}

// Store — открытая БД со схемой §8.
type Store struct {
	db *sql.DB
}

// currentRunIDExpr — run_id для записей, у которых прогон не передаётся
// явно (matches, errors): текущий (последний созданный) прогон; 0, если
// прогонов ещё нет.
const currentRunIDExpr = `(SELECT COALESCE(MAX(id), 0) FROM runs)`

// Open открывает БД по пути и создаёт схему §8 (идемпотентно).
// busy_timeout задаётся в DSN (см. dsn): разовый `PRAGMA busy_timeout`
// действует только на то соединение пула, через которое он выполнен, —
// остальные соединения остались бы без таймаута (пайплайн Ф3–Ф6 пишет
// параллельно). Для тестов путь должен указывать в t.TempDir().
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// dsn строит DSN драйвера modernc.org/sqlite: путь БД плюс
// `_pragma=busy_timeout(5000)` — параметр применяется к каждому соединению
// пула (ждать блокировку записи до 5 с; два писателя в один момент — не
// ошибка).
func dsn(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "_pragma=busy_timeout(5000)"
}

// Close закрывает БД.
func (s *Store) Close() error {
	return s.db.Close()
}

// formatTime — RFC3339 UTC («Z»), формат created_at/checked_at эталона (§5).
func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// timeOrNull — nil → SQL NULL, иначе RFC3339-строка.
func timeOrNull(t *time.Time) any {
	if t == nil {
		return nil
	}
	return formatTime(*t)
}

// marshalStrings — JSON-массив строк; пустой/nil → '[]' (дефолт колонок).
func marshalStrings(v []string) string {
	if len(v) == 0 {
		return "[]"
	}
	b, err := json.Marshal(v)
	if err != nil {
		// []string не может дать ошибку маршалинга; защищаемся дефолтом.
		return "[]"
	}
	return string(b)
}

// parseTime — чтение RFC3339 из БД; пустая строка → нулевое время.
func parseTime(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, s)
}

// UpsertOrg вставляет организацию; повтор по UNIQUE(source, source_id) —
// обновление строки, fetched_at берётся из записи (у повторов он новее, §4).
// district пишется всегда ” (R10: район не хранится в orgs), поле District
// структуры при записи игнорируется (остаётся в структуре для чтения).
func (s *Store) UpsertOrg(o Org) error {
	fetchedAt := o.FetchedAt
	if fetchedAt.IsZero() {
		fetchedAt = time.Now()
	}
	const q = `INSERT INTO orgs (
		run_id, source, source_id, name, name_norm, address, address_norm,
		district, lat, lon, phones, rubrics, socials, bookings, rating,
		reviews, has_site, site_url, card_url, details_fetched, fetched_at,
		last_review_at, branch_count
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(source, source_id) DO UPDATE SET
		run_id = excluded.run_id,
		name = excluded.name,
		name_norm = excluded.name_norm,
		address = excluded.address,
		address_norm = excluded.address_norm,
		district = excluded.district,
		lat = excluded.lat,
		lon = excluded.lon,
		phones = excluded.phones,
		rubrics = excluded.rubrics,
		socials = excluded.socials,
		bookings = excluded.bookings,
		rating = excluded.rating,
		reviews = excluded.reviews,
		has_site = excluded.has_site,
		site_url = excluded.site_url,
		card_url = excluded.card_url,
		details_fetched = excluded.details_fetched,
		fetched_at = excluded.fetched_at,
		last_review_at = excluded.last_review_at,
		branch_count = excluded.branch_count`
	_, err := s.db.Exec(q,
		o.RunID, o.Source, o.SourceID, o.Name, o.NameNorm, o.Address, o.AddressNorm,
		"" /* R10: district всегда '' */, o.Lat, o.Lon, marshalStrings(o.Phones), marshalStrings(o.Rubrics),
		marshalStrings(o.Socials), marshalStrings(o.Bookings), o.Rating,
		o.Reviews, b2i(o.HasSite), o.SiteURL, o.CardURL, b2i(o.DetailsFetched),
		formatTime(fetchedAt), timeOrNull(o.LastReviewAt), intOrNull(o.BranchCount),
	)
	return err
}

// UpsertLead вставляет лид; повтор по UNIQUE(fingerprint) — обновление данных
// и run_id последнего прогона (§4). id и created_at при этом не меняются
// (created_at — время первой вставки); sent_at не пишется вовсе (R11: NULL).
// При записи пишутся литералы: district всегда ” (R10), sent_to_tg всегда 0
// (R11) — поля District/SentToTg структуры игнорируются (остаются в
// структуре для чтения).
func (s *Store) UpsertLead(l Lead) error {
	createdAt := l.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	const q = `INSERT INTO leads (
		run_id, kind, name, niche, categories, address, district, phone,
		socials, bookings, rating, reviews, site_yandex, site_2gis,
		yandex_url, twogis_url, confidence, score, value, tier, why,
		has_phone, sent_to_tg, fingerprint, created_at, solvency,
		solvency_why, last_review_at, branch_count, socials_live,
		socials_checked
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(fingerprint) DO UPDATE SET
		run_id = excluded.run_id,
		kind = excluded.kind,
		name = excluded.name,
		niche = excluded.niche,
		categories = excluded.categories,
		address = excluded.address,
		district = excluded.district,
		phone = excluded.phone,
		socials = excluded.socials,
		bookings = excluded.bookings,
		rating = excluded.rating,
		reviews = excluded.reviews,
		site_yandex = excluded.site_yandex,
		site_2gis = excluded.site_2gis,
		yandex_url = excluded.yandex_url,
		twogis_url = excluded.twogis_url,
		confidence = excluded.confidence,
		score = excluded.score,
		value = excluded.value,
		tier = excluded.tier,
		why = excluded.why,
		has_phone = excluded.has_phone,
		sent_to_tg = excluded.sent_to_tg,
		solvency = excluded.solvency,
		solvency_why = excluded.solvency_why,
		last_review_at = excluded.last_review_at,
		branch_count = excluded.branch_count,
		socials_live = excluded.socials_live,
		socials_checked = excluded.socials_checked`
	_, err := s.db.Exec(q,
		l.RunID, l.Kind, l.Name, l.Niche, marshalStrings(l.Categories),
		l.Address, "" /* R10: district всегда '' */, l.Phone,
		marshalStrings(l.Socials), marshalStrings(l.Bookings),
		l.Rating, l.Reviews, b2i(l.SiteYandex), b2i(l.Site2gis),
		l.YandexURL, l.TwogisURL, l.Confidence, l.Score, l.Value,
		l.Tier, l.Why, b2i(l.HasPhone), 0, /* R11: sent_to_tg всегда 0 */
		l.Fingerprint, formatTime(createdAt), l.Solvency,
		l.SolvencyWhy, timeOrNull(l.LastReviewAt), intOrNull(l.BranchCount),
		l.SocialsLive, l.SocialsChecked,
	)
	return err
}

// UpsertMatch вставляет пару матчинга; повтор по
// UNIQUE(yandex_org_id, twogis_org_id) — обновление (§4). run_id — текущий
// прогон (currentRunIDExpr).
func (s *Store) UpsertMatch(m Match) error {
	const q = `INSERT INTO matches
		(run_id, yandex_org_id, twogis_org_id, confidence, method, status)
	VALUES (` + currentRunIDExpr + `, ?, ?, ?, ?, ?)
	ON CONFLICT(yandex_org_id, twogis_org_id) DO UPDATE SET
		run_id = excluded.run_id,
		confidence = excluded.confidence,
		method = excluded.method,
		status = excluded.status`
	_, err := s.db.Exec(q, m.YandexOrgID, m.TwogisOrgID, m.Confidence, m.Method, m.Status)
	return err
}

// AddError пишет ошибку fetch после ретраев (стадии list/detail, §3);
// run_id — текущий прогон, created_at — сейчас.
func (s *Store) AddError(stage, source, ref, msg string) error {
	const q = `INSERT INTO errors (run_id, stage, source, ref, message, created_at)
		VALUES (` + currentRunIDExpr + `, ?, ?, ?, ?, ?)`
	_, err := s.db.Exec(q, stage, source, ref, msg, formatTime(time.Now()))
	return err
}

// SiteCheck возвращает запись кэша site_checks по key; found=false, если нет.
func (s *Store) SiteCheck(key string) (*SiteCheck, bool, error) {
	const q = `SELECT query, status, url, checked_at FROM site_checks WHERE key = ?`
	var c SiteCheck
	c.Key = key
	var checkedAt string
	err := s.db.QueryRow(q, key).Scan(&c.Query, &c.Status, &c.URL, &checkedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	t, err := parseTime(checkedAt)
	if err != nil {
		return nil, false, err
	}
	c.CheckedAt = t
	return &c, true, nil
}

// PutSiteCheck пишет/обновляет запись кэша site_checks (UNIQUE(key)).
func (s *Store) PutSiteCheck(c SiteCheck) error {
	const q = `INSERT INTO site_checks (key, query, status, url, checked_at)
		VALUES (?, ?, ?, ?, ?)
	ON CONFLICT(key) DO UPDATE SET
		query = excluded.query,
		status = excluded.status,
		url = excluded.url,
		checked_at = excluded.checked_at`
	_, err := s.db.Exec(q, c.Key, c.Query, c.Status, c.URL, formatTime(c.CheckedAt))
	return err
}

// SocialCheck возвращает запись кэша social_checks по key; found=false, если нет.
func (s *Store) SocialCheck(key string) (*SocialCheck, bool, error) {
	const q = `SELECT status, checked_at FROM social_checks WHERE key = ?`
	var c SocialCheck
	c.Key = key
	var checkedAt string
	err := s.db.QueryRow(q, key).Scan(&c.Status, &checkedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	t, err := parseTime(checkedAt)
	if err != nil {
		return nil, false, err
	}
	c.CheckedAt = t
	return &c, true, nil
}

// PutSocialCheck пишет/обновляет запись кэша social_checks (UNIQUE(key)).
func (s *Store) PutSocialCheck(c SocialCheck) error {
	const q = `INSERT INTO social_checks (key, status, checked_at)
		VALUES (?, ?, ?)
	ON CONFLICT(key) DO UPDATE SET
		status = excluded.status,
		checked_at = excluded.checked_at`
	_, err := s.db.Exec(q, c.Key, c.Status, formatTime(c.CheckedAt))
	return err
}

// b2i — bool в 0/1 для INTEGER-колонок (has_site, sent_to_tg, …).
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// intOrNull — nil → SQL NULL (branch_count не определяется источником, §5).
func intOrNull(v *int) any {
	if v == nil {
		return nil
	}
	return *v
}
