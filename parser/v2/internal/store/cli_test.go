// Тесты read-API Ф6 (cli.go): глобальные счётчики кэшей site_checks/
// social_checks (в таблицах нет run_id — счётчики не по прогону) и
// UpdateLeadSocials. Только временные БД (t.TempDir()).
package store

import (
	"reflect"
	"testing"
	"time"
)

// TestSiteCheckCounts — счётчик по status: found×2, not_found×1,
// inconclusive×1; отсутствующего статуса в map нет (не 0).
func TestSiteCheckCounts(t *testing.T) {
	s := openTemp(t)
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	checks := []SiteCheck{
		{Key: "k1", Query: "q1", Status: "found", CheckedAt: now},
		{Key: "k2", Query: "q2", Status: "not_found", CheckedAt: now},
		{Key: "k3", Query: "q3", Status: "inconclusive", CheckedAt: now},
		{Key: "k4", Query: "q4", Status: "found", CheckedAt: now},
	}
	for i, c := range checks {
		if err := s.PutSiteCheck(c); err != nil {
			t.Fatalf("PutSiteCheck %d: %v", i, err)
		}
	}

	got, err := s.SiteCheckCounts()
	if err != nil {
		t.Fatalf("SiteCheckCounts: %v", err)
	}
	want := map[string]int{"found": 2, "not_found": 1, "inconclusive": 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SiteCheckCounts = %v, хочу %v", got, want)
	}
}

// TestSocialCheckCounts — счётчик по status: alive×2, dead×1;
// unchecked отсутствует в кэше → нет ключа в map.
func TestSocialCheckCounts(t *testing.T) {
	s := openTemp(t)
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	checks := []SocialCheck{
		{Key: "s1", Status: "alive", CheckedAt: now},
		{Key: "s2", Status: "dead", CheckedAt: now},
		{Key: "s3", Status: "alive", CheckedAt: now},
	}
	for i, c := range checks {
		if err := s.PutSocialCheck(c); err != nil {
			t.Fatalf("PutSocialCheck %d: %v", i, err)
		}
	}

	got, err := s.SocialCheckCounts()
	if err != nil {
		t.Fatalf("SocialCheckCounts: %v", err)
	}
	want := map[string]int{"alive": 2, "dead": 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SocialCheckCounts = %v, хочу %v", got, want)
	}
}

// TestCheckCountsEmpty — пустой кэш: пустая map (не 0-значения).
func TestCheckCountsEmpty(t *testing.T) {
	s := openTemp(t)

	site, err := s.SiteCheckCounts()
	if err != nil {
		t.Fatalf("SiteCheckCounts: %v", err)
	}
	if len(site) != 0 {
		t.Errorf("SiteCheckCounts пустой БД = %v, хочу пустую map", site)
	}
	soc, err := s.SocialCheckCounts()
	if err != nil {
		t.Fatalf("SocialCheckCounts: %v", err)
	}
	if len(soc) != 0 {
		t.Errorf("SocialCheckCounts пустой БД = %v, хочу пустую map", soc)
	}
}

