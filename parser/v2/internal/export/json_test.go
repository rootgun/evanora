// Тесты JSON-писателей (Ф5, V2-SPEC §7, RECON §9): порядок ключей —
// только поля-структуры, omitempty (phones/socials/bookings), sent_to_tg
// всегда false (R11), categories nil → [], хвост last_review_at/branch_count,
// prompt-шаблон дословно, leads.json пустого прогона — «[]».
package export

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"evanora/parser/v2/internal/store"
)

// jsonTags — список json-тегов полей структуры (порядок = порядок полей).
func jsonTags(t reflect.Type) []string {
	tags := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		tags = append(tags, strings.Split(t.Field(i).Tag.Get("json"), ",")[0])
	}
	return tags
}

// TestJSONKeyOrder — порядок ключей jsonLead/brief по RECON §9 дословно
// (Review Focus №3) + 2 хвостовых поля в конец.
func TestJSONKeyOrder(t *testing.T) {
	wantLead := []string{
		"id", "run_id", "kind", "name", "niche", "categories", "address",
		"district", "phone", "phones", "socials", "bookings", "rating",
		"reviews", "site_yandex", "site_2gis", "yandex_url", "2gis_url",
		"confidence", "score", "value", "tier", "why", "has_phone",
		"fingerprint", "sent_to_tg", "created_at", "solvency", "solvency_why",
		"last_review_at", "branch_count",
	}
	if got := jsonTags(reflect.TypeOf(JSONLead{})); !reflect.DeepEqual(got, wantLead) {
		t.Errorf("ключи jsonLead:\n  %v\nожидалось:\n  %v", got, wantLead)
	}
	wantBrief := []string{
		"name", "niche", "categories", "city", "language", "address",
		"district", "phones", "socials", "bookings", "rating", "reviews",
		"value", "tier", "why", "has_website", "sources", "source_urls",
		"suggested_prompt", "solvency", "solvency_why", "last_review_at",
		"branch_count",
	}
	if got := jsonTags(reflect.TypeOf(Brief{})); !reflect.DeepEqual(got, wantBrief) {
		t.Errorf("ключи brief:\n  %v\nожидалось:\n  %v", got, wantBrief)
	}
}

// fullLead — fixture с двумя телефонами, соцсетями, записью и true в
// SentToTg (вывод обязан быть false, R11).
var fullLead = store.Lead{
	ID: 1, RunID: 7, Kind: "single", Name: "Шоколад", Niche: "кофейни",
	Categories: []string{"кофе", "десерты"},
	Socials:    []string{"https://t.me/x", "https://vk.com/y"},
	Bookings:   []string{"https://booking.example"},
	Address:    "ул. Баумана, 1", Phone: "78432911016, 78432911017",
	Rating: 5, Reviews: 59, SiteYandex: true, Site2gis: false,
	YandexURL:  "https://yandex.ru/maps/org/1",
	Confidence: 0.93, Score: 97.8, Value: 92, Tier: "A",
	Why: "solvency 97.8/115", HasPhone: true, SentToTg: true,
	Fingerprint: "aa11", CreatedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
	Solvency: 91.4, SolvencyWhy: "итог",
	LastReviewAt: ptrTime(time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)),
	BranchCount:  ptrInt(3),
}

// minimalLead — без phone/socials/bookings/categories: omitempty-ключей
// нет, categories → [].
var minimalLead = store.Lead{
	ID: 2, RunID: 7, Kind: "single", Name: "Минимал",
	Fingerprint: "bb22", CreatedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
}

// TestWriteLeadsJSONL — объект на строку: полная строка fixture байт-в-байт
// (порядок ключей, float-формат, R11), omitempty-строка минимала.
func TestWriteLeadsJSONL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "leads.jsonl")
	if err := writeLeadsJSONL(path, []store.Lead{fullLead, minimalLead}); err != nil {
		t.Fatalf("writeLeadsJSONL: %v", err)
	}

	raw := readRaw(t, path)
	if strings.Contains(string(raw), "\r") {
		t.Errorf("leads.jsonl содержит CR — нужен LF")
	}
	want := `{"id":1,"run_id":7,"kind":"single","name":"Шоколад","niche":"кофейни","categories":["кофе","десерты"],"address":"ул. Баумана, 1","district":"","phone":"78432911016, 78432911017","phones":["78432911016","78432911017"],"socials":["https://t.me/x","https://vk.com/y"],"bookings":["https://booking.example"],"rating":5,"reviews":59,"site_yandex":true,"site_2gis":false,"yandex_url":"https://yandex.ru/maps/org/1","2gis_url":"","confidence":0.93,"score":97.8,"value":92,"tier":"A","why":"solvency 97.8/115","has_phone":true,"fingerprint":"aa11","sent_to_tg":false,"created_at":"2026-12-01T10:00:00Z","solvency":91.4,"solvency_why":"итог","last_review_at":"2026-11-30T09:00:00Z","branch_count":3}` + "\n" +
		`{"id":2,"run_id":7,"kind":"single","name":"Минимал","niche":"","categories":[],"address":"","district":"","phone":"","rating":0,"reviews":0,"site_yandex":false,"site_2gis":false,"yandex_url":"","2gis_url":"","confidence":0,"score":0,"value":0,"tier":"","why":"","has_phone":false,"fingerprint":"bb22","sent_to_tg":false,"created_at":"2026-12-01T10:00:00Z","solvency":0,"solvency_why":"","last_review_at":null,"branch_count":null}` + "\n"
	if string(raw) != want {
		t.Errorf("leads.jsonl:\n  %s\nожидалось:\n  %s", raw, want)
	}
}

