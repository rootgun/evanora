// CSV-писатели (Ф5, V2-SPEC §7, RECON §9): 7 лидовых CSV + errors/ambiguous.
// Разделитель «;», кавычирование encoding/csv (минимальное), LF
// (UseCRLF=false), UTF-8; BOM U+FEFF — только в errors.csv/ambiguous.csv.
// Форматы: rating/score/value/solvency — %.1f, confidence — %.2f,
// site_* — 0/1, categories/socials/bookings — join ", ".
// Наборы лидов задаёт WriteAll (порог/тир — не здесь).
package export

import (
	"encoding/csv"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"evanora/parser/v2/internal/store"
)

// bom — U+FEFF: Excel видит UTF-8 (RECON §9); по §7 пишется только в
// errors.csv и ambiguous.csv.
var bom = []byte{0xEF, 0xBB, 0xBF}

// fmtF1 — формат float-колонок §7: strconv.FormatFloat(v, 'f', 1, 64).
func fmtF1(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}

// fmtF2 — формат confidence (§7): strconv.FormatFloat(v, 'f', 2, 64).
func fmtF2(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

// b01 — bool в "1"/"0" (site_yandex/site_2gis, §7).
func b01(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// timeOrNullStr — nil → "", иначе RFC3339 UTC (формат эталона, §5).
// Локальный аналог timeOrNull из store — тот не экспортирован.
func timeOrNullStr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// intOrNullStr — nil → "", иначе число. Локальный аналог intOrNull из
// store — тот не экспортирован.
func intOrNullStr(v *int) string {
	if v == nil {
		return ""
	}
	return strconv.Itoa(*v)
}

// newCSVWriter — csv.Writer поверх файла: разделитель «;», LF по
// умолчанию (UseCRLF=false, §7), кавычирование минимальное.
func newCSVWriter(w io.Writer) *csv.Writer {
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	return cw
}

// writeLeadsCSV пишет лидовый CSV: шапка CSVHeader (24 колонки: 22 v1 +
// last_review_at, branch_count) и строка на лид (§7).
func writeLeadsCSV(path string, leads []store.Lead) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := newCSVWriter(f)
	if err := w.Write(CSVHeader); err != nil {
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
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// writeErrorsCSV пишет errors.csv: BOM U+FEFF перед шапкой (RECON §9),
// строка на ошибку, created_at — RFC3339 UTC (§7).
func writeErrorsCSV(path string, rows []store.ErrorRow) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.Write(bom); err != nil {
		return err
	}
	w := newCSVWriter(f)
	if err := w.Write([]string{"stage", "source", "ref", "message", "created_at"}); err != nil {
		return err
	}
	for _, r := range rows {
		rec := []string{r.Stage, r.Source, r.Ref, r.Message, r.CreatedAt.UTC().Format(time.RFC3339)}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

// writeAmbiguousCSV пишет ambiguous.csv: BOM U+FEFF перед шапкой (RECON
// §9), строка на матч, confidence — %.2f (§7).
func writeAmbiguousCSV(path string, rows []store.AmbiguousRow) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.Write(bom); err != nil {
		return err
	}
	w := newCSVWriter(f)
	if err := w.Write([]string{
		"yandex_name", "yandex_phone", "yandex_url",
		"2gis_name", "2gis_phone", "2gis_url", "confidence", "method",
	}); err != nil {
		return err
	}
	for _, r := range rows {
		rec := []string{
			r.YandexName, r.YandexPhone, r.YandexURL,
			r.TwogisName, r.TwogisPhone, r.TwogisURL,
			fmtF2(r.Confidence), r.Method,
		}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
