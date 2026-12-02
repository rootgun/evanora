// Golden-тесты §12c (Ф5, Task 5): сверка экспортов WriteAll с эталоном
// прогона 24 (parser/data/export — READ-ONLY). Эталонный leads.jsonl
// импортируется в temp-БД через UpsertLead, после чего WriteAll
// перегенерирует все 13 файлов; сравнение построчное/побайтовое с
// ДОКУМЕНТИРОВАННЫМИ нормализациями:
//   - CSV: шапка + ";last_review_at;branch_count", данные + ";;" — 2 новые
//     колонки §5 в конец;
//   - JSON: суффикс `,"last_review_at":null,"branch_count":null}` заменяется
//     на «}» (поля новые, v1 их не имел, §5);
//   - `"sent_to_tg":true` в эталоне → false перед сравнением (R11, PARITY
//     §2: 4 строки run 24 — задокументированное отклонение);
//   - summary.files: эталон хранит абсолютные пути /opt/scraper/...,
//     v2 — относительные имена (R7); сравнение по базовому имени.
//
// Всё остальное — байт-в-байт: стабильные колонки CSV, порядок JSON-ключей,
// prompt, errors.csv/ambiguous.csv целиком (включая BOM). id/run_id в
// fixture сохранены эталонные (сдвиг id — см. importGoldenLeads), поэтому
// JSON-сравнение идёт без нормализаций id.
package export

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"evanora/parser/v2/internal/score"
	"evanora/parser/v2/internal/solvency"
	"evanora/parser/v2/internal/store"
	"evanora/parser/v2/internal/threshold"
)

// goldenDir — эталонные файлы прогона 24 (read-only, путь из пакета — как
// loadReal в solvency_test.go).
var goldenDir = filepath.Join("..", "..", "..", "..", "parser", "data", "export")

const (
	// goldenRunID — run_id эталона (JSON run_id, не входит в CSV).
	goldenRunID = int64(24)
	// goldenFirstID/goldenLastID — эталонные id первого/последнего лида
	// leads.jsonl (непрерывная последовательность 13412..13979).
	goldenFirstID = int64(13412)
	goldenLastID  = int64(13979)
	// goldenShift — сдвиг temp-id (1..568) до эталонных.
	goldenShift = int64(13411)
)

// goldenJSONTail — фактический суффикс marshal JSONLead/Brief при nil
// last_review_at/branch_count (факт проверяется в тесте через HasSuffix,
// не по брифу); включает закрывающую скобку объекта. Замена хвоста на «}»
// восстанавливает эталонный вид строки.
const goldenJSONTail = `,"last_review_at":null,"branch_count":null}`

// Хвосты CSV (§5: 2 новые колонки в конец).
const (
	goldenCSVHeadTail = ";last_review_at;branch_count"
	goldenCSVTail     = ";;"
)

// loadRealScore читает реальный score.yaml из корня репозитория (как
// loadReal в solvency_test.go): fixture формульного теста обязан совпадать
// с текущими весами файла.
func loadRealScore(t *testing.T) *score.Spec {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "score.yaml")
	sp, _, err := score.Load(path)
	if err != nil {
		t.Fatalf("score.Load(%q): %v", path, err)
	}
	return sp
}

