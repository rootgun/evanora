// Тесты команды status (status.go, §11/R8): JSON в stdout — ровно ключи
// city/status/started_at/finished_at/stats, порядок stats — §11 дословно;
// finished_at = null, пока прогон идёт; формулы счётчиков и skipped.
// Temp-БД + конфиг-фикстура в t.TempDir(), сети нет.
package cli

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"evanora/parser/v2/internal/store"
	"evanora/parser/v2/internal/verify"
)

// statusJSONKeys — порядок ключей stats по §11 (дословно).
var statusJSONKeys = []string{
	"orgs", "orgs_yandex", "orgs_2gis", "details", "leads",
	"incomplete", "single", "tier_a", "tier_b", "tier_c",
	"sent_tg", "pending_jobs", "failed_jobs", "site_checks", "social_checks",
}

// jsonKeysTopLevel — порядок ключей объекта верхнего уровня raw JSON:
// токен-декодер читает ключи по порядку, значения — RawMessage.
func jsonKeysTopLevel(t *testing.T, raw string) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		t.Fatalf("JSON не объект: %v %v", tok, err)
	}
	var keys []string
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			t.Fatalf("token: %v", err)
		}
		keys = append(keys, k.(string))
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("decode %q: %v", k, err)
		}
	}
	return keys
}

// extractStatsRaw возвращает сырой фрагмент stats из JSON stdout.
func extractStatsRaw(t *testing.T, raw string) string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		t.Fatalf("JSON не объект: %v %v", tok, err)
	}
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			t.Fatalf("token: %v", err)
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("decode %q: %v", k, err)
		}
		if k.(string) == "stats" {
			return string(v)
		}
	}
	t.Fatal("ключ stats не найден")
	return ""
}

// jsonMemberRaw — сырые значения членов объекта: ключ → Raw JSON
// (для вложенных site_checks/social_checks без повторного разбора).
func jsonMemberRaw(t *testing.T, raw string) map[string]string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		t.Fatalf("JSON не объект: %v %v", tok, err)
	}
	out := map[string]string{}
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			t.Fatalf("token: %v", err)
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("decode %q: %v", k, err)
		}
		out[k.(string)] = string(v)
	}
	return out
}

// checkNumbers сверяет числовые значения map с ожиданиями.
func checkNumbers(t *testing.T, got, want map[string]float64) {
	t.Helper()
	for k, w := range want {
		g, ok := got[k]
		if !ok {
			t.Errorf("нет ключа %q в %+v", k, got)
			continue
		}
		if g != w {
			t.Errorf("%s = %v, хочу %v", k, g, w)
		}
	}
}

// flattenStats разворачивает stats JSON в плоский map «ключ → число»:
// вложенные объекты (site_checks/social_checks) дают ключи вида
// «site_checks.found».
func flattenStats(t *testing.T, raw string) map[string]float64 {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("unmarshal stats: %v", err)
	}
	out := map[string]float64{}
	for k, v := range m {
		switch x := v.(type) {
		case float64:
			out[k] = x
		case map[string]any:
			for k2, v2 := range x {
				if f, ok := v2.(float64); ok {
					out[k+"."+k2] = f
				}
			}
		}
	}
	return out
}

// seedStatusFixture наполняет temp-БД под status-тест (числа — из брифа
// плюс положительный skipped-кейс ревью I2): прогон running; лида passing
// Tier A с телефоном и сайтом; single passing без телефона и без сайта —
// его реальный verify-ключ отсутствует в кэше → skipped=1; лида passing
// без сайта, чей РЕАЛЬНЫЙ verify-ключ есть в кэше (found) → skipped=0;
// лида ниже порога; джобы pending=2/failed=1; кэш: found=1 (реальный
// ключ «Проверен») + inconclusive=1 (чужой ключ), social alive=1.
// Возвращает store и id прогока.
func seedStatusFixture(t *testing.T, dbPath string) (*store.Store, int64) {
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

	leads := []store.Lead{
		{RunID: runID, Kind: "pair", Name: "Шоколад", Phone: "78432911011",
			Rating: 4.8, Reviews: 100, SiteYandex: true, HasPhone: true,
			Tier: "A", Fingerprint: "fp-a"},
		{RunID: runID, Kind: "single", Name: "Соло",
			Rating: 4.0, Reviews: 10, HasPhone: false, Fingerprint: "fp-s"},
		// Положительный skipped-кейс (ревью I2): без сайта, но реальный
		// verify-ключ есть в кэше (ниже, статус found) → НЕ skipped.
		{RunID: runID, Kind: "pair", Name: "Проверен", Phone: "78432911022",
			Rating: 4.2, Reviews: 15, HasPhone: true, Fingerprint: "fp-c"},
		{RunID: runID, Kind: "single", Name: "Мелочь",
			Rating: 4.9, Reviews: 0, Fingerprint: "fp-low"}, // ниже порога (0 < 1)
	}
	for i, l := range leads {
		if err := s.UpsertLead(l); err != nil {
			t.Fatalf("UpsertLead %d: %v", i, err)
		}
	}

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

	now := time.Now()
	// РЕАЛЬНЫЙ ключ «Проверен» (ревью I2): phones = split(l.Phone, ", ")
	// — формула skippedSiteChecks; кэш для него found → не skipped.
	keyChecked := verify.Key(verify.Query("Проверен", []string{"78432911022"}))
	if err := s.PutSiteCheck(store.SiteCheck{Key: keyChecked, Query: "Проверен +7 843 291-10-22", Status: "found", CheckedAt: now}); err != nil {
		t.Fatalf("PutSiteCheck checked: %v", err)
	}
	// Чужой ключ в кэше (не совпадает ни с одним лидом) — inconclusive.
	if err := s.PutSiteCheck(store.SiteCheck{Key: "k2", Query: "q2", Status: "inconclusive", CheckedAt: now}); err != nil {
		t.Fatalf("PutSiteCheck k2: %v", err)
	}
	if err := s.PutSocialCheck(store.SocialCheck{Key: "s1", Status: "alive", CheckedAt: now}); err != nil {
		t.Fatalf("PutSocialCheck s1: %v", err)
	}
	return s, runID
}

