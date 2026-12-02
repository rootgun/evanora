// Read-слой для экспорта (Ф5): выборки по прогону — leads, errors,
// ambiguous-матчи и счётчики orgs (V2-SPEC §5/§7/§8). Один SELECT на
// метод; время в БД — RFC3339 UTC (§5), читается через parseTime.
// Методы только читают: записи не меняют.
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ErrorRow — строка errors для errors.csv (§7): поля + created_at.
type ErrorRow struct {
	Stage     string
	Source    string
	Ref       string
	Message   string
	CreatedAt time.Time
}

// AmbiguousRow — строка ambiguous.csv (§7): стороны матча + confidence/
// method. Телефоны — JSON-массив orgs.phones, join ", ".
type AmbiguousRow struct {
	YandexName  string
	YandexPhone string
	YandexURL   string
	TwogisName  string
	TwogisPhone string
	TwogisURL   string
	Confidence  float64
	Method      string
}

// OrgCounts — счётчики orgs прогона для summary.json (§7).
type OrgCounts struct {
	Total   int
	Yandex  int
	Twogis  int
	Details int
}

// leadColumns — колонки SELECT для LeadsByRun: тот же набор, что пишет
// UpsertLead (порядок — как в его INSERT), плюс id.
const leadColumns = `id, run_id, kind, name, niche, categories, address,
	district, phone, socials, bookings, rating, reviews, site_yandex,
	site_2gis, yandex_url, twogis_url, confidence, score, value, tier, why,
	has_phone, sent_to_tg, fingerprint, created_at, solvency, solvency_why,
	last_review_at, branch_count, socials_live, socials_checked`

// unmarshalStrings — чтение JSON-массива строк (categories/socials/
// bookings); пустое или не-массив значение → nil.
func unmarshalStrings(raw string) []string {
	if raw == "" {
		return nil
	}
	var v []string
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil
	}
	if len(v) == 0 {
		return nil
	}
	return v
}

// orgPhones — JSON-массив phones орга → «p1, p2»; пусто/ошибка → "".
func orgPhones(raw string) string {
	return strings.Join(unmarshalStrings(raw), ", ")
}

// leadScan сканирует строку leads в колонках leadColumns (см. LeadsByRun).
func leadScan(scan func(dest ...any) error) (Lead, error) {
	var l Lead
	var categories, socials, bookings, createdAt string
	var siteYandex, site2gis, hasPhone, sentToTg int
	var lastReviewAt sql.NullString
	var branchCount, socialsLive, socialsChecked sql.NullInt64
	err := scan(&l.ID, &l.RunID, &l.Kind, &l.Name, &l.Niche, &categories,
		&l.Address, &l.District, &l.Phone, &socials, &bookings,
		&l.Rating, &l.Reviews, &siteYandex, &site2gis,
		&l.YandexURL, &l.TwogisURL, &l.Confidence, &l.Score, &l.Value,
		&l.Tier, &l.Why, &hasPhone, &sentToTg, &l.Fingerprint, &createdAt,
		&l.Solvency, &l.SolvencyWhy, &lastReviewAt, &branchCount,
		&socialsLive, &socialsChecked)
	if err != nil {
		return l, err
	}
	l.Categories = unmarshalStrings(categories)
	l.Socials = unmarshalStrings(socials)
	l.Bookings = unmarshalStrings(bookings)
	l.SiteYandex = siteYandex != 0
	l.Site2gis = site2gis != 0
	l.HasPhone = hasPhone != 0
	l.SentToTg = sentToTg != 0
	if l.CreatedAt, err = parseTime(createdAt); err != nil {
		return l, fmt.Errorf("leads.created_at: %w", err)
	}
	if lastReviewAt.Valid {
		t, err := parseTime(lastReviewAt.String)
		if err != nil {
			return l, fmt.Errorf("leads.last_review_at: %w", err)
		}
		l.LastReviewAt = &t
	}
	if branchCount.Valid {
		v := int(branchCount.Int64)
		l.BranchCount = &v
	}
	l.SocialsLive = int(socialsLive.Int64)
	l.SocialsChecked = int(socialsChecked.Int64)
	return l, nil
}

