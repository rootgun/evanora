// Read-only выборка для нотификатора (веха M2 плана «Доставка лидов в
// Telegram»): БД парсера открывается в режиме mode=ro, схема не создаётся;
// отбор очереди на уведомление — по признакам плана (телефон, tier A/B,
// своего сайта нет). Записи в БД парсера нотификатор не делает.
package store

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"time"
)

// OpenReadOnly открывает БД парсера только на чтение: DSN mode=ro, схема §8
// не создаётся — несуществующий файл даёт ошибку. Ping обязателен:
// sql.Open ленивый и без него отсутствие файла всплыло бы на первом запросе.
func OpenReadOnly(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// NotifyCandidates — очередь на уведомление: лиды с телефоном, tier A/B и
// без своего сайта (site_yandex/site_2gis = 0), порядок score DESC, id ASC,
// не больше limit строк. Колонки/скан — общие с LeadsByRun (leadColumns/
// leadScan), чтобы состав не расходился.
func (s *Store) NotifyCandidates(limit int) ([]Lead, error) {
	q := `SELECT ` + leadColumns + ` FROM leads
		WHERE has_phone = 1 AND tier IN ('A', 'B')
		AND site_yandex = 0 AND site_2gis = 0
		ORDER BY score DESC, id ASC
		LIMIT ?`
	rows, err := s.db.Query(q, limit)
	if err != nil {
		return nil, fmt.Errorf("select notify candidates: %w", err)
	}
	defer rows.Close()
	var out []Lead
	for rows.Next() {
		l, err := leadScan(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("scan notify candidates: %w", err)
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("notify candidates: %w", err)
	}
	return out, nil
}

// CountLeadsCreatedAfter — число лидов, созданных не раньше t (created_at
// >= t, граница включительная; время в БД — RFC3339 UTC, §5). Нужен
// нотификатору для строки дайджеста «новых лидов нет» (спека §7.6).
func (s *Store) CountLeadsCreatedAfter(t time.Time) (int, error) {
	const q = `SELECT COUNT(*) FROM leads WHERE created_at >= ?`
	var n int
	if err := s.db.QueryRow(q, formatTime(t)).Scan(&n); err != nil {
		return 0, fmt.Errorf("count leads created after %s: %w", formatTime(t), err)
	}
	return n, nil
}