// TestWriteLeadsJSON — массив одной строкой; пустой прогон → «[]»
// (minor ревью батча 1).
func TestWriteLeadsJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "leads.json")
	if err := writeLeadsJSON(path, []store.Lead{fullLead}); err != nil {
		t.Fatalf("writeLeadsJSON: %v", err)
	}
	raw := readRaw(t, path)
	if n := strings.Count(string(raw), "\n"); n != 1 {
		t.Errorf("leads.json: %d переводов строки, хочу 1 (массив одной строкой)", n)
	}
	var arr []map[string]any
	if err := json.Unmarshal(raw, &arr); err != nil {
		t.Fatalf("разбор массива: %v", err)
	}
	if len(arr) != 1 || arr[0]["name"] != "Шоколад" {
		t.Fatalf("массив: %d элементов, имя %v", len(arr), arr[0]["name"])
	}
	if _, ok := arr[0]["2gis_url"]; !ok {
		t.Errorf("ключа «2gis_url» нет (RECON §9)")
	}

	empty := filepath.Join(dir, "empty.json")
	if err := writeLeadsJSON(empty, nil); err != nil {
		t.Fatalf("writeLeadsJSON(nil): %v", err)
	}
	if got := string(readRaw(t, empty)); got != "[]\n" {
		t.Errorf("пустой прогон: %q, хочу \"[]\\n\"", got)
	}
}

// TestWriteBriefs — brief на строку: полный набор ключей fixture,
// sources/source_urls по непустым URL (yandex, потом 2gis), language «ru».
func TestWriteBriefs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "site_briefs.jsonl")
	city := "Казань"
	if err := writeBriefs(path, []store.Lead{fullLead}, city); err != nil {
		t.Fatalf("writeBriefs: %v", err)
	}
	raw := readRaw(t, path)
	prompt := suggestedPrompt(fullLead, city)
	want := `{"name":"Шоколад","niche":"кофейни","categories":["кофе","десерты"],"city":"Казань","language":"ru","address":"ул. Баумана, 1","district":"","phones":["78432911016","78432911017"],"socials":["https://t.me/x","https://vk.com/y"],"bookings":["https://booking.example"],"rating":5,"reviews":59,"value":92,"tier":"A","why":"solvency 97.8/115","has_website":true,"sources":["yandex"],"source_urls":{"yandex":"https://yandex.ru/maps/org/1"},"suggested_prompt":"` + prompt + `","solvency":91.4,"solvency_why":"итог","last_review_at":"2026-11-30T09:00:00Z","branch_count":3}` + "\n"
	if string(raw) != want {
		t.Errorf("site_briefs.jsonl:\n  %s\nожидалось:\n  %s", raw, want)
	}

	// Обе карты: sources в порядке yandex, 2gis; source_urls с обоими ключами.
	both := store.Lead{
		ID: 3, RunID: 7, Kind: "chain", Name: "Две карты", Niche: "кофейни",
		Address: "ул. Баумана, 2", Phone: "78432911018", Rating: 4.5,
		Reviews: 60, SiteYandex: true, Site2gis: true,
		YandexURL: "https://yandex.ru/maps/org/y2",
		TwogisURL: "https://2gis.ru/kazan/t2",
		Score:     90, Value: 88, Tier: "B", Why: "w", HasPhone: true,
		Fingerprint: "cc33", CreatedAt: fullLead.CreatedAt, Solvency: 88,
	}
	path2 := filepath.Join(dir, "both.jsonl")
	if err := writeBriefs(path2, []store.Lead{both}, city); err != nil {
		t.Fatalf("writeBriefs(both): %v", err)
	}
	var b map[string]any
	if err := json.Unmarshal(readRaw(t, path2), &b); err != nil {
		t.Fatalf("разбор brief: %v", err)
	}
	if !reflect.DeepEqual(b["sources"], []any{"yandex", "2gis"}) {
		t.Errorf("sources = %v, хочу [yandex 2gis]", b["sources"])
	}
	wantURLs := map[string]any{
		"yandex": "https://yandex.ru/maps/org/y2",
		"2gis":   "https://2gis.ru/kazan/t2",
	}
	if !reflect.DeepEqual(b["source_urls"], wantURLs) {
		t.Errorf("source_urls = %v, хочу %v", b["source_urls"], wantURLs)
	}
	if b["suggested_prompt"] != suggestedPrompt(both, city) {
		t.Errorf("suggested_prompt не совпал с suggestedPrompt()")
	}
	if _, ok := b["phones"]; !ok {
		t.Errorf("ключа phones нет (телефон непустой)")
	}
}

