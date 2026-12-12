// Состояние нотификатора (веха M3 плана «Доставка лидов в Telegram»):
// отдельный файл notifier.db (TELEGRAM-DELIVERY-DESIGN §7.2) с таблицей
// sent. БД парсера остаётся read-only; записи об отправке — только здесь.
package notify

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // драйвер "sqlite", без CGO
)

// stateSchemaSQL — таблица отправленного: fingerprint первичный ключ,
// повторная отметка обновляет строку, а не плодит дубли.
const stateSchemaSQL = `
CREATE TABLE IF NOT EXISTS sent (
    fingerprint TEXT PRIMARY KEY,
    lead_id     INTEGER NOT NULL,
    batch_id    TEXT NOT NULL,
    sent_at     TEXT NOT NULL,
    message_id  INTEGER,
    document_id INTEGER
);
`

// Sent — запись об отправке лида в Telegram. MessageID/DocumentID = 0
// означают «ещё не известен» и пишутся в БД как NULL.
type Sent struct {
	Fingerprint string
	LeadID      int64
	BatchID     string
	SentAt      time.Time
	MessageID   int64
	DocumentID  int64
}

// State — открытый notifier.db.
type State struct {
	db *sql.DB
}

// OpenState открывает (создаёт при отсутствии) notifier.db по пути path и
// создаёт схему. Каталог файла создаётся, если его нет: state/ на VPS
// заводится первым запуском нотификатора.
func OpenState(path string) (*State, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("notifier.db: mkdir %s: %w", filepath.Dir(path), err)
	}
	db, err := sql.Open("sqlite", stateDSN(path))
	if err != nil {
		return nil, fmt.Errorf("notifier.db: %w", err)
	}
	if _, err := db.Exec(stateSchemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("notifier.db: схема: %w", err)
	}
	return &State{db: db}, nil
}

// stateDSN — DSN драйвера modernc.org/sqlite: путь плюс busy_timeout,
// общий для всех соединений пула (аналогично store.dsn).
func stateDSN(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return "file:" + filepath.ToSlash(path) + sep + "_pragma=busy_timeout(5000)"
}

// Close закрывает notifier.db.
func (s *State) Close() error {
	return s.db.Close()
}

// SentSet возвращает множество fingerprint отправленных лидов (пустое
// множество, если отправок ещё не было).
func (s *State) SentSet() (map[string]struct{}, error) {
	rows, err := s.db.Query(`SELECT fingerprint FROM sent`)
	if err != nil {
		return nil, fmt.Errorf("notifier.db: выборка sent: %w", err)
	}
	defer rows.Close()
	out := make(map[string]struct{})
	for rows.Next() {
		var fp string
		if err := rows.Scan(&fp); err != nil {
			return nil, fmt.Errorf("notifier.db: строка sent: %w", err)
		}
		out[fp] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("notifier.db: выборка sent: %w", err)
	}
	return out, nil
}

// MarkSent отмечает отправку лидов одной транзакцией: повтор по
// fingerprint обновляет поля (message_id/document_id уточняются после
// отправки), дублей нет.
func (s *State) MarkSent(entries []Sent) error {
	if len(entries) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("notifier.db: транзакция: %w", err)
	}
	defer tx.Rollback() // после Commit — no-op
	const q = `INSERT INTO sent (fingerprint, lead_id, batch_id, sent_at, message_id, document_id)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(fingerprint) DO UPDATE SET
			lead_id = excluded.lead_id,
			batch_id = excluded.batch_id,
			sent_at = excluded.sent_at,
			message_id = excluded.message_id,
			document_id = excluded.document_id`
	for _, e := range entries {
		if _, err := tx.Exec(q, e.Fingerprint, e.LeadID, e.BatchID,
			e.SentAt.UTC().Format(time.RFC3339),
			nullInt(e.MessageID), nullInt(e.DocumentID)); err != nil {
			return fmt.Errorf("notifier.db: отметка %s: %w", e.Fingerprint, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("notifier.db: commit: %w", err)
	}
	return nil
}

// nullInt — 0 как SQL NULL: id сообщения/документа Telegram положительные,
// ноль означает «не известен».
func nullInt(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}
