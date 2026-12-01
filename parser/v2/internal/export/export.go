// Package export — контракты выгрузок v2 (V2-SPEC §7, R8): единая шапка CSV,
// состав файлов и структура JSON статуса CLI. Пакет чистый: только данные,
// записи файлов (Ф2) и выборка строк из store.Lead здесь нет — Lead из
// internal/store лишь источник значений колонок (22 колонки v1 + 2 новые).
//
// Кодировка UTF-8, LF, разделитель «;» (§7); форматы значений — RECON §9.
package export

// CSVHeader — единая шапка всех 7 CSV выгрузок лидов (§7): 22 колонки v1
// (RECON §9, дословно) + 2 новые в конец (last_review_at, branch_count).
var CSVHeader = []string{
	"name", "niche", "categories", "address", "district", "phone",
	"socials", "bookings", "rating", "reviews", "tier", "why",
	"site_yandex", "site_2gis", "yandex_url", "2gis_url",
	"confidence", "score", "value", "kind", "solvency", "solvency_why",
	"last_review_at", "branch_count",
}

// FileNames — состав файлов экспорта (§7), 13 штук; в summary.json попадает
// как files относительно storage.export_dir (R7).
var FileNames = []string{
	"leads.csv", "tier_a.csv", "tier_b.csv", "tier_c.csv",
	"single_source.csv", "incomplete.csv", "all_leads.csv",
	"errors.csv", "ambiguous.csv",
	"leads.json", "leads.jsonl", "site_briefs.jsonl", "summary.json",
}

// Status — JSON-вывод `scraper2 status` (R8, V2-SPEC §11). Порядок ключей —
// по образцу summary.json; files в статус НЕ входит (R7/R8). finished_at —
// null, пока прогон идёт.
type Status struct {
	City       string  `json:"city"`
	Status     string  `json:"status"`
	StartedAt  string  `json:"started_at"`
	FinishedAt *string `json:"finished_at"` // null если идёт
	Stats      Stats   `json:"stats"`
}

// Stats — сводка прогона: блок summary.json (§7) + счётчики проверок
// site_checks/social_checks (только в статусе, в summary.json не входят).
// Порядок полей — как в §11; sent_tg всегда 0 (R11, поле для совместимости).
type Stats struct {
	Orgs         int            `json:"orgs"`
	OrgsYandex   int            `json:"orgs_yandex"`
	Orgs2gis     int            `json:"orgs_2gis"`
	Details      int            `json:"details"`
	Leads        int            `json:"leads"`
	Incomplete   int            `json:"incomplete"`
	Single       int            `json:"single"`
	TierA        int            `json:"tier_a"`
	TierB        int            `json:"tier_b"`
	TierC        int            `json:"tier_c"`
	SentTg       int            `json:"sent_tg"` // всегда 0 (R11)
	PendingJobs  int            `json:"pending_jobs"`
	FailedJobs   int            `json:"failed_jobs"`
	SiteChecks   map[string]int `json:"site_checks"`   // found/not_found/inconclusive/skipped
	SocialChecks map[string]int `json:"social_checks"` // alive/dead/unchecked
}
