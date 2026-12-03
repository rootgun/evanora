// Тесты команды export (export.go, §11): resolveRun → выборки прогона
// → WriteAll (13 файлов) → сводка в stderr. Temp-БД + конфиг-фикстура
// в t.TempDir(); второго источника сети нет — экспорт чистое чтение БД.
package cli

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"evanora/parser/v2/internal/store"
)

// exportFiles — все 13 файлов WriteAll (§7), включая summary.json.
var exportFiles = []string{
	"leads.csv", "tier_a.csv", "tier_b.csv", "tier_c.csv",
	"single_source.csv", "incomplete.csv", "all_leads.csv",
	"leads.jsonl", "leads.json", "site_briefs.jsonl",
	"errors.csv", "ambiguous.csv", "summary.json",
}

// readExportDir читает все файлы каталога в map «имя → содержимое».
func readExportDir(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir %s: %v", dir, err)
	}
	out := map[string]string{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("ReadFile %s: %v", e.Name(), err)
		}
		out[e.Name()] = string(b)
	}
	return out
}

// seedExportFixture наполняет temp-БД под export-тест: прогон, 2 орга,
// ambiguous-матч, лида passing (Tier A, с телефоном) + лида ниже порога,
// ошибка fetch, джобы pending=2/failed=1. Возвращает store.
func seedExportFixture(t *testing.T, dbPath string) *store.Store {
	t.Helper()
	s, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	runID, err := s.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	orgs := []store.Org{
		{RunID: runID, Source: "yandex", SourceID: "y1", Name: "Шоколад",
			NameNorm: "шоколад", CardURL: "https://yandex.ru/maps/org/y1", Rating: 4.8, Reviews: 100},
		{RunID: runID, Source: "2gis", SourceID: "t1", Name: "Шоколад",
			NameNorm: "шоколад", CardURL: "https://2gis.ru/test/t1", Rating: 4.7, Reviews: 41},
	}
	for i, o := range orgs {
		if err := s.UpsertOrg(o); err != nil {
			t.Fatalf("UpsertOrg %d: %v", i, err)
		}
	}
	if err := s.UpsertMatch(store.Match{
		YandexOrgID: 1, TwogisOrgID: 2, Confidence: 0.5, Method: "name", Status: "ambiguous",
	}); err != nil {
		t.Fatalf("UpsertMatch: %v", err)
	}

	leads := []store.Lead{
		{RunID: runID, Kind: "pair", Name: "Шоколад", Phone: "78432911011",
			Rating: 4.8, Reviews: 100, SiteYandex: true, HasPhone: true,
			Tier: "A", Fingerprint: "fp-a"},
		{RunID: runID, Kind: "single", Name: "Мелочь",
			Rating: 4.9, Reviews: 0, Fingerprint: "fp-low"}, // ниже порога (0 < 1)
	}
	for i, l := range leads {
		if err := s.UpsertLead(l); err != nil {
			t.Fatalf("UpsertLead %d: %v", i, err)
		}
	}

	if err := s.AddError("list", "yandex", "кафе#1", "fetch after retries: http 502"); err != nil {
		t.Fatalf("AddError: %v", err)
	}

	// Джобы: 3 pending, один из них переводим в failed → pending=2/failed=1.
	jobs := []store.Job{
		{Kind: store.KindList, Source: "yandex", Ref: "кафе#1"},
		{Kind: store.KindList, Source: "yandex", Ref: "кафе#2"},
		{Kind: store.KindList, Source: "2gis", Ref: "кафе#1"},
	}
	if _, err := s.EnqueueJobs(runID, jobs); err != nil {
		t.Fatalf("EnqueueJobs: %v", err)
	}
	j, ok, err := s.ClaimNextJob(runID)
	if err != nil || !ok {
		t.Fatalf("ClaimNextJob: ok=%v err=%v", ok, err)
	}
	if err := s.FailJob(j.ID, "fetch after retries: http 502"); err != nil {
		t.Fatalf("FailJob: %v", err)
	}
	return s
}