// linesOf — строки файла (LF; CRLF/обрыв без \n — ошибка).
func linesOf(t *testing.T, path string) []string {
	t.Helper()
	s := string(readRaw(t, path))
	if strings.Contains(s, "\r") {
		t.Fatalf("%s: CR вместо LF", path)
	}
	if !strings.HasSuffix(s, "\n") {
		t.Fatalf("%s: нет завершающего LF", path)
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// goldenLines — строки эталонного файла по имени.
func goldenLines(t *testing.T, name string) []string {
	t.Helper()
	return linesOf(t, goldenPath(name))
}

// goldenPath — путь эталонного файла по имени.
func goldenPath(name string) string { return filepath.Join(goldenDir, name) }

// normalizeSent — нормализация эталона перед сравнением: sent_to_tg
// true→false (R11, PARITY §2: 4 строки run 24 отправлялись в Telegram).
func normalizeSent(s string) string {
	return strings.ReplaceAll(s, `"sent_to_tg":true`, `"sent_to_tg":false`)
}

// firstDiff — индекс первого различающегося байта; длина меньшей строки,
// если одна — префикс другой; −1 при равенстве.
func firstDiff(a, b string) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	if len(a) != len(b) {
		return n
	}
	return -1
}

// diffContext — контекст вокруг позиции расхождения (для отчёта).
func diffContext(s string, i int) string {
	lo := i - 120
	if lo < 0 {
		lo = 0
	}
	hi := i + 120
	if hi > len(s) {
		hi = len(s)
	}
	return s[lo:hi]
}

// compareGoldenBytes — byte-eq v2-файла эталону; при расхождении — первый
// отличающийся байт с контекстом обеих сторон.
func compareGoldenBytes(t *testing.T, name, got string) {
	t.Helper()
	want := string(readRaw(t, goldenPath(name)))
	if got == want {
		return
	}
	i := firstDiff(got, want)
	if i < 0 {
		i = 0
	}
	t.Fatalf("%s: первое расхождение на байте %d:\n v2    : %q\n эталон: %q",
		name, i, diffContext(got, i), diffContext(want, i))
}

// importGoldenLeads импортирует эталонный leads.jsonl (568 лидов run 24)
// в temp-БД через UpsertLead и возвращает LeadsByRun (id ASC).
// last_review_at/branch_count → nil, SentToTg → false (R11). id
// восстанавливаются до эталонных 13412..13979 одним сдвигом (все новые id
// больше старого максимума — конфликтов нет): JSON-сравнение тогда идёт с
// эталонными id/run_id без дополнительных нормализаций.
func importGoldenLeads(t *testing.T) []store.Lead {
	t.Helper()
	lines := goldenLines(t, "leads.jsonl")
	if len(lines) != 568 {
		t.Fatalf("эталон leads.jsonl: %d строк, хочу 568", len(lines))
	}
	dbPath := filepath.Join(t.TempDir(), "golden.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	for i, line := range lines {
		// Поля по ключам эталона; nil-хвост и sent_to_tg — умолчаниями.
		var raw struct {
			Kind        string   `json:"kind"`
			Name        string   `json:"name"`
			Niche       string   `json:"niche"`
			Categories  []string `json:"categories"`
			Address     string   `json:"address"`
			Phone       string   `json:"phone"`
			Socials     []string `json:"socials"`
			Bookings    []string `json:"bookings"`
			Rating      float64  `json:"rating"`
			Reviews     int      `json:"reviews"`
			SiteYandex  bool     `json:"site_yandex"`
			Site2gis    bool     `json:"site_2gis"`
			YandexURL   string   `json:"yandex_url"`
			TwogisURL   string   `json:"2gis_url"`
			Confidence  float64  `json:"confidence"`
			Score       float64  `json:"score"`
			Value       float64  `json:"value"`
			Tier        string   `json:"tier"`
			Why         string   `json:"why"`
			HasPhone    bool     `json:"has_phone"`
			Fingerprint string   `json:"fingerprint"`
			CreatedAt   string   `json:"created_at"`
			Solvency    float64  `json:"solvency"`
			SolvencyWhy string   `json:"solvency_why"`
		}
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			t.Fatalf("leads.jsonl строка %d: %v", i+1, err)
		}
		createdAt, err := time.Parse(time.RFC3339, raw.CreatedAt)
		if err != nil {
			t.Fatalf("leads.jsonl строка %d: created_at %q: %v", i+1, raw.CreatedAt, err)
		}
		lead := store.Lead{
			RunID: goldenRunID, Kind: raw.Kind, Name: raw.Name, Niche: raw.Niche,
			Categories: raw.Categories, Socials: raw.Socials, Bookings: raw.Bookings,
			Address: raw.Address, Phone: raw.Phone, Rating: raw.Rating,
			Reviews: raw.Reviews, SiteYandex: raw.SiteYandex, Site2gis: raw.Site2gis,
			YandexURL: raw.YandexURL, TwogisURL: raw.TwogisURL,
			Confidence: raw.Confidence, Score: raw.Score, Value: raw.Value,
			Tier: raw.Tier, Why: raw.Why, HasPhone: raw.HasPhone,
			Fingerprint: raw.Fingerprint, CreatedAt: createdAt,
			Solvency: raw.Solvency, SolvencyWhy: raw.SolvencyWhy,
			// LastReviewAt/BranchCount nil, SentToTg false — нулевые значения.
		}
		if err := st.UpsertLead(lead); err != nil {
			t.Fatalf("UpsertLead строки %d: %v", i+1, err)
		}
	}

	// Сдвиг temp-id (1..568) до goldenFirstID..goldenFirstID+567 (см.
	// докомментарий функции). Отдельное соединение: sql у Store не
	// экспортирован; драйвер «sqlite» зарегистрирован blank-импортом в store.
	ddb, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer ddb.Close()
	if _, err := ddb.Exec(`UPDATE leads SET id = id + ?`, goldenShift); err != nil {
		t.Fatalf("сдвиг id: %v", err)
	}

	leads, err := st.LeadsByRun(goldenRunID)
	if err != nil {
		t.Fatalf("LeadsByRun: %v", err)
	}
	if len(leads) != 568 {
		t.Fatalf("LeadsByRun: %d лидов, хочу 568", len(leads))
	}
	// Sanity свежей вставки: на чистой temp-БД после UpsertLead×568 id
	// обязаны быть 1..568 (после сдвига — goldenFirstID..goldenFirstID+567).
	// НЕ проверка эталона: эталонные id могут быть с дырами, соответствие
	// эталонным id проверяет byte-eq leads.jsonl ниже по тесту.
	for i, l := range leads {
		if want := goldenFirstID + int64(i); l.ID != want {
			t.Fatalf("свежая вставка дала неожиданный id: строка %d id=%d, ожидался %d",
				i+1, l.ID, want)
		}
	}
	return leads
}