// TestStatusRunningJSON — статус идущего прогона: код 0, stderr пуст,
// top-level ключи ровно city/status/started_at/finished_at/stats в
// порядке §11, finished_at = null, счётчики по формулам, порядок
// stats (и вложенных site_checks/social_checks) — §11.
func TestStatusRunningJSON(t *testing.T) {
	configPath, dbPath, _ := writeFixtures(t)
	s, _ := seedStatusFixture(t, dbPath)

	code, stdout, stderr := runCLI("status", "-config", configPath)
	if code != 0 {
		t.Fatalf("код = %d, ожидалось 0; stderr: %q", code, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr должен быть пуст, получено %q", stderr)
	}

	// Порядок и набор top-level ключей.
	gotTop := jsonKeysTopLevel(t, stdout)
	wantTop := []string{"city", "status", "started_at", "finished_at", "stats"}
	if len(gotTop) != len(wantTop) {
		t.Fatalf("top-level ключей = %d (%v), хочу %d (%v)", len(gotTop), gotTop, len(wantTop), wantTop)
	}
	for i, k := range wantTop {
		if gotTop[i] != k {
			t.Fatalf("top-level порядок = %v, хочу %v (позиция %d)", gotTop, wantTop, i)
		}
	}

	// Значения: finished_at null, status running.
	var doc struct {
		City       string  `json:"city"`
		Status     string  `json:"status"`
		StartedAt  string  `json:"started_at"`
		FinishedAt *string `json:"finished_at"`
	}
	if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
		t.Fatalf("unmarshal: %v; raw: %s", err, stdout)
	}
	if doc.City != "Тест" || doc.Status != "running" || doc.StartedAt == "" {
		t.Errorf("шапка = %+v", doc)
	}
	if doc.FinishedAt != nil {
		t.Errorf("finished_at = %v, хочу null (прогон идёт)", *doc.FinishedAt)
	}

	// Порядок ключей stats — §11 дословно.
	statsRaw := extractStatsRaw(t, stdout)
	gotStats := jsonKeysTopLevel(t, statsRaw)
	if len(gotStats) != len(statusJSONKeys) {
		t.Fatalf("ключей stats = %d (%v), хочу %d", len(gotStats), gotStats, len(statusJSONKeys))
	}
	for i, k := range statusJSONKeys {
		if gotStats[i] != k {
			t.Fatalf("порядок stats = %v, хочу %v (позиция %d)", gotStats, statusJSONKeys, i)
		}
	}

	// Числовые счётчики (формулы брифа + кейс ревью I2): leads=3 passing
	// (Шоколад, Соло, Проверен), incomplete=1 (Соло), single=1 (Соло),
	// tier_a=1, tier_b/tier_c=0, sent_tg=0, pending=2, failed=1;
	// site_checks {found:1, not_found:0, inconclusive:1, skipped:1}:
	// skipped=1 — только Соло (ключа нет в кэше); «Проверен» имеет
	// РЕАЛЬНЫЙ ключ в кэше → не посчитан; social_checks {alive:1,
	// dead:0, unchecked:0}.
	flat := flattenStats(t, statsRaw)
	checkNumbers(t, flat, map[string]float64{
		"orgs": 0, "orgs_yandex": 0, "orgs_2gis": 0, "details": 0,
		"leads": 3, "incomplete": 1, "single": 1, "tier_a": 1,
		"tier_b": 0, "tier_c": 0, "sent_tg": 0, "pending_jobs": 2, "failed_jobs": 1,
		"site_checks.found": 1, "site_checks.not_found": 0,
		"site_checks.inconclusive": 1, "site_checks.skipped": 1,
		"social_checks.alive": 1, "social_checks.dead": 0, "social_checks.unchecked": 0,
	})

	// Порядок ключей ВНУТРИ site_checks/social_checks — §11 (ревью M3).
	members := jsonMemberRaw(t, statsRaw)
	checkNumbers(t, flattenStats(t, members["site_checks"]),
		map[string]float64{"found": 1, "not_found": 0, "inconclusive": 1, "skipped": 1})
	if got := jsonKeysTopLevel(t, members["site_checks"]); !slices.Equal(got, []string{"found", "not_found", "inconclusive", "skipped"}) {
		t.Errorf("порядок site_checks = %v, хочу [found not_found inconclusive skipped]", got)
	}
	checkNumbers(t, flattenStats(t, members["social_checks"]),
		map[string]float64{"alive": 1, "dead": 0, "unchecked": 0})
	if got := jsonKeysTopLevel(t, members["social_checks"]); !slices.Equal(got, []string{"alive", "dead", "unchecked"}) {
		t.Errorf("порядок social_checks = %v, хочу [alive dead unchecked]", got)
	}

	// skipped-формула на реальных ключах (ревью I2): ключ «Соло» (без
	// телефона) отсутствует в кэше; ключ «Проверен» — присутствует
	// (положительный кейс: регрессия «все считаются skipped» упадёт).
	keySolo := verify.Key(verify.Query("Соло", nil))
	if _, ok, err := s.SiteCheck(keySolo); err != nil {
		t.Fatalf("SiteCheck skipped-ключа: %v", err)
	} else if ok {
		t.Errorf("skipped-лид: ключ %q найден в кэше, а формула считает его отсутствующим", keySolo)
	}
	keyChecked := verify.Key(verify.Query("Проверен", []string{"78432911022"}))
	if _, ok, err := s.SiteCheck(keyChecked); err != nil {
		t.Fatalf("SiteCheck проверенного ключа: %v", err)
	} else if !ok {
		t.Errorf("ключ «Проверен» %q не в кэше — положительный кейс не задан", keyChecked)
	}
}

