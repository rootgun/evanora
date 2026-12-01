package export

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evanora/postproc/internal/score"
	"evanora/postproc/internal/solvency"
	"evanora/postproc/internal/store"
	"evanora/postproc/internal/threshold"

	_ "modernc.org/sqlite"
)

// solvencyOf — обёртка расчёта solvency для теста.
func solvencyOf(spec *score.Spec, l *store.Lead) *Solv {
	res := solvency.Compute(spec, solvency.Input{
		Reviews:    l.Reviews,
		Rating:     l.Rating,
		Niche:      l.Niche,
		Socials:    l.SocialList,
		HasPhone:   l.HasPhone,
		SiteYandex: l.SiteYand,
		Site2GIS:   l.Site2GIS,
	})
	return &Solv{Value: res.Value, Why: res.Why}
}

// testSpec — точная копия score.yaml репозитория (v0, niches пусты).
func testSpec(t *testing.T) *score.Spec {
	t.Helper()
	yamlText := `version: v0
features:
  reviews:
    weight: 0.25
  rating:
    weight: 0.15
  freshness:
    weight: 0.15
  niche:
    weight: 0.15
  size:
    weight: 0.10
  reachability:
    weight: 0.10
  socials:
    weight: 0.10
multiplier:
  no_own_site: 1.15
scale: 100
niches:
`
	p := filepath.Join(t.TempDir(), "score.yaml")
	if err := os.WriteFile(p, []byte(yamlText), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := score.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

const schema = `
create table runs (
	id integer primary key autoincrement,
	city text not null default '',
	status text not null default 'finished',
	started_at text not null default '',
	finished_at text not null default ''
);
create table leads (
	id integer primary key autoincrement,
	run_id integer not null references runs(id) on delete cascade,
	kind text not null,
	name text not null,
	niche text not null default '',
	address text not null default '',
	district text not null default '',
	phone text not null default '',
	rating real not null default 0,
	reviews integer not null default 0,
	site_yandex integer not null default 0,
	site_2gis integer not null default 0,
	yandex_url text not null default '',
	twogis_url text not null default '',
	confidence real not null default 0,
	score real not null default 0,
	has_phone integer not null default 0,
	fingerprint text not null default '',
	sent_to_tg integer not null default 0,
	sent_at text not null default '',
	created_at text not null,
	tier text not null default '',
	why text not null default '',
	value real not null default 0,
	socials text not null default '[]',
	bookings text not null default '[]',
	categories text not null default '[]'
);
`

// seedDB — база с одним «старым» битым лидом (1 отзыв, в TG) и одним корректным.
func seedDB(t *testing.T) (string, []*store.Lead) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`insert into runs (id, city) values (24, 'Казань')`); err != nil {
		t.Fatal(err)
	}
	// «старый» лид: 1 отзыв, рейтинг 5.0, уже ушёл в TG — как в прогонах 1–4
	if _, err := db.Exec(`insert into leads
		(id, run_id, kind, name, niche, phone, rating, reviews, has_phone, score, value, tier, confidence, created_at, sent_to_tg, socials, categories)
		values (1, 24, 'single', 'БитыйЛид', 'Красота и уход', '79000000001', 5.0, 1, 1, 50.1, 58.1, 'B', 0.0, '2026-11-15T09:18:51Z', 1, '[]', '[]')`); err != nil {
		t.Fatal(err)
	}
	// корректный лид: на границе порога
	if _, err := db.Exec(`insert into leads
		(id, run_id, kind, name, niche, address, phone, rating, reviews, has_phone, score, value, tier, confidence, created_at, yandex_url, twogis_url, socials, categories)
		values (2, 24, 'both', 'ХорошийЛид', 'Красота и уход', 'ул. Тест, 1', '79000000002', 4.0, 50, 1, 70.0, 65.0, 'A', 0.93, '2026-11-15T09:18:51Z', 'https://yandex.ru/maps/org/x/1/', 'https://2gis.ru/kazan/firm/1', '["https://wa.me/79000000002"]', '["салон красоты"]')`); err != nil {
		t.Fatal(err)
	}
	leads, err := store.LoadRun(db, 24)
	if err != nil {
		t.Fatal(err)
	}
	return dbPath, leads
}

