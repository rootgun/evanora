// Файл detail.go — разбор карточки организации 2ГИС (Ф3, Task 6).
// Регэксп координат — ФАКТ бинарника v1 (RECON §4), дословно;
// Rating/Reviews/Address/URLs/Phones идут через пакет cardjson — общие
// регэкспы карточек, привязка их к 2ГИС — ПРЕДПОЛОЖЕНИЕ RECON §4. Захваты
// сырые: JSON-эскейпы не разворачиваются (тот же выбор, что в cardjson).
// Функции чистые: I/O нет, сеть (fetch) — Ф4.
//
// Живых формата ДВА (PARITY §6): v1 — адрес строкой "address", телефоны
// массивом "phones" (старые страницы, тест-фикстура detail.html); живой —
// адрес строкой "address_name" (address — объект components), телефоны в
// "contact_groups" → контакты {"type":"phone","value":...,"text":...},
// значение берётся из "value" (машинный формат, без NBSP), фолбэк "text"
// (живой факт 2026-12-04). Контакты whatsapp/telegram/website/email —
// НЕ телефоны.
//
// У 2ГИС капча-строк нет (RECON §4): ErrBlocked здесь НЕ возвращается
// никогда (502 — уровень fetch, Ф4). Rubrics 2ГИС НЕ извлекаются:
// parseRubrics v1 не реконструирован (RECON §14), поле не заводится —
// фиксация в PARITY на этапе Task 11.

package twogis

import (
	"regexp"
	"strconv"
	"time"

	"evanora/parser/v2/internal/sources/cardjson"
)

// pointRe — координаты карточки: ФАКТ v1 (RECON §4), дословно.
var pointRe = regexp.MustCompile(`(?s)"point"\s*:\s*\{\s*"lat"\s*:\s*([0-9.]+)\s*,\s*"lon"\s*:\s*([0-9.]+)`)

// Регэкспы телефона внутри объекта блока phones / контакта contact_groups
// (RECON §4; contact_groups — живой формат 2026-12-04).
var (
	// phoneTypeRe — объект/контакт с типом «phone».
	phoneTypeRe = regexp.MustCompile(`"type"\s*:\s*"phone"`)
	// phoneValueRe — захват значения «value» контакта (живой формат
	// 2026-12-04): машинный формат без NBSP, приоритетнее «text».
	phoneValueRe = regexp.MustCompile(`"value"\s*:\s*"([^"]+)"`)
	// phoneTextRe — захват значения «text» объекта (v1 / дисплейная
	// форма контакта, фолбэк при отсутствии «value»).
	phoneTextRe = regexp.MustCompile(`"text"\s*:\s*"([^"]+)"`)
)

// Detail — поля карточки организации 2ГИС (RECON §4).
type Detail struct {
	Lat, Lon float64 // регэксп point: "lat", "lon"; нет → 0,0
	Rating   float64 // cardjson.ReviewsBlock (ПРЕДПОЛОЖЕНИЕ RECON §4)
	Reviews  int
	Address  string // cardjson.AddressName (живой формат) / cardjson.Address (v1); ПРЕДПОЛОЖЕНИЕ RECON §4
	// Phones — сырые строки телефонов: живой формат (2026-12-04) —
	// contact_groups → контакты с "type":"phone", значение из "value"
	// (машинный формат, без NBSP), фолбэк "text"; v1-формат — объект блока
	// phones с "type":"phone" → захват "text". Объекты/контакты без
	// type:"phone" (fax, whatsapp, telegram, website, email) игнорируются.
	// Нормализация телефонов — конвейер (Ф6).
	Phones []string
	// URLs — массив urls карточки (cardjson.URLList).
	URLs []string
	// LastReviewAt — дата последнего отзыва: в Ф3 всегда nil (бриф §Task 6).
	LastReviewAt *time.Time
	// BranchCount — число филиалов: в Ф3 всегда nil, branch определяется
	// ТОЛЬКО в списке по «N филиал» (ParseList, бриф §Task 5).
	BranchCount *int
}

// ParseDetail разбирает страницу карточки организации (RECON §4).
// Встроенного JSON нет → нулевой Detail и nil error (мусорный HTML ошибкой
// не считается).
func ParseDetail(pageHTML string) (Detail, error) {
	var d Detail
	if m := pointRe.FindStringSubmatch(pageHTML); m != nil {
		lat, errLat := strconv.ParseFloat(m[1], 64)
		lon, errLon := strconv.ParseFloat(m[2], 64)
		if errLat == nil && errLon == nil {
			d.Lat, d.Lon = lat, lon
		}
	}
	if rating, reviews, ok := cardjson.ReviewsBlock(pageHTML); ok {
		d.Rating, d.Reviews = rating, reviews
	}
	// Address: сначала address_name (живой формат 2026-12-04), при промахе
	// фолбэк на v1-регэксп address (старые страницы).
	d.Address = cardjson.AddressName(pageHTML)
	if d.Address == "" {
		d.Address = cardjson.Address(pageHTML)
	}
	d.Phones = phonesOf(pageHTML)
	d.URLs = cardjson.URLList(pageHTML)
	// LastReviewAt/BranchCount в Ф3 не заполняются — всегда nil
	// (см. doc-комментарий полей).
	return d, nil
}

// phonesOf — телефоны из встроенного JSON. Порядок (PARITY §6):
// (а) живой формат 2026-12-04 — cardjson.ContactGroupsBlock →
// cardjson.PhoneObjects; в каждом контакте, содержащем "type":"phone",
// берётся захват "value" (машинный формат без NBSP), при отсутствии
// "value" — "text"; контакты whatsapp/telegram/website/email игнорируются;
// (б) фолбэк — v1-путь: cardjson.PhonesBlock → объекты с "type":"phone" →
// захват "text" (старые страницы, тест-фикстура detail.html). Объекты без
// type:"phone" (например fax) игнорируются (RECON §4). Телефонов нет → nil.
func phonesOf(pageHTML string) []string {
	if block, ok := cardjson.ContactGroupsBlock(pageHTML); ok {
		var phones []string
		for _, obj := range cardjson.PhoneObjects(block) {
			if !phoneTypeRe.MatchString(obj) {
				continue
			}
			// Приоритет «value» (машинный формат), фолбэк «text».
			if m := phoneValueRe.FindStringSubmatch(obj); m != nil {
				phones = append(phones, m[1])
				continue
			}
			if m := phoneTextRe.FindStringSubmatch(obj); m != nil {
				phones = append(phones, m[1])
			}
		}
		if len(phones) > 0 {
			return phones
		}
	}
	// Фолбэк: v1-формат — массив "phones".
	block, ok := cardjson.PhonesBlock(pageHTML)
	if !ok {
		return nil
	}
	var phones []string
	for _, obj := range cardjson.PhoneObjects(block) {
		if !phoneTypeRe.MatchString(obj) {
			continue
		}
		if m := phoneTextRe.FindStringSubmatch(obj); m != nil {
			phones = append(phones, m[1])
		}
	}
	return phones
}
