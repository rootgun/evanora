// detail.go — фаза detail §3: ClaimNextJob-цикл по detail-джобам, URL =
// orgs.card_url (ЕДИНОЕ правило для обоих источников; у 2ГИС card_url
// построен при list шаблоном DetailURL, у Яндекса — полный CardURL
// сниппета), ParseDetail, merge-правило (детали перезаписывают
// ненулевое), classifyDetail — site_url = normalize.ClassifyURLs для
// ОБОИХ источников, поле yandex.Detail.SiteURL не используется
// (Review Focus №3). Ошибка джоба → AddError("detail", …) + FailJob.
package cli

import (
	"context"
	"fmt"
	"strings"

	"evanora/parser/v2/internal/normalize"
	"evanora/parser/v2/internal/sources/twogis"
	"evanora/parser/v2/internal/sources/yandex"
	"evanora/parser/v2/internal/store"
)

// runDetailPhase догружает карточки: claim по id, org по
// (source, ref) → fetch card_url → ParseDetail → merge → UpsertOrg
// (details_fetched=true). Claim чужого (list-)джоба — фаза
// завершается, джоб возвращается в очередь (см. runListPhase).
func (p *pipeline) runDetailPhase(ctx context.Context, fetchPage pageFetcher, runID int64) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		job, ok, err := p.a.st.ClaimNextJob(runID)
		if err != nil {
			return fmt.Errorf("claim detail job: %w", err)
		}
		if !ok {
			return nil
		}
		if job.Kind != store.KindDetail {
			if err := p.a.st.ResetRunningJobs(runID); err != nil {
				return fmt.Errorf("вернуть job %d в очередь: %w", job.ID, err)
			}
			return nil
		}
		if err := p.processDetailJob(ctx, fetchPage, *job); err != nil {
			if err := p.a.st.AddError("detail", job.Source, job.Ref, err.Error()); err != nil {
				return fmt.Errorf("add detail error: %w", err)
			}
			if err := p.a.st.FailJob(job.ID, err.Error()); err != nil {
				return fmt.Errorf("fail detail job %d: %w", job.ID, err)
			}
			continue
		}
		if err := p.a.st.FinishJob(job.ID); err != nil {
			return fmt.Errorf("finish detail job %d: %w", job.ID, err)
		}
	}
}

// processDetailJob — один detail-джоб: org по (source, ref), URL =
// orgs.card_url, fetch → ParseDetail → merge → UpsertOrg
// (details_fetched=true). fetched_at от list не трогается: org прочитан
// из БД со своим fetched_at, UpsertOrg пишет его как есть.
func (p *pipeline) processDetailJob(ctx context.Context, fetchPage pageFetcher, job store.Job) error {
	org, ok, err := p.a.st.OrgBySourceID(job.Source, job.Ref)
	if err != nil {
		return fmt.Errorf("org %s/%s: %w", job.Source, job.Ref, err)
	}
	if !ok {
		return fmt.Errorf("org %s/%s не найден", job.Source, job.Ref)
	}
	if org.CardURL == "" {
		return fmt.Errorf("org %s/%s: card_url пуст", job.Source, job.Ref)
	}
	return fetchPage(ctx, org.CardURL, func(body string) error {
		switch job.Source {
		case sourceYandex:
			d, err := yandex.ParseDetail(body)
			if err != nil {
				return err
			}
			p.mergeYandexDetail(org, d)
		case source2gis:
			d, err := twogis.ParseDetail(body)
			if err != nil {
				return err
			}
			p.mergeTwogisDetail(org, d)
		default:
			return fmt.Errorf("неизвестный источник: %s", job.Source)
		}
		org.DetailsFetched = true
		return p.a.st.UpsertOrg(*org)
	})
}

// mergeYandexDetail — merge-правило (выбор v2, PARITY §6; v1-merge не
// восстановлен): detail перезаписывает, если ненулевое — Address≠"",
// Rating≠0, Reviews≠0; Phones/Socials/Bookings — non-empty slice
// перезаписывает, empty сохраняет list-значение. Яндекс-детали координат
// не несут — list-значения сохраняются всегда. LastReviewAt/BranchCount
// — nil сохраняет. name/name_norm/card_url/fetched_at — от list, не
// трогаются. site_url/socials/bookings — classifyDetail по d.URLs; поле
// yandex.Detail.SiteURL НЕ используется (Review Focus №3: в поле "url"
// бывает агрегатор из ignore_site). Phones в БД — нормализованные
// (normalize.Phones → normalize.Unique).
func (p *pipeline) mergeYandexDetail(o *store.Org, d yandex.Detail) {
	if d.Address != "" {
		o.Address = d.Address
		o.AddressNorm = normalize.Address(d.Address)
	}
	if d.Rating != 0 {
		o.Rating = d.Rating
	}
	if d.Reviews != 0 {
		o.Reviews = d.Reviews
	}
	if phones := normalize.Unique(normalize.Phones(strings.Join(d.Phones, ","))); len(phones) > 0 {
		o.Phones = phones
	}
	site, socials, bookings := p.classifyDetail(d.URLs)
	if len(socials) > 0 {
		o.Socials = socials
	}
	if len(bookings) > 0 {
		o.Bookings = bookings
	}
	if site != "" {
		o.SiteURL, o.HasSite = site, true
	}
	if d.LastReviewAt != nil {
		o.LastReviewAt = d.LastReviewAt
	}
	if d.BranchCount != nil {
		o.BranchCount = d.BranchCount
	}
}

// mergeTwogisDetail — то же merge-правило; отличие: 2ГИС-детали несут
// координаты — перезапись при (lat,lon)≠(0,0) (точка (0,0) — «координат
// нет», минор M6).
func (p *pipeline) mergeTwogisDetail(o *store.Org, d twogis.Detail) {
	if d.Address != "" {
		o.Address = d.Address
		o.AddressNorm = normalize.Address(d.Address)
	}
	if d.Rating != 0 {
		o.Rating = d.Rating
	}
	if d.Reviews != 0 {
		o.Reviews = d.Reviews
	}
	if phones := normalize.Unique(normalize.Phones(strings.Join(d.Phones, ","))); len(phones) > 0 {
		o.Phones = phones
	}
	if d.Lat != 0 || d.Lon != 0 {
		o.Lat, o.Lon = d.Lat, d.Lon
	}
	site, socials, bookings := p.classifyDetail(d.URLs)
	if len(socials) > 0 {
		o.Socials = socials
	}
	if len(bookings) > 0 {
		o.Bookings = bookings
	}
	if site != "" {
		o.SiteURL, o.HasSite = site, true
	}
	if d.LastReviewAt != nil {
		o.LastReviewAt = d.LastReviewAt
	}
	if d.BranchCount != nil {
		o.BranchCount = d.BranchCount
	}
}

// classifyDetail — единый источник orgs.site_url для ОБОИХ источников
// (Review Focus №3): normalize.ClassifyURLs по карточке. При
// cfg.Filters.IgnoreBookingSites=false booking-список не передаётся —
// домен онлайн-записи считается своим сайтом; ignore_site передаётся
// всегда (агрегаторы своим сайтом не становятся в любом случае).
func (p *pipeline) classifyDetail(urls []string) (siteURL string, socials, bookings []string) {
	var booking []string
	if p.a.cfg.Filters.IgnoreBookingSites {
		booking = p.a.cfg.Domains.Booking
	}
	return normalize.ClassifyURLs(urls, booking, p.a.cfg.Domains.Socials, p.a.cfg.Domains.IgnoreSite)
}
