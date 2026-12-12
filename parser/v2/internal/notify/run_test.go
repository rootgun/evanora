// Тесты запуска нотификатора (веха M3 плана «Доставка лидов в Telegram»):
// dry-run собирает zip, но ничего не пишет в notifier.db. Только временные
// конфиг и БД (t.TempDir()).
package notify

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
