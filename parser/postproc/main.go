// postproc — постпроцессор парсера лидов.
//
// Зачем: исходники парсера утеряны, остался только бинарник. Старый бинарь
// продолжает скрапить, создавать лиды и уведомлять в TG. postproc добавляет
// поверх него защиту в глубине:
//
//   - единая проверка порога (min_reviews, min_rating) во всех точках выхода
//     лида: карантин БД, все экспорты (tier_a/b/c, all_leads, single_source,
//     incomplete, leads.csv/json/jsonl, site_briefs), гейт-аудит TG;
//   - solvency/solvency_why (0..100, формула v0) по весам из score.yaml —
//     единственного источника весов; веса не хардкодятся;
//   - перегенерация выгрузок с добавлением новых полей в конец (форматы
//     исходных файлов сохранены).
//
// Команды:
//
//	postproc recompute  -config config.yaml [-run N]   — солвенси + перегенерация выгрузок
//	postproc quarantine -config config.yaml            — перенос лидов ниже порога в leads_quarantine
//	postproc gate-check -config config.yaml            — аудит: лиды ниже порога в leads / ушедшие в TG
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"evanora/postproc/internal/config"
	"evanora/postproc/internal/export"
	"evanora/postproc/internal/score"
	"evanora/postproc/internal/solvency"
	"evanora/postproc/internal/store"
	"evanora/postproc/internal/threshold"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	cfgPath := fs.String("config", "config.yaml", "путь к config.yaml")
	runID := fs.Int64("run", 0, "run_id (0 = последний прогон)")
	dryRun := fs.Bool("dry-run", false, "quarantine: только показать, что будет перенесено")
	if err := fs.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}
	if err := run(cmd, *cfgPath, *runID, *dryRun); err != nil {
		fmt.Fprintf(os.Stderr, "postproc %s: %v\n", cmd, err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "использование: postproc <recompute|quarantine|gate-check> -config config.yaml [-run N] [-dry-run]")
}

func run(cmd, cfgPath string, runID int64, dryRun bool) error {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}
	spec, err := score.Load(cfg.ScorePath)
	if err != nil {
		return err
	}
	lims := threshold.Limits{MinReviews: cfg.Filters.MinReviews, MinRating: cfg.Filters.MinRating}

	switch cmd {
	case "recompute":
		return recompute(cfg, spec, lims, runID)
	case "quarantine":
		return quarantine(cfg, lims, dryRun)
	case "gate-check":
		return gateCheck(cfg, lims)
	default:
		usage()
		os.Exit(2)
	}
	return nil
}

func recompute(cfg *config.Config, spec *score.Spec, lims threshold.Limits, runID int64) error {
	db, err := store.Open(cfg.Storage.DB, true)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := store.EnsureSolvencyColumns(db); err != nil {
		return err
	}
	if runID == 0 {
		runID, err = store.LatestRunID(db)
		if err != nil {
			return err
		}
	}
	leads, err := store.LoadRun(db, runID)
	if err != nil {
		return err
	}

	// предупреждения о данных, которых нет (не молчим)
	if spec.NichesEmpty {
		fmt.Println("ПРЕДУПРЕЖДЕНИЕ: секция niches в score.yaml пуста — признак «ниша» исключён из расчёта (не заменяется нулём молча).")
	}
	fmt.Println("ПРЕДУПРЕЖДЕНИЕ: дат последних отзывов нет ни в БД, ни в raw_jsonl — признак «свежесть» исключён из расчёта.")
	fmt.Println("ПРЕДУПРЕЖДЕНИЕ: числа точек в данных нет — признак «точки» исключён из расчёта.")

	solv := make(map[int64]*export.Solv, len(leads))
	for _, l := range leads {
		res := solvency.Compute(spec, solvency.Input{
			Reviews:    l.Reviews,
			Rating:     l.Rating,
			Niche:      l.Niche,
			Socials:    l.SocialList,
			HasPhone:   l.HasPhone,
			SiteYandex: l.SiteYand,
			Site2GIS:   l.Site2GIS,
		})
		if err := store.SaveSolvency(db, l.ID, res.Value, res.Why); err != nil {
			return fmt.Errorf("save solvency lead %d: %w", l.ID, err)
		}
		solv[l.ID] = &export.Solv{Value: res.Value, Why: res.Why}
		if res.Value == nil {
			fmt.Printf("ПРЕДУПРЕЖДЕНИЕ: lead %d — solvency null (%s)\n", l.ID, strings.Join(res.Missing, ", "))
		}
	}

	report, err := export.WriteAll(cfg.Storage.ExportDir, lims, spec, cfg.City, leads, solv)
	if err != nil {
		return err
	}

	fmt.Printf("прогон %d: лидов %d, ниже порога %d\n", runID, len(leads), sumExcluded(report.Excluded))
	names := make([]string, 0, len(report.Files))
	for n := range report.Files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Printf("  %-20s %d строк\n", n, report.Files[n])
	}
	for reason, n := range report.Excluded {
		fmt.Printf("  отсев: %s — %d\n", reason, n)
	}
	return nil
}

func sumExcluded(m map[string]int) int {
	t := 0
	for _, v := range m {
		t += v
	}
	return t
}

func quarantine(cfg *config.Config, lims threshold.Limits, dryRun bool) error {
	db, err := store.Open(cfg.Storage.DB, !dryRun)
	if err != nil {
		return err
	}
	defer db.Close()

	below, err := store.BelowThreshold(db, lims.MinReviews, lims.MinRating)
	if err != nil {
		return err
	}
	viol, err := store.GateViolations(db, lims.MinReviews, lims.MinRating)
	if err != nil {
		return err
	}
	fmt.Printf("ниже порога в leads: %d, из них sent_to_tg=1: %d\n", below, viol)
	if dryRun {
		fmt.Println("dry-run: ничего не перенесено")
		return nil
	}
	n, err := store.Quarantine(db, lims.MinReviews, lims.MinRating)
	if err != nil {
		return err
	}
	fmt.Printf("перенесено в leads_quarantine: %d\n", n)
	after, err := store.BelowThreshold(db, lims.MinReviews, lims.MinRating)
	if err != nil {
		return err
	}
	if after != 0 {
		return fmt.Errorf("после карантина осталось строк ниже порога: %d", after)
	}
	return nil
}

func gateCheck(cfg *config.Config, lims threshold.Limits) error {
	db, err := store.Open(cfg.Storage.DB, false)
	if err != nil {
		return err
	}
	defer db.Close()

	below, err := store.BelowThreshold(db, lims.MinReviews, lims.MinRating)
	if err != nil {
		return err
	}
	viol, err := store.GateViolations(db, lims.MinReviews, lims.MinRating)
	if err != nil {
		return err
	}
	fmt.Printf("leads ниже порога: %d\n", below)
	fmt.Printf("sent_to_tg=1 и ниже порога: %d\n", viol)
	if below > 0 || viol > 0 {
		return fmt.Errorf("гейт не пройден: выполните postproc quarantine (лиды ниже порога: %d, в TG: %d)", below, viol)
	}
	fmt.Println("гейт пройден: строк ниже порога нет, в TG все лиды в пороге")
	return nil
}
