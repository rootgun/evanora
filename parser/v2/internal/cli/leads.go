// leads.go — фаза match и сборка лидов (Task 4, §3): полный pairwise
// yandex×2gis по детализированным оргам с дешёвым префильтром ДО Score
// (надмножество всех веток Score); both/single с порогом (б) по полям
// собранного лида (Review Focus №1), fingerprint R4 от собранных полей,
// идемпотентность по UNIQUE(fingerprint). verify/solvency — Task 5
// (R14: Score/Value=0, Tier/Why пустые — пересчёт позже).
package cli

import (
	"fmt"
	"strings"
	"time"

	"evanora/parser/v2/internal/match"
	"evanora/parser/v2/internal/normalize"
	"evanora/parser/v2/internal/store"
	"evanora/parser/v2/internal/threshold"
)

// Вид лида (колонка kind, §5/§8): пара или одиночка.
const (
	leadKindBoth   = "both"
	leadKindSingle = "single"
)

// nicheOther — ниша по умолчанию (ruling плана Task 4; факт эталона:
// 262 «Прочее» в старых прогонах, 0 в run 24 — рубрики вне config.niches).
const nicheOther = "Прочее"

// matchKey — предвычисленные нормализованные поля орга для префильтра:
// множества/строки каждого орга считаются ОДИН раз.
type matchKey struct {
	phones   map[string]struct{}
	addr     string
	coordsOK bool
	lat, lon float64
}

// matchCandidate — дешёвый префильтр пары ДО Score (надмножество всех
// веток Score): пересечение множеств нормализованных телефонов ИЛИ
// (валидные координаты обеих И дистанция ≤ coordMeters) ИЛИ равенство
// нормализованных адресов (непустых — Score требует addressOf(a) != "").
// coordMeters — порог coords-ветки = max(match.NearMeters,
// cfg.Matching.CoordMeters): при coord_meters > 500 Score срабатывает
// на дистанции 500..coord_meters (coords+name/coords+weakname) —
// префильтр с одним NearMeters отбросил бы такую пару, и both-лид
// потерялся бы (фикс-раунд ревью Ф6).
func matchCandidate(a, b matchKey, coordMeters float64) bool {
	for ph := range a.phones {
		if _, ok := b.phones[ph]; ok {
			return true
		}
	}
	if a.coordsOK && b.coordsOK &&
		normalize.DistanceMeters(a.lat, a.lon, b.lat, b.lon) <= coordMeters {
		return true
	}
	return a.addr != "" && a.addr == b.addr
}

// runMatchPhase — пары yandex×2gis по детализированным оргам прогона
// (details_fetched=1): полный pairwise, Score — только на кандидатах
// префильтра; Result.Status != "" → UpsertMatch (run_id — текущий
// прогон, как в store.UpsertMatch). Повтор — обновление строк
// (UNIQUE(yandex_org_id, twogis_org_id)).
func (p *pipeline) runMatchPhase(runID int64) error {
	orgs, err := p.a.st.OrgsByRun(runID)
	if err != nil {
		return fmt.Errorf("orgs run %d: %w", runID, err)
	}
	keys := make(map[int64]matchKey, len(orgs))
	var ys, ts []store.Org
	// Порог coords-ветки префильтра — надмножество обеих координатных
	// веток Score: max(NearMeters, coord_meters) (см. matchCandidate).
	coordMax := match.NearMeters
	if cm := float64(p.a.cfg.Matching.CoordMeters); cm > coordMax {
		coordMax = cm
	}
	for _, o := range orgs {
		if !o.DetailsFetched {
			continue
		}
		k := matchKey{
			phones:   map[string]struct{}{},
			addr:     normalize.Address(o.Address),
			coordsOK: o.Lat != 0 || o.Lon != 0,
			lat:      o.Lat,
			lon:      o.Lon,
		}
		for _, ph := range normalize.Phones(strings.Join(o.Phones, ",")) {
			k.phones[ph] = struct{}{}
		}
		keys[o.ID] = k
		switch o.Source {
		case sourceYandex:
			ys = append(ys, o)
		case source2gis:
			ts = append(ts, o)
		}
	}
	for _, y := range ys {
		ky := keys[y.ID]
		for _, t := range ts {
			kt := keys[t.ID]
			if !matchCandidate(ky, kt, coordMax) {
				continue
			}
			res := match.Score(y, t, p.a.cfg.Matching.CoordMeters, p.a.cfg.Matching.NameThreshold)
			if res.Status == "" {
				continue
			}
			if err := p.a.st.UpsertMatch(store.Match{
				YandexOrgID: y.ID,
				TwogisOrgID: t.ID,
				Confidence:  res.Confidence,
				Method:      res.Method,
				Status:      res.Status,
			}); err != nil {
				return fmt.Errorf("upsert match %d-%d: %w", y.ID, t.ID, err)
			}
		}
	}
	return nil
}

