// Package cardjson — общие регэкспы встроенного JSON карточек v2 (Ф3).
//
// Регэкспы — ФАКТ бинарника v1, RECON §4, взяты дословно. Захваты сырые:
// JSON-эскейпы (\", \uXXXX) не разворачиваются — выбор v2, регистрируется в
// PARITY на этапе Task 11, живая сверка Ф7. Пакет не выполняет I/O и не
// импортирует net/http: функции принимают строку HTML, сеть — Ф4.
package cardjson

import (
	"regexp"
	"strconv"
)

var (
	// reviewsRe — блок reviews: general_rating + general_review_count.
	// Третий захват (general_review_count_with_stars) есть в регэкспе v1
	// и игнорируется.
	reviewsRe = regexp.MustCompile(`"reviews"\s*:\s*\{\s*"general_rating"\s*:\s*([0-9.]+)\s*,\s*"general_review_count"\s*:\s*(\d+)(?:\s*,\s*"general_review_count_with_stars"\s*:\s*(\d+))?`)
	// addressRe — значение поля address.
	addressRe = regexp.MustCompile(`"address"\s*:\s*"([^"]+)"`)
	// phonesRe — внутренности массива phones (однострочный (?s)).
	phonesRe = regexp.MustCompile(`(?s)"phones"\s*:\s*\[(.*?)\]`)
	// urlsRe — содержимое массива urls: список строк-элементов через запятую.
	urlsRe = regexp.MustCompile(`(?s)"urls"\s*:\s*\[((?:\s*"[^"]*"\s*,?)*)\]`)
	// urlItemRe — элемент массива urls.
	urlItemRe = regexp.MustCompile(`"([^"]+)"`)
	// phoneObjectRe — объект внутри блока phones.
	phoneObjectRe = regexp.MustCompile(`\{[^{}]*\}`)
)

// ReviewsBlock извлекает рейтинг и число отзывов из блока reviews.
// Блока нет или число не парсится → (0, 0, false).
func ReviewsBlock(pageHTML string) (rating float64, reviews int, ok bool) {
	m := reviewsRe.FindStringSubmatch(pageHTML)
	if m == nil {
		return 0, 0, false
	}
	r, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, 0, false
	}
	c, err := strconv.Atoi(m[2])
	if err != nil {
		return 0, 0, false
	}
	return r, c, true
}

// Address извлекает значение поля address (сырой захват, без разворота
// JSON-эскейпов). Блока нет → пустая строка.
func Address(pageHTML string) string {
	m := addressRe.FindStringSubmatch(pageHTML)
	if m == nil {
		return ""
	}
	return m[1]
}

// PhonesBlock возвращает внутренности массива phones целиком (текст между
// [ и ]). Блока нет → ok=false.
func PhonesBlock(pageHTML string) (block string, ok bool) {
	m := phonesRe.FindStringSubmatch(pageHTML)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// URLList извлекает строки из массива urls в порядке документа. Блока нет →
// nil.
func URLList(pageHTML string) []string {
	m := urlsRe.FindStringSubmatch(pageHTML)
	if m == nil {
		return nil
	}
	items := urlItemRe.FindAllStringSubmatch(m[1], -1)
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it[1])
	}
	return out
}

// PhoneObjects выделяет объекты \{[^{}]*\} из блока phones. Объектов нет →
// nil.
func PhoneObjects(block string) []string {
	return phoneObjectRe.FindAllString(block, -1)
}
