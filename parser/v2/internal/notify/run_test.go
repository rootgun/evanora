// Тесты запуска нотификатора (веха M3 плана «Доставка лидов в Telegram»):
// dry-run собирает zip, но ничего не пишет в notifier.db. Только временные
// конфиг и БД (t.TempDir()).
package notify

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"evanora/parser/v2/internal/store"
)

// notifyConfigBody — минимальный валидный config.yaml (как в cli-тестах);
// пути db/export_dir подставляются абсолютными.
const notifyConfigBody = `city: Тест
city_slug: test
yandex_region: "43"
user_agent: TestAgent/1.0
score_path: score.yaml
districts:
  - Район
niches:
  - name: Кофейни
    rubrics:
      - кофе
sources:
  yandex: true
  2gis: true
filters:
  min_reviews: 1
  min_rating: 1.0
  max_pages: 2
domains:
  booking:
    - book.example
  socials:
    - social.example
  ignore_site:
    - agg.example
rate:
  delay_ms: 100
  jitter_ms: 50
  timeout_ms: 5000
  retries: 2
verify:
  enabled: false
  delay_ms: 1000
  timeout_ms: 12000
  max_per_run: 10
  cache_days: 7
matching:
  coord_meters: 40
  name_threshold: 0.8
storage:
  db: %s
  export_dir: %s
`

