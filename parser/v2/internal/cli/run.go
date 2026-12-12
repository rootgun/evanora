// run.go — каркас пайплайна §3 (Task 3): состояние конвейера (pipeline),
// пороги R5 из флагов против конфига и постановка list-джобов (R6).
// Соединение фаз в команду run — Task 5 (cmdRun); здесь только
// строительные блоки фаз.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strconv"

	"evanora/parser/v2/internal/export"
	"evanora/parser/v2/internal/fetch"
	"evanora/parser/v2/internal/sources/yandex"
	"evanora/parser/v2/internal/store"
	"evanora/parser/v2/internal/verify"
)

// Имена источников в jobs/orgs (§8) — литералы эталона v1.
const (
	sourceYandex = "yandex"
	source2gis   = "2gis"
	sourceBoth   = "both"
)

// pageFetcher — единственная точка сети фаз list/detail (инъекция:
// прод-реализация — client.Fetch, тесты — стаб без сети). Сообщение об
// ошибке = err.Error(), поэтому формат Ф4 сохраняется автоматически.
type pageFetcher func(ctx context.Context, url string, handle func(body string) error) error

// pipeline — состояние конвейера одного прогона: app, порог R5
// (minReviews: флаг -min-reviews > 0 → он, иначе cfg.Filters; minRating —
// всегда из конфига) и память payload-рубрик list-джобов, находивших
// орг, по ключу "<source>/<source_id>" (порядок первого вхождения;
// потребители Task 4 — niche/categories). stderr — поток сигнала
// «0 организаций» (ruling Review Focus №4: не errors, не exit);
// newPipeline ставит os.Stderr, тесты подменяют. fetchPage — сеть фаз
// list/detail: прод-реализация client.Fetch (newPipeline), тесты
// подменяют поле (стаб без сети); runner — см. verify.go.
type pipeline struct {
	a          *app
	stderr     io.Writer
	minReviews int
	minRating  float64
	rubricRuns map[string][]string
	fetchPage  pageFetcher
	opts       *options // флаги команды run (maxPages/rubric/niche/district/source/minReviews)
	// runner — Runner verify-фазы; прод создаётся лениво в verifyRunner
	// (verify.NewRunner, боевые инъекции), тесты подменяют напрямую
	// (инъекция — как pageFetcher; см. verify.go).
	runner *verify.Runner
}

// newPipeline собирает конвейер прогона: пороги (а)/(б) вычисляются
// один раз (состояние пайплайна, не глобал), память rubricRuns пустая,
// fetchPage — прод-сеть (fetch.Client: User-Agent, rate, ретраи Ф4).
func newPipeline(a *app, opts *options) *pipeline {
	minReviews := a.cfg.Filters.MinReviews
	if opts.minReviews > 0 {
		minReviews = opts.minReviews
	}
	client := fetch.New(fetch.Options{
		UserAgent: a.cfg.UserAgent,
		TimeoutMS: a.cfg.Rate.TimeoutMS,
		DelayMS:   a.cfg.Rate.DelayMS,
		JitterMS:  a.cfg.Rate.JitterMS,
		Retries:   a.cfg.Rate.Retries,
		Robots:    a.cfg.Rate.Robots,
	})
	return &pipeline{
		a:          a,
		stderr:     os.Stderr,
		minReviews: minReviews,
		minRating:  a.cfg.Filters.MinRating,
		rubricRuns: map[string][]string{},
		fetchPage:  client.Fetch,
		opts:       opts,
	}
}

// listJobPayload — payload list/detail-джоба (§3): {"rubric":"..."}.
type listJobPayload struct {
	Rubric string `json:"rubric"`
}

// marshalRubric — payload джоба; строка ошибку маршалинга дать не
// может, дефолт — защита как в store.marshalStrings.
func marshalRubric(rubric string) string {
	b, err := json.Marshal(listJobPayload{Rubric: rubric})
	if err != nil {
		return "{}"
	}
	return string(b)
}

// recordRubric — память rubricRuns: payload-рубрика list-джоба,
// нашедшего орг; повтор (орг найден базовым и районным джобом) не
// дублирует рубрику — порядок первого вхождения.
func (p *pipeline) recordRubric(source, sourceID, rubric string) {
	key := source + "/" + sourceID
	for _, r := range p.rubricRuns[key] {
		if r == rubric {
			return
		}
	}
	p.rubricRuns[key] = append(p.rubricRuns[key], rubric)
}

