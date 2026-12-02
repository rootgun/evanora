// JSON-писатели (Ф5, V2-SPEC §7, RECON §9): leads.json (массив), leads.jsonl
// (объект на строку), site_briefs.jsonl. Порядок ключей — только поля
// структур (эталон §9, ключ «2gis_url»); phones/socials/bookings omitempty;
// categories nil → []; sent_to_tg всегда false (R11); created_at — RFC3339
// UTC; хвост last_review_at/branch_count (null при NULL). Кодирование без
// HTML-эскейпов (как postproc). Наборы лидов задаёт WriteAll.
package export

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"evanora/parser/v2/internal/store"
)

// JSONLead — порядок ключей leads.json/jsonl как в исходном экспорте
// парсера (RECON §9). Пустые массивы phones/socials/bookings старый парсер
// опускал (проверено по 568 записям прогона 24) — omitempty. Новые поля
// last_review_at/branch_count — в конец (null при NULL).
type JSONLead struct {
	ID           int64    `json:"id"`
	RunID        int64    `json:"run_id"`
	Kind         string   `json:"kind"`
	Name         string   `json:"name"`
	Niche        string   `json:"niche"`
	Categories   []string `json:"categories"`
	Address      string   `json:"address"`
	District     string   `json:"district"`
	Phone        string   `json:"phone"`
	Phones       []string `json:"phones,omitempty"`
	Socials      []string `json:"socials,omitempty"`
	Bookings     []string `json:"bookings,omitempty"`
	Rating       float64  `json:"rating"`
	Reviews      int      `json:"reviews"`
	SiteYandex   bool     `json:"site_yandex"`
	Site2gis     bool     `json:"site_2gis"`
	YandexURL    string   `json:"yandex_url"`
	TwogisURL    string   `json:"2gis_url"`
	Confidence   float64  `json:"confidence"`
	Score        float64  `json:"score"`
	Value        float64  `json:"value"`
	Tier         string   `json:"tier"`
	Why          string   `json:"why"`
	HasPhone     bool     `json:"has_phone"`
	Fingerprint  string   `json:"fingerprint"`
	SentToTG     bool     `json:"sent_to_tg"` // всегда false (R11)
	CreatedAt    string   `json:"created_at"`
	Solvency     float64  `json:"solvency"`
	SolvencyWhy  string   `json:"solvency_why"`
	LastReviewAt *string  `json:"last_review_at"` // новые поля — в конец
	BranchCount  *int     `json:"branch_count"`
}

// Brief — порядок ключей site_briefs.jsonl (RECON §9). Пустые массивы
// phones/socials/bookings старый парсер опускал — omitempty. Новые поля —
// в конец.
type Brief struct {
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
	Solvency        float64           `json:"solvency"`
	SolvencyWhy     string            `json:"solvency_why"`
	LastReviewAt    *string           `json:"last_review_at"` // новые поля — в конец
	BranchCount     *int              `json:"branch_count"`
}

// leadPhones — phones из колонки phone: split ", " при непустом телефоне,
// иначе nil (ключ уйдёт по omitempty).
func leadPhones(l store.Lead) []string {
	if l.Phone == "" {
		return nil
	}
	return strings.Split(l.Phone, ", ")
}

// toJSONLead — конвертация store.Lead в JSONLead (ключи §9, R11).
func toJSONLead(l store.Lead) JSONLead {
	j := JSONLead{
		ID: l.ID, RunID: l.RunID, Kind: l.Kind, Name: l.Name, Niche: l.Niche,
		Categories: l.Categories, Address: l.Address, District: l.District,
		Phone: l.Phone, Phones: leadPhones(l), Socials: l.Socials,
		Bookings: l.Bookings, Rating: l.Rating, Reviews: l.Reviews,
		SiteYandex: l.SiteYandex, Site2gis: l.Site2gis, YandexURL: l.YandexURL,
		TwogisURL: l.TwogisURL, Confidence: l.Confidence, Score: l.Score,
		Value: l.Value, Tier: l.Tier, Why: l.Why, HasPhone: l.HasPhone,
		Fingerprint: l.Fingerprint,
		SentToTG:    false, // R11: значение l.SentToTg игнорируется
		CreatedAt:   l.CreatedAt.UTC().Format(time.RFC3339),
		Solvency:    l.Solvency, SolvencyWhy: l.SolvencyWhy,
	}
	if j.Categories == nil {
		j.Categories = []string{}
	}
	if l.LastReviewAt != nil {
		s := l.LastReviewAt.UTC().Format(time.RFC3339)
		j.LastReviewAt = &s
	}
	j.BranchCount = l.BranchCount
	return j
}