// goldenAmbiguous — fixture ambiguous.csv: значения читаются из эталонного
// файла (сверка факта перед вставкой), orgs обеих сторон и матч вставляются
// в temp-БД, строка возвращается через AmbiguousByRun.
func goldenAmbiguous(t *testing.T) []store.AmbiguousRow {
	t.Helper()
	rows := readCSVRowsBOM(t, goldenPath("ambiguous.csv"))
	if len(rows) != 2 || len(rows[1]) != 8 {
		t.Fatalf("эталон ambiguous.csv: %d строк, хочу шапка+1 с 8 колонками", len(rows))
	}
	f := rows[1]
	conf, err := strconv.ParseFloat(f[6], 64)
	if err != nil {
		t.Fatalf("эталон ambiguous.csv: confidence %q: %v", f[6], err)
	}

	st, err := store.Open(filepath.Join(t.TempDir(), "amb.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()
	runID, err := st.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	// Temp-БД пустая: id оргов — 1 и 2 (автоинкремент).
	if err := st.UpsertOrg(store.Org{
		RunID: runID, Source: "yandex", SourceID: "golden-amb-y",
		Name: f[0], Phones: strings.Split(f[1], ", "), CardURL: f[2],
	}); err != nil {
		t.Fatalf("UpsertOrg yandex: %v", err)
	}
	if err := st.UpsertOrg(store.Org{
		RunID: runID, Source: "2gis", SourceID: "golden-amb-t",
		Name: f[3], Phones: strings.Split(f[4], ", "), CardURL: f[5],
	}); err != nil {
		t.Fatalf("UpsertOrg 2gis: %v", err)
	}
	if err := st.UpsertMatch(store.Match{
		YandexOrgID: 1, TwogisOrgID: 2, Confidence: conf,
		Method: f[7], Status: "ambiguous",
	}); err != nil {
		t.Fatalf("UpsertMatch: %v", err)
	}
	out, err := st.AmbiguousByRun(runID)
	if err != nil {
		t.Fatalf("AmbiguousByRun: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("AmbiguousByRun: %d строк, хочу 1", len(out))
	}
	// Сверка сохранённого с эталонной строкой — факт перед экспортом.
	r := out[0]
	if r.YandexName != f[0] || r.YandexPhone != f[1] || r.YandexURL != f[2] ||
		r.TwogisName != f[3] || r.TwogisPhone != f[4] || r.TwogisURL != f[5] ||
		r.Confidence != conf || r.Method != f[7] {
		t.Fatalf("AmbiguousByRun не совпал с эталонной строкой:\n v2    : %+v\n эталон: %v", r, f)
	}
	return out
}

// goldenInput — Input WriteAll для эталонного прогона: параметры из
// эталонного summary.json (город/статус/время/orgs) и порог §12c.
func goldenInput(t *testing.T, leads []store.Lead, amb []store.AmbiguousRow) Input {
	t.Helper()
	started, err := time.Parse(time.RFC3339, "2026-11-15T07:22:57Z")
	if err != nil {
		t.Fatalf("started_at: %v", err)
	}
	finished, err := time.Parse(time.RFC3339, "2026-11-15T09:18:51Z")
	if err != nil {
		t.Fatalf("finished_at: %v", err)
	}
	return Input{
		Run: store.Run{
			ID: goldenRunID, City: "Казань", Status: "finished",
			StartedAt: started, FinishedAt: &finished,
		},
		Limits:    Limits{MinReviews: 50, MinRating: 4.0},
		Leads:     leads,
		Ambiguous: amb,
		Orgs:      store.OrgCounts{Total: 10995, Yandex: 5132, Twogis: 5863, Details: 2519},
	}
}

// TestGoldenStableColumns — стабильные колонки §12c байт-в-байт: 7 CSV
// (шапка+2 колонки, данные+«;;»), leads.jsonl/site_briefs.jsonl (срез хвоста
// новых полей), leads.json (замены хвоста), errors.csv/ambiguous.csv целиком.
func TestGoldenStableColumns(t *testing.T) {
	leads := importGoldenLeads(t)
	amb := goldenAmbiguous(t)
	dir := t.TempDir()
	rep, err := WriteAll(dir, goldenInput(t, leads, amb))
	if err != nil {
		t.Fatalf("WriteAll: %v", err)
	}

	// Счётчики Report — sanity fixture: строки файлов против эталонного
	// summary (§7). single_source.csv — 510 (has_phone && kind=single:
	// 517 single минус 7 без телефона); summary.stats.single = 517 — ВСЕ
	// passing kind=single (проверяется в TestGoldenSummary) — обе величины
	// верны и различны.
	wantCounts := map[string]int{
		"leads.csv": 561, "tier_a.csv": 136, "tier_b.csv": 425, "tier_c.csv": 0,
		"single_source.csv": 510, "incomplete.csv": 7, "all_leads.csv": 568,
		"leads.jsonl": 568, "leads.json": 561, "site_briefs.jsonl": 561,
		"errors.csv": 0, "ambiguous.csv": 1,
	}
	if !reflect.DeepEqual(rep.Files, wantCounts) {
		t.Fatalf("Report.Files:\n  %v\nожидалось:\n  %v", rep.Files, wantCounts)
	}
	if len(rep.Excluded) != 0 {
		t.Fatalf("Excluded не пуст: %v", rep.Excluded)
	}

	// 7 лидовых CSV: шапка + 2 колонки, данные + 2 пустые колонки.
	for _, name := range []string{
		"all_leads.csv", "leads.csv", "single_source.csv", "incomplete.csv",
		"tier_a.csv", "tier_b.csv", "tier_c.csv",
	} {
		got := linesOf(t, filepath.Join(dir, name))
		want := goldenLines(t, name)
		if len(got) != len(want) {
			t.Fatalf("%s: %d строк, эталон %d", name, len(got), len(want))
		}
		if got[0] != want[0]+goldenCSVHeadTail {
			t.Fatalf("%s шапка:\n v2    : %q\n эталон: %q", name, got[0], want[0]+goldenCSVHeadTail)
		}
		for i := 1; i < len(want); i++ {
			if got[i] != want[i]+goldenCSVTail {
				t.Fatalf("%s: первое расхождение в строке данных %d:\n v2    : %q\n эталон: %q",
					name, i+1, got[i], want[i]+goldenCSVTail)
			}
		}
	}

	// leads.jsonl / site_briefs.jsonl: построчно, суффикс хвоста срезается.
	for _, name := range []string{"leads.jsonl", "site_briefs.jsonl"} {
		got := linesOf(t, filepath.Join(dir, name))
		want := goldenLines(t, name)
		if len(got) != len(want) {
			t.Fatalf("%s: %d строк, эталон %d", name, len(got), len(want))
		}
		for i, g := range got {
			if !strings.HasSuffix(g, goldenJSONTail) {
				t.Fatalf("%s строка %d: суффикс хвоста не %q, конец строки: %q",
					name, i+1, goldenJSONTail, g[max(0, len(g)-160):])
			}
			trimmed := strings.Replace(g, goldenJSONTail, "}", 1)
			if w := normalizeSent(want[i]); trimmed != w {
				j := firstDiff(trimmed, w)
				t.Fatalf("%s: первое расхождение в строке %d, байт %d:\n v2    : %q\n эталон: %q",
					name, i+1, j, diffContext(trimmed, j), diffContext(w, j))
			}
		}
	}

	// leads.json: замены хвоста и sent_to_tg → byte-eq эталону.
	gotJSON := strings.ReplaceAll(
		string(readRaw(t, filepath.Join(dir, "leads.json"))), goldenJSONTail, "}")
	wantJSON := normalizeSent(string(readRaw(t, goldenPath("leads.json"))))
	if gotJSON != wantJSON {
		i := firstDiff(gotJSON, wantJSON)
		if i < 0 {
			i = 0
		}
		t.Fatalf("leads.json: первое расхождение на байте %d:\n v2    : %q\n эталон: %q",
			i, diffContext(gotJSON, i), diffContext(wantJSON, i))
	}

	// errors.csv / ambiguous.csv — byte-eq целиком (BOM включительно).
	for _, name := range []string{"errors.csv", "ambiguous.csv"} {
		compareGoldenBytes(t, name, string(readRaw(t, filepath.Join(dir, name))))
	}
}

// TestGoldenSummary — summary.json §12c: порядок ключей (верхний уровень и
// stats) и значения == эталон; files — 12 имён в эталонном порядке (v2 —
// относительные имена, R7; эталон — абсолютные пути), sent_tg 0.
func TestGoldenSummary(t *testing.T) {
	leads := importGoldenLeads(t)
	amb := goldenAmbiguous(t)
	dir := t.TempDir()
	if _, err := WriteAll(dir, goldenInput(t, leads, amb)); err != nil {
		t.Fatalf("WriteAll: %v", err)
	}

	raw := string(readRaw(t, filepath.Join(dir, "summary.json")))
	wantRaw := string(readRaw(t, goldenPath("summary.json")))

	// Порядок ключей верхнего уровня — как эталон.
	wantKeys := objectKeys(t, wantRaw)
	if got := objectKeys(t, raw); !reflect.DeepEqual(got, wantKeys) {
		t.Errorf("ключи summary:\n v2    : %v\n эталон: %v", got, wantKeys)
	}

	var gotMap, wantMap map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &gotMap); err != nil {
		t.Fatalf("разбор v2 summary: %v", err)
	}
	if err := json.Unmarshal([]byte(wantRaw), &wantMap); err != nil {
		t.Fatalf("разбор эталона summary: %v", err)
	}

	// Порядок ключей stats — как эталон.
	wantStatsKeys := objectKeys(t, string(wantMap["stats"]))
	if got := objectKeys(t, string(gotMap["stats"])); !reflect.DeepEqual(got, wantStatsKeys) {
		t.Errorf("ключи stats:\n v2    : %v\n эталон: %v", got, wantStatsKeys)
	}

	// Значения stats — round-trip с эталоном (orgs 10995/5132/5863/2519 внутри).
	var gotStats, wantStats map[string]int
	if err := json.Unmarshal(gotMap["stats"], &gotStats); err != nil {
		t.Fatalf("разбор v2 stats: %v", err)
	}
	if err := json.Unmarshal(wantMap["stats"], &wantStats); err != nil {
		t.Fatalf("разбор эталона stats: %v", err)
	}
	if !reflect.DeepEqual(gotStats, wantStats) {
		t.Errorf("stats:\n v2    : %v\n эталон: %v", gotStats, wantStats)
	}
	if gotStats["sent_tg"] != 0 {
		t.Errorf("sent_tg = %d, хочу 0 (R11)", gotStats["sent_tg"])
	}
	if gotStats["orgs"] != 10995 || gotStats["orgs_yandex"] != 5132 ||
		gotStats["orgs_2gis"] != 5863 || gotStats["details"] != 2519 {
		t.Errorf("orgs-счётчики не совпали с эталоном: %v", gotStats)
	}

	// files: эталон — абсолютные пути /opt/scraper/..., v2 — относительные
	// имена (R7): сравнение по базовому имени + отсутствие «/» у v2.
	var gotFiles, wantFiles []string
	if err := json.Unmarshal(gotMap["files"], &gotFiles); err != nil {
		t.Fatalf("разбор v2 files: %v", err)
	}
	if err := json.Unmarshal(wantMap["files"], &wantFiles); err != nil {
		t.Fatalf("разбор эталона files: %v", err)
	}
	if len(gotFiles) != 12 || len(wantFiles) != 12 {
		t.Fatalf("files: v2 %d имён, эталон %d, хочу 12", len(gotFiles), len(wantFiles))
	}
	if !strings.Contains(wantFiles[0], "/") {
		t.Fatalf("эталон files потерял абсолютные пути — сверка базовых имён лишена смысла: %v", wantFiles)
	}
	for i, p := range wantFiles {
		base := p[strings.LastIndex(p, "/")+1:]
		if gotFiles[i] != base {
			t.Errorf("files[%d]: v2 %q, эталон-имя %q", i, gotFiles[i], base)
		}
	}
	if strings.Contains(strings.Join(gotFiles, ","), "/") {
		t.Errorf("v2 files не относительные имена (R7): %v", gotFiles)
	}
}

// TestGoldenFormuleExplicit — формульные колонки §12c на fixture из трёх
// лидов, посчитанных solvency.Compute на реальном score.yaml: в fixture
// сохранены Result.Value/Tier/Why(лид-why литералом)/Result.Why, ожидания —
// ЛИТЕРАЛЬНЫЕ строки/числа (не вызовы solvency). Проверяются CSV-колонки
// tier/why/score/value/solvency/solvency_why (%.1f у score/value/solvency)
// и одноимённые JSON-поля; sent_to_tg — false.
func TestGoldenFormuleExplicit(t *testing.T) {
	sp := loadRealScore(t)
	// fixtureTime как в solvency_test.go: UTC, без DST-сдвигов.
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	// Fixture-расчёты (сохраняются в лиды): 3 профиля — A с соцсетями без
	// сайта (главный fixture solvency-тестов), A со своим сайтом и свежим
	// отзывом, C без телефона.
	bc1, bc2 := 2, 4
	lr := now.AddDate(0, 0, -10)
	res1 := solvency.Compute(solvency.Input{
		Reviews: 59, Rating: 4.9, BranchCount: &bc1, HasPhone: true,
		SocialsTotal: 2, SocialsLive: 1, SocialsChecked: 2,
	}, sp, now)
	res2 := solvency.Compute(solvency.Input{
		Reviews: 59, Rating: 5.0, LastReviewAt: &lr, BranchCount: &bc2,
		HasPhone: true, HasMessenger: true,
		SocialsTotal: 1, SocialsLive: 1, SocialsChecked: 1, SiteYandex: true,
	}, sp, now)
	res3 := solvency.Compute(solvency.Input{Reviews: 60, Rating: 4.0}, sp, now)

	mk := func(id int64, name string, res solvency.Result, rating float64,
		reviews int, phone, why string) store.Lead {
		return store.Lead{
			ID: id, RunID: 1, Kind: "both", Name: name, Niche: "Красота и уход",
			Phone: phone, Rating: rating, Reviews: reviews,
			Score: res.Value, Value: res.Value, Tier: res.Tier, Why: why,
			HasPhone: phone != "", Fingerprint: name, CreatedAt: now,
			Solvency: res.Value, SolvencyWhy: res.Why,
		}
	}
	leads := []store.Lead{
		mk(1, "Альфа-Формула", res1, 4.9, 59, "79010000001",
			"нет сайта на Яндексе и в 2ГИС · 59 отзывов · рейтинг 4.9 · телефон прямой · карточки склеены · есть соцсети или онлайн-запись · потенциал 62/100"),
		mk(2, "Бета-Формула", res2, 5.0, 59, "79010000002",
			"есть сайт · 59 отзывов · рейтинг 5.0 · телефон и мессенджер · свежий отзыв · потенциал 78/100"),
		mk(3, "Гамма-Формула", res3, 4.0, 60, "",
			"нет сайта · 60 отзывов · рейтинг 4.0 · нет телефона · потенциал 26/100"),
	}

	dir := t.TempDir()
	in := Input{
		Run:    store.Run{City: "Казань", Status: "finished", StartedAt: now},
		Limits: Limits{MinReviews: 50, MinRating: 4.0},
		Leads:  leads,
	}
	rep, err := WriteAll(dir, in)
	if err != nil {
		t.Fatalf("WriteAll: %v", err)
	}
	if len(rep.Excluded) != 0 {
		t.Fatalf("Excluded не пуст: %v", rep.Excluded)
	}

	// Литеральные ожидания: тир/why хранятся дословно; score/value/solvency —
	// строки формата %.1f; solvency_why — точная строка Result.Way…
	// (сольвейнси-why зафиксирован литералом: смена формулы/весов роняет тест).
	wants := []struct {
		name     string // имя лида (поиск строки в CSV/JSONL)
		file     string // CSV, где проверяется строка (без телефона tier_* не попадает)
		tier     string
		why      string
		score    string
		value    string
		solvency string
		solvWhy  string
	}{
		{"Альфа-Формула", "tier_a.csv", "A",
			"нет сайта на Яндексе и в 2ГИС · 59 отзывов · рейтинг 4.9 · телефон прямой · карточки склеены · есть соцсети или онлайн-запись · потенциал 62/100",
			"61.8", "61.8", "61.8",
			"отзывы 0.71×0.25 (отзывов 59) · рейтинг 0.93×0.15 (рейтинг 4.9) · свежесть — нет данных о дате последнего отзыва (0) · ниша «» отсутствует в score.yaml — 0 · точки 0.60×0.10 (2 точки) · доступность 0.60×0.10 (только телефон) · соцсети 1.00×0.10 (живые) · нет своего сайта ×1.15 · solvency 61.8/115"},
		{"Бета-Формула", "tier_a.csv", "A",
			"есть сайт · 59 отзывов · рейтинг 5.0 · телефон и мессенджер · свежий отзыв · потенциал 78/100",
			"77.7", "77.7", "77.7",
			"отзывы 0.71×0.25 (отзывов 59) · рейтинг 1.00×0.15 (рейтинг 5.0) · свежесть 1.00×0.15 (последний отзыв не старше 30 дней) · ниша «» отсутствует в score.yaml — 0 · точки 1.00×0.10 (4 точки) · доступность 1.00×0.10 (телефон и мессенджер) · соцсети 1.00×0.10 (живые) · solvency 77.7/100"},
		{"Гамма-Формула", "all_leads.csv", "C",
			"нет сайта · 60 отзывов · рейтинг 4.0 · нет телефона · потенциал 26/100",
			"26.2", "26.2", "26.2",
			"отзывы 0.71×0.25 (отзывов 60) · рейтинг 0.33×0.15 (рейтинг 4.0) · свежесть — нет данных о дате последнего отзыва (0) · ниша «» отсутствует в score.yaml — 0 · точки — нет данных о числе точек (0) · доступность 0.00×0.10 (нет телефона и мессенджера) · соцсети — нет ссылок (0) · нет своего сайта ×1.15 · solvency 26.2/115"},
	}

	// CSV-колонки (индексы по CSVHeader): tier 10, why 11, score 17,
	// value 18, solvency 20, solvency_why 21.
	for _, w := range wants {
		rows := readCSVRowsBOM(t, filepath.Join(dir, w.file))
		var row []string
		for _, r := range rows[1:] {
			if r[0] == w.name {
				row = r
				break
			}
		}
		if row == nil {
			t.Fatalf("%s: строка лида %q не найдена", w.file, w.name)
		}
		for _, c := range []struct {
			idx  int
			what string
			want string
		}{
			{10, "tier", w.tier}, {11, "why", w.why},
			{17, "score", w.score}, {18, "value", w.value},
			{20, "solvency", w.solvency}, {21, "solvency_why", w.solvWhy},
		} {
			if row[c.idx] != c.want {
				t.Errorf("%s %s: колонка %q = %q, ожидалось %q",
					w.file, w.name, c.what, row[c.idx], c.want)
			}
		}
	}

	// JSON-поля тех же лидов + sent_to_tg false.
	jsonlLines := linesOf(t, filepath.Join(dir, "leads.jsonl"))
	if len(jsonlLines) != len(wants) {
		t.Fatalf("leads.jsonl: %d строк, хочу %d", len(jsonlLines), len(wants))
	}
	byName := map[string]JSONLead{}
	for _, line := range jsonlLines {
		var j JSONLead
		if err := json.Unmarshal([]byte(line), &j); err != nil {
			t.Fatalf("leads.jsonl разбор: %v", err)
		}
		byName[j.Name] = j
	}
	for _, w := range wants {
		j, ok := byName[w.name]
		if !ok {
			t.Fatalf("leads.jsonl: лид %q не найден", w.name)
		}
		if j.SentToTG {
			t.Errorf("%s: sent_to_tg = true, хочу false (R11)", w.name)
		}
		if j.Tier != w.tier {
			t.Errorf("%s: JSON tier = %q, ожидалось %q", w.name, j.Tier, w.tier)
		}
		if j.Why != w.why {
			t.Errorf("%s: JSON why = %q, ожидалось %q", w.name, j.Why, w.why)
		}
		if j.SolvencyWhy != w.solvWhy {
			t.Errorf("%s: JSON solvency_why = %q, ожидалось %q", w.name, j.SolvencyWhy, w.solvWhy)
		}
		for _, c := range []struct {
			what string
			got  float64
			want string
		}{
			{"score", j.Score, w.score},
			{"value", j.Value, w.value},
			{"solvency", j.Solvency, w.solvency},
		} {
			if got := strconv.FormatFloat(c.got, 'f', 1, 64); got != c.want {
				t.Errorf("%s: JSON %s = %v (округлённо %q), ожидалось %q",
					w.name, c.what, c.got, got, c.want)
			}
		}
	}
}

// TestThresholdSinglePoint — лид ниже порога (10 отзывов, рейтинг 3.0) не
// попадает ни в один из 13 файлов; Report.Excluded содержит РОВНО причину
// threshold.RejectReason, а формулировка причины захардкожена литералом
// рядом (смена текста в threshold роняет тест — double check батча 2).
func TestThresholdSinglePoint(t *testing.T) {
	at := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	in := Input{
		Run: store.Run{
			City: "Казань", Status: "finished", StartedAt: at,
			FinishedAt: ptrTime(at.Add(time.Hour)),
		},
		Limits: Limits{MinReviews: 50, MinRating: 4.0},
		Leads: []store.Lead{{
			ID: 1, RunID: 1, Kind: "single", Name: "Эпсилон", Niche: "кофейни",
			Phone: "79050000000", Rating: 3.0, Reviews: 10,
			Score: 50, Value: 50, Tier: "C", Why: "w", HasPhone: true,
			Fingerprint: "fp-эпсилон", CreatedAt: at, Solvency: 50, SolvencyWhy: "итог",
		}},
	}
	dir := t.TempDir()
	rep, err := WriteAll(dir, in)
	if err != nil {
		t.Fatalf("WriteAll: %v", err)
	}

	// Причина отсева: вычисленная == литерал (двойная проверка формулировки).
	computed := threshold.RejectReason(10, 3.0, 50, 4.0)
	const wantReason = "отзывов 10 < порога 50; рейтинг 3.00 ниже порога 4.00"
	if computed != wantReason {
		t.Errorf("RejectReason(10, 3.0, 50, 4.0) = %q, литерал %q", computed, wantReason)
	}
	if !reflect.DeepEqual(rep.Excluded, map[string]int{wantReason: 1}) {
		t.Errorf("Excluded:\n  %v\nожидалось:\n  {[%s]:1}", rep.Excluded, wantReason)
	}

	// Во всех 13 файлах — 0 строк данных.
	if len(rep.Files) != 12 {
		t.Errorf("Report.Files: %d файлов, хочу 12", len(rep.Files))
	}
	for name, n := range rep.Files {
		if n != 0 {
			t.Errorf("Report.Files[%s] = %d, хочу 0", name, n)
		}
	}
	for _, name := range []string{
		"leads.csv", "tier_a.csv", "tier_b.csv", "tier_c.csv",
		"single_source.csv", "incomplete.csv", "all_leads.csv",
	} {
		if rows := readCSVRowsBOM(t, filepath.Join(dir, name)); len(rows) != 1 {
			t.Errorf("%s: %d строк, хочу только шапку", name, len(rows))
		}
	}
	for _, name := range []string{"errors.csv", "ambiguous.csv"} {
		raw := string(readRaw(t, filepath.Join(dir, name)))
		if !strings.HasPrefix(raw, string(wantBOM)) {
			t.Errorf("%s: нет BOM", name)
		}
		if rows := readCSVRowsBOM(t, filepath.Join(dir, name)); len(rows) != 1 {
			t.Errorf("%s: %d строк, хочу только шапку", name, len(rows))
		}
	}
	for _, name := range []string{"leads.jsonl", "site_briefs.jsonl"} {
		if raw := readRaw(t, filepath.Join(dir, name)); len(raw) != 0 {
			t.Errorf("%s: не пуст (%d байт)", name, len(raw))
		}
	}
	if got := string(readRaw(t, filepath.Join(dir, "leads.json"))); got != "[]\n" {
		t.Errorf("leads.json = %q, хочу \"[]\\n\"", got)
	}
}

// TestTierSort — сортировка tier_* (§7): score DESC между разными, при
// равном score — id ASC (Бета с id 1 раньше Альфы с id 2, несмотря на имя).
func TestTierSort(t *testing.T) {
	at := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	mk := func(id int64, name string, score float64) store.Lead {
		return store.Lead{
			ID: id, RunID: 1, Kind: "chain", Name: name, Niche: "кофейни",
			Phone: "7901000000" + strconv.Itoa(int(id)), Rating: 5, Reviews: 60,
			Score: score, Value: score, Tier: "A", Why: "w", HasPhone: true,
			Fingerprint: name, CreatedAt: at, Solvency: score, SolvencyWhy: "итог",
		}
	}
	leads := []store.Lead{
		mk(1, "Бета", 90), mk(2, "Альфа", 90), mk(3, "Гамма", 85), mk(4, "Дельта", 95),
	}
	dir := t.TempDir()
	in := Input{
		Run: store.Run{
			City: "Казань", Status: "finished", StartedAt: at,
			FinishedAt: ptrTime(at.Add(time.Hour)),
		},
		Limits: Limits{MinReviews: 50, MinRating: 4.0},
		Leads:  leads,
	}
	if _, err := WriteAll(dir, in); err != nil {
		t.Fatalf("WriteAll: %v", err)
	}

	rows := readCSVRowsBOM(t, filepath.Join(dir, "tier_a.csv"))
	if len(rows) != 5 {
		t.Fatalf("tier_a.csv: %d строк, хочу 5 (шапка + 4)", len(rows))
	}
	// Дельта 95 → Бета/Альфа 90 (id ASC) → Гамма 85.
	wantOrder := []string{"Дельта", "Бета", "Альфа", "Гамма"}
	for i, want := range wantOrder {
		if rows[i+1][0] != want {
			t.Errorf("tier_a.csv строка %d = %q, ожидалось %q", i+1, rows[i+1][0], want)
		}
	}
}