// prepareListJobs ставит list-джобы прогона (R6): Яндекс — базовые
// (ListJobRef(rubric, "", page)) и районные (ListJobRef(rubric, query,
// page), query = rubric+" "+district, по районам); 2ГИС — ref
// "rubric#<page>"; page ≤ maxPages (флаг -max-pages > 0 → он, иначе
// cfg.Filters.MaxPages). Рубрики: при непустом флаге -niche — рубрики
// этой ниши, иначе при непустом -rubric — только флаги (без сплита по
// запятой, PARITY §7), иначе все cfg.Niches (порядок имён ниш
// сортируется для детерминизма). Районы: при непустом -district — только
// его значения, иначе cfg.Districts. Флаг -source фильтрует источники.
// Возвращает число вставленных джобов (повторный вызов — 0:
// идемпотентность EnqueueJobs).
func (p *pipeline) prepareListJobs(runID int64, opts *options) (int, error) {
	maxPages := p.a.cfg.Filters.MaxPages
	if opts.maxPages > 0 {
		maxPages = opts.maxPages
	}
	var rubrics []string
	switch {
	case opts.niche != "":
		rubrics = append(rubrics, p.a.cfg.Niches[opts.niche]...)
	case len(opts.rubric) > 0:
		rubrics = append(rubrics, opts.rubric...)
	default:
		names := make([]string, 0, len(p.a.cfg.Niches))
		for name := range p.a.cfg.Niches {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			rubrics = append(rubrics, p.a.cfg.Niches[name]...)
		}
	}

	districts := p.a.cfg.Districts
	if len(opts.district) > 0 {
		districts = opts.district
	}

	source := opts.source
	if source == "" {
		source = sourceBoth // дефолт флага; прямая сборка options в тестах
	}
	yandexOn := p.a.cfg.Sources.Yandex && (source == sourceYandex || source == sourceBoth)
	twogisOn := p.a.cfg.Sources.Twogis && (source == source2gis || source == sourceBoth)

	js := make([]store.Job, 0, len(rubrics)*maxPages)
	for _, rubric := range rubrics {
		for page := 1; page <= maxPages; page++ {
			if yandexOn {
				js = append(js, store.Job{
					Kind: store.KindList, Source: sourceYandex,
					Ref:     yandex.ListJobRef(rubric, "", page),
					Payload: marshalRubric(rubric),
				})
				for _, district := range districts {
					js = append(js, store.Job{
						Kind: store.KindList, Source: sourceYandex,
						Ref:     yandex.ListJobRef(rubric, rubric+" "+district, page),
						Payload: marshalRubric(rubric),
					})
				}
			}
			if twogisOn {
				js = append(js, store.Job{
					Kind: store.KindList, Source: source2gis,
					Ref:     rubric + "#" + strconv.Itoa(page),
					Payload: marshalRubric(rubric),
				})
			}
		}
	}
	return p.a.st.EnqueueJobs(runID, js)
}

// collectExport собирает вход WriteAll из БД (§7): лиды/ошибки/ambiguous
// прогона, счётчики orgs и джобов (pending/failed). minReviews/minRating —
// тот же порог R5, что применён в точке (б) ЭТОГО пути: cmdRun передаёт
// пороги пайплайна (флаг -min-reviews разрешён), cmdRecompute — из
// конфига (§11: порог флага в recompute-семантике не определён).
// Общий для cmdRun и cmdRecompute (cmdExport собирает по-своему —
// историческая сигнатура).
func collectExport(a *app, run *store.Run, minReviews int, minRating float64) (export.Input, []store.Lead, error) {
	leads, err := a.st.LeadsByRun(run.ID)
	if err != nil {
		return export.Input{}, nil, fmt.Errorf("leads run %d: %w", run.ID, err)
	}
	errs, err := a.st.ErrorsByRun(run.ID)
	if err != nil {
		return export.Input{}, nil, fmt.Errorf("errors run %d: %w", run.ID, err)
	}
	amb, err := a.st.AmbiguousByRun(run.ID)
	if err != nil {
		return export.Input{}, nil, fmt.Errorf("ambiguous run %d: %w", run.ID, err)
	}
	orgs, err := a.st.OrgCounts(run.ID)
	if err != nil {
		return export.Input{}, nil, fmt.Errorf("orgs run %d: %w", run.ID, err)
	}
	pending, err := a.st.CountJobs(run.ID, store.StatePending)
	if err != nil {
		return export.Input{}, nil, fmt.Errorf("pending jobs run %d: %w", run.ID, err)
	}
	failed, err := a.st.CountJobs(run.ID, store.StateFailed)
	if err != nil {
		return export.Input{}, nil, fmt.Errorf("failed jobs run %d: %w", run.ID, err)
	}
	return export.Input{
		Run:    *run,
		Limits: export.Limits{MinReviews: minReviews, MinRating: minRating},
		Leads:  leads, Errors: errs, Ambiguous: amb, Orgs: orgs,
		PendingJobs: pending, FailedJobs: failed,
	}, leads, nil
}

// cmdRun — команда run (§11): полный пайплайн §3 над прогоном. ctx —
// signal.NotifyContext(os.Interrupt) (отмена — закрытие прогона с
// ошибкой); пайплайн живёт в pipeline.runCommand — p.fetchPage и
// p.runner инъектируются там (тесты подменяют поле до вызова).
func cmdRun(a *app, opts *options, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	p := newPipeline(a, opts)
	p.stderr = stderr // writer-инъекция: сводки/сигнал — поток команды
	return p.runCommand(ctx)
}

