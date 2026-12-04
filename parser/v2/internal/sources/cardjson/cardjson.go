// Package cardjson — общие регэкспы встроенного JSON карточек v2 (Ф3).
//
// Регэкспы — ФАКТ бинарника v1, RECON §4, взяты дословно; блок ratingData —
// живой формат Ф7 (2026-12-04). Живых формата ДВА, оба подтверждены живыми
// страницами 2026-12-04 (PARITY §6): Яндекс — ratingData (v1-формат reviews
// с general_rating/general_review_count у Яндекса сменился после эталона),
// 2ГИС — v1-формат general_rating (живая карточка 2ГИС всё ещё в нём),
// поэтому ReviewsBlock двойной. Захваты
// сырые: JSON-эскейпы (\", \uXXXX) не разворачиваются — выбор v2,
// регистрируется в PARITY на этапе Task 11, живая сверка Ф7. Пакет не
// выполняет I/O и не импортирует net/http: функции принимают строку HTML,
// сеть — Ф4.
package cardjson

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	// ratingBlockRe — блок ratingData карточки: живой формат Яндекса Ф7
	// (2026-12-04), например {"ratingCount":514,"ratingValue":5,
	// "reviewCount":341}. Формат v1 («reviews» с
	// general_rating/general_review_count) у Яндекса сменился после эталона
	// — на живых страницах Яндекса 0 вхождений; у 2ГИС он жив (см.
	// reviewsRe, PARITY §6). Берётся первое вхождение.
	ratingBlockRe = regexp.MustCompile(`"ratingData"\s*:\s*\{[^{}]*\}`)
	// ratingCountRe — число ОЦЕНОК внутри блока ratingData (семантика
	// reviews: v1 держал reviews≈ratingCount, не reviewCount — Ф7).
	ratingCountRe = regexp.MustCompile(`"ratingCount"\s*:\s*(\d+)`)
	// ratingValueRe — рейтинг внутри блока ratingData.
	ratingValueRe = regexp.MustCompile(`"ratingValue"\s*:\s*([0-9.]+)`)
	// reviewsRe — v1-регэксп «reviews» с general_rating/general_review_count:
	// ФАКТ бинарника v1 (RECON §4), дословно. Живой формат 2ГИС (Ф7,
	// 2026-12-04): живая карточка 2ГИС всё ещё отдаёт general_rating/
	// general_review_count (PARITY §6). Третий захват
	// (general_review_count_with_stars) игнорируется.
	reviewsRe = regexp.MustCompile(`"reviews"\s*:\s*\{\s*"general_rating"\s*:\s*([0-9.]+)\s*,\s*"general_review_count"\s*:\s*(\d+)(?:\s*,\s*"general_review_count_with_stars"\s*:\s*(\d+))?`)
	// addressRe — значение поля address (v1-формат: строка; в живом
	// формате 2026-12-04 address — ОБЪЕКТ, адрес берётся из address_name —
	// см. addressNameRe, PARITY §6).
	addressRe = regexp.MustCompile(`"address"\s*:\s*"([^"]+)"`)
	// addressNameRe — значение поля address_name: живой формат 2ГИС
	// (2026-12-04, PARITY §6), строка «улица Такая-то, 1». Берётся первое
	// вхождение. Захват сырой, без разворота JSON-эскейпов.
	addressNameRe = regexp.MustCompile(`"address_name"\s*:\s*"([^"]+)"`)
	// phonesRe — внутренности массива phones (однострочный (?s)).
	phonesRe = regexp.MustCompile(`(?s)"phones"\s*:\s*\[(.*?)\]`)
	// urlsRe — содержимое массива urls: список строк-элементов через запятую.
	urlsRe = regexp.MustCompile(`(?s)"urls"\s*:\s*\[((?:\s*"[^"]*"\s*,?)*)\]`)
	// urlItemRe — элемент массива urls.
	urlItemRe = regexp.MustCompile(`"([^"]+)"`)
	// phoneObjectRe — объект внутри блока phones.
	phoneObjectRe = regexp.MustCompile(`\{[^{}]*\}`)
)

// ReviewsBlock извлекает рейтинг и число отзывов карточки (сигнатура
// сохранена: раньше блок назывался reviews). Живых формата ДВА (Ф7,
// 2026-12-04, PARITY §6): сначала пробуется блок ratingData (живой формат
// Яндекса), при промахе — v1-регэксп «reviews» с general_rating/
// general_review_count (живой формат 2ГИС). Ни один формат не совпал →
// (0, 0, false).
func ReviewsBlock(pageHTML string) (rating float64, reviews int, ok bool) {
	// Формат 1: ratingData (Яндекс, Ф7).
	b := ratingBlockRe.FindString(pageHTML)
	if b != "" {
		mc := ratingCountRe.FindStringSubmatch(b)
		mv := ratingValueRe.FindStringSubmatch(b)
		if mc != nil && mv != nil {
			c, err1 := strconv.Atoi(mc[1])
			r, err2 := strconv.ParseFloat(mv[1], 64)
			if err1 == nil && err2 == nil {
				return r, c, true
			}
		}
	}
	// Формат 2: v1-регэксп «reviews» с general_rating (2ГИС, Ф7).
	if m := reviewsRe.FindStringSubmatch(pageHTML); m != nil {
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
	return 0, 0, false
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

// AddressName извлекает значение поля address_name — живой формат 2ГИС
// (2026-12-04, PARITY §6), аналог Address. В живом HTML ключ address —
// ОБЪЕКТ (building_id, components), поэтому v1-регэксп Address живьём
// не матчит; адрес живой карточки лежит в строке address_name. Первое
// вхождение, промах → "". Захват сырой.
func AddressName(pageHTML string) string {
	m := addressNameRe.FindStringSubmatch(pageHTML)
	if m == nil {
		return ""
	}
	return m[1]
}

// ContactGroupsBlock возвращает внутренности массива contact_groups —
// живой формат телефонов/контактов карточки 2ГИС (2026-12-04, PARITY §6).
// Реализация НЕ регэкспом: массив вложенный ([...] групп), поэтому — скан
// по ключу-якорю (якорь на ключ "contact_groups", не на CSS-классы): от
// первого вхождения маркера ищется открывающая [, затем — парная ] с
// учётом глубины [/{/]/} и строк JSON (внутри "..." структурные символы
// не считаются; эскейпы \" и \\ внутри строки обрабатываются флагом).
// Возврат — текст между [ и парной ] (не включительно). Маркера или
// парной ] не нашлось (текст кончился) → ("", false). Ключ "contact_groups"
// — строка-маркер v1 (detail.go), в живом JSON пишется дословно.
func ContactGroupsBlock(pageHTML string) (block string, ok bool) {
	const marker = `"contact_groups"`
	i := strings.Index(pageHTML, marker)
	if i < 0 {
		return "", false
	}
	// От маркера — первый символ '[' (открывающая скобка массива).
	j := strings.IndexByte(pageHTML[i+len(marker):], '[')
	if j < 0 {
		return "", false
	}
	start := i + len(marker) + j + 1 // позиция за '['
	depth := 1
	inStr := false
	esc := false
	for k := start; k < len(pageHTML); k++ {
		c := pageHTML[k]
		if inStr {
			if esc {
				esc = false
				continue
			}
			if c == '\\' {
				esc = true
				continue
			}
			if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '[', '{':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return pageHTML[start:k], true
			}
		case '}':
			depth--
		}
	}
	return "", false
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
