// Package threshold — единый порог допуска R5 (V2-SPEC §3): лид проходит в
// разбор, если отзывов не меньше minReviews И рейтинг не меньше minRating.
// Обе границы включительные: ровно minReviews отзывов и ровно minRating
// проходят. Пакет чистый, I/O не выполняет.
package threshold

import "fmt"

// Pass сообщает, проходит ли лид порог R5: обе границы включительные.
func Pass(reviews int, rating float64, minReviews int, minRating float64) bool {
	return reviews >= minReviews && rating >= minRating
}

// RejectReason возвращает "" для проходящего порог лида, иначе причину отсева
// по-русски (для why/логов). Если нарушены оба условия, перечисляются оба.
func RejectReason(reviews int, rating float64, minReviews int, minRating float64) string {
	reason := ""
	if reviews < minReviews {
		reason = fmt.Sprintf("отзывов %d < порога %d", reviews, minReviews)
	}
	if rating < minRating {
		if reason != "" {
			reason += "; "
		}
		reason += fmt.Sprintf("рейтинг %.2f ниже порога %.2f", rating, minRating)
	}
	return reason
}
