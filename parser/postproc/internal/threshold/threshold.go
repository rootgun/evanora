// threshold — ЕДИНАЯ проверка порога платёжеспособных лидов.
//
// Задача 1: фильтр (min_reviews, min_rating) применяется в одной функции,
// которую используют все точки выхода лида: карантин/очистка БД, все экспорты
// (tier_a/b/c, all_leads, single_source, incomplete, leads.*, site_briefs)
// и гейт-проверка уведомлений в Telegram.
//
// Исторический контекст: в утерянной версии парсера фильтр не применялся
// при создании single-лидов (прогоны 1–4 оставили 1548 строк с reviews<50,
// из них 708 ушли в TG). Эта функция — защита в глубине: даже если лид
// уже есть в БД, в выгрузку и TG он не попадает.
package threshold

import "fmt"

// Limits — пороги из config.yaml (filters.min_reviews, filters.min_rating).
type Limits struct {
	MinReviews int
	MinRating  float64
}

// Pass — единственная точка проверки порога. Возвращает true, если лид
// допущен к экспорту/уведомлению. Границы включительные (>=).
func (l Limits) Pass(reviews int, rating float64) bool {
	return reviews >= l.MinReviews && rating >= l.MinRating
}

// RejectReason — человекочитаемая причина отказа (для отчётов и логов).
func (l Limits) RejectReason(reviews int, rating float64) string {
	switch {
	case reviews < l.MinReviews && rating < l.MinRating:
		return fmt.Sprintf("reviews %d < %d и rating %.1f < %.1f", reviews, l.MinReviews, rating, l.MinRating)
	case reviews < l.MinReviews:
		return fmt.Sprintf("reviews %d < %d", reviews, l.MinReviews)
	default:
		return fmt.Sprintf("rating %.2f < %.1f", rating, l.MinRating)
	}
}
