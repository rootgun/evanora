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
