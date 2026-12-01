// Package export — перегенерация всех выгрузок из БД в формате парсера.
//
// Форматы не ломаются: разделитель CSV «;», LF, минимальное кавычирование
// (как encoding/csv), JSON-ключи в исходном порядке, HTML-эскейпы выключены.
// Новые поля solvency/solvency_why добавляются В КОНЕЦ строк/объектов.
//
// Единая проверка порога (threshold.Limits.Pass) применяется ровно один раз
// к каждому лиду — в WriteAll; ни один лид ниже порога не попадает ни в один
// файл: tier_a/b/c, all_leads, single_source, incomplete, leads.csv/json/jsonl,
// site_briefs.
package export

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"evanora/postproc/internal/score"
	"evanora/postproc/internal/store"
	"evanora/postproc/internal/threshold"
)

// Report — сводка перегенерации.
type Report struct {
	Files    map[string]int // файл → строк
	Excluded map[string]int // причина отказа порога → число лидов
	Warnings []string
}

func newReport() *Report {
	return &Report{Files: map[string]int{}, Excluded: map[string]int{}}
}

// Writer — контекст выгрузки.
type Writer struct {
	Dir    string
	Lims   threshold.Limits
	Spec   *score.Spec
	City   string
	report *Report
}

// Solv — посчитанная платёжеспособность лида.
type Solv struct {
	Value *float64
	Why   string
}

// WriteAll перегенерирует все файлы выгрузок для набора лидов.
// solv — solvency по id лида (заполняется до вызова, см. main.ComputeAll).
func WriteAll(dir string, lims threshold.Limits, spec *score.Spec, city string, leads []*store.Lead, solv map[int64]*Solv) (*Report, error) {
	w := &Writer{Dir: dir, Lims: lims, Spec: spec, City: city, report: newReport()}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	// ЕДИНАЯ точка проверки порога для ВСЕХ выгрузок.
	passing := make([]*store.Lead, 0, len(leads))
	for _, l := range leads {
		if lims.Pass(l.Reviews, l.Rating) {
			passing = append(passing, l)
		} else {
			w.report.Excluded[lims.RejectReason(l.Reviews, l.Rating)]++
		}
	}

	withPhone := filter(passing, func(l *store.Lead) bool { return l.HasPhone })
	byTier := func(t string) []*store.Lead {
		out := filter(withPhone, func(l *store.Lead) bool { return l.Tier == t })
		sort.Slice(out, func(i, j int) bool {
			if out[i].Score != out[j].Score {
				return out[i].Score > out[j].Score
			}
			return out[i].ID < out[j].ID
		})
		return out
	}

	csvFiles := map[string][]*store.Lead{
		"tier_a.csv":        byTier("A"),
		"tier_b.csv":        byTier("B"),
		"tier_c.csv":        byTier("C"),
		"all_leads.csv":     passing, // все лиды прогона, включая без телефона
		"single_source.csv": filter(withPhone, func(l *store.Lead) bool { return l.Kind == "single" }),
		"incomplete.csv":    filter(passing, func(l *store.Lead) bool { return !l.HasPhone }),
		"leads.csv":         withPhone,
	}
	for _, name := range []string{"tier_a.csv", "tier_b.csv", "tier_c.csv", "all_leads.csv", "single_source.csv", "incomplete.csv", "leads.csv"} {
		rows := csvFiles[name]
		if err := w.writeCSV(filepath.Join(dir, name), rows, solv); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		w.report.Files[name] = len(rows)
	}

	if err := w.writeLeadsArray(filepath.Join(dir, "leads.json"), withPhone, solv); err != nil {
		return nil, fmt.Errorf("leads.json: %w", err)
	}
	w.report.Files["leads.json"] = len(withPhone)

	if err := w.writeJSONL(filepath.Join(dir, "leads.jsonl"), passing, solv); err != nil {
		return nil, fmt.Errorf("leads.jsonl: %w", err)
	}
	w.report.Files["leads.jsonl"] = len(passing)

	if err := w.writeBriefs(filepath.Join(dir, "site_briefs.jsonl"), withPhone, solv); err != nil {
		return nil, fmt.Errorf("site_briefs.jsonl: %w", err)
	}
	w.report.Files["site_briefs.jsonl"] = len(withPhone)

	return w.report, nil
}

func filter(in []*store.Lead, ok func(*store.Lead) bool) []*store.Lead {
	out := make([]*store.Lead, 0, len(in))
	for _, l := range in {
		if ok(l) {
			out = append(out, l)
		}
	}
	return out
}

