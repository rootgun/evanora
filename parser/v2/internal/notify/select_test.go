// Тесты выборки и slug (веха M3 плана «Доставка лидов в Telegram»):
// Pick пропускает отправленных и даёт мягкое разнообразие ниш, Slug —
// транслит имени в [a-z0-9-] до 40 символов с суффиксом fingerprint.
package notify

import (
	"regexp"
	"strings"
	"testing"

	"evanora/parser/v2/internal/store"
)

// TestPickSkipsSentAndDiversifies — из шести кандидатов трёх ниш один уже
// отправлен: в выборку не попадает; сначала по одному из разных ниш, затем
// добор лучшими по score.
func TestPickSkipsSentAndDiversifies(t *testing.T) {
	sentFP := "aaaaaaaaaaaaaaa1"
	candidates := []store.Lead{
		{ID: 1, Name: "Отправленный", Niche: "Красота", Score: 95, Fingerprint: sentFP},
		{ID: 2, Name: "Медицина-1", Niche: "Медицина", Score: 90, Fingerprint: "bbbbbbbbbbbbbbb2"},
		{ID: 3, Name: "Медицина-2", Niche: "Медицина", Score: 89, Fingerprint: "ccccccccccccccc3"},
		{ID: 4, Name: "Красота-2", Niche: "Красота", Score: 88, Fingerprint: "ddddddddddddddd4"},
		{ID: 5, Name: "Ремонт-1", Niche: "Ремонт", Score: 87, Fingerprint: "eeeeeeeeeeeeeee5"},
		{ID: 6, Name: "Ремонт-2", Niche: "Ремонт", Score: 86, Fingerprint: "fffffffffffffff6"},
	}
	sent := map[string]struct{}{sentFP: {}}

	ids := func(leads []store.Lead) []int64 {
		out := make([]int64, 0, len(leads))
		for _, l := range leads {
			out = append(out, l.ID)
		}
		return out
	}

	got := Pick(candidates, sent, 3)
	want := []int64{2, 4, 5}
	if !equalIDs(ids(got), want) {
		t.Fatalf("Pick(limit=3) = %v, хочу %v (по одному из разных ниш, отправленный пропущен)", ids(got), want)
	}
	for _, l := range got {
		if l.Fingerprint == sentFP {
			t.Errorf("в выборке оказался отправленный лид %q", l.Name)
		}
	}

	// Лимит больше числа ниш: после первого прохода добор лучшим по score.
	got = Pick(candidates, sent, 4)
	want = []int64{2, 4, 5, 3}
	if !equalIDs(ids(got), want) {
		t.Errorf("Pick(limit=4) = %v, хочу %v (добор по score)", ids(got), want)
	}

	// Кандидатов меньше лимита — возвращаются все неотправленные.
	got = Pick(candidates, sent, 10)
	if len(got) != len(candidates)-1 {
		t.Errorf("Pick(limit=10) = %d лидов, хочу %d", len(got), len(candidates)-1)
	}
}

// equalIDs — сравнение последовательностей id.
func equalIDs(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestSlugPattern — шаблон ^[a-z0-9-]{3,40}$, транслит кириллицы и
// уникальный суффикс из первых 8 символов fingerprint.
func TestSlugPattern(t *testing.T) {
	re := regexp.MustCompile(`^[a-z0-9-]{3,40}$`)

	l := store.Lead{Name: "Барбершоп «Тип-Топ»", Fingerprint: "7f3a2b1c9d8e7f6a"}
	slug := Slug(l)
	if !re.MatchString(slug) {
		t.Errorf("Slug(%q) = %q, не соответствует ^[a-z0-9-]{3,40}$", l.Name, slug)
	}
	if want := "barbershop-tip-top-7f3a2b1c"; slug != want {
		t.Errorf("Slug(%q) = %q, хочу %q", l.Name, slug, want)
	}

	// Транслит кириллицы (не только имя бренда).
	if got := Slug(store.Lead{Name: "Кофейня", Fingerprint: "0011223344556677"}); !strings.HasPrefix(got, "kofeynya-") {
		t.Errorf("Slug(Кофейня) = %q, хочу префикс kofeynya-", got)
	}

	// Один и тот же fingerprint-суффикс не даёт коллизий у одинаковых имён.
	other := store.Lead{Name: l.Name, Fingerprint: "aaaaaaaa9d8e7f6a"}
	slugOther := Slug(other)
	if slug == slugOther {
		t.Errorf("Slug одинаковых имён с разными fingerprint совпал: %q", slug)
	}
	if !strings.HasSuffix(slugOther, "aaaaaaaa") {
		t.Errorf("Slug(%q) = %q, хочу суффикс aaaaaaaa", other.Fingerprint, slugOther)
	}

	// Длинное имя обрезается до 40 символов.
	long := store.Lead{Name: strings.Repeat("Очень длинное название ", 10), Fingerprint: "abcdef0123456789"}
	if got := Slug(long); len(got) > 40 {
		t.Errorf("Slug длинного имени = %q (%d символов), хочу не больше 40", got, len(got))
	}
}