// TestExportCreates13Files — cmdExport через run(): код 0, stdout пуст,
// в export_dir 13 файлов, в stderr сводка (имена файлов).
func TestExportCreates13Files(t *testing.T) {
	configPath, dbPath, exportDir := writeFixtures(t)
	seedExportFixture(t, dbPath)

	code, stdout, stderr := runCLI("export", "-config", configPath)
	if code != 0 {
		t.Fatalf("код = %d, ожидалось 0; stderr: %q", code, stderr)
	}
	if stdout != "" {
		t.Errorf("stdout должен быть пуст, получено %q", stdout)
	}
	for _, name := range exportFiles {
		if _, err := os.Stat(filepath.Join(exportDir, name)); err != nil {
			t.Errorf("файл %s не создан: %v", name, err)
		}
	}
	if !strings.Contains(stderr, "leads.csv") {
		t.Errorf("в сводке нет leads.csv: %q", stderr)
	}
	if !strings.Contains(stderr, "errors.csv") {
		t.Errorf("в сводке нет errors.csv: %q", stderr)
	}
}

// TestExportIdempotent — повторный export перезаписывает те же файлы
// (идемпотентность WriteAll): содержимое каталога не меняется.
func TestExportIdempotent(t *testing.T) {
	configPath, dbPath, exportDir := writeFixtures(t)
	seedExportFixture(t, dbPath)

	if code, _, _ := runCLI("export", "-config", configPath); code != 0 {
		t.Fatalf("первый export: код = %d, ожидалось 0", code)
	}
	before := readExportDir(t, exportDir)
	if len(before) != len(exportFiles) {
		t.Fatalf("файлов после первого экспорта = %d, хочу %d", len(before), len(exportFiles))
	}

	if code, _, _ := runCLI("export", "-config", configPath); code != 0 {
		t.Fatalf("второй export: код = %d, ожидалось 0", code)
	}
	after := readExportDir(t, exportDir)
	if len(after) != len(before) {
		t.Fatalf("файлов после повтора = %d, хочу %d (дублей нет)", len(after), len(before))
	}
	for name, want := range before {
		got, ok := after[name]
		if !ok {
			t.Errorf("файл %s исчез при повторном экспорте", name)
			continue
		}
		if got != want {
			t.Errorf("содержимое %s изменилось при повторном экспорте", name)
		}
	}
}

// TestExportNoRuns — прогонов нет: код 1, ошибка «прогонов нет».
func TestExportNoRuns(t *testing.T) {
	configPath, _, _ := writeFixtures(t)

	code, stdout, stderr := runCLI("export", "-config", configPath)
	if code != exitFail {
		t.Fatalf("код = %d, ожидалось %d", code, exitFail)
	}
	if stdout != "" {
		t.Errorf("stdout должен быть пуст, получено %q", stdout)
	}
	if !strings.Contains(stderr, "прогонов нет") {
		t.Errorf("в stderr нет «прогонов нет»: %q", stderr)
	}
}

// TestExportRunFlag — -run N: экспорт по указанному прогону; неизвестный
// id — код 1.
func TestExportRunFlag(t *testing.T) {
	configPath, dbPath, exportDir := writeFixtures(t)
	s := seedExportFixture(t, dbPath)

	// Второй (пустой) прогон: экспорт по нему — файлы пустые, но 13 есть.
	second, err := s.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun 2: %v", err)
	}
	code, _, stderr := runCLI("export", "-config", configPath, "-run", strconv.Itoa(int(second)))
	if code != 0 {
		t.Fatalf("export -run %d: код = %d; stderr: %q", second, code, stderr)
	}
	if _, err := os.Stat(filepath.Join(exportDir, "leads.csv")); err != nil {
		t.Errorf("leads.csv не создан: %v", err)
	}

	code, _, _ = runCLI("export", "-config", configPath, "-run", "999")
	if code != exitFail {
		t.Errorf("export -run 999: код = %d, ожидалось %d", code, exitFail)
	}
}
