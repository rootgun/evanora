// Выборка партии и имена файлов (веха M3 плана «Доставка лидов в
// Telegram»): мягкое разнообразие ниш (TELEGRAM-DELIVERY-DESIGN §7.2) и
// slug из имени с суффиксом fingerprint (§7.3, R6).
package notify

import (
	"strings"

	"evanora/parser/v2/internal/store"
)

// Pick выбирает до limit неотправленных кандидатов: сначала по одному из
// разных ниш (в порядке кандидатов — score DESC), затем добирает лучшими по
// score из оставшихся. Отправленные (sent) пропускаются.
func Pick(candidates []store.Lead, sent map[string]struct{}, limit int) []store.Lead {
	if limit <= 0 {
		return nil
	}
	picked := make([]store.Lead, 0, limit)
	used := make(map[string]struct{}, limit)

	// Первый проход: по одному лиду из каждой ниши.
	niches := make(map[string]struct{}, limit)
	for _, l := range candidates {
		if len(picked) >= limit {
			return picked
		}
		if _, ok := sent[l.Fingerprint]; ok {
			continue
		}
		if _, ok := niches[l.Niche]; ok {
			continue
		}
		niches[l.Niche] = struct{}{}
		used[l.Fingerprint] = struct{}{}
		picked = append(picked, l)
	}

	// Добор: оставшиеся лучшие по score (кандидаты уже в порядке score DESC).
	for _, l := range candidates {
		if len(picked) >= limit {
			break
		}
		if _, ok := sent[l.Fingerprint]; ok {
			continue
		}
		if _, ok := used[l.Fingerprint]; ok {
			continue
		}
		used[l.Fingerprint] = struct{}{}
		picked = append(picked, l)
	}
	return picked
}

// slugMaxLen — предел длины slug целиком (шаблон ^[a-z0-9-]{3,40}$):
// суффикс fingerprint входит в 40 символов.
const slugMaxLen = 40

// slugSuffixLen — длина суффикса из fingerprint (R6: первые 8 hex-символов).
const slugSuffixLen = 8

// Slug — имя файла лида в zip: транслит имени в нижний регистр [a-z0-9-],
// плюс "-" и первые 8 символов fingerprint для уникальности. Незнакомые
// символы заменяются на "-", повторы сжимаются, длина — не больше 40.
func Slug(l store.Lead) string {
	base := slugBase(l.Name)
	suffix := slugChars(l.Fingerprint)
	if len(suffix) > slugSuffixLen {
		suffix = suffix[:slugSuffixLen]
	}

	maxBase := slugMaxLen
	if suffix != "" {
		maxBase -= len(suffix) + 1 // место под "-" и суффикс
	}
	if len(base) > maxBase {
		base = strings.Trim(base[:maxBase], "-")
	}
	if base == "" {
		base = "lead"
	}
	if suffix == "" {
		return base
	}
	return base + "-" + suffix
}

// slugBase — транслит имени: нижний регистр, [a-z0-9] и "-", без повторных
// и краевых дефисов.
func slugBase(name string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(name) {
		var s string
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			s = string(r)
		default:
			if tr, ok := cyrillicTranslit[r]; ok {
				s = tr
			} else {
				s = "-"
			}
		}
		if s == "" {
			continue // ъ/ь не дают символа
		}
		if s == "-" {
			if b.Len() == 0 || lastDash {
				continue
			}
			b.WriteByte('-')
			lastDash = true
			continue
		}
		b.WriteString(s)
		lastDash = false
	}
	return strings.Trim(b.String(), "-")
}

// slugChars — только допустимые для slug символы fingerprint (hex в
// нижнем регистре); страховка шаблона при неожиданном значении.
func slugChars(fp string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(fp) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// cyrillicTranslit — таблица транслита кириллицы (R6: своя маленькая
// таблица, без внешних зависимостей). ъ/ь опускаются.
var cyrillicTranslit = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "kh", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "shch",
	'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
	// украинские буквы — на случай данных с других площадок.
	'і': "i", 'ї': "i", 'є': "e", 'ґ': "g",
}
