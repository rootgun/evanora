// Read-API Ф6 для CLI: глобальные счётчики кэшей check'ов и обновление
// полей socials лида (V2-SPEC §11, §11a). В site_checks/social_checks
// нет run_id — счётчики считаются по всему кэшу, не по прогону.
// Один SELECT GROUP BY на метод (скан — как в read.go); UPDATE —
// отдельным методом (Task 5 вызывает после RunSocials).
package store

import "fmt"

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
