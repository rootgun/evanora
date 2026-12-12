// Сборка zip-партии (веха M3 плана «Доставка лидов в Telegram»): временный
// каталог с файлами §7.3, архивирование с прямыми слэшами, имя
// leads-YYYY-MM-DD-<batch>.zip и уборка старых архивов.
package notify

import (
	"archive/zip"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"evanora/parser/v2/internal/export"
	"evanora/parser/v2/internal/store"
)

// batchRetention — срок хранения zip-партий в outDir.
const batchRetention = 30 * 24 * time.Hour

// batchMaxFiles — сколько zip-партий держать в outDir (включая новую).
const batchMaxFiles = 30

// Batch — собранная партия: id, путь к zip, выбранные лиды, slug по
// fingerprint и число оставшихся в очереди (R7).
type Batch struct {
	ID        string
	ZipPath   string
	Leads     []store.Lead
	Slugs     map[string]string
	Remaining int
}

// batchSummary — summary.json партии (TELEGRAM-DELIVERY-DESIGN §7.3):
// дата, batch_id, run_id, сколько выбрано и осталось.
type batchSummary struct {
	Date      string `json:"date"`
	BatchID   string `json:"batch_id"`
	RunID     int64  `json:"run_id"`
	Selected  int    `json:"selected"`
	Remaining int    `json:"remaining"`
}

// leadDoc — leads/<slug>.json: пара lead + brief.
type leadDoc struct {
	Lead  export.JSONLead `json:"lead"`
	Brief export.Brief    `json:"brief"`
}

// BuildBatch собирает zip-партию в outDir: summary.json, leads.csv,
// leads.jsonl, site_briefs.jsonl и leads/<slug>.json. run может быть nil
// (прогонов ещё не было) — тогда run_id в summary равен 0. После успешной
// сборки убирает zip старше 30 дней и оставляет не больше 30 файлов.
func BuildBatch(outDir string, leads []store.Lead, remaining int, run *store.Run, city string, now time.Time) (*Batch, error) {
	id, err := newBatchID(now)
	if err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp("", "notifier-batch-*")
	if err != nil {
		return nil, fmt.Errorf("партия: временный каталог: %w", err)
	}
	defer os.RemoveAll(tmp)

	var runID int64
	if run != nil {
		runID = run.ID
	}
	slugs := make(map[string]string, len(leads))
	if err := writeBatchFiles(tmp, leads, city, id, runID, remaining, now, slugs); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("партия: mkdir %s: %w", outDir, err)
	}
	zipPath := filepath.Join(outDir, "leads-"+now.Format("2006-01-02")+"-"+id+".zip")
	if err := writeZip(zipPath, tmp); err != nil {
		return nil, err
	}
	pruneOldZips(outDir, now, filepath.Base(zipPath))

	return &Batch{ID: id, ZipPath: zipPath, Leads: leads, Slugs: slugs, Remaining: remaining}, nil
}

// newBatchID — id партии (R5): время запуска до секунд плюс короткий
// случайный суффикс, уникальность в пределах запусков.
func newBatchID(now time.Time) (string, error) {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("партия: batch id: %w", err)
	}
	return now.Format("20060102-150405") + "-" + hex.EncodeToString(b[:]), nil
}

// writeBatchFiles пишет файлы партии во временный каталог dir и заполняет
// slugs (fingerprint → slug).
func writeBatchFiles(dir string, leads []store.Lead, city, batchID string, runID int64, remaining int, now time.Time, slugs map[string]string) error {
	if err := writeFileAt(filepath.Join(dir, "leads.csv"), func(w io.Writer) error {
		return export.WriteLeadsCSV(w, leads)
	}); err != nil {
		return fmt.Errorf("партия: leads.csv: %w", err)
	}
	if err := writeFileAt(filepath.Join(dir, "leads.jsonl"), func(w io.Writer) error {
		return export.WriteLeadsJSONL(w, leads)
	}); err != nil {
		return fmt.Errorf("партия: leads.jsonl: %w", err)
	}
	if err := writeFileAt(filepath.Join(dir, "site_briefs.jsonl"), func(w io.Writer) error {
		return export.WriteBriefsJSONL(w, leads, city)
	}); err != nil {
		return fmt.Errorf("партия: site_briefs.jsonl: %w", err)
	}

	leadsDir := filepath.Join(dir, "leads")
	if err := os.MkdirAll(leadsDir, 0o755); err != nil {
		return fmt.Errorf("партия: mkdir leads: %w", err)
	}
	for _, l := range leads {
		slug := Slug(l)
		slugs[l.Fingerprint] = slug
		path := filepath.Join(leadsDir, slug+".json")
		if err := writeLeadDoc(path, l, city); err != nil {
			return fmt.Errorf("партия: %s: %w", path, err)
		}
	}

	sum := batchSummary{
		Date: now.Format("2006-01-02"), BatchID: batchID, RunID: runID,
		Selected: len(leads), Remaining: remaining,
	}
	if err := writeJSONFile(filepath.Join(dir, "summary.json"), sum); err != nil {
		return fmt.Errorf("партия: summary.json: %w", err)
	}
	return nil
}

// writeLeadDoc пишет leads/<slug>.json: lead и brief без HTML-эскейпов,
// с отступом 2 (как остальные JSON-файлы экспорта).
func writeLeadDoc(path string, l store.Lead, city string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(leadDoc{Lead: export.LeadJSON(l), Brief: export.LeadBrief(l, city)}); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// writeJSONFile пишет JSON с отступом 2 и без HTML-эскейпов.
func writeJSONFile(path string, v any) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// writeFileAt создаёт файл path и пишет в него через write.
func writeFileAt(path string, write func(io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := write(f); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// writeZip упаковывает каталог srcDir в zip path: имена файлов — с прямыми
// слэшами, каталоги отдельными записями не пишутся. При ошибке неполный
// архив удаляется.
func writeZip(path, srcDir string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("zip: создать %s: %w", path, err)
	}
	zw := zip.NewWriter(f)
	err = filepath.WalkDir(srcDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(srcDir, p)
		if err != nil {
			return err
		}
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(w, in)
		return err
	})
	if closeErr := zw.Close(); err == nil {
		err = closeErr
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		return fmt.Errorf("zip: %s: %w", path, err)
	}
	return nil
}

// pruneOldZips — best effort уборка outDir: удаляет zip старше
// batchRetention и оставляет не больше batchMaxFiles (keep не трогается).
// Ошибки уборки партию не роняют: zip уже собран.
func pruneOldZips(dir string, now time.Time, keep string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	type zipFile struct {
		name string
		mod  time.Time
	}
	old := make([]zipFile, 0, len(entries))
	cutoff := now.Add(-batchRetention)
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "leads-") || !strings.HasSuffix(e.Name(), ".zip") {
			continue
		}
		if e.Name() == keep {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			os.Remove(filepath.Join(dir, e.Name()))
			continue
		}
		old = append(old, zipFile{name: e.Name(), mod: info.ModTime()})
	}
	excess := len(old) + 1 - batchMaxFiles // +1 — только что собранный zip
	if excess <= 0 {
		return
	}
	sort.Slice(old, func(i, j int) bool { return old[i].mod.Before(old[j].mod) })
	for _, z := range old[:excess] {
		os.Remove(filepath.Join(dir, z.name))
	}
}
