// recompute.go — команда recompute (§11, R14): пересчёт solvency/tier/why
// прогона по данным лидов — ТА ЖЕ функция пересчёта, что у run (Task 5:
// solvencyInput + solvency.Compute), БЕЗ verify и БЕЗ сети. Кэш
// social_checks НЕ читается (§11): непроверенные соцссылки дают признак 0
// с предупреждением — это даёт сам solvency.Input с Checked=0. Затем
// WriteAll (13 файлов §7) и краткая сводка в stderr.
package cli

import (
	"fmt"
	"io"
	"time"

	"evanora/parser/v2/internal/export"
	"evanora/parser/v2/internal/solvency"
)

// cmdRecompute — команда recompute: прогон (-run N или последний,
// resolveRun), лиды прогона → solvency.Compute → UpsertLead → WriteAll.
// R14: пересчёт — отдельная команда, не второй проход run.
func cmdRecompute(a *app, opts *options, stdout, stderr io.Writer) int {
	run, err := resolveRun(a, opts.runID)
	if err != nil {
		fmt.Fprintf(stderr, "recompute: %v\n", err)
		return exitFail
	}

	leads, err := a.st.LeadsByRun(run.ID)
	if err != nil {
		fmt.Fprintf(stderr, "recompute: %v\n", err)
		return exitFail
	}
	// Пересчёт по данным лида (solvencyInput — общая с run-фазой):
	// Score=Value=Solvency, Tier, Why=SolvencyWhy; остальные поля лида
	// уже в строке — UpsertLead обновляет их прочитанными значениями.
	now := time.Now()
	for _, l := range leads {
		res := solvency.Compute(solvencyInput(l), a.sc, now)
		applySolvency(&l, res)
		if err := a.st.UpsertLead(l); err != nil {
			fmt.Fprintf(stderr, "recompute: %v\n", err)
			return exitFail
		}
	}

	// WriteAll: 13 файлов §7 перегенерированы по текущим данным. Порог —
	// из конфига: §11 не определяет порог флага для recompute (флаг
	// -min-reviews задаётся в run-команде при создании прогона).
	input, leads, err := collectExport(a, run,
		a.cfg.Filters.MinReviews, a.cfg.Filters.MinRating)
	if err != nil {
		fmt.Fprintf(stderr, "recompute: %v\n", err)
		return exitFail
	}
	rep, err := export.WriteAll(a.cfg.Storage.ExportDir, input)
	if err != nil {
		fmt.Fprintf(stderr, "recompute: %v\n", err)
		return exitFail
	}

	fmt.Fprintf(stderr, "recompute: прогон %d, лидов %d, файлов %d\n",
		run.ID, len(leads), len(rep.Files))
	return 0
}
