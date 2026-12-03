// Read-API Ф6 для CLI: глобальные счётчики кэшей check'ов, обновление
// полей socials лида (V2-SPEC §11, §11a) и чтение orgs/matches по
// прогону (фазы list/detail/match — Tasks 3/4). В site_checks/
// social_checks нет run_id — счётчики считаются по всему кэшу, не по
// прогону. Один SELECT на метод (скан — как в read.go); UPDATE —
// отдельным методом (Task 5 вызывает после RunSocials).
package store

import (
	"database/sql"
	"errors"
	"fmt"
)

// checkStatusCounts — общий COUNT(*) GROUP BY status для таблиц
// site_checks/social_checks: статуса нет в кэше → нет ключа в map (не 0).
func (s *Store) checkStatusCounts(table string) (map[string]int, error) {
	rows, err := s.db.Query(`SELECT status, COUNT(*) FROM ` + table + ` GROUP BY status`)
	if err != nil {
		return nil, fmt.Errorf("count %s: %w", table, err)
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, fmt.Errorf("scan %s: %w", table, err)
		}
		counts[status] = n
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", table, err)
	}
	return counts, nil
}

// SiteCheckCounts — глобальный счётчик site_checks по status
// (§11: found|not_found|inconclusive); отсутствующие статусы —
// отсутствие ключа в map.
func (s *Store) SiteCheckCounts() (map[string]int, error) {
	return s.checkStatusCounts("site_checks")
}

// SocialCheckCounts — глобальный счётчик social_checks по status
// (§11: alive|dead|unchecked); отсутствующие статусы — отсутствие
// ключа в map.
func (s *Store) SocialCheckCounts() (map[string]int, error) {
	return s.checkStatusCounts("social_checks")
}

// UpdateLeadSocials записывает результаты соц-проверок лида (R12):
// UPDATE leads SET socials_live, socials_checked WHERE id=?.
func (s *Store) UpdateLeadSocials(leadID int64, live, checked int) error {
	const q = `UPDATE leads SET socials_live = ?, socials_checked = ? WHERE id = ?`
	if _, err := s.db.Exec(q, live, checked, leadID); err != nil {
		return fmt.Errorf("update lead %d socials: %w", leadID, err)
	}
	return nil
}

// orgColumns — колонки SELECT для OrgBySourceID/OrgsByRun: тот же
// набор, что пишет UpsertOrg (порядок — как в его INSERT), плюс id.
const orgColumns = `id, run_id, source, source_id, name, name_norm, address,
	address_norm, district, lat, lon, phones, rubrics, socials, bookings,
	rating, reviews, has_site, site_url, card_url, details_fetched,
	fetched_at, last_review_at, branch_count`

// orgScan сканирует строку orgs в колонках orgColumns (см.
// OrgBySourceID); district читается в переменную-пустышку (R10: в БД
// всегда ”).
func orgScan(scan func(dest ...any) error) (Org, error) {
	var o Org
	var phones, rubrics, socials, bookings, district, fetchedAt string
	var hasSite, detailsFetched int
	var lastReviewAt sql.NullString
	var branchCount sql.NullInt64
	err := scan(&o.ID, &o.RunID, &o.Source, &o.SourceID, &o.Name, &o.NameNorm,
		&o.Address, &o.AddressNorm, &district, &o.Lat, &o.Lon,
		&phones, &rubrics, &socials, &bookings, &o.Rating, &o.Reviews,
		&hasSite, &o.SiteURL, &o.CardURL, &detailsFetched, &fetchedAt,
		&lastReviewAt, &branchCount)
	if err != nil {
		return o, err
	}
	o.Phones = unmarshalStrings(phones)
	o.Rubrics = unmarshalStrings(rubrics)
	o.Socials = unmarshalStrings(socials)
	o.Bookings = unmarshalStrings(bookings)
	o.HasSite = hasSite != 0
	o.DetailsFetched = detailsFetched != 0
	if o.FetchedAt, err = parseTime(fetchedAt); err != nil {
		return o, fmt.Errorf("orgs.fetched_at: %w", err)
	}
	if lastReviewAt.Valid {
		t, err := parseTime(lastReviewAt.String)
		if err != nil {
			return o, fmt.Errorf("orgs.last_review_at: %w", err)
		}
		o.LastReviewAt = &t
	}
	if branchCount.Valid {
		v := int(branchCount.Int64)
		o.BranchCount = &v
	}
	return o, nil
}

// OrgBySourceID возвращает орг по (source, source_id) — ключ
// идемпотентности §4; found=false, если такого нет. Читается фазой
// detail (URL = orgs.card_url) и merge'ится с карточкой.
func (s *Store) OrgBySourceID(source, sourceID string) (*Org, bool, error) {
	row := s.db.QueryRow(
		`SELECT `+orgColumns+` FROM orgs WHERE source = ? AND source_id = ?`,
		source, sourceID,
	)
	o, err := orgScan(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("org %s/%s: %w", source, sourceID, err)
	}
	return &o, true, nil
}

// OrgsByRun — все орги прогона, порядок id ASC. Фазы match/лидов
// фильтруют details_fetched/source сами (объём — один город).
func (s *Store) OrgsByRun(runID int64) ([]Org, error) {
	rows, err := s.db.Query(
		`SELECT `+orgColumns+` FROM orgs WHERE run_id = ? ORDER BY id ASC`, runID,
	)
	if err != nil {
		return nil, fmt.Errorf("select orgs run %d: %w", runID, err)
	}
	defer rows.Close()
	var out []Org
	for rows.Next() {
		o, err := orgScan(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("scan orgs run %d: %w", runID, err)
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("orgs run %d: %w", runID, err)
	}
	return out, nil
}

// MatchesByRun — пары матчинга прогона, порядок id ASC (buildLeads:
// дедуп «первая пара по id matches ASC»). Поля — как в store.Match
// (run_id в таблице есть, но он равен аргументу).
func (s *Store) MatchesByRun(runID int64) ([]Match, error) {
	const q = `SELECT yandex_org_id, twogis_org_id, confidence, method, status
		FROM matches WHERE run_id = ? ORDER BY id ASC`
	rows, err := s.db.Query(q, runID)
	if err != nil {
		return nil, fmt.Errorf("select matches run %d: %w", runID, err)
	}
	defer rows.Close()
	var out []Match
	for rows.Next() {
		var m Match
		if err := rows.Scan(&m.YandexOrgID, &m.TwogisOrgID, &m.Confidence,
			&m.Method, &m.Status); err != nil {
			return nil, fmt.Errorf("scan matches run %d: %w", runID, err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("matches run %d: %w", runID, err)
	}
	return out, nil
}
