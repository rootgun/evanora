// Тесты CSV-писателей (Ф5, V2-SPEC §7, RECON §9): форматы float-колонок,
// join-массивы, nil-хвост (last_review_at/branch_count), BOM ровно в
// errors.csv/ambiguous.csv (и НЕ в лидовых), LF-концы, шапки дословно.
package export

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"evanora/parser/v2/internal/store"
)

// wantBOM — U+FEFF в байтах (RECON §9); по §7 только в errors/ambiguous.
var wantBOM = []byte{0xEF, 0xBB, 0xBF}

// readRaw читает файл целиком (для проверок BOM/CR).
func readRaw(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}

// readCSVRowsBOM читает CSV с разделителем ';' (encoding/csv — как эталон),
// срезая BOM перед шапкой, если он есть.
func readCSVRowsBOM(t *testing.T, path string) [][]string {
	t.Helper()
	raw := readRaw(t, path)
	if bytes.HasPrefix(raw, wantBOM) {
		raw = raw[3:]
	}
	r := csv.NewReader(bytes.NewReader(raw))
	r.Comma = ';'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return rows
}

// TestFmtFloats — форматы float-колонок §7 (Review Focus №2): %.1f у
// rating/score/value/solvency, %.2f у confidence — каждая колонка пинится
// значением-эталоном.
func TestFmtFloats(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"rating 5.0", fmtF1(5.0), "5.0"},
		{"score 97.8", fmtF1(97.8), "97.8"},
		{"value 92", fmtF1(92), "92.0"},
		{"solvency 91.4", fmtF1(91.4), "91.4"},
		{"confidence 0.93", fmtF2(0.93), "0.93"},
		{"confidence 1", fmtF2(1), "1.00"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %q, хочу %q", c.name, c.got, c.want)
		}
	}
}

// TestWriteLeadsCSV — шапка CSVHeader (24), строка лида по §7 (join ", ",
// %.1f/%.2f, site 0/1), nil-хвост пустыми строками, LF-концы, BOM НЕТ.
func TestWriteLeadsCSV(t *testing.T) {
	dir := t.TempDir()
	lastReview := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	branches := 3
	full := store.Lead{
		Kind: "single", Name: "Шоколад", Niche: "кофейни",
		Categories: []string{"кофе", "десерты"},
		Socials:    []string{"https://t.me/x", "https://vk.com/y"},
		Bookings:   []string{"https://booking.example"},
		Address:    "ул. Баумана, 1", Phone: "78432911016",
		Rating: 5.0, Reviews: 59,
		SiteYandex: true, Site2gis: false,
		YandexURL:  "https://yandex.ru/maps/org/1",
		Confidence: 0.93, Score: 97.8, Value: 92,
		Tier: "A", Why: "solvency 97.8/115",
		HasPhone: true, Fingerprint: "aa11",
		Solvency: 91.4, SolvencyWhy: "итог",
		LastReviewAt: &lastReview, BranchCount: &branches,
	}
	minimal := store.Lead{Name: "Минимал", Kind: "single", Fingerprint: "bb22"}

	path := filepath.Join(dir, "leads.csv")
	if err := writeLeadsCSV(path, []store.Lead{full, minimal}); err != nil {
		t.Fatalf("writeLeadsCSV: %v", err)
	}

	rows := readCSVRowsBOM(t, path)
	if len(rows) != 3 {
		t.Fatalf("строк = %d, хочу 3 (шапка + 2)", len(rows))
	}
	if got := strings.Join(rows[0], ";"); got != strings.Join(CSVHeader, ";") {
		t.Errorf("шапка не совпадает с CSVHeader:\n  %s", got)
	}
	want := []string{
		"Шоколад", "кофейни", "кофе, десерты", "ул. Баумана, 1", "",
		"78432911016", "https://t.me/x, https://vk.com/y", "https://booking.example",
		"5.0", "59", "A", "solvency 97.8/115", "1", "0",
		"https://yandex.ru/maps/org/1", "", "0.93", "97.8", "92.0", "single",
		"91.4", "итог", lastReview.UTC().Format(time.RFC3339), "3",
	}
	if !reflect.DeepEqual(rows[1], want) {
		t.Errorf("строка лида:\n  %q\nожидалось:\n  %q", rows[1], want)
	}
	tail := rows[2]
	if len(tail) != 24 {
		t.Fatalf("len строки = %d, хочу 24", len(tail))
	}
	if tail[22] != "" || tail[23] != "" {
		t.Errorf("nil-хвост: %q/%q, хочу ''/''", tail[22], tail[23])
	}

	// LF-концы и отсутствие BOM в лидовом CSV (§7).
	raw := readRaw(t, path)
	if bytes.Contains(raw, []byte("\r")) {
		t.Errorf("leads.csv содержит CR — нужен LF")
	}
	if bytes.HasPrefix(raw, wantBOM) {
		t.Errorf("leads.csv начинается с BOM — BOM должен быть только в errors/ambiguous")
	}
}