// LeadsByRun — все лиды прогона, порядок id ASC (§5): базовый порядок
// экспортных файлов (кроме tier_* — их сортирует WriteAll).
func (s *Store) LeadsByRun(runID int64) ([]Lead, error) {
	rows, err := s.db.Query(
		`SELECT `+leadColumns+` FROM leads WHERE run_id = ? ORDER BY id ASC`, runID,
	)
	if err != nil {
		return nil, fmt.Errorf("select leads run %d: %w", runID, err)
	}
	defer rows.Close()
	var out []Lead
	for rows.Next() {
		l, err := leadScan(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("scan leads run %d: %w", runID, err)
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("leads run %d: %w", runID, err)
	}
	return out, nil
}

// ErrorsByRun — ошибки fetch прогона, порядок id ASC (§7 errors.csv).
func (s *Store) ErrorsByRun(runID int64) ([]ErrorRow, error) {
	const q = `SELECT stage, source, ref, message, created_at
		FROM errors WHERE run_id = ? ORDER BY id ASC`
	rows, err := s.db.Query(q, runID)
	if err != nil {
		return nil, fmt.Errorf("select errors run %d: %w", runID, err)
	}
	defer rows.Close()
	var out []ErrorRow
	for rows.Next() {
		var r ErrorRow
		var createdAt string
		if err := rows.Scan(&r.Stage, &r.Source, &r.Ref, &r.Message, &createdAt); err != nil {
			return nil, fmt.Errorf("scan errors run %d: %w", runID, err)
		}
		if r.CreatedAt, err = parseTime(createdAt); err != nil {
			return nil, fmt.Errorf("errors.created_at run %d: %w", runID, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("errors run %d: %w", runID, err)
	}
	return out, nil
}

// AmbiguousByRun — ambiguous-матчи прогона для ambiguous.csv (§7):
// JOIN orgs обеих сторон (yandex_org_id/twogis_org_id), порядок m.id ASC.
// URL стороны — card_url орга соответствующего источника; телефоны —
// JSON-массив orgs.phones, join ", ".
func (s *Store) AmbiguousByRun(runID int64) ([]AmbiguousRow, error) {
	const q = `SELECT y.name, y.phones, y.card_url, t.name, t.phones, t.card_url,
		m.confidence, m.method
	FROM matches m
	JOIN orgs y ON y.id = m.yandex_org_id
	JOIN orgs t ON t.id = m.twogis_org_id
	WHERE m.status = 'ambiguous' AND m.run_id = ?
	ORDER BY m.id ASC`
	rows, err := s.db.Query(q, runID)
	if err != nil {
		return nil, fmt.Errorf("select ambiguous run %d: %w", runID, err)
	}
	defer rows.Close()
	var out []AmbiguousRow
	for rows.Next() {
		var r AmbiguousRow
		var yPhones, tPhones string
		if err := rows.Scan(&r.YandexName, &yPhones, &r.YandexURL,
			&r.TwogisName, &tPhones, &r.TwogisURL, &r.Confidence, &r.Method); err != nil {
			return nil, fmt.Errorf("scan ambiguous run %d: %w", runID, err)
		}
		r.YandexPhone = orgPhones(yPhones)
		r.TwogisPhone = orgPhones(tPhones)
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ambiguous run %d: %w", runID, err)
	}
	return out, nil
}

// OrgCounts — счётчики orgs прогона (summary.json §7): всего, по
// источникам и с загруженными деталями (details_fetched=1).
func (s *Store) OrgCounts(runID int64) (OrgCounts, error) {
	const q = `SELECT COUNT(*),
		COALESCE(SUM(CASE WHEN source = 'yandex' THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN source = '2gis' THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN details_fetched = 1 THEN 1 ELSE 0 END), 0)
	FROM orgs WHERE run_id = ?`
	var c OrgCounts
	if err := s.db.QueryRow(q, runID).Scan(&c.Total, &c.Yandex, &c.Twogis, &c.Details); err != nil {
		return OrgCounts{}, fmt.Errorf("count orgs run %d: %w", runID, err)
	}
	return c, nil
}