// toBrief — конвертация store.Lead в Brief (ключи §9): sources/source_urls
// по непустым URL — «yandex», потом «2gis»; language всегда «ru».
func toBrief(l store.Lead, city string) Brief {
	b := Brief{
		Name: l.Name, Niche: l.Niche, Categories: l.Categories,
		City: city, Language: "ru", Address: l.Address, District: l.District,
		Phones: leadPhones(l), Socials: l.Socials, Bookings: l.Bookings,
		Rating: l.Rating, Reviews: l.Reviews, Value: l.Value,
		Tier: l.Tier, Why: l.Why, HasWebsite: l.SiteYandex || l.Site2gis,
		SourceURLs:      map[string]string{},
		SuggestedPrompt: suggestedPrompt(l, city),
		Solvency:        l.Solvency, SolvencyWhy: l.SolvencyWhy,
	}
	if l.YandexURL != "" {
		b.Sources = append(b.Sources, "yandex")
		b.SourceURLs["yandex"] = l.YandexURL
	}
	if l.TwogisURL != "" {
		b.Sources = append(b.Sources, "2gis")
		b.SourceURLs["2gis"] = l.TwogisURL
	}
	if b.Categories == nil {
		b.Categories = []string{}
	}
	if l.LastReviewAt != nil {
		s := l.LastReviewAt.UTC().Format(time.RFC3339)
		b.LastReviewAt = &s
	}
	b.BranchCount = l.BranchCount
	return b
}

// suggestedPrompt — шаблон восстановлен по образцам site_briefs.jsonl
// (перенос из parser/postproc/internal/export/export.go дословно: сверен
// побайтово на всех 561 записи прогона 24).
func suggestedPrompt(l store.Lead, city string) string {
	addr := l.Address
	if addr == "" {
		addr = "не указан"
	}
	p := fmt.Sprintf("Сделай современный одностраничный лендинг на русском для «%s» (ниша: %s) в городе %s. Адрес: %s.", l.Name, l.Niche, city, addr)
	if phones := leadPhones(l); len(phones) > 0 {
		p += fmt.Sprintf(" Телефон: %s.", strings.Join(phones, ", "))
	}
	p += fmt.Sprintf(" Рейтинг %.1f, отзывов: %d.", l.Rating, l.Reviews)
	if !l.SiteYandex && !l.Site2gis {
		p += " Своего сайта у бизнеса нет."
	} else {
		p += " У бизнеса есть сайт."
	}
	p += " Собери структуру под нишу: первый экран с оффером, услуги, преимущества, отзывы, контакты и кнопку связи. Не придумывай факты, которых нет в данных."
	return p
}

// writeJSONEnc — кодирование без HTML-эскейпов, UTF-8 как в исходных
// файлах; Encode добавляет «\n» после каждого значения (как в эталоне).
func writeJSONEnc(w *os.File, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// writeLeadsJSON пишет leads.json: один массив одной строкой; пустой прогон
// даёт «[]» (arr не nil).
func writeLeadsJSON(path string, leads []store.Lead) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	arr := make([]JSONLead, 0, len(leads))
	for _, l := range leads {
		arr = append(arr, toJSONLead(l))
	}
	return writeJSONEnc(f, arr)
}

// writeLeadsJSONL пишет leads.jsonl: объект на строку.
func writeLeadsJSONL(path string, leads []store.Lead) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, l := range leads {
		if err := writeJSONEnc(f, toJSONLead(l)); err != nil {
			return err
		}
	}
	return nil
}

// writeBriefs пишет site_briefs.jsonl: brief на лид, city — город прогона.
func writeBriefs(path string, leads []store.Lead, city string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, l := range leads {
		if err := writeJSONEnc(f, toBrief(l, city)); err != nil {
			return err
		}
	}
	return nil
}