// TestWriteErrorsCSV — BOM EF BB BF перед шапкой stage;source;ref;message;
// created_at (дословно), created_at RFC3339, LF-концы.
func TestWriteErrorsCSV(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 1, 10, 30, 0, 0, time.UTC)
	path := filepath.Join(dir, "errors.csv")
	if err := writeErrorsCSV(path, []store.ErrorRow{
		{Stage: "list", Source: "yandex", Ref: "кафе@район#3",
			Message: "fetch after retries: http 502", CreatedAt: at},
	}); err != nil {
		t.Fatalf("writeErrorsCSV: %v", err)
	}

	raw := readRaw(t, path)
	if !bytes.HasPrefix(raw, wantBOM) {
		t.Errorf("errors.csv: нет BOM EF BB BF, первые байты % x", raw[:3])
	}
	if bytes.Contains(raw, []byte("\r")) {
		t.Errorf("errors.csv содержит CR — нужен LF")
	}

	rows := readCSVRowsBOM(t, path)
	if len(rows) != 2 {
		t.Fatalf("строк = %d, хочу 2 (шапка + 1)", len(rows))
	}
	if got := strings.Join(rows[0], ";"); got != "stage;source;ref;message;created_at" {
		t.Errorf("шапка errors.csv = %q", got)
	}
	want := []string{"list", "yandex", "кафе@район#3",
		"fetch after retries: http 502", at.UTC().Format(time.RFC3339)}
	if !reflect.DeepEqual(rows[1], want) {
		t.Errorf("строка ошибки:\n  %q\nожидалось:\n  %q", rows[1], want)
	}
}

// TestWriteAmbiguousCSV — BOM + шапка дословно (8 колонок §7), confidence
// %.2f, телефоны уже строкой «p1, p2».
func TestWriteAmbiguousCSV(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ambiguous.csv")
	if err := writeAmbiguousCSV(path, []store.AmbiguousRow{{
		YandexName:  "Шоколад",
		YandexPhone: "78432911011, 78432911012",
		YandexURL:   "https://yandex.ru/maps/org/y1",
		TwogisName:  "Шоколад",
		TwogisPhone: "78432911031",
		TwogisURL:   "https://2gis.ru/kazan/t1",
		Confidence:  0.72,
		Method:      "name+near",
	}}); err != nil {
		t.Fatalf("writeAmbiguousCSV: %v", err)
	}

	raw := readRaw(t, path)
	if !bytes.HasPrefix(raw, wantBOM) {
		t.Errorf("ambiguous.csv: нет BOM EF BB BF, первые байты % x", raw[:3])
	}
	if bytes.Contains(raw, []byte("\r")) {
		t.Errorf("ambiguous.csv содержит CR — нужен LF")
	}

	rows := readCSVRowsBOM(t, path)
	if len(rows) != 2 {
		t.Fatalf("строк = %d, хочу 2 (шапка + 1)", len(rows))
	}
	if got := strings.Join(rows[0], ";"); got !=
		"yandex_name;yandex_phone;yandex_url;2gis_name;2gis_phone;2gis_url;confidence;method" {
		t.Errorf("шапка ambiguous.csv = %q", got)
	}
	want := []string{
		"Шоколад", "78432911011, 78432911012", "https://yandex.ru/maps/org/y1",
		"Шоколад", "78432911031", "https://2gis.ru/kazan/t1",
		"0.72", "name+near",
	}
	if !reflect.DeepEqual(rows[1], want) {
		t.Errorf("строка ambiguous:\n  %q\nожидалось:\n  %q", rows[1], want)
	}
}
