// Тесты состояния нотификатора (веха M3 плана «Доставка лидов в Telegram»):
// notifier.db — отдельный SQLite-файл, MarkSent идемпотентен по fingerprint.
// Только временные БД (t.TempDir()).
package notify

import (
	"path/filepath"
	"testing"
	"time"
)

// TestStateMarkSentIdempotent — пустое состояние, две записи после MarkSent,
// повторный MarkSent не падает и не дублирует записи.
func TestStateMarkSentIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notifier.db")
	s, err := OpenState(path)
	if err != nil {
		t.Fatalf("OpenState: %v", err)
	}
	defer s.Close()

	sent, err := s.SentSet()
	if err != nil {
		t.Fatalf("SentSet (пустое состояние): %v", err)
	}
	if len(sent) != 0 {
		t.Fatalf("SentSet пустого состояния = %d записей, хочу 0", len(sent))
	}

	at := time.Date(2026, 12, 12, 6, 0, 0, 0, time.UTC)
	entries := []Sent{
		{
			Fingerprint: "aaaaaaaaaaaaaaa1", LeadID: 11, BatchID: "b1",
			SentAt: at, MessageID: 101, DocumentID: 201,
		},
		{
			Fingerprint: "bbbbbbbbbbbbbbb2", LeadID: 12, BatchID: "b1",
			SentAt: at, MessageID: 101, DocumentID: 201,
		},
	}
	if err := s.MarkSent(entries); err != nil {
		t.Fatalf("MarkSent: %v", err)
	}

	sent, err = s.SentSet()
	if err != nil {
		t.Fatalf("SentSet после MarkSent: %v", err)
	}
	if len(sent) != 2 {
		t.Fatalf("SentSet после MarkSent = %d записей, хочу 2", len(sent))
	}
	for _, e := range entries {
		if _, ok := sent[e.Fingerprint]; !ok {
			t.Errorf("SentSet не содержит fingerprint %q", e.Fingerprint)
		}
	}

	// Повторная отметка тех же записей — не ошибка и не новые строки.
	if err := s.MarkSent(entries); err != nil {
		t.Fatalf("повторный MarkSent: %v", err)
	}
	sent, err = s.SentSet()
	if err != nil {
		t.Fatalf("SentSet после повторного MarkSent: %v", err)
	}
	if len(sent) != 2 {
		t.Errorf("после повторного MarkSent %d записей, хочу 2", len(sent))
	}
}
