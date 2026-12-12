// Тесты сборки zip-партии (веха M3 плана «Доставка лидов в Telegram»):
// состав архива (TELEGRAM-DELIVERY-DESIGN §7.3), байты писателей экспорта,
// файлы leads/<slug>.json и сводка summary.json.
package notify

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"evanora/parser/v2/internal/export"
	"evanora/parser/v2/internal/store"
)

// TestBuildBatchZipContents — два лида: zip создаётся в outDir, внутри
// summary.json, leads.csv, leads.jsonl, site_briefs.jsonl и leads/<slug>.json;
// файлы совпадают с export.Write*, summary содержит дату, batch_id, число
// выбранных и remaining.
func TestBuildBatchZipContents(t *testing.T) {
	const city = "Казань"
	now := time.Date(2026, 12, 12, 6, 0, 0, 0, time.UTC)
	outDir := filepath.Join(t.TempDir(), "batches")
	leads := []store.Lead{
		{
			ID: 11, RunID: 7, Kind: "single", Name: "Барбершоп «Тип-Топ»",
			Niche: "Красота и уход", Categories: []string{"барбершоп"},
			Address: "Казань, ул. Баумана, 12", Phone: "+7 999 123-45-67",
			Rating: 4.9, Reviews: 127, Score: 63.1, Value: 63.1, Solvency: 63.1,
			Tier: "A", Why: "отзывов много, рейтинг высокий, сайта нет",
			HasPhone: true, Fingerprint: "7f3a2b1c9d8e7f6a",
			CreatedAt: now.Add(-48 * time.Hour),
		},
		{
			ID: 12, RunID: 7, Kind: "single", Name: "Стоматология «Улыбка»",
			Niche: "Медицина", Categories: []string{"стоматология"},
			Address: "Казань, ул. Пушкина, 5", Phone: "+7 843 200-00-00",
			Rating: 4.7, Reviews: 64, Score: 58.4, Value: 58.4, Solvency: 58.4,
			Tier: "B", Why: "сайта нет", HasPhone: true,
			Fingerprint: "aaaaaaaaaaaaaaa2", CreatedAt: now.Add(-24 * time.Hour),
		},
	}
	run := &store.Run{ID: 7, City: city, Status: "finished", StartedAt: now.Add(-72 * time.Hour)}

	b, err := BuildBatch(outDir, leads, 5, run, city, now)
	if err != nil {
		t.Fatalf("BuildBatch: %v", err)
	}
	if b.ID == "" {
		t.Error("Batch.ID пуст")
	}
	if b.Remaining != 5 {
		t.Errorf("Batch.Remaining = %d, хочу 5", b.Remaining)
	}
	if len(b.Leads) != len(leads) {
		t.Errorf("Batch.Leads = %d лидов, хочу %d", len(b.Leads), len(leads))
	}
	if len(b.Slugs) != len(leads) {
		t.Fatalf("Batch.Slugs = %d записей, хочу %d", len(b.Slugs), len(leads))
	}
	if base := filepath.Base(b.ZipPath); !regexp.MustCompile(`^leads-\d{4}-\d{2}-\d{2}-.+\.zip$`).MatchString(base) {
		t.Errorf("имя zip = %q, хочу leads-YYYY-MM-DD-<batch>.zip", base)
	}

	files := readZipFiles(t, b.ZipPath)
	for _, name := range []string{"summary.json", "leads.csv", "leads.jsonl", "site_briefs.jsonl"} {
		if files[name] == nil {
			t.Errorf("в zip нет %s", name)
		}
	}
	for _, l := range leads {
		slug, ok := b.Slugs[l.Fingerprint]
		if !ok || slug == "" {
			t.Fatalf("Batch.Slugs[%s] пуст", l.Fingerprint)
		}
		name := "leads/" + slug + ".json"
		if files[name] == nil {
			t.Errorf("в zip нет %s", name)
			continue
		}
		if !strings.Contains(name, "/") {
			t.Errorf("путь в zip без прямых слэшей: %q", name)
		}
		var doc map[string]json.RawMessage
		if err := json.Unmarshal(zipBytes(t, files[name]), &doc); err != nil {
			t.Fatalf("%s: разбор JSON: %v", name, err)
		}
		if doc["lead"] == nil || doc["brief"] == nil {
			t.Errorf("%s: нет ключей lead и brief", name)
		}
		var lead export.JSONLead
		if err := json.Unmarshal(doc["lead"], &lead); err != nil {
			t.Errorf("%s: lead: %v", name, err)
		}
		if lead.ID != l.ID {
			t.Errorf("%s: lead.id = %d, хочу %d", name, lead.ID, l.ID)
		}
		var brief export.Brief
		if err := json.Unmarshal(doc["brief"], &brief); err != nil {
			t.Errorf("%s: brief: %v", name, err)
		}
		if brief.Name != l.Name || brief.City != city {
			t.Errorf("%s: brief.name/city = %q/%q, хочу %q/%q", name, brief.Name, brief.City, l.Name, city)
		}
	}

	// CSV/JSONL/brief — ровно те же байты, что пишут функции экспорта.
	want := []struct {
		name  string
		write func(io.Writer) error
	}{
		{"leads.csv", func(w io.Writer) error { return export.WriteLeadsCSV(w, leads) }},
		{"leads.jsonl", func(w io.Writer) error { return export.WriteLeadsJSONL(w, leads) }},
		{"site_briefs.jsonl", func(w io.Writer) error { return export.WriteBriefsJSONL(w, leads, city) }},
	}
	for _, c := range want {
		var buf bytes.Buffer
		if err := c.write(&buf); err != nil {
			t.Fatalf("%s: запись в буфер: %v", c.name, err)
		}
		if got := zipBytes(t, files[c.name]); !bytes.Equal(got, buf.Bytes()) {
			t.Errorf("%s: байты в zip (%d) и у export.Write* (%d) различаются", c.name, len(got), buf.Len())
		}
	}

	// summary.json: дата, batch_id, run_id, число выбранных и remaining.
	var sum struct {
		Date      string `json:"date"`
		BatchID   string `json:"batch_id"`
		RunID     int64  `json:"run_id"`
		Selected  int    `json:"selected"`
		Remaining int    `json:"remaining"`
	}
	if err := json.Unmarshal(zipBytes(t, files["summary.json"]), &sum); err != nil {
		t.Fatalf("summary.json: разбор: %v", err)
	}
	if sum.Date != now.Format("2006-01-02") {
		t.Errorf("summary.date = %q, хочу %q", sum.Date, now.Format("2006-01-02"))
	}
	if sum.BatchID != b.ID {
		t.Errorf("summary.batch_id = %q, хочу %q", sum.BatchID, b.ID)
	}
	if sum.RunID != run.ID {
		t.Errorf("summary.run_id = %d, хочу %d", sum.RunID, run.ID)
	}
	if sum.Selected != len(leads) {
		t.Errorf("summary.selected = %d, хочу %d", sum.Selected, len(leads))
	}
	if sum.Remaining != 5 {
		t.Errorf("summary.remaining = %d, хочу 5", sum.Remaining)
	}
}

