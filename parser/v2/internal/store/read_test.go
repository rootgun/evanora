// Тесты read-слоя (Ф5): выборки экспорта по прогону — LeadsByRun,
// ErrorsByRun, AmbiguousByRun, OrgCounts. Только временные БД
// (t.TempDir()), эталонный scraper.db тестами не затрагивается.
package store

import (
	"reflect"
	"testing"
	"time"
)

// seedReadFixture наполняет temp-БД под read-тесты: прогон, 3 орга
// (2 yandex + 1 2gis, у первого details_fetched), 2 матча
// (ambiguous + matched), 2 лида (полный + минимальный), 2 ошибки.
// Возвращает store и id прогона.
func seedReadFixture(t *testing.T) (*Store, int64) {
	t.Helper()
	s := openTemp(t)

	runID, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	fetched := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	orgs := []Org{
		{
			RunID: runID, Source: "yandex", SourceID: "y1", Name: "Шоколад",
			NameNorm: "шоколад", Address: "ул. Баумана, 1",
			Phones:   []string{"78432911011", "78432911012"},
			Socials:  []string{"https://t.me/choco"},
			Bookings: []string{},
			Rating:   4.9, Reviews: 59,
			CardURL:        "https://yandex.ru/maps/org/y1",
			DetailsFetched: true, FetchedAt: fetched,
		},
		{
			RunID: runID, Source: "yandex", SourceID: "y2", Name: "Кофе Хауз",
			NameNorm: "кофе хауз", Address: "ул. Пушкина, 2",
			Phones: []string{"78432911021"},
			Rating: 4.5, Reviews: 30,
			CardURL:   "https://yandex.ru/maps/org/y2",
			FetchedAt: fetched,
		},
		{
			RunID: runID, Source: "2gis", SourceID: "t1", Name: "Шоколад",
			NameNorm: "шоколад", Address: "ул. Баумана, 3",
			Phones: []string{"78432911031"},
			Rating: 4.7, Reviews: 41,
			CardURL:   "https://2gis.ru/kazan/t1",
			FetchedAt: fetched,
		},
	}
	for i, o := range orgs {
		if err := s.UpsertOrg(o); err != nil {
			t.Fatalf("UpsertOrg %d: %v", i, err)
		}
	}

	// id оргов — автоинкремент в порядке вставки: y1=1, y2=2, t1=3.
	matches := []Match{
		{YandexOrgID: 1, TwogisOrgID: 3, Confidence: 0.72, Method: "name+near", Status: "ambiguous"},
		{YandexOrgID: 2, TwogisOrgID: 3, Confidence: 0.98, Method: "phone", Status: "matched"},
	}
	for i, m := range matches {
		if err := s.UpsertMatch(m); err != nil {
			t.Fatalf("UpsertMatch %d: %v", i, err)
		}
	}

	created := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	lastReview := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	branches := 3
	leads := []Lead{
		{
			RunID: runID, Kind: "pair", Name: "Шоколад", Niche: "кофейни",
			Categories: []string{"кофе", "десерты"},
			Socials:    []string{"https://t.me/choco"}, Bookings: []string{},
			Address: "ул. Баумана, 1", Phone: "78432911011, 78432911031",
			Rating: 4.8, Reviews: 100,
			SiteYandex: true, Site2gis: false,
			YandexURL: "https://yandex.ru/maps/org/y1", TwogisURL: "https://2gis.ru/kazan/t1",
			Confidence: 0.72, Score: 97.8, Value: 92,
			Tier: "A", Why: "solvency 97.8/115",
			HasPhone: true, Fingerprint: "aa11",
			CreatedAt: created, Solvency: 97.8, SolvencyWhy: "итог",
			SocialsLive: 1, SocialsChecked: 2,
			LastReviewAt: &lastReview, BranchCount: &branches,
		},
		{
			RunID: runID, Kind: "single", Name: "Кофе Хауз", Niche: "кофейни",
			Phone: "78432911021", Rating: 4.5, Reviews: 30,
			Tier: "B", Why: "solvency 40/115",
			HasPhone: true, Fingerprint: "bb22",
			CreatedAt: created.Add(time.Hour), Solvency: 40,
			LastReviewAt: nil, BranchCount: nil,
		},
	}
	for i, l := range leads {
		if err := s.UpsertLead(l); err != nil {
			t.Fatalf("UpsertLead %d: %v", i, err)
		}
	}

	errs := [][4]string{
		{"list", "yandex", "кафе@район#3", "fetch after retries: http 502"},
		{"detail", "2gis", "https://2gis.ru/kazan/t2", "detail: timeout"},
	}
	for _, e := range errs {
		if err := s.AddError(e[0], e[1], e[2], e[3]); err != nil {
			t.Fatalf("AddError %v: %v", e, err)
		}
	}
	return s, runID
}

