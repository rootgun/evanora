// run.go — каркас пайплайна §3 (Task 3): состояние конвейера (pipeline),
// пороги R5 из флагов против конфига и постановка list-джобов (R6).
// Соединение фаз в команду run — Task 5 (cmdRun); здесь только
// строительные блоки фаз.
package cli

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"sort"
	"strconv"

	"evanora/parser/v2/internal/sources/yandex"
	"evanora/parser/v2/internal/store"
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
// newPipeline ставит os.Stderr, тесты подменяют.
type pipeline struct {
	a          *app
	stderr     io.Writer
	minReviews int
	minRating  float64
	rubricRuns map[string][]string
}

// newPipeline собирает конвейер прогона: пороги (а)/(б) вычисляются
// один раз (состояние пайплайна, не глобал), память rubricRuns пустая.
func newPipeline(a *app, opts *options) *pipeline {
	minReviews := a.cfg.Filters.MinReviews
	if opts.minReviews > 0 {
		minReviews = opts.minReviews
	}
	return &pipeline{
		a:          a,
		stderr:     os.Stderr,
		minReviews: minReviews,
		minRating:  a.cfg.Filters.MinRating,
		rubricRuns: map[string][]string{},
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
// page), query = rubric+" "+district, по cfg.Districts); 2ГИС — ref
// "rubric#<page>"; page ≤ maxPages (флаг -max-pages > 0 → он, иначе
// cfg.Filters.MaxPages). Рубрики: cfg.Niches (все ниши; порядок имён
// ниш сортируется для детерминизма), при непустом флаге -rubric —
// только флаги (без сплита по запятой, PARITY §7). Флаг -source
// фильтрует источники. Возвращает число вставленных джобов (повторный
// вызов — 0: идемпотентность EnqueueJobs).
func (p *pipeline) prepareListJobs(runID int64, opts *options) (int, error) {
	maxPages := p.a.cfg.Filters.MaxPages
	if opts.maxPages > 0 {
		maxPages = opts.maxPages
	}
	rubrics := make([]string, 0, len(opts.rubric))
	if len(opts.rubric) > 0 {
		rubrics = append(rubrics, opts.rubric...)
	} else {
		names := make([]string, 0, len(p.a.cfg.Niches))
		for name := range p.a.cfg.Niches {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			rubrics = append(rubrics, p.a.cfg.Niches[name]...)
		}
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
				for _, district := range p.a.cfg.Districts {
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
