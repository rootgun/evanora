// list.go — фаза list §3: ClaimNextJob-цикл по list-джобам, URL из ref
// (Яндекс: query — часть ref после "@"; 2ГИС: ref "rubric#page"),
// ParseList, порог (а) → detail-джобы выше порога, UpsertOrg
// сниппет-полей, сигнал «0 организаций» для 2ГИС (Review Focus №4: в
// stderr, не errors, не влияет на exit; у Яндекса сигнала нет). Ошибка
// джоба → AddError("list", …) + FailJob, прогон продолжается.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"evanora/parser/v2/internal/normalize"
	"evanora/parser/v2/internal/sources/twogis"
	"evanora/parser/v2/internal/sources/yandex"
	"evanora/parser/v2/internal/store"
	"evanora/parser/v2/internal/threshold"
)

// runListPhase разбирает все list-джобы прогона: claim по id, fetch →
// ParseList → rubricRuns (payload-рубрика, первое вхождение) + порог
// (а) (EnqueueJobs detail) + UpsertOrg. Claim чужого (detail-)джоба
// означает «list-джобов не осталось»: detail-джобы ставятся позже
// list-джобов по id, поэтому первым чужим джобом фаза завершается, а
// джоб возвращается в очередь (ResetRunningJobs — однопроцессная
// модель, в running только он).
func (p *pipeline) runListPhase(ctx context.Context, fetchPage pageFetcher, runID int64) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		job, ok, err := p.a.st.ClaimNextJob(runID)
		if err != nil {
			return fmt.Errorf("claim list job: %w", err)
		}
		if !ok {
			return nil
		}
		if job.Kind != store.KindList {
			if err := p.a.st.ResetRunningJobs(runID); err != nil {
				return fmt.Errorf("вернуть job %d в очередь: %w", job.ID, err)
			}
			return nil
		}
		if err := p.processListJob(ctx, fetchPage, runID, *job); err != nil {
			if err := p.a.st.AddError("list", job.Source, job.Ref, err.Error()); err != nil {
				return fmt.Errorf("add list error: %w", err)
			}
			if err := p.a.st.FailJob(job.ID, err.Error()); err != nil {
				return fmt.Errorf("fail list job %d: %w", job.ID, err)
			}
			continue
		}
		if err := p.a.st.FinishJob(job.ID); err != nil {
			return fmt.Errorf("finish list job %d: %w", job.ID, err)
		}
	}
}

// listSnippet — унифицированный item страницы списка: то, что нужно
// фазе list (source_id, порог-поля, сниппет-поля орга).
type listSnippet struct {
	sourceID string
	org      store.Org
	reviews  int
	rating   float64
}

// processListJob — один list-джоб: URL из ref → fetch → ParseList → на
// каждый item: recordRubric, порог (а) (detail-джобы ставятся пачкой
// после страницы) и UpsertOrg сниппет-полей.
func (p *pipeline) processListJob(ctx context.Context, fetchPage pageFetcher, runID int64, job store.Job) error {
	url, query, err := p.listURL(job)
	if err != nil {
		return err
	}
	var payload listJobPayload
	if err := json.Unmarshal([]byte(job.Payload), &payload); err != nil {
		return fmt.Errorf("payload %s: %w", job.Payload, err)
	}
	citySlug := p.a.cfg.CitySlug

	handle := func(body string) error {
		snippets, err := parseListPage(job.Source, body, citySlug)
		if err != nil {
			return err
		}
		// Сигнал «0 организаций» — только 2ГИС (Review Focus №4): строка
		// в stderr, не errors и не влияет на exit; у Яндекса сигнала нет.
		if job.Source == source2gis && len(snippets) == 0 {
			fmt.Fprintf(p.stderr, "list %s: 0 организаций\n", url)
		}
		var detailRefs []string
		for _, sn := range snippets {
			// Фильтр района по координатам (district.go): районный запрос
			// (query != "") и сниппет за радиусом → отбраковка: строка в
			// rejected.csv, без recordRubric/UpsertOrg и без detail-джоба.
			if rej := p.districtReject(job, query, sn); rej != nil {
				if err := p.writeRejectedRow(*rej); err != nil {
					return fmt.Errorf("rejected.csv %s/%s: %w", job.Source, sn.sourceID, err)
				}
				continue
			}
			p.recordRubric(job.Source, sn.sourceID, payload.Rubric)
			if threshold.Pass(sn.reviews, sn.rating, p.minReviews, p.minRating) {
				detailRefs = append(detailRefs, sn.sourceID)
			}
			sn.org.RunID = runID
			if err := p.a.st.UpsertOrg(sn.org); err != nil {
				return fmt.Errorf("upsert org %s/%s: %w", job.Source, sn.sourceID, err)
			}
		}
		// Detail-джобы выше порога — пачкой после разбора страницы
		// (payload с rubric — потребители Task 4).
		djs := make([]store.Job, 0, len(detailRefs))
		for _, ref := range detailRefs {
			djs = append(djs, store.Job{
				Kind: store.KindDetail, Source: job.Source,
				Ref:     ref,
				Payload: marshalRubric(payload.Rubric),
			})
		}
		if _, err := p.a.st.EnqueueJobs(runID, djs); err != nil {
			return fmt.Errorf("enqueue detail jobs %s/%s: %w", job.Source, job.Ref, err)
		}
		return nil
	}
	return fetchPage(ctx, url, handle)
}

