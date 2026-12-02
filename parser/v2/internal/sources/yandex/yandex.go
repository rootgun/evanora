// Package yandex — источник Яндекс.Карты v2: URL-шаблоны, форматы джобов
// и разбор HTML-страниц (ParseList/ParseDetail, Ф3 — parse.go/detail.go).
// Пакет чистый: I/O нет, сеть (fetch) — Ф4.
//
// Шаблоны — ФАКТ v1 (V2-SPEC §2, RECON §4):
//
//	list   https://yandex.ru/maps/{region}/{city_slug}/search/{query}/?page={n}
//	detail https://yandex.ru/maps/org/{slug}/{id}/
//
// Кодирование query — url.QueryEscape (выбор v2; в эталоне v1 запросы уже
// приходят в URL-encoded виде, escape-набор совместим). Районные джобы (R6):
// район входит только в query, в orgs/leads не пишется (R10).
package yandex

import (
	"net/url"
	"strconv"
)

// ListURL собирает URL страницы списка по шаблону v1: query кодируется
// url.QueryEscape, параметр page присутствует всегда (включая 1).
func ListURL(region, citySlug, query string, page int) string {
	return "https://yandex.ru/maps/" + region + "/" + citySlug +
		"/search/" + url.QueryEscape(query) + "/?page=" + strconv.Itoa(page)
}

// ListJobRef возвращает reference джоба списка (R6: базовые и районные джобы):
// query пуст → "rubric#page", иначе "rubric@query#page". В ref query не
// кодируется — это внутренняя строка jobs.ref, а не URL.
func ListJobRef(rubric string, query string, page int) string {
	ref := rubric
	if query != "" {
		ref += "@" + query
	}
	return ref + "#" + strconv.Itoa(page)
}

// DetailURL собирает URL карточки организации (RECON §4: card_url
// начинается с /maps/org/ — шаблон вшит).
func DetailURL(slug, id string) string {
	return "https://yandex.ru/maps/org/" + slug + "/" + id + "/"
}