func computeSolv(t *testing.T, spec *score.Spec, leads []*store.Lead) map[int64]*Solv {
	t.Helper()
	m := map[int64]*Solv{}
	for _, l := range leads {
		res := solvencyOf(spec, l)
		m[l.ID] = res
	}
	return m
}

// TestLowReviewLeadNowhere — РЕГРЕССИЯ задачи 1.
// Лид с 1 отзывом не попадает ни в один экспорт. На старом коде (без гейта
// в точках выгрузки — утерянная версия парсера) он попадал бы во все файлы,
// поэтому тест падал бы.
func TestLowReviewLeadNowhere(t *testing.T) {
	spec := testSpec(t)
	dbPath, leads := seedDB(t)
	lims := threshold.Limits{MinReviews: 50, MinRating: 4.0}
	solv := computeSolv(t, spec, leads)

	out := filepath.Join(t.TempDir(), "export")
	rep, err := WriteAll(out, lims, spec, "Казань", leads, solv)
	if err != nil {
		t.Fatal(err)
	}

	// файл, где лид ДОЛЖЕН быть / не должен быть
	inFile := map[string]bool{
		"tier_a.csv": true, "tier_b.csv": false, "tier_c.csv": false,
		"all_leads.csv": true, "single_source.csv": false, // kind=both
		"incomplete.csv": false, // телефон есть
		"leads.csv": true, "leads.json": true, "leads.jsonl": true,
		"site_briefs.jsonl": true,
	}
	for fn, wantPresent := range inFile {
		data, err := os.ReadFile(filepath.Join(out, fn))
		if err != nil {
			t.Fatalf("%s: %v", fn, err)
		}
		s := string(data)
		if strings.Contains(s, "БитыйЛид") {
			t.Errorf("РЕГРЕССИЯ: лид с 1 отзывом попал в %s", fn)
		}
		if wantPresent && !strings.Contains(s, "ХорошийЛид") {
			t.Errorf("%s: корректный лид пропал", fn)
		}
		if !wantPresent && strings.Contains(s, "ХорошийЛид") {
			t.Errorf("%s: корректный лид не должен быть в этом файле", fn)
		}
	}

	// всеLeaders файл (all_leads) содержит только корректный лид
	if got := rep.Files["all_leads.csv"]; got != 1 {
		t.Errorf("all_leads.csv: %d строк, хочу 1 (только лиды в пороге)", got)
	}
	if got := rep.Files["tier_a.csv"]; got != 1 {
		t.Errorf("tier_a.csv: %d строк, хочу 1", got)
	}
	if got := rep.Files["site_briefs.jsonl"]; got != 1 {
		t.Errorf("site_briefs.jsonl: %d строк, хочу 1", got)
	}
	if total := totalExcluded(rep); total != 1 {
		t.Errorf("отсев = %d, хочу 1 (битый лид)", total)
	}
	_ = dbPath
}

