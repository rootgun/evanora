// Тесты WriteAll (Ф5, V2-SPEC §7): единая точка порога (Review Focus №1),
// наборы файлов как postproc, сортировка tier (score DESC, id ASC),
// summary.json — порядок ключей §7, files — 12 имён в эталонном порядке
// (R7), sent_tg=0 (R11), пустой прогон — все 13 файлов с нулями.
package export

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"evanora/parser/v2/internal/store"
	"evanora/parser/v2/internal/threshold"
)

// objectKeys — порядок ключей верхнего уровня JSON-объекта (потоковый
// разбор: карта порядок не хранит).
func objectKeys(t *testing.T, raw string) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		t.Fatalf("ожидался JSON-объект, получено %v", tok)
	}
	var keys []string
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			t.Fatalf("ключ: %v", err)
		}
		key, ok := keyTok.(string)
		if !ok {
			t.Fatalf("ключ не строка: %v", keyTok)
		}
		keys = append(keys, key)
		var skip any
		if err := dec.Decode(&skip); err != nil {
			t.Fatalf("значение ключа %q: %v", key, err)
		}
	}
	if _, err := dec.Token(); err != nil { // закрывающая скобка
		t.Fatalf("конец объекта: %v", err)
	}
	return keys
}

// writeallFixture — 4 passing-лида + 1 ниже порога: A×2 с равным score
// (сортировка id ASC), B с телефоном, single без телефона.
func writeallFixture() (Input, []store.Lead) {
	at := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	mk := func(id int64, name string, tier string, phone string, kind string,
		rating float64, reviews int, score float64) store.Lead {
		return store.Lead{
			ID: id, RunID: 7, Kind: kind, Name: name, Niche: "кофейни",
			Phone: phone, Rating: rating, Reviews: reviews,
			Score: score, Value: score - 5, Tier: tier, Why: "w",
			HasPhone: phone != "", Fingerprint: name,
			CreatedAt: at, Solvency: score - 5, SolvencyWhy: "итог",
		}
	}
	leads := []store.Lead{
		mk(1, "Альфа", "A", "7901", "chain", 5, 59, 97.8),
		mk(2, "Бета", "A", "7902", "chain", 4.9, 61, 97.8),
		mk(3, "Гамма", "B", "7903", "chain", 4.5, 60, 90),
		mk(4, "Дельта", "C", "", "single", 4.5, 60, 80),
		mk(5, "Эпсилон", "C", "7905", "single", 3, 10, 50), // ниже порога
	}
	in := Input{
		Run: store.Run{
			City: "Казань", Status: "finished", StartedAt: at,
			FinishedAt: ptrTime(time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)),
		},
		Limits: Limits{MinReviews: 50, MinRating: 4.0},
		Leads:  leads,
		Errors: []store.ErrorRow{{
			Stage: "list", Source: "yandex", Ref: "кафе@район#3",
			Message: "fetch after retries: http 502", CreatedAt: at,
		}},
		Ambiguous: []store.AmbiguousRow{{
			YandexName: "Шоколад", YandexURL: "https://yandex.ru/maps/org/y1",
			TwogisName: "Шоколад", TwogisURL: "https://2gis.ru/kazan/t1",
			Confidence: 0.72, Method: "name+near",
		}},
		Orgs:        store.OrgCounts{Total: 3, Yandex: 2, Twogis: 1, Details: 1},
		PendingJobs: 2, FailedJobs: 1,
	}
	return in, leads
}

