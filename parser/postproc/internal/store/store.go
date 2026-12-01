// Package store — доступ к scraper.db: чтение лидов, колонки solvency, карантин.
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

// Lead — строка таблицы leads (те же поля, что в экспортах).
type Lead struct {
	ID        int64
	RunID     int64
	Kind      string
	Name      string
	Niche     string
	Address   string
	District  string
	Phone     string
	Rating    float64
	Reviews   int
	SiteYand  bool
	Site2GIS  bool
	YandexURL string
	TwoGISURL string
	Confidence float64
	Score     float64
	HasPhone  bool
	Fingerprint string
	SentToTG  bool
	CreatedAt string
	Tier      string
	Why       string
	Value     float64
	Socials   string // raw JSON из БД
	Bookings  string
	Categories string

	// заполняется при выгрузке
	Phones    []string
	SocialList []string
	BookingList []string
	CatList   []string
}

const selectLeads = `select id, run_id, kind, name, niche, address, district, phone,
	rating, reviews, site_yandex, site_2gis, yandex_url, twogis_url, confidence,
	score, has_phone, fingerprint, sent_to_tg, created_at,
	tier, why, value, socials, bookings, categories
	from leads`

func scanLead(row interface{ Scan(...any) error }) (*Lead, error) {
	l := &Lead{}
	var socials, bookings, categories string
	err := row.Scan(&l.ID, &l.RunID, &l.Kind, &l.Name, &l.Niche, &l.Address, &l.District, &l.Phone,
		&l.Rating, &l.Reviews, &l.SiteYand, &l.Site2GIS, &l.YandexURL, &l.TwoGISURL, &l.Confidence,
		&l.Score, &l.HasPhone, &l.Fingerprint, &l.SentToTG, &l.CreatedAt,
		&l.Tier, &l.Why, &l.Value, &socials, &bookings, &categories)
	if err != nil {
		return nil, err
	}
	l.Socials, l.Bookings, l.Categories = socials, bookings, categories
	l.SocialList = ParseJSONArray(socials)
	l.BookingList = ParseJSONArray(bookings)
	l.CatList = ParseJSONArray(categories)
	l.Phones = SplitPhones(l.Phone)
	return l, nil
}

// SplitPhones — "a, b, c" → ["a","b","c"].
func SplitPhones(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ", ")
	out := parts[:0]
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ParseJSONArray разбирает "[]" / 'null' / JSON-массив строк из текстовой
// колонки. Честный JSON-парсинг: элементы могут содержать запятые
// («Эпиляция, депиляция»).
func ParseJSONArray(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" || s == "null" || s == "[]" {
		return nil
	}
	if s[0] != '[' {
		// не JSON — вернуть как один элемент
		return []string{s}
	}
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		// повреждённый JSON — вернуть как один элемент, чтобы не терять данные
		return []string{s}
	}
	return out
}