// TestGateDetectsSentLowLead — гейт-аудит TG находит историческое нарушение.
func TestGateDetectsSentLowLead(t *testing.T) {
	dbPath, _ := seedDB(t)
	db, err := store.Open(dbPath, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	viol, err := store.GateViolations(db, 50, 4.0)
	if err != nil {
		t.Fatal(err)
	}
	if viol != 1 {
		t.Errorf("гейт должен найти 1 нарушение (sent_to_tg=1, reviews=1), нашёл %d", viol)
	}
}

// TestQuarantineMovesLowLead — карантин переносит битые строки из leads.
func TestQuarantineMovesLowLead(t *testing.T) {
	dbPath, leads := seedDB(t)
	if len(leads) != 2 {
		t.Fatalf("в базе %d лида, хочу 2", len(leads))
	}
	db, err := store.Open(dbPath, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	n, err := store.Quarantine(db, 50, 4.0)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("карантин перенёс %d строк, хочу 1", n)
	}
	after, err := store.BelowThreshold(db, 50, 4.0)
	if err != nil {
		t.Fatal(err)
	}
	if after != 0 {
		t.Fatalf("после карантина осталось %d строк ниже порога", after)
	}
	viol, err := store.GateViolations(db, 50, 4.0)
	if err != nil {
		t.Fatal(err)
	}
	if viol != 0 {
		t.Fatalf("после карантина в TG остались лиды ниже порога: %d", viol)
	}
	// перенесённая строка жива в leads_quarantine
	var name string
	if err := db.QueryRow(`select name from leads_quarantine`).Scan(&name); err != nil {
		t.Fatalf("строки нет в leads_quarantine: %v", err)
	}
	if name != "БитыйЛид" {
		t.Fatalf("в карантине не тот лид: %s", name)
	}
}

// TestFormatMatchesParserExport — форматы не сломаны: ключи JSON в исходном
// порядке, новые поля в конце; CSV с разделителем «;» и новыми колонками
// solvency/solvency_why в конце.
func TestFormatMatchesParserExport(t *testing.T) {
	_, leads := seedDB(t)
	lims := threshold.Limits{MinReviews: 50, MinRating: 4.0}
	spec := testSpec(t)
	solv := computeSolv(t, spec, leads)
	out := filepath.Join(t.TempDir(), "export")
	if _, err := WriteAll(out, lims, spec, "Казань", leads, solv); err != nil {
		t.Fatal(err)
	}

	// leads.jsonl: ключи в исходном порядке парсера, solvency — в конце
	raw, err := os.ReadFile(filepath.Join(out, "leads.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	line := strings.TrimSpace(strings.SplitN(string(raw), "\n", 2)[0])
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatal(err)
	}
	// порядок ключей: перечитать через декодер с сохранением порядка нельзя,
	// поэтому проверяем подстрокой позицию последних ключей
	wantOrder := `"id":2,"run_id":24,"kind":"both","name":"ХорошийЛид"`
	if !strings.Contains(line, wantOrder) {
		t.Errorf("порядок ключей нарушен:\n%s", line[:min(200, len(line))])
	}
	solIdx := strings.Index(line, `"solvency":`)
	whyIdx := strings.Index(line, `"solvency_why":`)
	createdIdx := strings.Index(line, `"created_at"`)
	if createdIdx < 0 || solIdx < 0 || whyIdx < solIdx || solIdx < createdIdx {
		t.Errorf("новые поля не в конце: created_at@%d, solvency@%d, solvency_why@%d", createdIdx, solIdx, whyIdx)
	}

	// CSV: заголовок с новыми колонками в конце
	csvRaw, err := os.ReadFile(filepath.Join(out, "leads.csv"))
	if err != nil {
		t.Fatal(err)
	}
	header := strings.SplitN(string(csvRaw), "\n", 2)[0]
	if !strings.HasSuffix(strings.TrimRight(header, "\r"), ";solvency;solvency_why") {
		t.Errorf("CSV-заголовок не кончается на ;solvency;solvency_why: %s", header)
	}
	if strings.Count(header, ";") != 21 {
		t.Errorf("в заголовке %d колонок, хочу 22", strings.Count(header, ";")+1)
	}

	// CSV-строка: формат чисел как в парсере (rating 4.0, confidence 0.93)
	rows := strings.Split(strings.TrimRight(string(csvRaw), "\n"), "\n")
	if len(rows) != 2 {
		t.Fatalf("leads.csv: %d строк, хочу 2 (заголовок + лид)", len(rows))
	}
	fields := strings.Split(rows[1], ";")
	if fields[8] != "4.0" || fields[9] != "50" || fields[16] != "0.93" || fields[17] != "70.0" {
		t.Errorf("формат чисел сломан: rating=%q reviews=%q confidence=%q score=%q", fields[8], fields[9], fields[16], fields[17])
	}
	if fields[19] != "both" {
		t.Errorf("kind = %q, хочу both", fields[19])
	}
}

func totalExcluded(r *Report) int {
	t := 0
	for _, v := range r.Excluded {
		t += v
	}
	return t
}