// readZipFiles — содержимое zip по именам (только файлы, без каталогов).
func readZipFiles(t *testing.T, path string) map[string]*zip.File {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("zip.OpenReader(%s): %v", path, err)
	}
	t.Cleanup(func() { zr.Close() })
	out := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		if !f.FileInfo().IsDir() {
			out[f.Name] = f
		}
	}
	return out
}

// zipBytes — распакованные байты файла из zip.
func zipBytes(t *testing.T, f *zip.File) []byte {
	t.Helper()
	if f == nil {
		t.Fatal("zipBytes: файл не найден")
	}
	rc, err := f.Open()
	if err != nil {
		t.Fatalf("%s: открытие: %v", f.Name, err)
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("%s: чтение: %v", f.Name, err)
	}
	return b
}

// TestBuildBatchPrunesOldZips — после успешной сборки: zip старше 30 дней
// удаляется, свежих остаётся не больше 30 (включая только что собранный).
func TestBuildBatchPrunesOldZips(t *testing.T) {
	now := time.Date(2026, 12, 12, 6, 0, 0, 0, time.UTC)
	lead := store.Lead{ID: 1, Name: "Лид", Fingerprint: "abcdef0123456789"}
	cases := []struct {
		name      string
		fresh     int
		old       int
		wantFiles int
	}{
		{name: "старые удаляются", fresh: 0, old: 20, wantFiles: 1},
		{name: "свежих не больше 30", fresh: 35, old: 0, wantFiles: 30},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			outDir := filepath.Join(t.TempDir(), "batches")
			if err := os.MkdirAll(outDir, 0o755); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < c.fresh; i++ {
				makeDummyZip(t, outDir, fmt.Sprintf("leads-fresh-%02d.zip", i), now.Add(-time.Hour))
			}
			for i := 0; i < c.old; i++ {
				makeDummyZip(t, outDir, fmt.Sprintf("leads-old-%02d.zip", i), now.Add(-40*24*time.Hour))
			}

			if _, err := BuildBatch(outDir, []store.Lead{lead}, 0, nil, "Казань", now); err != nil {
				t.Fatalf("BuildBatch: %v", err)
			}

			entries, err := os.ReadDir(outDir)
			if err != nil {
				t.Fatalf("ReadDir: %v", err)
			}
			zips := 0
			for _, e := range entries {
				if strings.HasSuffix(e.Name(), ".zip") {
					zips++
				}
			}
			if zips != c.wantFiles {
				t.Errorf("в outDir %d zip, хочу %d", zips, c.wantFiles)
			}
			if _, err := os.Stat(filepath.Join(outDir, "leads-old-00.zip")); !os.IsNotExist(err) {
				t.Errorf("старый zip не удалён (stat: %v)", err)
			}
		})
	}
}

// makeDummyZip — пустой файл с именем zip и заданным временем изменения:
// уборке достаточно имени и mtime.
func makeDummyZip(t *testing.T, dir, name string, mod time.Time) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mod, mod); err != nil {
		t.Fatal(err)
	}
}