// TestLeadsByRun — полный скан строки leads в структуру Lead (§5/§8):
// порядок id ASC, JSON-массивы, bool-колонки, nil-хвост (last_review_at/
// branch_count), время первой вставки; чужой прогон — пусто.
func TestLeadsByRun(t *testing.T) {
	s, runID := seedReadFixture(t)

	leads, err := s.LeadsByRun(runID)
	if err != nil {
		t.Fatalf("LeadsByRun: %v", err)
	}
	if len(leads) != 2 {
		t.Fatalf("LeadsByRun = %d строк, хочу 2", len(leads))
	}

	// Порядок id ASC: aa11 вставлен первым.
	if leads[0].Fingerprint != "aa11" || leads[1].Fingerprint != "bb22" {
		t.Fatalf("порядок нарушен: %q, %q", leads[0].Fingerprint, leads[1].Fingerprint)
	}

	a := leads[0]
	if a.ID != 1 || a.RunID != runID || a.Kind != "pair" || a.Name != "Шоколад" || a.Niche != "кофейни" {
		t.Errorf("шапка лида: %+v", a)
	}
	if !reflect.DeepEqual(a.Categories, []string{"кофе", "десерты"}) {
		t.Errorf("Categories = %v", a.Categories)
	}
	if !reflect.DeepEqual(a.Socials, []string{"https://t.me/choco"}) {
		t.Errorf("Socials = %v", a.Socials)
	}
	if len(a.Bookings) != 0 {
		t.Errorf("Bookings = %v, хочу пустой", a.Bookings)
	}
	if a.District != "" { // R10: в БД всегда ''
		t.Errorf("District = %q, хочу ''", a.District)
	}
	if a.Phone != "78432911011, 78432911031" || a.Rating != 4.8 || a.Reviews != 100 {
		t.Errorf("phone/rating/reviews = %q/%v/%d", a.Phone, a.Rating, a.Reviews)
	}
	if !a.SiteYandex || a.Site2gis {
		t.Errorf("site-флаги = %v/%v", a.SiteYandex, a.Site2gis)
	}
	if a.YandexURL != "https://yandex.ru/maps/org/y1" || a.TwogisURL != "https://2gis.ru/kazan/t1" {
		t.Errorf("URL-ы = %q / %q", a.YandexURL, a.TwogisURL)
	}
	if a.Confidence != 0.72 || a.Score != 97.8 || a.Value != 92 {
		t.Errorf("conf/score/value = %v/%v/%v", a.Confidence, a.Score, a.Value)
	}
	if a.Tier != "A" || a.Why != "solvency 97.8/115" || !a.HasPhone || a.SentToTg {
		t.Errorf("tier/why/has_phone/sent_to_tg = %q/%q/%v/%v", a.Tier, a.Why, a.HasPhone, a.SentToTg)
	}
	if a.Solvency != 97.8 || a.SolvencyWhy != "итог" {
		t.Errorf("solvency = %v/%q", a.Solvency, a.SolvencyWhy)
	}
	if a.SocialsLive != 1 || a.SocialsChecked != 2 {
		t.Errorf("socials_live/checked = %d/%d", a.SocialsLive, a.SocialsChecked)
	}
	wantCreated := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	if !a.CreatedAt.Equal(wantCreated) {
		t.Errorf("CreatedAt = %v, хочу %v", a.CreatedAt, wantCreated)
	}
	wantLastReview := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	if a.LastReviewAt == nil || !a.LastReviewAt.Equal(wantLastReview) {
		t.Errorf("LastReviewAt = %v, хочу %v", a.LastReviewAt, wantLastReview)
	}
	if a.BranchCount == nil || *a.BranchCount != 3 {
		t.Errorf("BranchCount = %v, хочу 3", a.BranchCount)
	}

	// Второй лид: nil-хвост и время второй вставки.
	b := leads[1]
	if b.LastReviewAt != nil || b.BranchCount != nil {
		t.Errorf("LastReviewAt/BranchCount = %v/%v, хочу nil", b.LastReviewAt, b.BranchCount)
	}
	if !b.CreatedAt.Equal(wantCreated.Add(time.Hour)) {
		t.Errorf("CreatedAt = %v, хочу %v", b.CreatedAt, wantCreated.Add(time.Hour))
	}

	// Чужой прогон — пусто.
	empty, err := s.LeadsByRun(runID + 1)
	if err != nil {
		t.Fatalf("LeadsByRun чужой прогон: %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("чужой прогон: %d строк, хочу 0", len(empty))
	}
}

// TestErrorsByRun — ошибки fetch прогона: 2 строки, порядок id ASC,
// поля и created_at (RFC3339 из БД); чужой прогон — пусто.
func TestErrorsByRun(t *testing.T) {
	s, runID := seedReadFixture(t)

	rows, err := s.ErrorsByRun(runID)
	if err != nil {
		t.Fatalf("ErrorsByRun: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("ErrorsByRun = %d строк, хочу 2", len(rows))
	}
	first, second := rows[0], rows[1]
	if first.Stage != "list" || first.Source != "yandex" || first.Ref != "кафе@район#3" ||
		first.Message != "fetch after retries: http 502" {
		t.Errorf("строка 1 = %+v", first)
	}
	if second.Stage != "detail" || second.Source != "2gis" ||
		second.Ref != "https://2gis.ru/kazan/t2" || second.Message != "detail: timeout" {
		t.Errorf("строка 2 = %+v", second)
	}
	if first.CreatedAt.IsZero() || second.CreatedAt.IsZero() {
		t.Errorf("created_at нулевой: %v / %v", first.CreatedAt, second.CreatedAt)
	}

	empty, err := s.ErrorsByRun(runID + 1)
	if err != nil {
		t.Fatalf("ErrorsByRun чужой прогон: %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("чужой прогон: %d строк, хочу 0", len(empty))
	}
}

// TestAmbiguousByRun — только ambiguous-матчи прогона; имена/телефоны
// (join ", " из JSON orgs.phones)/card_url обеих сторон, confidence, method.
func TestAmbiguousByRun(t *testing.T) {
	s, runID := seedReadFixture(t)

	rows, err := s.AmbiguousByRun(runID)
	if err != nil {
		t.Fatalf("AmbiguousByRun: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("AmbiguousByRun = %d строк, хочу 1 (только ambiguous)", len(rows))
	}
	want := AmbiguousRow{
		YandexName:  "Шоколад",
		YandexPhone: "78432911011, 78432911012",
		YandexURL:   "https://yandex.ru/maps/org/y1",
		TwogisName:  "Шоколад",
		TwogisPhone: "78432911031",
		TwogisURL:   "https://2gis.ru/kazan/t1",
		Confidence:  0.72,
		Method:      "name+near",
	}
	if rows[0] != want {
		t.Errorf("AmbiguousRow = %+v, хочу %+v", rows[0], want)
	}

	empty, err := s.AmbiguousByRun(runID + 1)
	if err != nil {
		t.Fatalf("AmbiguousByRun чужой прогон: %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("чужой прогон: %d строк, хочу 0", len(empty))
	}
}

// TestOrgCounts — счётчики orgs прогона: всего, по источникам,
// с загруженными деталями.
func TestOrgCounts(t *testing.T) {
	s, runID := seedReadFixture(t)

	c, err := s.OrgCounts(runID)
	if err != nil {
		t.Fatalf("OrgCounts: %v", err)
	}
	want := OrgCounts{Total: 3, Yandex: 2, Twogis: 1, Details: 1}
	if c != want {
		t.Errorf("OrgCounts = %+v, хочу %+v", c, want)
	}
}
