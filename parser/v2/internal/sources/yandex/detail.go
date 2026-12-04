// Файл detail.go — разбор карточки организации Яндекс.Карт (Ф3, Task 4).
// Регэкспы — ФАКТ бинарника v1 (RECON §4), дословно; захваты сырые
// (JSON-эскейпы не разворачиваются — тот же выбор, что в cardjson, живая
// сверка Ф7). Функции чистые: I/O нет, сеть (fetch) — Ф4.

package yandex

import (
	"regexp"
	"time"

	"evanora/parser/v2/internal/sources"
	"evanora/parser/v2/internal/sources/cardjson"
)

// Регэкспы карточки — ФАКТ v1 (RECON §4), дословно.
var (
	// phoneValueRe — значение «value» внутри блока phones.
	phoneValueRe = regexp.MustCompile(`"value"\s*:\s*"([^"]+)"`)
	// telHrefRe — телефон из ссылки tel:.
	telHrefRe = regexp.MustCompile(`href="tel:([^"]+)"`)
	// siteURLRe — первое совпадение поля "url" с http(s)-ссылкой.
	siteURLRe = regexp.MustCompile(`"url"\s*:\s*"(https?://[^"]+)"`)
)

// Detail — поля карточки организации Яндекс.Карт (RECON §4).
type Detail struct {
	Rating  float64 // блок ratingData: ratingValue (Ф7; был general_rating)
	Reviews int     // блок ratingData: ratingCount (Ф7; был general_review_count)
	Address string  // поле address, сырой захват (cardjson.Address)
	// Phones — сырые строки телефонов: «value» из phones-блока, затем
	// tel:-href; нормализация телефонов — конвейер (Ф6).
	Phones []string
	// URLs — массив urls карточки (cardjson.URLList).
	URLs []string
	// SiteURL — первое совпадение поля "url" с http(s)-ссылкой.
	SiteURL string
	// LastReviewAt — дата последнего отзыва: в Ф3 всегда nil (RECON §4
	// поле не документирует, бриф §Task 4).
	LastReviewAt *time.Time
	// BranchCount — число филиалов: в Ф3 всегда nil (из карточки Яндекса
	// не определяется, бриф §Task 4).
	BranchCount *int
}

// ParseDetail разбирает страницу карточки организации (RECON §4). Анти-бот
// страница → sources.ErrBlocked (проверка до разбора). JSON-блоков нет →
// нулевой Detail и nil error.
func ParseDetail(pageHTML string) (Detail, error) {
	if blocked(pageHTML) {
		return Detail{}, sources.ErrBlocked
	}
	var d Detail
	if rating, reviews, ok := cardjson.ReviewsBlock(pageHTML); ok {
		d.Rating, d.Reviews = rating, reviews
	}
	d.Address = cardjson.Address(pageHTML)
	d.Phones = phonesOf(pageHTML)
	d.URLs = cardjson.URLList(pageHTML)
	if m := siteURLRe.FindStringSubmatch(pageHTML); m != nil {
		d.SiteURL = m[1]
	}
	// LastReviewAt/BranchCount в Ф3 не заполняются — всегда nil
	// (см. doc-комментарий полей).
	return d, nil
}

// phonesOf собирает телефоны карточки: сначала значения «value» из
// phones-блока (cardjson.PhonesBlock), затем tel:-href со всей страницы,
// в порядке первого вхождения. Строки сырые, дубликаты по точному сравнению
// строк выбрасываются; телефонов нет → nil.
func phonesOf(pageHTML string) []string {
	var phones []string
	seen := make(map[string]struct{})
	add := func(raw string) {
		if _, dup := seen[raw]; dup {
			return
		}
		seen[raw] = struct{}{}
		phones = append(phones, raw)
	}
	if block, ok := cardjson.PhonesBlock(pageHTML); ok {
		for _, m := range phoneValueRe.FindAllStringSubmatch(block, -1) {
			add(m[1])
		}
	}
	for _, m := range telHrefRe.FindAllStringSubmatch(pageHTML, -1) {
		add(m[1])
	}
	return phones
}
