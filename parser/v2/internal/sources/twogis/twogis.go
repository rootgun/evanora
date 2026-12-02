// Package twogis — источник 2ГИС v2: URL-шаблоны списка и карточки, разбор
// HTML (ParseList/ParseDetail — parse.go/detail.go, Ф3). Пакет чистый:
// I/O нет, сети (fetch, Ф4) здесь нет.
//
// Шаблоны — ФАКТ v1 (V2-SPEC §2, RECON §4):
//
//	list   https://2gis.ru/{city_slug}/search/{rubric} (+/page/{n} при n>1)
//	detail https://2gis.ru/{city_slug}/firm/{source_id}
//
// Кодирование rubric — url.QueryEscape (выбор v2; в эталоне v1 запросы уже
// приходят в URL-encoded виде, escape-набор совместим). Районов у 2ГИС нет —
// только базовые рубрики (R6).
package twogis

import (
	"net/url"
	"strconv"
)

// ListURL собирает URL страницы списка: суффикс `/page/{n}` добавляется
// только при page > 1 (RECON §4).
func ListURL(citySlug, rubric string, page int) string {
	u := "https://2gis.ru/" + citySlug + "/search/" + url.QueryEscape(rubric)
	if page > 1 {
		u += "/page/" + strconv.Itoa(page)
	}
	return u
}

// DetailURL собирает URL карточки организации по source_id (RECON §4).
func DetailURL(citySlug, sourceID string) string {
	return "https://2gis.ru/" + citySlug + "/firm/" + sourceID
}
