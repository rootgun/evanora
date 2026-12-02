// summary.json (Ф5, V2-SPEC §7): город/статус/время прогона, блок stats
// (13 счётчиков, sent_tg всегда 0 — R11, site_checks/social_checks не
// входят — они только в CLI status) и files — 12 имён относительно
// storage.export_dir в эталонном порядке (R7, без путей, без summary.json).
// Формат — Encoder с SetIndent 2 пробела и без HTML-эскейпов (как эталон).
package export

import (
	"encoding/json"
	"os"
	"time"

	"evanora/parser/v2/internal/store"
)

// Summary — структура summary.json: порядок ключей = порядок полей.
type Summary struct {
	City       string       `json:"city"`
	Status     string       `json:"status"`
	StartedAt  string       `json:"started_at"`
	FinishedAt *string      `json:"finished_at"` // null, пока прогон идёт
	Stats      SummaryStats `json:"stats"`
	Files      []string     `json:"files"`
}

// SummaryStats — блок stats summary.json (§7). Отдельная от Stats
// (export.go): без site_checks/social_checks.
type SummaryStats struct {
	Orgs        int `json:"orgs"`
	OrgsYandex  int `json:"orgs_yandex"`
	Orgs2gis    int `json:"orgs_2gis"`
	Details     int `json:"details"`
	Leads       int `json:"leads"`
	Incomplete  int `json:"incomplete"`
	Single      int `json:"single"`
	TierA       int `json:"tier_a"`
	TierB       int `json:"tier_b"`
	TierC       int `json:"tier_c"`
	SentTg      int `json:"sent_tg"` // всегда 0 (R11)
	PendingJobs int `json:"pending_jobs"`
	FailedJobs  int `json:"failed_jobs"`
}

// summaryFileOrder — files в эталонном порядке: имена файлов относительно
// каталога экспорта (R7), без summary.json.
var summaryFileOrder = []string{
	"leads.csv", "tier_a.csv", "tier_b.csv", "tier_c.csv",
	"single_source.csv", "incomplete.csv", "all_leads.csv",
	"leads.jsonl", "leads.json", "site_briefs.jsonl",
	"errors.csv", "ambiguous.csv",
}

// buildSummary собирает Summary прогона: счётчики из наборов WriteAll
// (leads/incomplete — passing; single — ВСЕ passing kind=single, включая
// без телефона — как в эталоне 517; tier_* — наборы с телефоном).
func buildSummary(in Input, passing, incomplete, tierA, tierB, tierC []store.Lead) Summary {
	s := Summary{
		City:      in.Run.City,
		Status:    in.Run.Status,
		StartedAt: in.Run.StartedAt.UTC().Format(time.RFC3339),
		Files:     summaryFileOrder,
	}
	if in.Run.FinishedAt != nil {
		v := in.Run.FinishedAt.UTC().Format(time.RFC3339)
		s.FinishedAt = &v
	}
	single := 0
	for _, l := range passing {
		if l.Kind == "single" {
			single++
		}
	}
	s.Stats = SummaryStats{
		Orgs: in.Orgs.Total, OrgsYandex: in.Orgs.Yandex, Orgs2gis: in.Orgs.Twogis,
		Details: in.Orgs.Details, Leads: len(passing), Incomplete: len(incomplete),
		Single: single, TierA: len(tierA), TierB: len(tierB), TierC: len(tierC),
		SentTg: 0, PendingJobs: in.PendingJobs, FailedJobs: in.FailedJobs,
	}
	return s
}

// writeSummary пишет summary.json: отступ 2 пробела, без HTML-эскейпов.
func writeSummary(path string, s Summary) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(s)
}