// buildLeads — сборка лидов прогона (§3, порог (б) R5 ровно здесь):
// both — по matched-парам; single — детализированные орги без
// matched-пары, проходящие порог по своим полям. Повторный вызов —
// 0 новых лидов (UNIQUE(fingerprint) — upsert обновляет строки).
func (p *pipeline) buildLeads(runID int64, minReviews int, minRating float64) error {
	orgs, err := p.a.st.OrgsByRun(runID)
	if err != nil {
		return fmt.Errorf("orgs run %d: %w", runID, err)
	}
	orgByID := make(map[int64]store.Org, len(orgs))
	for _, o := range orgs {
		orgByID[o.ID] = o
	}
	matches, err := p.a.st.MatchesByRun(runID)
	if err != nil {
		return fmt.Errorf("matches run %d: %w", runID, err)
	}

	now := time.Now()
	usedY := map[int64]bool{}
	usedT := map[int64]bool{}
	paired := map[int64]bool{} // орг в matched-паре: single не становится

	for _, m := range matches { // id ASC: дедуп «первая пара»
		if m.Status != match.StatusMatched {
			continue
		}
		y, okY := orgByID[m.YandexOrgID]
		t, okT := orgByID[m.TwogisOrgID]
		if !okY || !okT {
			continue // пары без оргов прогона не бывает; защита от мусора
		}
		paired[y.ID], paired[t.ID] = true, true
		if usedY[y.ID] || usedT[t.ID] {
			continue // дедуп: орг максимум в одном both-лиде (id ASC)
		}
		lead, ok := p.bothLead(runID, m, y, t, minReviews, minRating, now)
		if !ok {
			continue // порог (б) не пройден собранным лидом — лида нет
		}
		usedY[y.ID], usedT[t.ID] = true, true
		if err := p.a.st.UpsertLead(lead); err != nil {
			return fmt.Errorf("upsert lead %s: %w", lead.Fingerprint, err)
		}
	}

	for _, o := range orgs {
		if !o.DetailsFetched || paired[o.ID] {
			continue
		}
		if !threshold.Pass(o.Reviews, o.Rating, minReviews, minRating) {
			continue
		}
		if err := p.a.st.UpsertLead(p.singleLead(runID, o, now)); err != nil {
			return fmt.Errorf("upsert lead %s/%s: %w", o.Source, o.SourceID, err)
		}
	}
	return nil
}