// TestWriteAll — порог, наборы, сортировка тира, summary (§7).
func TestWriteAll(t *testing.T) {
	dir := t.TempDir()
	in, _ := writeallFixture()
	rep, err := WriteAll(dir, in)
	if err != nil {
		t.Fatalf("WriteAll: %v", err)
	}

	// Все 13 файлов существуют.
	for _, name := range FileNames {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("нет файла %s: %v", name, err)
		}
	}

	// Report.Files — строки данных (без шапки).
	wantFiles := map[string]int{
		"leads.csv": 3, "tier_a.csv": 2, "tier_b.csv": 1, "tier_c.csv": 0,
		"single_source.csv": 0, "incomplete.csv": 1, "all_leads.csv": 4,
		"leads.jsonl": 4, "leads.json": 3, "site_briefs.jsonl": 3,
		"errors.csv": 1, "ambiguous.csv": 1,
	}
	if !reflect.DeepEqual(rep.Files, wantFiles) {
		t.Errorf("Report.Files:\n  %v\nожидалось:\n  %v", rep.Files, wantFiles)
	}

	// Единая точка порога: Эпсилон (10 отзывов, рейтинг 3) не в одном файле.
	wantExcluded := map[string]int{
		threshold.RejectReason(10, 3, 50, 4): 1,
	}
	if !reflect.DeepEqual(rep.Excluded, wantExcluded) {
		t.Errorf("Report.Excluded:\n  %v\nожидалось:\n  %v", rep.Excluded, wantExcluded)
	}

	// tier_a.csv: 2 строки, равный score → id ASC (Альфа, Бета).
	rows := readCSVRowsBOM(t, filepath.Join(dir, "tier_a.csv"))
	if len(rows) != 3 {
		t.Fatalf("tier_a.csv строк = %d, хочу 3 (шапка + 2)", len(rows))
	}
	if rows[1][0] != "Альфа" || rows[2][0] != "Бета" {
		t.Errorf("порядок tier_a: %s, %s — хочу Альфа, Бета", rows[1][0], rows[2][0])
	}

	// single_source.csv — только kind=single С телефоном (Дельта без телефона
	// не попадает: пусто, кроме шапки).
	rows = readCSVRowsBOM(t, filepath.Join(dir, "single_source.csv"))
	if len(rows) != 1 {
		t.Fatalf("single_source.csv строк = %d, хочу 1 (только шапка)", len(rows))
	}

	// incomplete.csv — passing без телефона (Дельта).
	rows = readCSVRowsBOM(t, filepath.Join(dir, "incomplete.csv"))
	if len(rows) != 2 || rows[1][0] != "Дельта" {
		t.Fatalf("incomplete.csv: %d строк, первая %v — хочу Дельта", len(rows)-1, rows[1:])
	}

	// leads.jsonl — все passing (4), лид ниже порога не попал.
	jsonl := string(readRaw(t, filepath.Join(dir, "leads.jsonl")))
	if n := strings.Count(jsonl, "\n"); n != 4 {
		t.Errorf("leads.jsonl строк = %d, хочу 4", n)
	}
	if strings.Contains(jsonl, "Эпсилон") {
		t.Errorf("лид ниже порога попал в leads.jsonl")
	}

	// summary.json: порядок ключей §7, значения, files — эталонный порядок.
	raw := string(readRaw(t, filepath.Join(dir, "summary.json")))
	if got := objectKeys(t, raw); !reflect.DeepEqual(got,
		[]string{"city", "status", "started_at", "finished_at", "stats", "files"}) {
		t.Errorf("ключи summary = %v", got)
	}
	var sum map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &sum); err != nil {
		t.Fatalf("разбор summary: %v", err)
	}
	if got := objectKeys(t, string(sum["stats"])); !reflect.DeepEqual(got,
		[]string{"orgs", "orgs_yandex", "orgs_2gis", "details", "leads",
			"incomplete", "single", "tier_a", "tier_b", "tier_c", "sent_tg",
			"pending_jobs", "failed_jobs"}) {
		t.Errorf("ключи stats = %v", got)
	}
	var stats map[string]int
	if err := json.Unmarshal(sum["stats"], &stats); err != nil {
		t.Fatalf("разбор stats: %v", err)
	}
	wantStats := map[string]int{
		"orgs": 3, "orgs_yandex": 2, "orgs_2gis": 1, "details": 1,
		"leads": 4, "incomplete": 1, "single": 1, "tier_a": 2, "tier_b": 1,
		"tier_c": 0, "sent_tg": 0, "pending_jobs": 2, "failed_jobs": 1,
	}
	if !reflect.DeepEqual(stats, wantStats) {
		t.Errorf("stats:\n  %v\nожидалось:\n  %v", stats, wantStats)
	}
	var files []string
	if err := json.Unmarshal(sum["files"], &files); err != nil {
		t.Fatalf("разбор files: %v", err)
	}
	wantOrder := []string{
		"leads.csv", "tier_a.csv", "tier_b.csv", "tier_c.csv",
		"single_source.csv", "incomplete.csv", "all_leads.csv",
		"leads.jsonl", "leads.json", "site_briefs.jsonl",
		"errors.csv", "ambiguous.csv",
	}
	if !reflect.DeepEqual(files, wantOrder) {
		t.Errorf("files:\n  %v\nожидалось:\n  %v", files, wantOrder)
	}
	if !strings.Contains(raw, `"started_at": "2026-12-01T08:00:00Z"`) ||
		!strings.Contains(raw, `"finished_at": "2026-12-01T09:00:00Z"`) {
		t.Errorf("started_at/finished_at не RFC3339: %s", raw)
	}
}