// TestStatusAfterFinish — после FinishRun: status finished, finished_at не null.
func TestStatusAfterFinish(t *testing.T) {
	configPath, dbPath, _ := writeFixtures(t)
	s, runID := seedStatusFixture(t, dbPath)
	if err := s.FinishRun(runID, ""); err != nil {
		t.Fatalf("FinishRun: %v", err)
	}

	code, stdout, _ := runCLI("status", "-config", configPath)
	if code != 0 {
		t.Fatalf("код = %d, ожидалось 0", code)
	}
	var doc struct {
		Status     string  `json:"status"`
		FinishedAt *string `json:"finished_at"`
	}
	if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
		t.Fatalf("unmarshal: %v; raw: %s", err, stdout)
	}
	if doc.Status != "finished" {
		t.Errorf("status = %q, хочу finished", doc.Status)
	}
	if doc.FinishedAt == nil || *doc.FinishedAt == "" {
		t.Errorf("finished_at = %v, хочу не-null", doc.FinishedAt)
	}
}

// TestStatusRunFlag — -run N: статус по указанному прогону; неизвестный
// id — код 1; прогона нет — код 1 «прогонов нет».
func TestStatusRunFlag(t *testing.T) {
	configPath, dbPath, _ := writeFixtures(t)
	_, runID := seedStatusFixture(t, dbPath)

	code, stdout, _ := runCLI("status", "-config", configPath, "-run", strconv.Itoa(int(runID)))
	if code != 0 {
		t.Fatalf("status -run %d: код = %d", runID, code)
	}
	if !strings.Contains(stdout, `"city":"Тест"`) {
		t.Errorf("stdout не содержит city Тест: %q", stdout)
	}

	if code, _, _ := runCLI("status", "-config", configPath, "-run", "999"); code != exitFail {
		t.Errorf("status -run 999: код = %d, ожидалось %d", code, exitFail)
	}

	// Чистая БД: «прогонов нет».
	configPath2, dbPath2, _ := writeFixtures(t)
	s2, err := store.Open(dbPath2)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer s2.Close()
	code, _, stderr := runCLI("status", "-config", configPath2)
	if code != exitFail {
		t.Errorf("status без прогонов: код = %d, ожидалось %d", code, exitFail)
	}
	if !strings.Contains(stderr, "прогонов нет") {
		t.Errorf("в stderr нет «прогонов нет»: %q", stderr)
	}
}
