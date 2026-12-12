// HTML-карточка и дайджест (веха M4 плана «Доставка лидов в Telegram»):
// карточка по образцу TELEGRAM-DELIVERY-DESIGN §7.3, экранирование всех
// интерполированных строк (R10), строки «осталось N» и алерты §7.6.
package notify

import (
	"fmt"
	"strings"

	"evanora/parser/v2/internal/store"
)

// lowQueueThreshold — порог «очередь низкая» (§7.2): меньше 3 неотправленных
// после отправки — в дайджесте строка «осталось N».
const lowQueueThreshold = 3

// htmlEscaper — экранирование HTML для parse_mode=HTML (включая кавычки:
// значения href тоже проходят через EscapeHTML).
var htmlEscaper = strings.NewReplacer(
	"&", "&amp;",
	"<", "&lt;",
	">", "&gt;",
	`"`, "&quot;",
	"'", "&#39;",
)

// EscapeHTML экранирует &, <, > и кавычки: данные лидов могут содержать
// что угодно, а Telegram разбирает parse_mode=HTML.
func EscapeHTML(s string) string {
	return htmlEscaper.Replace(s)
}

// Card — HTML-карточка лида (образец §7.3): tier · score · имя, ниша и
// адрес, рейтинг/отзывы/филиалы, телефон, наличие сайта, «почему», имя
// файла leads/<slug>.json и ссылки на Яндекс/2ГИС при непустых URL.
func Card(l store.Lead, slug string) string {
	lines := make([]string, 0, 8)

	title := fmt.Sprintf("%.1f · %s", l.Score, EscapeHTML(l.Name))
	if l.Tier != "" {
		title = tierEmoji(l.Tier) + " " + EscapeHTML(l.Tier) + " · " + title
	}
	lines = append(lines, title)

	if second := joinNonEmpty(" · ", EscapeHTML(l.Niche), EscapeHTML(l.Address)); second != "" {
		lines = append(lines, second)
	}

	rating := fmt.Sprintf("⭐ %.1f · %d %s", l.Rating, l.Reviews, plural(l.Reviews, "отзыв", "отзыва", "отзывов"))
	if l.BranchCount != nil && *l.BranchCount > 0 {
		n := *l.BranchCount
		rating += fmt.Sprintf(" · %d %s", n, plural(n, "филиал", "филиала", "филиалов"))
	}
	lines = append(lines, rating)

	if l.Phone != "" {
		lines = append(lines, "📞 "+EscapeHTML(l.Phone))
	}
	if l.SiteYandex || l.Site2gis {
		lines = append(lines, "🌐 сайт есть")
	} else {
		lines = append(lines, "🌐 своего сайта нет")
	}
	if l.Why != "" {
		lines = append(lines, "Почему: "+EscapeHTML(l.Why))
	}
	lines = append(lines, "📄 leads/"+EscapeHTML(slug)+".json")

	links := make([]string, 0, 2)
	if l.YandexURL != "" {
		links = append(links, `<a href="`+EscapeHTML(l.YandexURL)+`">Яндекс</a>`)
	}
	if l.TwogisURL != "" {
		links = append(links, `<a href="`+EscapeHTML(l.TwogisURL)+`">2ГИС</a>`)
	}
	if len(links) > 0 {
		lines = append(lines, strings.Join(links, " · "))
	}

	return strings.Join(lines, "\n")
}

// Digest — текст сообщения: карточки выбранных лидов и служебные строки
// (упавший прогон, «осталось N»). Строки «прогон не дал новых лидов» и имя
// архива добавляет run (там известно число новых лидов и путь zip) через
// внутренний digest с extras.
func Digest(leads []store.Lead, slugs map[string]string, remaining int, run *store.Run) string {
	return digest(leads, slugs, remaining, run, digestExtras{})
}

// digestExtras — служебные строки, которые знает только запуск: ноль новых
// лидов после завершённого прогона и имя архива.
type digestExtras struct {
	noNew   bool
	archive string
}

// digest собирает карточки и служебные строки в порядке R10: прогон,
// новые лиды, очередь, архив.
func digest(leads []store.Lead, slugs map[string]string, remaining int, run *store.Run, extra digestExtras) string {
	lines := make([]string, 0, len(leads)+4)
	for _, l := range leads {
		slug, ok := slugs[l.Fingerprint]
		if !ok {
			slug = Slug(l) // страховка: карточка всегда с именем файла
		}
		lines = append(lines, Card(l, slug))
	}
	if runFailed(run) {
		lines = append(lines, "⚠️ последний прогон упал: "+EscapeHTML(run.Error))
	}
	if extra.noNew {
		lines = append(lines, "📉 прогон не дал новых лидов")
	}
	if remaining < lowQueueThreshold {
		lines = append(lines, fmt.Sprintf("В очереди осталось %d", remaining))
	}
	if extra.archive != "" {
		lines = append(lines, "📦 "+EscapeHTML(extra.archive))
	}
	return strings.Join(lines, "\n\n")
}

// Alert — сообщение-алерт: выделенный текст, экранированный HTML.
func Alert(text string) string {
	return "⚠️ <b>" + EscapeHTML(text) + "</b>"
}

// runFailed — последний прогон завершился ошибкой (§7.6): error непустой
// или статус failed.
func runFailed(run *store.Run) bool {
	return run != nil && (run.Error != "" || run.Status == "failed")
}

// tierEmoji — значок tier: A зелёный, B жёлтый, остальное белое.
func tierEmoji(tier string) string {
	switch tier {
	case "A":
		return "🟢"
	case "B":
		return "🟡"
	default:
		return "⚪"
	}
}

// plural — русская форма слова по числу (1 отзыв, 2 отзыва, 5 отзывов;
// 11–14 — всегда «много»).
func plural(n int, one, few, many string) string {
	if n%100 >= 11 && n%100 <= 14 {
		return many
	}
	switch n % 10 {
	case 1:
		return one
	case 2, 3, 4:
		return few
	default:
		return many
	}
}

// joinNonEmpty склеивает непустые части через sep.
func joinNonEmpty(sep string, parts ...string) string {
	nonEmpty := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}
	return strings.Join(nonEmpty, sep)
}
