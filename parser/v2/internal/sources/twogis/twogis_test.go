package twogis

import "testing"

// Эталонные строки — ФАКТ v1 (V2-SPEC §2, RECON §4), вшиты в тест
// независимо от реализации; эталонные файлы v1 в тестах не читаются.
// %D0%B1%D0%B0... — «барбершоп» в url.QueryEscape (выбор v2 кодирования).

// TestListURL — шаблон списка `https://2gis.ru/{city}/search/{rubric}`,
// суффикс `/page/{n}` только при page > 1.
func TestListURL(t *testing.T) {
	cases := []struct {
		name             string
		citySlug, rubric string
		page             int
		want             string
	}{
		{"страница 1 — без суффикса /page", "kazan", "барбершоп", 1,
			"https://2gis.ru/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF"},
		{"страница 0 — как первая, без суффикса", "kazan", "барбершоп", 0,
			"https://2gis.ru/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF"},
		{"страница 2 — суффикс /page/2", "kazan", "барбершоп", 2,
			"https://2gis.ru/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF/page/2"},
		{"страница 80 — капа max_pages эталона", "kazan", "salon", 80,
			"https://2gis.ru/kazan/search/salon/page/80"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ListURL(c.citySlug, c.rubric, c.page); got != c.want {
				t.Errorf("ListURL(%q, %q, %d) =\n  %s\nожидалось:\n  %s",
					c.citySlug, c.rubric, c.page, got, c.want)
			}
		})
	}
}

// TestDetailURL — шаблон карточки `https://2gis.ru/{city}/firm/{id}` (RECON §4).
func TestDetailURL(t *testing.T) {
	const want = "https://2gis.ru/kazan/firm/1234567890"
	if got := DetailURL("kazan", "1234567890"); got != want {
		t.Errorf("DetailURL(%q, %q) = %s, ожидалось %s", "kazan", "1234567890", got, want)
	}
}