// TestOrgBySourceID — чтение орга по (source, source_id) (Task 3
// runDetailPhase): все поля восстанавливаются, включая JSON-массивы,
// NULL-поля и details_fetched; отсутствующий орг — ok=false.
func TestOrgBySourceID(t *testing.T) {
	s := openTemp(t)
	runID, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	lastReview := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	branch := 3
	if err := s.UpsertOrg(Org{
		RunID: runID, Source: "yandex", SourceID: "y-1", Name: "Шоколад",
		NameNorm: "шоколад", Address: "ул. Батыева, 17", AddressNorm: "батыева 17",
		Lat: 55.87, Lon: 49.1,
		Phones:   []string{"78432911016"},
		Rubrics:  []string{"Барбершоп", "Салон красоты"},
		Socials:  []string{"https://vk.com/x"},
		Bookings: []string{"https://book.example/x"},
		Rating:   4.8, Reviews: 59, HasSite: true, SiteURL: "https://x.ru",
		CardURL: "https://yandex.ru/maps/org/x/1/", DetailsFetched: true,
		LastReviewAt: &lastReview, BranchCount: &branch,
	}); err != nil {
		t.Fatalf("UpsertOrg: %v", err)
	}

	o, ok, err := s.OrgBySourceID("yandex", "y-1")
	if err != nil {
		t.Fatalf("OrgBySourceID: %v", err)
	}
	if !ok {
		t.Fatal("OrgBySourceID: ok = false, хочу true")
	}
	if o.RunID != runID || o.Source != "yandex" || o.SourceID != "y-1" {
		t.Errorf("run/source/source_id = %d/%q/%q", o.RunID, o.Source, o.SourceID)
	}
	if o.Name != "Шоколад" || o.NameNorm != "шоколад" ||
		o.Address != "ул. Батыева, 17" || o.AddressNorm != "батыева 17" {
		t.Errorf("имя/адрес = %q/%q/%q/%q", o.Name, o.NameNorm, o.Address, o.AddressNorm)
	}
	if o.Lat != 55.87 || o.Lon != 49.1 {
		t.Errorf("lat/lon = %v/%v, хочу 55.87/49.1", o.Lat, o.Lon)
	}
	if len(o.Phones) != 1 || o.Phones[0] != "78432911016" {
		t.Errorf("phones = %q, хочу [78432911016]", o.Phones)
	}
	if len(o.Rubrics) != 2 || o.Rubrics[0] != "Барбершоп" {
		t.Errorf("rubrics = %q, хочу [Барбершоп Салон красоты]", o.Rubrics)
	}
	if len(o.Socials) != 1 || o.Socials[0] != "https://vk.com/x" {
		t.Errorf("socials = %q", o.Socials)
	}
	if len(o.Bookings) != 1 || o.Bookings[0] != "https://book.example/x" {
		t.Errorf("bookings = %q", o.Bookings)
	}
	if o.Rating != 4.8 || o.Reviews != 59 {
		t.Errorf("rating/reviews = %v/%d, хочу 4.8/59", o.Rating, o.Reviews)
	}
	if !o.HasSite || o.SiteURL != "https://x.ru" {
		t.Errorf("has_site/site_url = %v/%q", o.HasSite, o.SiteURL)
	}
	if o.CardURL != "https://yandex.ru/maps/org/x/1/" || !o.DetailsFetched {
		t.Errorf("card_url/details_fetched = %q/%v", o.CardURL, o.DetailsFetched)
	}
	if o.District != "" { // R10: district всегда ''
		t.Errorf("district = %q, хочу пустую строку", o.District)
	}
	if o.FetchedAt.IsZero() {
		t.Error("fetched_at не прочитан")
	}
	if o.LastReviewAt == nil || !o.LastReviewAt.Equal(lastReview) {
		t.Errorf("last_review_at = %v, хочу %v", o.LastReviewAt, lastReview)
	}
	if o.BranchCount == nil || *o.BranchCount != 3 {
		t.Errorf("branch_count = %v, хочу 3", o.BranchCount)
	}

	// NULL-поля: without last_review_at/branch_count.
	if err := s.UpsertOrg(Org{
		RunID: runID, Source: "2gis", SourceID: "t-1", Name: "Аймеди",
	}); err != nil {
		t.Fatalf("UpsertOrg 2: %v", err)
	}
	o, ok, err = s.OrgBySourceID("2gis", "t-1")
	if err != nil || !ok {
		t.Fatalf("OrgBySourceID t-1: ok=%v err=%v", ok, err)
	}
	if o.LastReviewAt != nil || o.BranchCount != nil {
		t.Errorf("NULL-поля: last_review_at/branch_count = %v/%v, хочу nil/nil",
			o.LastReviewAt, o.BranchCount)
	}

	// Отсутствующий орг.
	o, ok, err = s.OrgBySourceID("yandex", "нет")
	if err != nil {
		t.Fatalf("OrgBySourceID отсутствующего: %v", err)
	}
	if ok || o != nil {
		t.Errorf("отсутствующий орг: ok=%v o=%v, хочу false/nil", ok, o)
	}
}