// TestRunDryRunWritesZipNoState — 4 подходящих лида, limit 3: zip создан,
// в notifier.db нет записей sent, повторный dry-run состояние не меняет.
func TestRunDryRunWritesZipNoState(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "data", "parser.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(dir, "config.yaml")
	body := fmt.Sprintf(notifyConfigBody, dbPath, filepath.Join(dir, "out"))
	if err := os.WriteFile(configPath, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	created := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	s, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	leads := []store.Lead{
		{ID: 1, RunID: 1, Kind: "single", Name: "Барбершоп «Тип-Топ»", Niche: "Красота",
			Phone: "+7 999 123-45-67", Tier: "A", Score: 90, Value: 90, Solvency: 90,
			HasPhone: true, Fingerprint: "aaaaaaaaaaaaaaa1", CreatedAt: created},
		{ID: 2, RunID: 1, Kind: "single", Name: "Кофейня", Niche: "Кофейни",
			Phone: "+7 843 200-00-01", Tier: "A", Score: 89, Value: 89, Solvency: 89,
			HasPhone: true, Fingerprint: "bbbbbbbbbbbbbbb2", CreatedAt: created},
		{ID: 3, RunID: 1, Kind: "single", Name: "Стоматология", Niche: "Медицина",
			Phone: "+7 843 200-00-02", Tier: "B", Score: 88, Value: 88, Solvency: 88,
			HasPhone: true, Fingerprint: "ccccccccccccccc3", CreatedAt: created},
		{ID: 4, RunID: 1, Kind: "single", Name: "Ремонт квартир", Niche: "Ремонт",
			Phone: "+7 843 200-00-03", Tier: "B", Score: 87, Value: 87, Solvency: 87,
			HasPhone: true, Fingerprint: "ddddddddddddddd4", CreatedAt: created},
	}
	for _, l := range leads {
		if err := s.UpsertLead(l); err != nil {
			t.Fatalf("UpsertLead %d: %v", l.ID, err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatalf("store.Close: %v", err)
	}

	statePath := filepath.Join(dir, "state", "notifier.db")
	outDir := filepath.Join(dir, "batches")
	now := time.Date(2026, 12, 12, 6, 0, 0, 0, time.UTC)
	opts := Options{
		ConfigPath: configPath,
		StatePath:  statePath,
		OutDir:     outDir,
		Limit:      3,
		DryRun:     true,
		Now:        func() time.Time { return now },
	}

	if err := Run(opts); err != nil {
		t.Fatalf("Run (dry-run): %v", err)
	}

	zips, err := filepath.Glob(filepath.Join(outDir, "*.zip"))
	if err != nil {
		t.Fatalf("Glob: %v", err)
	}
	if len(zips) != 1 {
		t.Fatalf("после dry-run %d zip, хочу 1 (%v)", len(zips), zips)
	}
	files := readZipFiles(t, zips[0])
	selected := 0
	for name := range files {
		if strings.HasPrefix(name, "leads/") && strings.HasSuffix(name, ".json") {
			selected++
		}
	}
	if selected != 3 {
		t.Errorf("в zip %d файлов leads/<slug>.json, хочу 3", selected)
	}

	assertNoSent(t, statePath)

	// Повторный dry-run: состояние по-прежнему пустое.
	if err := Run(opts); err != nil {
		t.Fatalf("Run (повторный dry-run): %v", err)
	}
	assertNoSent(t, statePath)
}

// TestRunDryRunPrintsAlert — dry-run печатает текст алерта, который был бы
// отправлен (R21/R25): пустая очередь с упавшим последним прогоном, прогонов
// нет вообще (R8) и прогон без новых лидов. Sender в dry-run равен nil (как в
// main.go): отправок нет, sent пуст, exit 0.
func TestRunDryRunPrintsAlert(t *testing.T) {
	cases := []struct {
		name     string
		runErr   string
		hasRun   bool
		leads    []store.Lead
		wantText string
	}{
		{
			name:     "упавший прогон",
			hasRun:   true,
			runErr:   "источник недоступен",
			wantText: "⚠️ <b>последний прогон упал: источник недоступен</b>",
		},
		{
			name:     "прогонов нет",
			hasRun:   false,
			leads:    testRunLeads()[:1],
			wantText: "⚠️ <b>парсер ещё не запускался</b>",
		},
		{
			name:     "прогон без новых лидов",
			hasRun:   true,
			wantText: "⚠️ <b>прогон не дал новых лидов</b>",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newNotifyFixture(t)
			if tc.hasRun {
				f.writeRun(t, tc.runErr)
			}
			if len(tc.leads) > 0 {
				f.writeLeads(t, tc.leads)
			}

			opts := f.options(nil)
			opts.DryRun = true
			out := captureStdout(t, func() {
				if err := Run(opts); err != nil {
					t.Fatalf("Run (dry-run): %v", err)
				}
			})

			if !strings.Contains(out, tc.wantText) {
				t.Errorf("dry-run не напечатал алерт %q, вывод:\n%s", tc.wantText, out)
			}
			if !strings.Contains(out, "dry-run: zip ") {
				t.Errorf("dry-run потерял строку zip, вывод:\n%s", out)
			}
			assertNoSent(t, f.statePath)
		})
	}
}

// captureStdout — запускает fn, подменив os.Stdout файлом в t.TempDir(), и
// возвращает напечатанное (dry-run пишет в stdout через fmt.Printf).
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdout.txt")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("captureStdout: %v", err)
	}
	old := os.Stdout
	os.Stdout = file
	defer func() { os.Stdout = old }()
	fn()
	if err := file.Close(); err != nil {
		t.Fatalf("captureStdout: close: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("captureStdout: read: %v", err)
	}
	return string(data)
}

// assertNoSent — notifier.db не содержит отправленных лидов.
func assertNoSent(t *testing.T, statePath string) {
	t.Helper()
	st, err := OpenState(statePath)
	if err != nil {
		t.Fatalf("OpenState: %v", err)
	}
	defer st.Close()
	sent, err := st.SentSet()
	if err != nil {
		t.Fatalf("SentSet: %v", err)
	}
	if len(sent) != 0 {
		t.Errorf("в notifier.db %d записей sent, хочу 0", len(sent))
	}
}

// fakeSender — фейковый Sender: считает вызовы и порядок document/message,
// ошибки задаются полями docErr/msgErr.
type fakeSender struct {
	mu        sync.Mutex
	calls     []string
	messages  []string
	documents []string
	docErr    error
	msgErr    error
	nextID    int64
}

func (f *fakeSender) SendDocument(ctx context.Context, path, caption string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "document")
	if f.docErr != nil {
		return 0, f.docErr
	}
	f.documents = append(f.documents, path)
	f.nextID++
	return f.nextID, nil
}

func (f *fakeSender) SendMessage(ctx context.Context, text string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "message")
	if f.msgErr != nil {
		return 0, f.msgErr
	}
	f.messages = append(f.messages, text)
	f.nextID++
	return f.nextID, nil
}

func (f *fakeSender) snapshot() (calls []string, messages, documents []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...), append([]string(nil), f.messages...), append([]string(nil), f.documents...)
}

// notifyFixture — временные конфиг, БД парсера и пути нотификатора.
type notifyFixture struct {
	dbPath     string
	configPath string
	statePath  string
	outDir     string
}