// Open открывает БД в режиме только для чтения по умолчанию или для записи.
func Open(path string, writable bool) (*sql.DB, error) {
	dsn := "file:" + path
	if !writable {
		dsn += "?mode=ro"
	} else {
		dsn += "?_pragma=foreign_keys(1)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return db, nil
}

// LoadRun читает лиды одного прогона. runID <= 0 — последний прогон.
func LoadRun(db *sql.DB, runID int64) ([]*Lead, error) {
	q := selectLeads
	args := []any{}
	if runID > 0 {
		q += " where run_id = ?"
		args = append(args, runID)
	} else {
		q += " where run_id = (select max(id) from runs)"
	}
	q += " order by id"
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Lead
	for rows.Next() {
		l, err := scanLead(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// LatestRunID — id последнего прогона.
func LatestRunID(db *sql.DB) (int64, error) {
	var id sql.NullInt64
	err := db.QueryRow(`select max(id) from runs`).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id.Int64, nil
}

// EnsureSolvencyColumns добавляет колонки solvency/solvency_why, если их нет.
func EnsureSolvencyColumns(db *sql.DB) error {
	existing := map[string]bool{}
	rows, err := db.Query(`pragma table_info(leads)`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var cid int
		var name, typ string
		var notNull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			rows.Close()
			return err
		}
		existing[name] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !existing["solvency"] {
		if _, err := db.Exec(`alter table leads add column solvency real not null default -1`); err != nil {
			return fmt.Errorf("add solvency: %w", err)
		}
	}
	if !existing["solvency_why"] {
		if _, err := db.Exec(`alter table leads add column solvency_why text not null default ''`); err != nil {
			return fmt.Errorf("add solvency_why: %w", err)
		}
	}
	return nil
}

// SaveSolvency записывает solvency и разложение для лида.
func SaveSolvency(db *sql.DB, leadID int64, value *float64, why string) error {
	if value == nil {
		_, err := db.Exec(`update leads set solvency = -1, solvency_why = ? where id = ?`, why, leadID)
		return err
	}
	_, err := db.Exec(`update leads set solvency = ?, solvency_why = ? where id = ?`, *value, why, leadID)
	return err
}

// Quarantine переносит из leads в leads_quarantine все строки, не проходящие
// порог (threshold.Limits). Возвращает число перенесённых строк.
func Quarantine(db *sql.DB, minReviews int, minRating float64) (int, error) {
	// актуальная схема leads
	type col struct{ name, typ string }
	var leadCols []col
	rows, err := db.Query(`pragma table_info(leads)`)
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var cid int
		var name, typ string
		var notNull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			rows.Close()
			return 0, err
		}
		leadCols = append(leadCols, col{name, typ})
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	rows.Close()
	if len(leadCols) == 0 {
		return 0, fmt.Errorf("leads: пустая схема")
	}

	// таблица карантина
	if _, err := db.Exec(`create table if not exists leads_quarantine as select * from leads where 0`); err != nil {
		return 0, err
	}
	have := map[string]bool{}
	rows, err = db.Query(`pragma table_info(leads_quarantine)`)
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var cid int
		var name, typ string
		var notNull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			rows.Close()
			return 0, err
		}
		have[name] = true
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	rows.Close()
	for _, c := range leadCols {
		if !have[c.name] {
			if _, err := db.Exec(fmt.Sprintf(`alter table leads_quarantine add column %s %s`, c.name, c.typ)); err != nil {
				return 0, err
			}
		}
	}

	names := make([]string, 0, len(leadCols))
	for _, c := range leadCols {
		names = append(names, c.name)
	}
	collist := strings.Join(names, ", ")

	res, err := db.Exec(fmt.Sprintf(`insert into leads_quarantine (%[1]s)
		select %[1]s from leads
		where reviews < ? or rating < ?`, collist), minReviews, minRating)
	if err != nil {
		return 0, fmt.Errorf("copy to quarantine: %w", err)
	}
	_ = res
	res2, err := db.Exec(`delete from leads
		where reviews < ? or rating < ?`, minReviews, minRating)
	if err != nil {
		return 0, fmt.Errorf("delete from leads: %w", err)
	}
	n, _ := res2.RowsAffected()
	return int(n), nil
}

// GateViolations — лиды, ушедшие в TG, но не проходящие порог.
// Это аудит точки уведомления: после карантина должно быть 0.
func GateViolations(db *sql.DB, minReviews int, minRating float64) (int, error) {
	var n int
	err := db.QueryRow(`select count(*) from leads
		where sent_to_tg = 1 and (reviews < ? or rating < ?)`, minReviews, minRating).Scan(&n)
	return n, err
}

// BelowThreshold — лиды в leads, не проходящие порог (после карантина = 0).
func BelowThreshold(db *sql.DB, minReviews int, minRating float64) (int, error) {
	var n int
	err := db.QueryRow(`select count(*) from leads
		where reviews < ? or rating < ?`, minReviews, minRating).Scan(&n)
	return n, err
}
