// status.go — команда status (§11/R8): JSON в stdout — city/status/
// started_at/finished_at/stats; finished_at = null, пока прогон идёт;
// sent_tg всегда 0 (R11). Порядок ключей — §11 дословно: поля структур
// = порядок JSON; SetEscapeHTML(false). Счётчики site_checks/
// social_checks — глобальные (в таблицах кэша нет run_id).
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"evanora/parser/v2/internal/store"
	"evanora/parser/v2/internal/verify"
)

// statusOut — верхний уровень JSON статуса: порядок полей = §11.
type statusOut struct {
	City       string   `json:"city"`
	Status     string   `json:"status"`
	StartedAt  string   `json:"started_at"`
	FinishedAt *string  `json:"finished_at"` // null, пока прогон не закрыт
	Stats      statsOut `json:"stats"`
}

// statsOut — блок stats §11: порядок ключей дословно (R8).
type statsOut struct {
	Orgs         int             `json:"orgs"`
	OrgsYandex   int             `json:"orgs_yandex"`
	Orgs2gis     int             `json:"orgs_2gis"`
	Details      int             `json:"details"`
	Leads        int             `json:"leads"`
	Incomplete   int             `json:"incomplete"`
	Single       int             `json:"single"`
	TierA        int             `json:"tier_a"`
	TierB        int             `json:"tier_b"`
	TierC        int             `json:"tier_c"`
	SentTg       int             `json:"sent_tg"` // всегда 0 (R11)
	PendingJobs  int             `json:"pending_jobs"`
	FailedJobs   int             `json:"failed_jobs"`
	SiteChecks   siteChecksOut   `json:"site_checks"`
	SocialChecks socialChecksOut `json:"social_checks"`
}

// siteChecksOut — счётчики кэша site_checks (§11): skipped — НЕ кэш, а
// формула по лидам прогона (см. skippedSiteChecks).
type siteChecksOut struct {
	Found        int `json:"found"`
	NotFound     int `json:"not_found"`
	Inconclusive int `json:"inconclusive"`
	Skipped      int `json:"skipped"`
}

// socialChecksOut — счётчики кэша social_checks (§11).
type socialChecksOut struct {
	Alive     int `json:"alive"`
	Dead      int `json:"dead"`
	Unchecked int `json:"unchecked"`
}

// cmdStatus — команда status: JSON статуса прогона (-run N или
// последний) в stdout, код 0; ошибки (в т.ч. «прогонов нет») — stderr, 1.
func cmdStatus(a *app, opts *options, stdout, stderr io.Writer) int {
	run, err := resolveRun(a, opts.runID)
	if err != nil {
		fmt.Fprintf(stderr, "status: %v\n", err)
		return exitFail
	}

	orgs, err := a.st.OrgCounts(run.ID)
	if err != nil {
		fmt.Fprintf(stderr, "status: %v\n", err)
		return exitFail
	}
	leads, err := a.st.LeadsByRun(run.ID)
	if err != nil {
		fmt.Fprintf(stderr, "status: %v\n", err)
		return exitFail
	}
	pending, err := a.st.CountJobs(run.ID, store.StatePending)
	if err != nil {
		fmt.Fprintf(stderr, "status: %v\n", err)
		return exitFail
	}
	failed, err := a.st.CountJobs(run.ID, store.StateFailed)
	if err != nil {
		fmt.Fprintf(stderr, "status: %v\n", err)
		return exitFail
	}
	siteCounts, err := a.st.SiteCheckCounts()
	if err != nil {
		fmt.Fprintf(stderr, "status: %v\n", err)
		return exitFail
	}
	socialCounts, err := a.st.SocialCheckCounts()
	if err != nil {
		fmt.Fprintf(stderr, "status: %v\n", err)
		return exitFail
	}
	skipped, err := skippedSiteChecks(a, leads)
	if err != nil {
		fmt.Fprintf(stderr, "status: %v\n", err)
		return exitFail
	}

	out := statusOut{
		City:      run.City,
		Status:    run.Status,
		StartedAt: run.StartedAt.UTC().Format(time.RFC3339),
	}
	if run.FinishedAt != nil {
		v := run.FinishedAt.UTC().Format(time.RFC3339)
		out.FinishedAt = &v
	}

	// Passing-набор — единый порог R5 (формулы брифа: leads — все
	// passing; incomplete — без телефона; single — kind=single;
	// tier_* — passing по tier).
	minReviews, minRating := a.cfg.Filters.MinReviews, a.cfg.Filters.MinRating
	for _, l := range leads {
		if !thresholdPass(l, minReviews, minRating) {
			continue
		}
		out.Stats.Leads++
		if !l.HasPhone {
			out.Stats.Incomplete++
		}
		if l.Kind == "single" {
			out.Stats.Single++
		}
		switch l.Tier {
		case "A":
			out.Stats.TierA++
		case "B":
			out.Stats.TierB++
		case "C":
			out.Stats.TierC++
		}
	}
	out.Stats.Orgs = orgs.Total
	out.Stats.OrgsYandex = orgs.Yandex
	out.Stats.Orgs2gis = orgs.Twogis
	out.Stats.Details = orgs.Details
	out.Stats.SentTg = 0 // R11
	out.Stats.PendingJobs = pending
	out.Stats.FailedJobs = failed
	// Отсутствующий статус кэша — 0 (§11: все ключи в JSON присутствуют).
	out.Stats.SiteChecks = siteChecksOut{
		Found:        siteCounts["found"],
		NotFound:     siteCounts["not_found"],
		Inconclusive: siteCounts["inconclusive"],
		Skipped:      skipped,
	}
	out.Stats.SocialChecks = socialChecksOut{
		Alive:     socialCounts["alive"],
		Dead:      socialCounts["dead"],
		Unchecked: socialCounts["unchecked"],
	}

	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		fmt.Fprintf(stderr, "status: %v\n", err)
		return exitFail
	}
	return 0
}

// thresholdPass — порог R5 на лидах статуса (ruling: единственная точка
// проверки — threshold.Pass, как в экспорте Ф5).
func thresholdPass(l store.Lead, minReviews int, minRating float64) bool {
	return l.Reviews >= minReviews && l.Rating >= minRating
}

// skippedSiteChecks — skipped (post-фактум, ruling плана Ф6/Review Focus
// №5): passing-лиды прогона БЕЗ своего сайта (site_yandex==0 &&
// site_2gis==0), чей ключ verify.Key(verify.Query(name, phones))
// отсутствует в кэше site_checks; phones — split(l.Phone, ", ").
// Формула детерминированная — работает и для прерванного прогона.
func skippedSiteChecks(a *app, leads []store.Lead) (int, error) {
	minReviews, minRating := a.cfg.Filters.MinReviews, a.cfg.Filters.MinRating
	skipped := 0
	for _, l := range leads {
		if !thresholdPass(l, minReviews, minRating) {
			continue
		}
		if l.SiteYandex || l.Site2gis {
			continue
		}
		phones := strings.Split(l.Phone, ", ")
		key := verify.Key(verify.Query(l.Name, phones))
		_, ok, err := a.st.SiteCheck(key)
		if err != nil {
			return 0, fmt.Errorf("site_check %s: %w", key, err)
		}
		if !ok {
			skipped++
		}
	}
	return skipped, nil
}