var csvHeader = []string{
	"name", "niche", "categories", "address", "district", "phone", "socials",
	"bookings", "rating", "reviews", "tier", "why", "site_yandex", "site_2gis",
	"yandex_url", "2gis_url", "confidence", "score", "value", "kind",
	"solvency", "solvency_why", // новые поля — в конец
}

func (w *Writer) writeCSV(path string, leads []*store.Lead, solv map[int64]*Solv) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	cw := csv.NewWriter(f)
	cw.Comma = ';'
	_ = cw.Write(csvHeader)
	for _, l := range leads {
		s := solv[l.ID]
		var val, why string
		if s != nil {
			val, why = fmtSolv(s.Value), s.Why
		}
		rec := []string{
			l.Name, l.Niche, strings.Join(l.CatList, ", "), l.Address, l.District,
			l.Phone, strings.Join(l.SocialList, ", "), strings.Join(l.BookingList, ", "),
			fmtF1(l.Rating), strconv.Itoa(l.Reviews), l.Tier, l.Why,
			boolInt(l.SiteYand), boolInt(l.Site2GIS), l.YandexURL, l.TwoGISURL,
			fmtF2(l.Confidence), fmtF1(l.Score), fmtF1(l.Value), l.Kind,
			val, why,
		}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func boolInt(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func fmtF1(v float64) string  { return strconv.FormatFloat(v, 'f', 1, 64) }
func fmtF2(v float64) string  { return strconv.FormatFloat(v, 'f', 2, 64) }
func fmtSolv(v *float64) string {
	if v == nil {
		return ""
	}
	return fmtF1(*v)
}

// jsonLead — порядок ключей как в исходном экспорте парсера.
// Пустые массивы phones/socials/bookings опускались старым парсером
// (проверено по 568 записям leads.jsonl прогона 24) — omitempty.
type jsonLead struct {
	ID          int64    `json:"id"`
	RunID       int64    `json:"run_id"`
	Kind        string   `json:"kind"`
	Name        string   `json:"name"`
	Niche       string   `json:"niche"`
	Categories  []string `json:"categories"`
	Address     string   `json:"address"`
	District    string   `json:"district"`
	Phone       string   `json:"phone"`
	Phones      []string `json:"phones,omitempty"`
	Socials     []string `json:"socials,omitempty"`
	Bookings    []string `json:"bookings,omitempty"`
	Rating      float64  `json:"rating"`
	Reviews     int      `json:"reviews"`
	SiteYandex  bool     `json:"site_yandex"`
	Site2GIS    bool     `json:"site_2gis"`
	YandexURL   string   `json:"yandex_url"`
	TwoGISURL   string   `json:"2gis_url"`
	Confidence  float64  `json:"confidence"`
	Score       float64  `json:"score"`
	Value       float64  `json:"value"`
	Tier        string   `json:"tier"`
	Why         string   `json:"why"`
	HasPhone    bool     `json:"has_phone"`
	Fingerprint string   `json:"fingerprint"`
	SentToTG    bool     `json:"sent_to_tg"`
	CreatedAt   string   `json:"created_at"`
	Solvency    *float64 `json:"solvency"`     // новое поле — в конец
	SolvencyWhy string   `json:"solvency_why"` // новое поле — в конец
}

func toJSONLead(l *store.Lead, s *Solv) jsonLead {
	j := jsonLead{
		ID: l.ID, RunID: l.RunID, Kind: l.Kind, Name: l.Name, Niche: l.Niche,
		Categories: l.CatList, Address: l.Address, District: l.District,
		Phone: l.Phone, Phones: l.Phones, Socials: l.SocialList,
		Bookings: l.BookingList, Rating: l.Rating, Reviews: l.Reviews,
		SiteYandex: l.SiteYand, Site2GIS: l.Site2GIS, YandexURL: l.YandexURL,
		TwoGISURL: l.TwoGISURL, Confidence: l.Confidence, Score: l.Score,
		Value: l.Value, Tier: l.Tier, Why: l.Why, HasPhone: l.HasPhone,
		Fingerprint: l.Fingerprint, SentToTG: l.SentToTG, CreatedAt: l.CreatedAt,
	}
	if s != nil {
		j.Solvency = s.Value
		j.SolvencyWhy = s.Why
	}
	if j.Categories == nil {
		j.Categories = []string{}
	}
	return j
}

// writeJSONEnc — кодирование без HTML-эскейпов, UTF-8 как в исходных файлах.
func writeJSONEnc(w *os.File, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func (w *Writer) writeLeadsArray(path string, leads []*store.Lead, solv map[int64]*Solv) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	arr := make([]jsonLead, 0, len(leads))
	for _, l := range leads {
		arr = append(arr, toJSONLead(l, solv[l.ID]))
	}
	return writeJSONEnc(f, arr)
}

func (w *Writer) writeJSONL(path string, leads []*store.Lead, solv map[int64]*Solv) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, l := range leads {
		if err := writeJSONEnc(f, toJSONLead(l, solv[l.ID])); err != nil {
			return err
		}
	}
	return nil
}

// brief — порядок ключей site_briefs.jsonl. Пустые массивы phones/socials/
// bookings старый парсер опускал (проверено по 561 записи прогона 24).
type brief struct {
	Name            string            `json:"name"`
	Niche           string            `json:"niche"`
	Categories      []string          `json:"categories"`
	City            string            `json:"city"`
	Language        string            `json:"language"`
	Address         string            `json:"address"`
	District        string            `json:"district"`
	Phones          []string          `json:"phones,omitempty"`
	Socials         []string          `json:"socials,omitempty"`
	Bookings        []string          `json:"bookings,omitempty"`
	Rating          float64           `json:"rating"`
	Reviews         int               `json:"reviews"`
	Value           float64           `json:"value"`
	Tier            string            `json:"tier"`
	Why             string            `json:"why"`
	HasWebsite      bool              `json:"has_website"`
	Sources         []string          `json:"sources"`
	SourceURLs      map[string]string `json:"source_urls"`
	SuggestedPrompt string            `json:"suggested_prompt"`
	Solvency        *float64          `json:"solvency"`     // новое поле — в конец
	SolvencyWhy     string            `json:"solvency_why"` // новое поле — в конец
}

// suggestedPrompt — шаблон восстановлен по образцам site_briefs.jsonl
// (сверен побайтово на всех 561 записях прогона 24, см. регрессионную
// проверку в отчёте).
func suggestedPrompt(l *store.Lead, city string) string {
	addr := l.Address
	if addr == "" {
		addr = "не указан"
	}
	p := fmt.Sprintf("Сделай современный одностраничный лендинг на русском для «%s» (ниша: %s) в городе %s. Адрес: %s.", l.Name, l.Niche, city, addr)
	if len(l.Phones) > 0 {
		p += fmt.Sprintf(" Телефон: %s.", strings.Join(l.Phones, ", "))
	}
	p += fmt.Sprintf(" Рейтинг %.1f, отзывов: %d.", l.Rating, l.Reviews)
	if !l.SiteYand && !l.Site2GIS {
		p += " Своего сайта у бизнеса нет."
	} else {
		p += " У бизнеса есть сайт."
	}
	p += " Собери структуру под нишу: первый экран с оффером, услуги, преимущества, отзывы, контакты и кнопку связи. Не придумывай факты, которых нет в данных."
	return p
}

func (w *Writer) writeBriefs(path string, leads []*store.Lead, solv map[int64]*Solv) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, l := range leads {
		b := brief{
			Name: l.Name, Niche: l.Niche, Categories: l.CatList,
			City: w.City, Language: "ru", Address: l.Address, District: l.District,
			Phones: l.Phones, Socials: l.SocialList, Bookings: l.BookingList,
			Rating: l.Rating, Reviews: l.Reviews, Value: l.Value,
			Tier: l.Tier, Why: l.Why, HasWebsite: l.SiteYand || l.Site2GIS,
			SourceURLs: map[string]string{}, SuggestedPrompt: suggestedPrompt(l, w.City),
		}
		if l.YandexURL != "" {
			b.Sources = append(b.Sources, "yandex")
			b.SourceURLs["yandex"] = l.YandexURL
		}
		if l.TwoGISURL != "" {
			b.Sources = append(b.Sources, "2gis")
			b.SourceURLs["2gis"] = l.TwoGISURL
		}
		if b.Categories == nil {
			b.Categories = []string{}
		}
		if s := solv[l.ID]; s != nil {
			b.Solvency = s.Value
			b.SolvencyWhy = s.Why
		}
		if err := writeJSONEnc(f, b); err != nil {
			return err
		}
	}
	return nil
}
