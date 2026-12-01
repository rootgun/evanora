// Package threshold — единый порог допуска R5 (V2-SPEC §3): лид проходит в
// разбор, если отзывов не меньше minReviews И рейтинг не меньше minRating.
// Обе границы включительные: ровно minReviews отзывов и ровно minRating
// проходят. Пакет чистый, I/O не выполняет.
package threshold

import (
	"fmt"
	"math"
)

// Pass сообщает, проходит ли лид порог R5: обе границы включительные.
func Pass(reviews int, rating float64, minReviews int, minRating float64) bool {
	return reviews >= minReviews && rating >= minRating
}

// RejectReason возвращает "" для проходящего порог лида, иначе причину отсева
// по-русски (для why/логов). Причина строится от !Pass: рейтинг NaN порог не
// проходит, поэтому получает непустую причину. Если нарушены оба условия,
// перечисляются оба.
func RejectReason(reviews int, rating float64, minReviews int, minRating float64) string {
	if Pass(reviews, rating, minReviews, minRating) {
		return ""
	}
	reason := ""
	if reviews < minReviews {
		reason = fmt.Sprintf("отзывов %d < порога %d", reviews, minReviews)
	}
	// NaN не проходит ни одно сравнение >=, поэтому явный кейс: без него
	// причина для NaN-рейтинга осталась бы пустой при непустом !Pass.
	if math.IsNaN(rating) || rating < minRating {
		if reason != "" {
			reason += "; "
		}
		reason += fmt.Sprintf("рейтинг %.2f ниже порога %.2f", rating, minRating)
	}
	return reason
}
