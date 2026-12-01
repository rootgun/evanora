package threshold

import (
	"math"
	"testing"
)

// TestPass — табличный тест порога R5 на min_reviews=50, min_rating=4.0:
// обе границы включительные (ровно 50 отзывов и ровно 4.0 проходят).
func TestPass(t *testing.T) {
	const minReviews = 50
	const minRating = 4.0

	cases := []struct {
		name     string
		reviews  int
		rating   float64
		wantPass bool
	}{
		{"ровно на границе — проходит", 50, 4.0, true},
		{"на один отзыв меньше порога — отсев", 49, 4.0, false},
		{"рейтинг ниже порога — отсев", 50, 3.99, false},
		{"запас по обоим — проходит", 100, 5.0, true},
		{"нулевые значения — отсев", 0, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Pass(c.reviews, c.rating, minReviews, minRating); got != c.wantPass {
				t.Errorf("Pass(%d, %.2f) = %v, ожидалось %v",
					c.reviews, c.rating, got, c.wantPass)
			}
		})
	}
}

// TestRejectReason проверяет парность Pass/RejectReason: для проходящих —
// пустая строка, для отсева — непустая причина по-русски.
func TestRejectReason(t *testing.T) {
	const minReviews = 50
	const minRating = 4.0

	cases := []struct {
		name    string
		reviews int
		rating  float64
		want    string // "" — причина должна быть пустой
	}{
		{"проходит — без причины", 50, 4.0, ""},
		{"проходит с запасом — без причины", 100, 5.0, ""},
		{"мало отзывов — причина", 49, 4.0, "непусто"},
		{"низкий рейтинг — причина", 50, 3.99, "непусто"},
		{"оба условия нарушены — причина", 0, 0, "непусто"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := RejectReason(c.reviews, c.rating, minReviews, minRating)
			if c.want == "" && got != "" {
				t.Errorf("RejectReason(%d, %.2f) = %q, ожидалось пусто",
					c.reviews, c.rating, got)
			}
			if c.want != "" && got == "" {
				t.Errorf("RejectReason(%d, %.2f) пуст, ожидалась причина",
					c.reviews, c.rating)
			}
		})
	}
}

// TestRejectReasonNaN проверяет NaN-рейтинг: Pass=false (NaN не проходит ни
// одно сравнение >=), и причина НЕ пустая — она строится от !Pass, а не от
// сырых сравнений <.
func TestRejectReasonNaN(t *testing.T) {
	const minReviews = 50
	const minRating = 4.0
	if Pass(100, math.NaN(), minReviews, minRating) {
		t.Error("Pass(100, NaN) = true, ожидалось false")
	}
	got := RejectReason(100, math.NaN(), minReviews, minRating)
	if got == "" {
		t.Error("RejectReason(100, NaN) пуст, ожидалась причина")
	}
}
