package yandex

import "testing"

// Эталонные строки — ФАКТ v1 (V2-SPEC §2, RECON §4), вшиты в тест
// независимо от реализации; эталонные файлы v1 в тестах не читаются.
// %D0%B1%D0%B0... — «барбершоп» в url.QueryEscape (выбор v2 кодирования).
// Хост — yandex.com (живой факт Ф7 2026-12-04: был yandex.ru, RECON §4).

// TestListURL — шаблон списка `https://yandex.com/maps/{region}/{city}/
// search/{query}/?page={n}` (RECON §4, хост Ф7): query кодируется
// QueryEscape, page присутствует всегда.
func TestListURL(t *testing.T) {
	cases := []struct {
		name             string
		region, citySlug string
		query            string
		page             int
		want             string
	}{
		{"страница 2 — эталон брифа", "43", "kazan", "барбершоп", 2,
			"https://yandex.com/maps/43/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF/?page=2"},
		{"страница 1 — page присутствует всегда", "43", "kazan", "барбершоп", 1,
			"https://yandex.com/maps/43/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF/?page=1"},
		{"другой регион и город", "51", "makhachkala", "salon", 3,
			"https://yandex.com/maps/51/makhachkala/search/salon/?page=3"},
		{"пробел в запросе", "43", "kazan", "парикмахерские Вахитовский", 1,
			"https://yandex.com/maps/43/kazan/search/%D0%BF%D0%B0%D1%80%D0%B8%D0%BA%D0%BC%D0%B0%D1%85%D0%B5%D1%80%D1%81%D0%BA%D0%B8%D0%B5+%D0%92%D0%B0%D1%85%D0%B8%D1%82%D0%BE%D0%B2%D1%81%D0%BA%D0%B8%D0%B9/?page=1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ListURL(c.region, c.citySlug, c.query, c.page); got != c.want {
				t.Errorf("ListURL(%q, %q, %q, %d) =\n  %s\nожидалось:\n  %s",
					c.region, c.citySlug, c.query, c.page, got, c.want)
			}
		})
	}
}

// TestDetailURL — шаблон карточки `https://yandex.com/maps/org/{slug}/{id}/`
// (RECON §4, card_url; хост Ф7): ведущий слэш в конце — часть шаблона.
func TestDetailURL(t *testing.T) {
	const want = "https://yandex.com/maps/org/izumrud/941756377/"
	if got := DetailURL("izumrud", "941756377"); got != want {
		t.Errorf("DetailURL(%q, %q) = %s, ожидалось %s", "izumrud", "941756377", got, want)
	}
}

// TestListJobRef — форматы джобов R6: базовые и районные джобы.
// query пуст → `rubric#page`, иначе `rubric@query#page` (R6).
func TestListJobRef(t *testing.T) {
	cases := []struct {
		name   string
		rubric string
		query  string
		page   int
		want   string
	}{
		{"базовый джоб — без query", "парикмахерские", "", 3, "парикмахерские#3"},
		{"районный джоб — query через @", "парикмахерские", "парикмахерские Вахитовский", 3,
			"парикмахерские@парикмахерские Вахитовский#3"},
		{"страница 1", "барбершоп", "", 1, "барбершоп#1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ListJobRef(c.rubric, c.query, c.page); got != c.want {
				t.Errorf("ListJobRef(%q, %q, %d) = %q, ожидалось %q",
					c.rubric, c.query, c.page, got, c.want)
			}
		})
	}
}