// TestSuggestedPrompt — шаблон перенесён из postproc дословно: три кейса
// (адрес пуст/есть, сайта нет/есть, телефона нет) — точные строки.
func TestSuggestedPrompt(t *testing.T) {
	const tail = " Собери структуру под нишу: первый экран с оффером, услуги, преимущества, отзывы, контакты и кнопку связи. Не придумывай факты, которых нет в данных."
	cases := []struct {
		name string
		l    store.Lead
		city string
		want string
	}{
		{
			name: "адрес есть, телефона нет, сайт есть",
			l: store.Lead{
				Name: "Две карты", Niche: "кофейни", Address: "ул. Баумана, 2",
				Rating: 4.5, Reviews: 60, Site2gis: true,
			},
			city: "Казань",
			want: "Сделай современный одностраничный лендинг на русском для «Две карты» (ниша: кофейни) в городе Казань. Адрес: ул. Баумана, 2." +
				" Рейтинг 4.5, отзывов: 60. У бизнеса есть сайт." + tail,
		},
		{
			name: "адрес пуст, телефона нет, сайта нет",
			l: store.Lead{
				Name: "Кофейня", Niche: "кофейни", Rating: 4.7, Reviews: 12,
			},
			city: "Казань",
			want: "Сделай современный одностраничный лендинг на русском для «Кофейня» (ниша: кофейни) в городе Казань. Адрес: не указан." +
				" Рейтинг 4.7, отзывов: 12. Своего сайта у бизнеса нет." + tail,
		},
		{
			name: "два телефона, сайт есть",
			l: store.Lead{
				Name: "Шоколад", Niche: "кофейни", Address: "ул. Баумана, 1",
				Phone: "78432911016, 78432911017", Rating: 5, Reviews: 59,
				SiteYandex: true,
			},
			city: "Казань",
			want: "Сделай современный одностраничный лендинг на русском для «Шоколад» (ниша: кофейни) в городе Казань. Адрес: ул. Баумана, 1." +
				" Телефон: 78432911016, 78432911017." +
				" Рейтинг 5.0, отзывов: 59. У бизнеса есть сайт." + tail,
		},
	}
	for _, c := range cases {
		if got := suggestedPrompt(c.l, c.city); got != c.want {
			t.Errorf("%s:\n  %s\nожидалось:\n  %s", c.name, got, c.want)
		}
	}
}

// TestJSONLTailNull — хвост null для nil last_review_at/branch_count стоит
// в конце объекта (после solvency_why).
func TestJSONLTailNull(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tail.jsonl")
	if err := writeLeadsJSONL(path, []store.Lead{minimalLead}); err != nil {
		t.Fatalf("writeLeadsJSONL: %v", err)
	}
	line := strings.TrimRight(string(readRaw(t, path)), "\n")
	if !strings.HasSuffix(line, `,"last_review_at":null,"branch_count":null}`) {
		t.Errorf("хвост строки: %s", line[len(line)-80:])
	}
}

// TestWriteBriefsEmptyCategories — categories nil → [] в brief (ключ есть).
func TestWriteBriefsEmptyCategories(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "b.jsonl")
	if err := writeBriefs(path, []store.Lead{minimalLead}, "Казань"); err != nil {
		t.Fatalf("writeBriefs: %v", err)
	}
	var b map[string]any
	if err := json.Unmarshal(readRaw(t, path), &b); err != nil {
		t.Fatalf("разбор brief: %v", err)
	}
	cats, ok := b["categories"].([]any)
	if !ok || len(cats) != 0 {
		t.Errorf("categories = %v, хочу пустой массив", b["categories"])
	}
	if b["language"] != "ru" {
		t.Errorf("language = %v, хочу ru", b["language"])
	}
}

// Тест-хелперы-указатели: имена свои (хелперы csv_test не переименовывать).
func ptrTime(v time.Time) *time.Time { return &v }
func ptrInt(v int) *int              { return &v }
