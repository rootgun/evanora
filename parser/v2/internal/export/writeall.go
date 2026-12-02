// WriteAll — оркестрация всех выгрузок v2 (Ф5, V2-SPEC §7): перенос
// postproc.WriteAll. ЕДИНАЯ точка проверки порога threshold.Pass — ровно
// один раз на лид; не прошедшие не попадают ни в один файл, причина —
// threshold.RejectReason. Наборы: tier_* — has_phone, score DESC/id ASC;
// leads.csv/json/briefs — has_phone; all_leads/jsonl — все passing;
// single_source — has_phone и kind=single; incomplete — passing без
// телефона; errors/ambiguous — вход как есть (без порога). 12 файлов +
// summary.json последним; Report.Files — строки данных (без шапки).
package export

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"evanora/parser/v2/internal/store"
	"evanora/parser/v2/internal/threshold"
)

// Limits — порог допуска R5 (границы включительные, threshold.Pass).
type Limits struct {
	MinReviews int
	MinRating  float64
}

// Input — данные одного прогона для WriteAll (Ф6 собирает из store).
type Input struct {
	Run         store.Run
	Limits      Limits
	Leads       []store.Lead
	Errors      []store.ErrorRow
	Ambiguous   []store.AmbiguousRow
	Orgs        store.OrgCounts
	PendingJobs int
	FailedJobs  int
}

// Report — сводка перегенерации: файл → строк данных (без шапки) и
// причина отсева порога → число лидов.
type Report struct {
	Files    map[string]int
	Excluded map[string]int
}

// filter — подмножество лидов по предикату (порядок входа сохраняется).
func filter(in []store.Lead, ok func(store.Lead) bool) []store.Lead {
	out := make([]store.Lead, 0, len(in))
	for _, l := range in {
		if ok(l) {
			out = append(out, l)
		}
	}
	return out
}

// WriteAll пишет все 13 файлов §7 в каталог dir.
func WriteAll(dir string, in Input) (*Report, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir %s: %w", dir, err)
	}
	rep := &Report{Files: map[string]int{}, Excluded: map[string]int{}}

	// ЕДИНАЯ точка проверки порога для ВСЕХ выгрузок.
	passing := make([]store.Lead, 0, len(in.Leads))
	for _, l := range in.Leads {
		if threshold.Pass(l.Reviews, l.Rating, in.Limits.MinReviews, in.Limits.MinRating) {
			passing = append(passing, l)
		} else {
			rep.Excluded[threshold.RejectReason(l.Reviews, l.Rating, in.Limits.MinReviews, in.Limits.MinRating)]++
		}
	}

	withPhone := filter(passing, func(l store.Lead) bool { return l.HasPhone })
	byTier := func(t string) []store.Lead {
		out := filter(withPhone, func(l store.Lead) bool { return l.Tier == t })
		sort.Slice(out, func(i, j int) bool {
			if out[i].Score != out[j].Score {
				return out[i].Score > out[j].Score
			}
			return out[i].ID < out[j].ID
		})
		return out
	}
	tierA, tierB, tierC := byTier("A"), byTier("B"), byTier("C")
	singles := filter(withPhone, func(l store.Lead) bool { return l.Kind == "single" })
	incomplete := filter(passing, func(l store.Lead) bool { return !l.HasPhone })

	csvSets := map[string][]store.Lead{
		"leads.csv":         withPhone,
		"tier_a.csv":        tierA,
		"tier_b.csv":        tierB,
		"tier_c.csv":        tierC,
		"single_source.csv": singles,
		"incomplete.csv":    incomplete,
		"all_leads.csv":     passing, // все passing, включая без телефона
	}
	for _, name := range []string{"leads.csv", "tier_a.csv", "tier_b.csv",
		"tier_c.csv", "single_source.csv", "incomplete.csv", "all_leads.csv"} {
		if err := writeLeadsCSV(filepath.Join(dir, name), csvSets[name]); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		rep.Files[name] = len(csvSets[name])
	}

	if err := writeLeadsJSON(filepath.Join(dir, "leads.json"), withPhone); err != nil {
		return nil, fmt.Errorf("leads.json: %w", err)
	}
	rep.Files["leads.json"] = len(withPhone)

	if err := writeLeadsJSONL(filepath.Join(dir, "leads.jsonl"), passing); err != nil {
		return nil, fmt.Errorf("leads.jsonl: %w", err)
	}
	rep.Files["leads.jsonl"] = len(passing)

	if err := writeBriefs(filepath.Join(dir, "site_briefs.jsonl"), withPhone, in.Run.City); err != nil {
		return nil, fmt.Errorf("site_briefs.jsonl: %w", err)
	}
	rep.Files["site_briefs.jsonl"] = len(withPhone)

	if err := writeErrorsCSV(filepath.Join(dir, "errors.csv"), in.Errors); err != nil {
		return nil, fmt.Errorf("errors.csv: %w", err)
	}
	rep.Files["errors.csv"] = len(in.Errors)

	if err := writeAmbiguousCSV(filepath.Join(dir, "ambiguous.csv"), in.Ambiguous); err != nil {
		return nil, fmt.Errorf("ambiguous.csv: %w", err)
	}
	rep.Files["ambiguous.csv"] = len(in.Ambiguous)

	// summary.json — последним (13-й файл).
	if err := writeSummary(filepath.Join(dir, "summary.json"),
		buildSummary(in, passing, incomplete, tierA, tierB, tierC)); err != nil {
		return nil, fmt.Errorf("summary.json: %w", err)
	}

	return rep, nil
}
