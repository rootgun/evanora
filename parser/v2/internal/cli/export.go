// export.go — команда export (§11): перегенерация всех экспортов
// прогона без парсинга и verify. resolveRun → выборки из store →
// export.WriteAll (Ф5, единая точка порога R5 внутри) → краткая сводка
// «файл: N» в stderr (формат свободный, не контракт).
package cli

import (
	"fmt"
	"io"
	"maps"
	"slices"

	"evanora/parser/v2/internal/export"
	"evanora/parser/v2/internal/store"
)

// cmdExport — команда export: по прогону (-run N или последний)
// собирает вход WriteAll из БД и перегенерирует 13 файлов §7 в
// cfg.Storage.ExportDir.
func cmdExport(a *app, opts *options, stderr io.Writer) int {
	run, err := resolveRun(a, opts.runID)
	if err != nil {
		fmt.Fprintf(stderr, "export: %v\n", err)
		return exitFail
	}

	leads, err := a.st.LeadsByRun(run.ID)
	if err != nil {
		fmt.Fprintf(stderr, "export: %v\n", err)
		return exitFail
	}
	errs, err := a.st.ErrorsByRun(run.ID)
	if err != nil {
		fmt.Fprintf(stderr, "export: %v\n", err)
		return exitFail
	}
	amb, err := a.st.AmbiguousByRun(run.ID)
	if err != nil {
		fmt.Fprintf(stderr, "export: %v\n", err)
		return exitFail
	}
	orgs, err := a.st.OrgCounts(run.ID)
	if err != nil {
		fmt.Fprintf(stderr, "export: %v\n", err)
		return exitFail
	}
	pending, err := a.st.CountJobs(run.ID, store.StatePending)
	if err != nil {
		fmt.Fprintf(stderr, "export: %v\n", err)
		return exitFail
	}
	failed, err := a.st.CountJobs(run.ID, store.StateFailed)
	if err != nil {
		fmt.Fprintf(stderr, "export: %v\n", err)
		return exitFail
	}

	rep, err := export.WriteAll(a.cfg.Storage.ExportDir, export.Input{
		Run:    *run,
		Limits: export.Limits{MinReviews: a.cfg.Filters.MinReviews, MinRating: a.cfg.Filters.MinRating},
		Leads:  leads, Errors: errs, Ambiguous: amb, Orgs: orgs,
		PendingJobs: pending, FailedJobs: failed,
	})
	if err != nil {
		fmt.Fprintf(stderr, "export: %v\n", err)
		return exitFail
	}

	// Краткая сводка: одна строка на файл «имя: строк данных» (имена —
	// по алфавиту, чтобы вывод не зависел от порядка в map).
	fmt.Fprintf(stderr, "export: прогон %d, файлов %d\n", run.ID, len(rep.Files))
	for _, name := range slices.Sorted(maps.Keys(rep.Files)) {
		fmt.Fprintf(stderr, "%s: %d\n", name, rep.Files[name])
	}
	return 0
}
