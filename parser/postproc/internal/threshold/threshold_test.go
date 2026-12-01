package threshold

import "testing"

// Регрессия задачи 1: лид с 1 отзывом не проходит порог (50 / 4.0).
// Старый код (утерянная версия парсера) создавал такие лиды и отправлял в TG.
func TestPassRejectsSingleReview(t *testing.T) {
	lims := Limits{MinReviews: 50, MinRating: 4.0}
	if lims.Pass(1, 5.0) {
		t.Fatal("лид с 1 отзывом не должен проходить порог (старое поведение, утерянная версия)")
	}
}

func TestPassBoundaries(t *testing.T) {
	lims := Limits{MinReviews: 50, MinRating: 4.0}
	cases := []struct {
		reviews int
		rating  float64
		want    bool
	}{
		{50, 4.0, true},   // граница включительно
		{49, 4.0, false},  // reviews ниже
		{50, 3.99, false}, // rating ниже
		{111, 4.3, true},
		{0, 0, false},
	}
	for _, c := range cases {
		if got := lims.Pass(c.reviews, c.rating); got != c.want {
			t.Errorf("Pass(%d, %.2f) = %v, хочу %v", c.reviews, c.rating, got, c.want)
		}
	}
}

func TestRejectReason(t *testing.T) {
	lims := Limits{MinReviews: 50, MinRating: 4.0}
	if s := lims.RejectReason(1, 5.0); s == "" {
		t.Fatal("причина отказа пустая")
	}
}