// listURL собирает URL страницы списка из ref джоба (R6) и возвращает
// query ref'а (после "@"; пуст у базовых и 2ГИС-джобов — потребители
// фильтра района). Неизвестный источник и плохой ref — ошибка джоба
// (не фазы).
func (p *pipeline) listURL(job store.Job) (url, refQuery string, err error) {
	rubric, refQuery, page, err := parseListRef(job.Ref)
	if err != nil {
		return "", "", err
	}
	switch job.Source {
	case sourceYandex:
		// Базовые джобы (ref без @) ищут по самой рубрике: RECON §4 —
		// до прогона 9 district-джобов нет, orgs собирались базовыми,
		// пустой query дал бы 0 организаций; районные — query из ref.
		// Наружу — query ref'а (пустой у базовых): районность запроса
		// определяет фильтр района (district.go), а не эффективный query.
		effective := refQuery
		if effective == "" {
			effective = rubric
		}
		return yandex.ListURL(p.a.cfg.YandexRegion, p.a.cfg.CitySlug, effective, page), refQuery, nil
	case source2gis:
		return twogis.ListURL(p.a.cfg.CitySlug, rubric, page), "", nil
	}
	return "", "", fmt.Errorf("неизвестный источник: %s", job.Source)
}

// parseListRef разбирает ref list-джоба: "rubric[@query]#page" (формат
// yandex.ListJobRef; 2ГИС — "rubric#page", query пуст).
func parseListRef(ref string) (rubric, query string, page int, err error) {
	hash := strings.LastIndex(ref, "#")
	if hash < 0 {
		return "", "", 0, fmt.Errorf("ref без страницы: %s", ref)
	}
	if page, err = strconv.Atoi(ref[hash+1:]); err != nil || page < 1 {
		return "", "", 0, fmt.Errorf("ref с плохой страницей: %s", ref)
	}
	head := ref[:hash]
	if at := strings.Index(head, "@"); at >= 0 {
		rubric, query = head[:at], head[at+1:]
	} else {
		rubric = head
	}
	return rubric, query, page, nil
}

// parseListPage — разбор страницы списка по источнику (таблица Ф3) в
// унифицированные listSnippet.
func parseListPage(source, body, citySlug string) ([]listSnippet, error) {
	switch source {
	case sourceYandex:
		items, err := yandex.ParseList(body)
		if err != nil {
			return nil, err
		}
		out := make([]listSnippet, 0, len(items))
		for _, it := range items {
			// Сниппет-поля Яндекса: lat/lon из data-coordinates, CardURL —
			// полный URL из ListItem.
			out = append(out, listSnippet{
				sourceID: it.SourceID,
				org: store.Org{
					Source:      sourceYandex,
					SourceID:    it.SourceID,
					Name:        it.Name,
					NameNorm:    normalize.Name(it.Name),
					Address:     it.Address,
					AddressNorm: normalize.Address(it.Address),
					Lat:         it.Lat,
					Lon:         it.Lon,
					Rubrics:     it.Rubrics,
					Rating:      it.Rating,
					Reviews:     it.Reviews,
					CardURL:     it.CardURL,
				},
				reviews: it.Reviews,
				rating:  it.Rating,
			})
		}
		return out, nil
	case source2gis:
		items, err := twogis.ParseList(body, citySlug)
		if err != nil {
			return nil, err
		}
		out := make([]listSnippet, 0, len(items))
		for _, it := range items {
			// Сниппет-поля 2ГИС: адреса/координат в списке нет; CardURL —
			// шаблон DetailURL; BranchCount из текста «N филиал».
			out = append(out, listSnippet{
				sourceID: it.SourceID,
				org: store.Org{
					Source:      source2gis,
					SourceID:    it.SourceID,
					Name:        it.Name,
					NameNorm:    normalize.Name(it.Name),
					Rating:      it.Rating,
					Reviews:     it.Reviews,
					BranchCount: it.BranchCount,
					CardURL:     twogis.DetailURL(citySlug, it.SourceID),
				},
				reviews: it.Reviews,
				rating:  it.Rating,
			})
		}
		return out, nil
	}
	return nil, fmt.Errorf("неизвестный источник: %s", source)
}
