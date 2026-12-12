// Экспортируемый API экспорта для нотификатора (веха M2 плана «Доставка
// лидов в Telegram»): писатели в io.Writer и конвертация store.Lead в
// структуры экспорта. Файловые писатели WriteAll (csv.go/json.go) остаются
// тонкими обёртками над ними — байты файлов не меняются.
package export

import (
	"io"
	"strconv"
	"strings"

	"evanora/parser/v2/internal/store"
)

// LeadJSON — store.Lead в структуру leads.json/jsonl (ключи RECON §9,
// sent_to_tg всегда false — R11).
func LeadJSON(l store.Lead) JSONLead {
	return toJSONLead(l)
}

// LeadBrief — store.Lead в структуру brief site_briefs.jsonl; city — город
// прогона.
func LeadBrief(l store.Lead, city string) Brief {
	return toBrief(l, city)
}

// WriteLeadsCSV пишет лидовый CSV: шапка CSVHeader (24 колонки: 22 v1 +
// last_review_at, branch_count) и строка на лид (§7).
func WriteLeadsCSV(w io.Writer, leads []store.Lead) error {
	cw := newCSVWriter(w)
	if err := cw.Write(CSVHeader); err != nil {
		return err
	}
	for _, l := range leads {
		rec := []string{
			l.Name, l.Niche, strings.Join(l.Categories, ", "), l.Address,
			l.District, l.Phone, strings.Join(l.Socials, ", "),
			strings.Join(l.Bookings, ", "), fmtF1(l.Rating),
			strconv.Itoa(l.Reviews), l.Tier, l.Why, b01(l.SiteYandex),
			b01(l.Site2gis), l.YandexURL, l.TwogisURL, fmtF2(l.Confidence),
			fmtF1(l.Score), fmtF1(l.Value), l.Kind, fmtF1(l.Solvency),
			l.SolvencyWhy, timeOrNullStr(l.LastReviewAt), intOrNullStr(l.BranchCount),
		}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteLeadsJSONL пишет leads.jsonl: объект на строку.
func WriteLeadsJSONL(w io.Writer, leads []store.Lead) error {
	for _, l := range leads {
		if err := writeJSONEnc(w, toJSONLead(l)); err != nil {
			return err
		}
	}
	return nil
}

// WriteBriefsJSONL пишет site_briefs.jsonl: brief на лид, city — город
// прогона.
func WriteBriefsJSONL(w io.Writer, leads []store.Lead, city string) error {
	for _, l := range leads {
		if err := writeJSONEnc(w, toBrief(l, city)); err != nil {
			return err
		}
	}
	return nil
}