// TestOrgsByRun — орги одного прогона, порядок id ASC; орги чужих
// прогонов не попадают.
func TestOrgsByRun(t *testing.T) {
	s := openTemp(t)
	r1, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun 1: %v", err)
	}
	r2, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun 2: %v", err)
	}
	for _, o := range []Org{
		{RunID: r1, Source: "yandex", SourceID: "y1", Name: "А"},
		{RunID: r2, Source: "yandex", SourceID: "y2", Name: "Б"},
		{RunID: r1, Source: "2gis", SourceID: "t1", Name: "В"},
	} {
		if err := s.UpsertOrg(o); err != nil {
			t.Fatalf("UpsertOrg %s/%s: %v", o.Source, o.SourceID, err)
		}
	}

	orgs, err := s.OrgsByRun(r1)
	if err != nil {
		t.Fatalf("OrgsByRun(%d): %v", r1, err)
	}
	if len(orgs) != 2 {
		t.Fatalf("OrgsByRun(%d) = %d строк, хочу 2", r1, len(orgs))
	}
	if orgs[0].SourceID != "y1" || orgs[1].SourceID != "t1" {
		t.Errorf("порядок = %q,%q, хочу y1,t1 (id ASC)", orgs[0].SourceID, orgs[1].SourceID)
	}
	if orgs[0].Name != "А" || orgs[1].Name != "В" {
		t.Errorf("имена = %q,%q", orgs[0].Name, orgs[1].Name)
	}

	orgs, err = s.OrgsByRun(r2)
	if err != nil {
		t.Fatalf("OrgsByRun(%d): %v", r2, err)
	}
	if len(orgs) != 1 || orgs[0].SourceID != "y2" {
		t.Fatalf("OrgsByRun(%d) = %v, хочу только y2", r2, orgs)
	}
}

// TestMatchesByRun — пары матчинга прогона (Task 4 buildLeads): порядок
// id ASC, все поля; чужие пары не попадают.
func TestMatchesByRun(t *testing.T) {
	s := openTemp(t)
	runID, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	// matches.run_id = текущий прогон (currentRunIDExpr): создан один.
	for _, m := range []Match{
		{YandexOrgID: 1, TwogisOrgID: 2, Confidence: 0.98, Method: "phone", Status: "matched"},
		{YandexOrgID: 3, TwogisOrgID: 4, Confidence: 0.72, Method: "name+near", Status: "ambiguous"},
	} {
		if err := s.UpsertMatch(m); err != nil {
			t.Fatalf("UpsertMatch %d-%d: %v", m.YandexOrgID, m.TwogisOrgID, err)
		}
	}

	rows, err := s.MatchesByRun(runID)
	if err != nil {
		t.Fatalf("MatchesByRun: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("MatchesByRun = %d строк, хочу 2", len(rows))
	}
	if rows[0].YandexOrgID != 1 || rows[0].TwogisOrgID != 2 ||
		rows[0].Confidence != 0.98 || rows[0].Method != "phone" || rows[0].Status != "matched" {
		t.Errorf("rows[0] = %+v", rows[0])
	}
	if rows[1].YandexOrgID != 3 || rows[1].Status != "ambiguous" {
		t.Errorf("rows[1] = %+v, порядок id ASC нарушен", rows[1])
	}
}

// TestUpdateLeadSocials — UPDATE leads SET socials_live/socials_checked:
// LeadsByRun отдаёт обновлённые значения.
func TestUpdateLeadSocials(t *testing.T) {
	s := openTemp(t)
	runID, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if err := s.UpsertLead(Lead{
		RunID: runID, Kind: "single", Name: "Соло",
		Phone: "78432911001", Rating: 4, Reviews: 10,
		HasPhone: true, Fingerprint: "fp-solo",
	}); err != nil {
		t.Fatalf("UpsertLead: %v", err)
	}

	leads, err := s.LeadsByRun(runID)
	if err != nil {
		t.Fatalf("LeadsByRun: %v", err)
	}
	if len(leads) != 1 {
		t.Fatalf("LeadsByRun = %d строк, хочу 1", len(leads))
	}
	id := leads[0].ID

	if err := s.UpdateLeadSocials(id, 1, 2); err != nil {
		t.Fatalf("UpdateLeadSocials: %v", err)
	}

	leads, err = s.LeadsByRun(runID)
	if err != nil {
		t.Fatalf("LeadsByRun повторно: %v", err)
	}
	if leads[0].SocialsLive != 1 || leads[0].SocialsChecked != 2 {
		t.Errorf("socials_live/checked = %d/%d, хочу 1/2",
			leads[0].SocialsLive, leads[0].SocialsChecked)
	}
}