// bothLead собирает лида пары (сущность = пара). Поля от ЯНДЕКС-стороны:
// name, address, categories, niche, district всегда ” (R10);
// reviews/rating лида = max(y,t) (факт эталона 1133/1133); phone —
// телефоны Яндекса + новые телефоны 2ГИС (union, порядок y, затем t,
// нормализованные, через ", "); socials/bookings — union (y, затем t,
// уникализация); site_yandex/site_2gis, yandex_url/twogis_url — по
// сторонам (card_url); confidence/method — из match. ok=false —
// собранный лид не прошёл порог (б) threshold.Pass.
func (p *pipeline) bothLead(runID int64, m store.Match, y, t store.Org,
	minReviews int, minRating float64, now time.Time) (store.Lead, bool) {
	phones := normalize.Unique(append(
		normalize.Phones(strings.Join(y.Phones, ",")),
		normalize.Phones(strings.Join(t.Phones, ","))...,
	))
	socials := normalize.Unique(append(append([]string{}, y.Socials...), t.Socials...))
	bookings := normalize.Unique(append(append([]string{}, y.Bookings...), t.Bookings...))
	categories := normalize.Unique(append(append([]string{}, p.orgCategories(y)...), p.orgCategories(t)...))
	reviews := y.Reviews
	if t.Reviews > reviews {
		reviews = t.Reviews
	}
	rating := y.Rating
	if t.Rating > rating {
		rating = t.Rating
	}
	lead := store.Lead{
		RunID:      runID,
		Kind:       leadKindBoth,
		Name:       y.Name,
		Niche:      p.orgNiche(y),
		Categories: categories,
		Socials:    socials,
		Bookings:   bookings,
		Address:    y.Address,
		Phone:      strings.Join(phones, ", "),
		Rating:     rating,
		Reviews:    reviews,
		SiteYandex: y.HasSite,
		Site2gis:   t.HasSite,
		YandexURL:  y.CardURL,
		TwogisURL:  t.CardURL,
		Confidence: m.Confidence,
		HasPhone:   len(phones) > 0,
		Fingerprint: normalize.Fingerprint(
			y.Name, y.Address, phones,
		),
		CreatedAt:    now,
		LastReviewAt: y.LastReviewAt,
		BranchCount:  y.BranchCount,
	}
	if !threshold.Pass(lead.Reviews, lead.Rating, minReviews, minRating) {
		return store.Lead{}, false
	}
	return lead, true
}

// singleLead собирает лида одиночки: поля org'а, kind=single,
// confidence=0; site-флаги и URL — по стороне источника.
func (p *pipeline) singleLead(runID int64, o store.Org, now time.Time) store.Lead {
	phones := normalize.Phones(strings.Join(o.Phones, ","))
	isYandex := o.Source == sourceYandex
	return store.Lead{
		RunID:      runID,
		Kind:       leadKindSingle,
		Name:       o.Name,
		Niche:      p.orgNiche(o),
		Categories: p.orgCategories(o),
		Socials:    o.Socials,
		Bookings:   o.Bookings,
		Address:    o.Address,
		Phone:      strings.Join(phones, ", "),
		Rating:     o.Rating,
		Reviews:    o.Reviews,
		SiteYandex: isYandex && o.HasSite,
		Site2gis:   !isYandex && o.HasSite,
		YandexURL:  yandexURL(o, isYandex),
		TwogisURL:  twogisURL(o, isYandex),
		Confidence: 0,
		HasPhone:   len(phones) > 0,
		Fingerprint: normalize.Fingerprint(
			o.Name, o.Address, phones,
		),
		CreatedAt:    now,
		LastReviewAt: o.LastReviewAt,
		BranchCount:  o.BranchCount,
	}
}

// yandexURL/twogisURL — card_url по стороне (у одиночки заполнена
// только сторона её источника).
func yandexURL(o store.Org, isYandex bool) string {
	if isYandex {
		return o.CardURL
	}
	return ""
}

func twogisURL(o store.Org, isYandex bool) string {
	if !isYandex {
		return o.CardURL
	}
	return ""
}

// orgCategories — categories лида: payload-рубрики прогона, находившие
// орг (память rubricRuns, порядок первого вхождения) ∪ org.rubrics.
func (p *pipeline) orgCategories(o store.Org) []string {
	out := append([]string{}, p.rubricRuns[o.Source+"/"+o.SourceID]...)
	return normalize.Unique(append(out, o.Rubrics...))
}

// orgNiche — ниша лида: первая payload-рубрика орга (память
// rubricRuns, порядок джобов), принадлежащая нише cfg.Niches → имя
// ниши; ни одной известной (в т.ч. -rubric-джобы) → «Прочее».
func (p *pipeline) orgNiche(o store.Org) string {
	for _, rubric := range p.rubricRuns[o.Source+"/"+o.SourceID] {
		for niche, rubrics := range p.a.cfg.Niches {
			for _, r := range rubrics {
				if rubric == r {
					return niche
				}
			}
		}
	}
	return nicheOther
}
