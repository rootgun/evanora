// Файл detail.go — разбор карточки организации 2ГИС (Ф3, Task 6).
// Регэксп координат — ФАКТ бинарника v1 (RECON §4), дословно;
// Rating/Reviews/Address/URLs/Phones идут через пакет cardjson — общие
// регэкспы карточек, привязка их к 2ГИС — ПРЕДПОЛОЖЕНИЕ RECON §4. Захваты
// сырые: JSON-эскейпы не разворачиваются (тот же выбор, что в cardjson).
// Функции чистые: I/O нет, сеть (fetch) — Ф4.
//
// У 2ГИС капча-строк нет (RECON §4): ErrBlocked здесь НЕ возвращается
// никогда (502 — уровень fetch, Ф4). Rubrics 2ГИС НЕ извлекаются:
// parseRubrics v1 не реконструирован (RECON §14), поле не заводится —
// фиксация в PARITY на этапе Task 11. Строка-маркер "contact_groups" —
// ФАКТ v1, к извлечению не используется.

package twogis

import (
	"regexp"
	"strconv"
	"time"

	"evanora/parser/v2/internal/sources/cardjson"
)

// pointRe — координаты карточки: ФАКТ v1 (RECON §4), дословно.
var pointRe = regexp.MustCompile(`(?s)"point"\s*:\s*\{\s*"lat"\s*:\s*([0-9.]+)\s*,\s*"lon"\s*:\s*([0-9.]+)`)

// Регэкспы телефона внутри объекта блока phones (RECON §4).
var (
	// phoneTypeRe — объект с типом «phone».
	phoneTypeRe = regexp.MustCompile(`"type"\s*:\s*"phone"`)
	// phoneTextRe — захват значения «text» объекта.
	phoneTextRe = regexp.MustCompile(`"text"\s*:\s*"([^"]+)"`)
)

// Detail — поля карточки организации 2ГИС (RECON §4).
type Detail struct {
	Lat, Lon float64 // регэксп point: "lat", "lon"; нет → 0,0
	Rating   float64 // cardjson.ReviewsBlock (ПРЕДПОЛОЖЕНИЕ RECON §4)
	Reviews  int
	Address  string // cardjson.Address (ПРЕДПОЛОЖЕНИЕ RECON §4)
	// Phones — сырые строки телефонов: объект блока phones с
	// "type":"phone" → захват "text"; объекты без type:"phone"
	// (например fax) игнорируются. Нормализация телефонов — конвейер (Ф6).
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
	d.Address = cardjson.Address(pageHTML)
	d.Phones = phonesOf(pageHTML)
	d.URLs = cardjson.URLList(pageHTML)
	// LastReviewAt/BranchCount в Ф3 не заполняются — всегда nil
	// (см. doc-комментарий полей).
	return d, nil
}

// phonesOf — телефоны из встроенного JSON: cardjson.PhonesBlock →
// cardjson.PhoneObjects; в каждом объекте, содержащем "type":"phone",
// берётся захват "text". Объекты без type:"phone" (например fax)
// игнорируются (RECON §4). Телефонов нет → nil.
func phonesOf(pageHTML string) []string {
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