// TestWriteAllEmptyRun — пустой прогон: все 13 файлов, CSV — только шапка,
// leads.json — «[]», jsonl/briefs пусты, summary — нули, finished_at null.
func TestWriteAllEmptyRun(t *testing.T) {
	dir := t.TempDir()
	in := Input{
		Run: store.Run{
			City: "Казань", Status: "running",
			StartedAt: time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC),
		},
		Limits: Limits{MinReviews: 50, MinRating: 4.0},
	}
	rep, err := WriteAll(dir, in)
	if err != nil {
		t.Fatalf("WriteAll: %v", err)
	}

	for _, name := range FileNames {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("нет файла %s: %v", name, err)
		}
	}

	// Лидовые CSV — только шапка; errors/ambiguous — BOM + шапка.
	leadsCSV := string(readRaw(t, filepath.Join(dir, "leads.csv")))
	if leadsCSV != strings.Join(CSVHeader, ";")+"\n" {
		t.Errorf("leads.csv = %q", leadsCSV)
	}
	for name, header := range map[string]string{
		"errors.csv":    "stage;source;ref;message;created_at",
		"ambiguous.csv": "yandex_name;yandex_phone;yandex_url;2gis_name;2gis_phone;2gis_url;confidence;method",
	} {
		raw := readRaw(t, filepath.Join(dir, name))
		if !strings.HasPrefix(string(raw), string(wantBOM)+header+"\n") {
			t.Errorf("%s = %q — хочу BOM + шапка", name, raw)
		}
	}

	if got := string(readRaw(t, filepath.Join(dir, "leads.json"))); got != "[]\n" {
		t.Errorf("leads.json = %q, хочу \"[]\\n\"", got)
	}
	if got := readRaw(t, filepath.Join(dir, "leads.jsonl")); len(got) != 0 {
		t.Errorf("leads.jsonl не пуст: %q", got)
	}

	raw := string(readRaw(t, filepath.Join(dir, "summary.json")))
	if !strings.Contains(raw, `"finished_at": null`) {
		t.Errorf("finished_at не null: %s", raw)
	}
	var sum struct {
		Stats map[string]int `json:"stats"`
		Files []string       `json:"files"`
	}
	if err := json.Unmarshal([]byte(raw), &sum); err != nil {
		t.Fatalf("разбор summary: %v", err)
	}
	for _, v := range sum.Stats {
		if v != 0 {
			t.Errorf("stats не нули: %v", sum.Stats)
			break
		}
	}
	if len(sum.Files) != 12 {
		t.Errorf("files = %d имён, хочу 12", len(sum.Files))
	}
	if len(rep.Excluded) != 0 || len(rep.Files) != 12 {
		t.Errorf("Report: Files %v, Excluded %v", rep.Files, rep.Excluded)
	}
}