// runCommand — пайплайн §3: list → detail → match → лиды → verify →
// solvency → FinishRun → WriteAll (13 файлов §7). FinishRun — ОДИН вызов
// с итоговым текстом (failed-джобы определяются до него): summary
// собирается из перечитанного Run и согласован с runs (finished_at/error).
// ЛЮБАЯ ошибка фазы (в т.ч. отмена ctx): FailJob/AddError текущего джоба
// уже сделаны фазами — прогон закрывается FinishRun(errText), exit 1,
// экспорт не пишется. Штатный проход с failed-джобами: экспорт написан
// из прогона с runs.error, exit 1. Успех: exit 0.
func (p *pipeline) runCommand(ctx context.Context) int {
	a := p.a
	runID, err := a.st.CreateRun(a.cfg.City)
	if err != nil {
		fmt.Fprintf(p.stderr, "run: %v\n", err)
		return exitFail
	}
	// failRun закрывает прогон с ошибкой (status finished) и даёт exit 1.
	failRun := func(err error) int {
		fmt.Fprintf(p.stderr, "run: %v\n", err)
		if ferr := a.st.FinishRun(runID, err.Error()); ferr != nil {
			fmt.Fprintf(p.stderr, "run: finish: %v\n", ferr)
		}
		return exitFail
	}

	if _, err := p.prepareListJobs(runID, p.opts); err != nil {
		return failRun(fmt.Errorf("подготовка list-джобов: %w", err))
	}
	if err := p.runListPhase(ctx, p.fetchPage, runID); err != nil {
		return failRun(err)
	}
	if err := a.st.MarkDetailsPrepared(runID); err != nil {
		return failRun(fmt.Errorf("mark details_prepared: %w", err))
	}
	if err := p.runDetailPhase(ctx, p.fetchPage, runID); err != nil {
		return failRun(err)
	}
	if err := p.runMatchPhase(runID); err != nil {
		return failRun(fmt.Errorf("match: %w", err))
	}
	if err := p.buildLeads(runID, p.minReviews, p.minRating); err != nil {
		return failRun(fmt.Errorf("лиды: %w", err))
	}
	siteStats, socialStats, err := p.runVerifyPhase(ctx, runID)
	if err != nil {
		return failRun(err)
	}
	if err := p.runSolvencyPhase(runID); err != nil {
		return failRun(fmt.Errorf("solvency: %w", err))
	}

	// FinishRun ДО WriteAll — ОДИН вызов с ИТОГОВЫМ текстом (решение
	// финального ревью: раньше было два — "" до WriteAll и перезапись
	// при failed-джобах, и summary, собранный из перечитанного Run,
	// расходился с runs по finished_at/error). failed-джобы определяются
	// до FinishRun; Run перечитывается из БД — collectExport собирает
	// summary, согласованный с runs (status finished, finished_at,
	// error). При ошибке/отмене фаз — failRun (FinishRun с errText) и
	// БЕЗ WriteAll (summary не создаётся).
	failed, err := a.st.CountJobs(runID, store.StateFailed)
	if err != nil {
		return failRun(fmt.Errorf("count failed jobs: %w", err))
	}
	errText := ""
	if failed > 0 {
		errText = fmt.Sprintf("завершено с ошибками: %d джобов failed", failed)
		fmt.Fprintf(p.stderr, "run: %s\n", errText)
	}
	if err := a.st.FinishRun(runID, errText); err != nil {
		return failRun(fmt.Errorf("finish: %w", err))
	}
	run, ok, err := a.st.Run(runID)
	if err != nil {
		return failRun(fmt.Errorf("прогон %d: %w", runID, err))
	}
	if !ok {
		return failRun(fmt.Errorf("прогон %d не найден", runID))
	}
	input, leads, err := collectExport(a, run, p.minReviews, p.minRating)
	if err != nil {
		return failRun(err)
	}
	if _, err := export.WriteAll(a.cfg.Storage.ExportDir, input); err != nil {
		return failRun(fmt.Errorf("export: %w", err))
	}
	// failed-джобы — прогон завершён с ошибками: exit 1 (runs.error и
	// summary с ним согласованы; детали — в errors.csv/джобах).
	if failed > 0 {
		return exitFail
	}

	// Сводка фаз в stderr (формат свободный): orgs/лиды/verify-статы.
	orgs := input.Orgs
	fmt.Fprintf(p.stderr,
		"run: прогон %d — orgs %d (yandex %d, 2gis %d, details %d), лидов %d, site found/not_found/inconclusive/skipped %d/%d/%d/%d, socials alive/dead/unchecked %d/%d/%d\n",
		runID, orgs.Total, orgs.Yandex, orgs.Twogis, orgs.Details, len(leads),
		siteStats.Found, siteStats.NotFound, siteStats.Inconclusive, siteStats.Skipped,
		socialStats.Alive, socialStats.Dead, socialStats.Unchecked)
	return 0
}
