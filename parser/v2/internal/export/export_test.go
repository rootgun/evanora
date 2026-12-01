package export

import (
	"encoding/json"
	"strings"
	"testing"
)

// Эталонная шапка v1 (RECON §9, 22 колонки) вшита в тест независимой
// строкой; эталонные файлы v1 в тестах НЕ читаются.
const v1Header = "name;niche;categories;address;district;phone;socials;bookings;" +
	"rating;reviews;tier;why;site_yandex;site_2gis;yandex_url;2gis_url;" +
	"confidence;score;value;kind;solvency;solvency_why"

// TestCSVHeader — контракт 24 колонок: 22 колонки v1 дословно (порядок и
// написание — RECON §9), 2 новые в конец (V2-SPEC §7).
func TestCSVHeader(t *testing.T) {
	if len(CSVHeader) != 24 {
		t.Fatalf("len(CSVHeader) = %d, ожидалось 24", len(CSVHeader))
	}
	if got := strings.Join(CSVHeader[0:22], ";"); got != v1Header {
		t.Errorf("шапка v1 не совпадает с эталоном RECON §9:\n  %s\nожидалось:\n  %s", got, v1Header)
	}
	wantTail := []string{"last_review_at", "branch_count"}
	for i, want := range wantTail {
		if got := CSVHeader[22+i]; got != want {
			t.Errorf("CSVHeader[%d] = %q, ожидалось %q", 22+i, got, want)
		}
	}
}

// TestFileNames — контракт состава файлов экспорта: 13 имён (V2-SPEC §7).
func TestFileNames(t *testing.T) {
	want := []string{
		"leads.csv", "tier_a.csv", "tier_b.csv", "tier_c.csv",
		"single_source.csv", "incomplete.csv", "all_leads.csv",
		"errors.csv", "ambiguous.csv",
		"leads.json", "leads.jsonl", "site_briefs.jsonl", "summary.json",
	}
	if len(FileNames) != len(want) {
		t.Fatalf("len(FileNames) = %d, ожидалось %d", len(FileNames), len(want))
	}
	for i, name := range want {
		if FileNames[i] != name {
			t.Errorf("FileNames[%d] = %q, ожидалось %q", i, FileNames[i], name)
		}
	}
}

// TestStatusJSON — JSON статуса CLI (R8, V2-SPEC §11): ключи в snake_case,
// порядок ключей — city, status, started_at, finished_at, stats; внутри stats
// порядок по summary.json; finished_at — null при nil; sent_tg всегда 0.
func TestStatusJSON(t *testing.T) {
	finished := "2026-12-01T12:00:00Z"
	st := Status{
		City:       "kazan",
		Status:     "finished",
		StartedAt:  "2026-12-01T10:00:00Z",
		FinishedAt: &finished,
		Stats: Stats{
			Orgs: 1, OrgsYandex: 2, Orgs2gis: 3, Details: 4, Leads: 5,
			Incomplete: 6, Single: 7, TierA: 8, TierB: 9, TierC: 10,
			SentTg: 0, PendingJobs: 11, FailedJobs: 12,
			SiteChecks:   map[string]int{"found": 1, "not_found": 2, "inconclusive": 3, "skipped": 4},
			SocialChecks: map[string]int{"alive": 1, "dead": 2, "unchecked": 3},
		},
	}
	// Ключи map-ов json.Marshal сортирует лексикографически (детерминизм Go).
	statsJSON := `{"orgs":1,"orgs_yandex":2,"orgs_2gis":3,"details":4,"leads":5,"incomplete":6,"single":7,"tier_a":8,"tier_b":9,"tier_c":10,"sent_tg":0,"pending_jobs":11,"failed_jobs":12,"site_checks":{"found":1,"inconclusive":3,"not_found":2,"skipped":4},"social_checks":{"alive":1,"dead":2,"unchecked":3}}`
	want := `{"city":"kazan","status":"finished","started_at":"2026-12-01T10:00:00Z","finished_at":"2026-12-01T12:00:00Z","stats":` + statsJSON + `}`
	b, err := json.Marshal(st)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if got := string(b); got != want {
		t.Errorf("JSON статуса не совпадает с эталоном §11:\n  %s\nожидалось:\n  %s", got, want)
	}
}

// TestStatusJSONZeroNil — нулевой Status: finished_at — null при nil,
// присутствуют все обязательные ключи §11 (city, stats, site_checks,
// social_checks), sent_tg — 0.
func TestStatusJSONZeroNil(t *testing.T) {
	b, err := json.Marshal(Status{})
	if err != nil {
		t.Fatalf("json.Marshal(Status{}): %v", err)
	}
	got := string(b)
	for _, key := range []string{`"city":`, `"stats":`, `"site_checks":`, `"social_checks":`} {
		if !strings.Contains(got, key) {
			t.Errorf("JSON Status{} не содержит ключ %s: %s", key, got)
		}
	}
	if !strings.Contains(got, `"sent_tg":0`) {
		t.Errorf("JSON Status{} не содержит \"sent_tg\":0: %s", got)
	}
	if !strings.Contains(got, `"finished_at":null`) {
		t.Errorf("JSON Status{} не содержит \"finished_at\":null при nil: %s", got)
	}
	// Порядок ключей верхнего уровня: city < status < started_at < finished_at < stats.
	order := []string{`"city"`, `"status"`, `"started_at"`, `"finished_at"`, `"stats"`}
	last := -1
	for _, key := range order {
		idx := strings.Index(got, key)
		if idx < 0 {
			t.Fatalf("JSON Status{} не содержит ключ %s: %s", key, got)
		}
		if idx < last {
			t.Errorf("порядок ключей нарушен: %s после предыдущего: %s", key, got)
		}
		last = idx
	}
}