func newNotifyFixture(t *testing.T) *notifyFixture {
	t.Helper()
	dir := t.TempDir()
	f := &notifyFixture{
		dbPath:     filepath.Join(dir, "data", "parser.db"),
		configPath: filepath.Join(dir, "config.yaml"),
		statePath:  filepath.Join(dir, "state", "notifier.db"),
		outDir:     filepath.Join(dir, "batches"),
	}
	if err := os.MkdirAll(filepath.Dir(f.dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(notifyConfigBody, f.dbPath, filepath.Join(dir, "out"))
	if err := os.WriteFile(f.configPath, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return f
}

// options — параметры реального запуска (не dry-run) с заданным Sender.
func (f *notifyFixture) options(sender Sender) Options {
	return Options{
		ConfigPath: f.configPath,
		StatePath:  f.statePath,
		OutDir:     f.outDir,
		Limit:      3,
		Sender:     sender,
		Now:        func() time.Time { return time.Date(2026, 12, 12, 6, 0, 0, 0, time.UTC) },
	}
}

// writeLeads вставляет лидов в БД парсера.
func (f *notifyFixture) writeLeads(t *testing.T, leads []store.Lead) {
	t.Helper()
	s, err := store.Open(f.dbPath)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer s.Close()
	for _, l := range leads {
		if err := s.UpsertLead(l); err != nil {
			t.Fatalf("UpsertLead %d: %v", l.ID, err)
		}
	}
}

// writeRun создаёт и закрывает прогон; errMsg пуст при успехе.
func (f *notifyFixture) writeRun(t *testing.T, errMsg string) {
	t.Helper()
	s, err := store.Open(f.dbPath)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer s.Close()
	id, err := s.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if err := s.FinishRun(id, errMsg); err != nil {
		t.Fatalf("FinishRun: %v", err)
	}
}

// readSent — записи sent из notifier.db.
func readSent(t *testing.T, statePath string) []Sent {
	t.Helper()
	st, err := OpenState(statePath)
	if err != nil {
		t.Fatalf("OpenState: %v", err)
	}
	defer st.Close()
	rows, err := st.db.Query(`SELECT fingerprint, lead_id, batch_id, sent_at, message_id, document_id FROM sent ORDER BY fingerprint`)
	if err != nil {
		t.Fatalf("SELECT sent: %v", err)
	}
	defer rows.Close()
	var out []Sent
	for rows.Next() {
		var e Sent
		var sentAt string
		var msgID, docID sql.NullInt64
		if err := rows.Scan(&e.Fingerprint, &e.LeadID, &e.BatchID, &sentAt, &msgID, &docID); err != nil {
			t.Fatalf("scan sent: %v", err)
		}
		if e.SentAt, err = time.Parse(time.RFC3339, sentAt); err != nil {
			t.Fatalf("sent_at %q: %v", sentAt, err)
		}
		e.MessageID = msgID.Int64
		e.DocumentID = docID.Int64
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	return out
}

// testRunLeads — четыре подходящих лида (tier A/B, телефон, без сайта),
// созданные до последнего прогона.
func testRunLeads() []store.Lead {
	created := time.Now().Add(-48 * time.Hour)
	return []store.Lead{
		{ID: 1, RunID: 1, Kind: "single", Name: "Барбершоп «Тип-Топ»", Niche: "Красота",
			Phone: "+7 999 123-45-67", Tier: "A", Score: 90, Value: 90, Solvency: 90,
			HasPhone: true, Fingerprint: "aaaaaaaaaaaaaaa1", CreatedAt: created},
		{ID: 2, RunID: 1, Kind: "single", Name: "Кофейня", Niche: "Кофейни",
			Phone: "+7 843 200-00-01", Tier: "A", Score: 89, Value: 89, Solvency: 89,
			HasPhone: true, Fingerprint: "bbbbbbbbbbbbbbb2", CreatedAt: created},
		{ID: 3, RunID: 1, Kind: "single", Name: "Стоматология", Niche: "Медицина",
			Phone: "+7 843 200-00-02", Tier: "B", Score: 88, Value: 88, Solvency: 88,
			HasPhone: true, Fingerprint: "ccccccccccccccc3", CreatedAt: created},
		{ID: 4, RunID: 1, Kind: "single", Name: "Ремонт квартир", Niche: "Ремонт",
			Phone: "+7 843 200-00-03", Tier: "B", Score: 87, Value: 87, Solvency: 87,
			HasPhone: true, Fingerprint: "ddddddddddddddd4", CreatedAt: created},
	}
}

// TestRunMarksSentOnlyAfterBoth — успешная отправка: сначала документ, потом
// сообщение; только после обоих лид помечается sent с id сообщения и
// документа; в сообщении — карточки с именами файлов, строка про новые лиды
// и «осталось N».
func TestRunMarksSentOnlyAfterBoth(t *testing.T) {
	f := newNotifyFixture(t)
	f.writeLeads(t, testRunLeads())
	f.writeRun(t, "")

	sender := &fakeSender{}
	if err := Run(f.options(sender)); err != nil {
		t.Fatalf("Run: %v", err)
	}

	calls, messages, documents := sender.snapshot()
	if len(calls) != 2 || calls[0] != "document" || calls[1] != "message" {
		t.Fatalf("порядок вызовов = %v, хочу [document message]", calls)
	}
	if len(documents) != 1 {
		t.Errorf("документов = %d, хочу 1", len(documents))
	}
	if len(messages) != 1 {
		t.Fatalf("сообщений = %d, хочу 1", len(messages))
	}
	text := messages[0]
	for _, part := range []string{"leads/", "осталось 1", "прогон не дал новых лидов", "📦 leads-"} {
		if !strings.Contains(text, part) {
			t.Errorf("в сообщении нет %q:\n%s", part, text)
		}
	}

	entries := readSent(t, f.statePath)
	if len(entries) != 3 {
		t.Fatalf("sent = %d записей, хочу 3", len(entries))
	}
	for _, e := range entries {
		if e.MessageID == 0 || e.DocumentID == 0 {
			t.Errorf("sent %s: message_id=%d document_id=%d, хочу оба непустыми", e.Fingerprint, e.MessageID, e.DocumentID)
		}
		if e.BatchID == "" {
			t.Errorf("sent %s: пустой batch_id", e.Fingerprint)
		}
	}
}

// TestRunPartialSendDoesNotMark — документ ушёл, сообщение упало: ошибка,
// sent пуст (следующий запуск повторит).
func TestRunPartialSendDoesNotMark(t *testing.T) {
	f := newNotifyFixture(t)
	f.writeLeads(t, testRunLeads()[:2])
	f.writeRun(t, "")

	sender := &fakeSender{msgErr: errors.New("telegram: сообщение не ушло")}
	err := Run(f.options(sender))
	if err == nil {
		t.Fatal("Run: ошибка отправки сообщения не вернулась")
	}
	if !strings.Contains(err.Error(), "сообщение") {
		t.Errorf("ошибка без пометки о сообщении: %v", err)
	}
	calls, messages, documents := sender.snapshot()
	if len(documents) != 1 || len(calls) != 2 || calls[1] != "message" {
		t.Errorf("вызовы = %v (документов %d, сообщений %d), хочу документ и попытку сообщения", calls, len(documents), len(messages))
	}
	assertNoSent(t, f.statePath)
}

// TestRunEmptyQueueSendsAlert — 0 кандидатов: одно сообщение-алерт, без
// пустого дайджеста, sent пуст.
func TestRunEmptyQueueSendsAlert(t *testing.T) {
	f := newNotifyFixture(t)
	f.writeRun(t, "")

	sender := &fakeSender{}
	if err := Run(f.options(sender)); err != nil {
		t.Fatalf("Run: %v", err)
	}
	calls, messages, documents := sender.snapshot()
	if len(calls) != 1 || calls[0] != "message" {
		t.Fatalf("вызовы = %v, хочу только message", calls)
	}
	if len(documents) != 0 {
		t.Errorf("документов = %d, хочу 0 (пустой zip не шлём)", len(documents))
	}
	if len(messages) != 1 || !strings.HasPrefix(messages[0], "⚠️") {
		t.Fatalf("сообщения = %v, хочу один алерт", messages)
	}
	if !strings.Contains(messages[0], "прогон не дал новых лидов") {
		t.Errorf("алерт без причины пустой очереди:\n%s", messages[0])
	}
	assertNoSent(t, f.statePath)
}

// TestRunNoRunSendsAlert — прогонов ещё не было: алерт «парсер ещё не
// запускался», даже если в очереди есть лиды (R8).
func TestRunNoRunSendsAlert(t *testing.T) {
	f := newNotifyFixture(t)
	f.writeLeads(t, testRunLeads()[:1])

	sender := &fakeSender{}
	if err := Run(f.options(sender)); err != nil {
		t.Fatalf("Run: %v", err)
	}
	calls, messages, documents := sender.snapshot()
	if len(documents) != 0 {
		t.Errorf("документов = %d, хочу 0", len(documents))
	}
	if len(calls) != 1 || len(messages) != 1 {
		t.Fatalf("вызовы = %v, сообщения = %v, хочу один алерт", calls, messages)
	}
	if !strings.Contains(messages[0], "парсер ещё не запускался") {
		t.Errorf("алерт без текста про отсутствие прогонов:\n%s", messages[0])
	}
	assertNoSent(t, f.statePath)
}

// TestRunLowQueueAddsLine — 1–2 лида: дайджест с карточками и строкой
// «осталось N» (после отправки очередь пуста), без второго алерта.
func TestRunLowQueueAddsLine(t *testing.T) {
	f := newNotifyFixture(t)
	f.writeLeads(t, testRunLeads()[:2])
	f.writeRun(t, "")

	sender := &fakeSender{}
	if err := Run(f.options(sender)); err != nil {
		t.Fatalf("Run: %v", err)
	}
	_, messages, _ := sender.snapshot()
	if len(messages) != 1 {
		t.Fatalf("сообщений = %d, хочу 1 дайджест", len(messages))
	}
	text := messages[0]
	if !strings.Contains(text, "осталось 0") {
		t.Errorf("в дайджесте нет строки «осталось 0»:\n%s", text)
	}
	if !strings.Contains(text, "leads/") {
		t.Errorf("в дайджесте нет карточек с именами файлов:\n%s", text)
	}
	if len(readSent(t, f.statePath)) != 2 {
		t.Errorf("sent = %d записей, хочу 2", len(readSent(t, f.statePath)))
	}
}

// TestRunFailedRunAlertInDigest — последний прогон упал: строка в дайджесте
// «последний прогон упал: <error>».
func TestRunFailedRunAlertInDigest(t *testing.T) {
	f := newNotifyFixture(t)
	f.writeLeads(t, testRunLeads()[:1])
	f.writeRun(t, "источник недоступен")

	sender := &fakeSender{}
	if err := Run(f.options(sender)); err != nil {
		t.Fatalf("Run: %v", err)
	}
	_, messages, _ := sender.snapshot()
	if len(messages) != 1 {
		t.Fatalf("сообщений = %d, хочу 1", len(messages))
	}
	if !strings.Contains(messages[0], "последний прогон упал: источник недоступен") {
		t.Errorf("в дайджесте нет строки про упавший прогон:\n%s", messages[0])
	}
}

// TestRunSlugCollisionFails — два лида с одинаковым именем и одинаковыми
// первыми 8 hex fingerprint: сборка останавливается ошибкой, ничего не
// отправляется и не помечается (страховка m3-minor-2).
func TestRunSlugCollisionFails(t *testing.T) {
	f := newNotifyFixture(t)
	created := time.Now().Add(-48 * time.Hour)
	f.writeLeads(t, []store.Lead{
		{ID: 1, Kind: "single", Name: "Кофейня", Niche: "Кофейни", Phone: "+7 843 200-00-01",
			Tier: "A", Score: 90, HasPhone: true, Fingerprint: "aaaaaaaa0001", CreatedAt: created},
		{ID: 2, Kind: "single", Name: "Кофейня", Niche: "Кофейни", Phone: "+7 843 200-00-02",
			Tier: "B", Score: 80, HasPhone: true, Fingerprint: "aaaaaaaa0002", CreatedAt: created},
	})
	f.writeRun(t, "")

	sender := &fakeSender{}
	err := Run(f.options(sender))
	if err == nil {
		t.Fatal("Run: коллизия slug не обнаружена")
	}
	if !strings.Contains(err.Error(), "коллизия") {
		t.Errorf("ошибка без упоминания коллизии: %v", err)
	}
	calls, _, _ := sender.snapshot()
	if len(calls) != 0 {
		t.Errorf("при коллизии были отправки: %v", calls)
	}
	assertNoSent(t, f.statePath)
	zips, err := filepath.Glob(filepath.Join(f.outDir, "*.zip"))
	if err != nil {
		t.Fatalf("Glob: %v", err)
	}
	if len(zips) != 0 {
		t.Errorf("при коллизии собран zip: %v", zips)
	}
}
