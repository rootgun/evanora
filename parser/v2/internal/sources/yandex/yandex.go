// Package yandex — источник Яндекс.Карты v2: URL-шаблоны, форматы джобов
// и разбор HTML-страниц (ParseList/ParseDetail, Ф3 — parse.go/detail.go).
// Пакет чистый: I/O нет, сеть (fetch) — Ф4.
//
// Хост — живой факт Ф7 (2026-12-04): шаблон v1 был yandex.ru (V2-SPEC §2,
// RECON §4), но с не-RU IP yandex.ru отдаёт 302 → yandex.com без SSR-списка;
// yandex.com/maps/... отдаёт SSR с любого IP (проверено RU-IP и VPS), robots
// yandex.com /maps/ разрешён. Используется финальный хост yandex.com
// (maps.yandex.com редиректит туда же), решение человека — Ф7, запись в
// docs/DECISIONS.md, реестр PARITY §6:
//
//	list   https://yandex.com/maps/{region}/{city_slug}/search/{query}/?page={n}
//	detail https://yandex.com/maps/org/{slug}/{id}/
//
// Кодирование query — url.QueryEscape (выбор v2; в эталоне v1 запросы уже
// приходят в URL-encoded виде, escape-набор совместим). Районные джобы (R6):
// район входит только в query, в orgs/leads не пишется (R10).
package yandex

import (
	"net/url"
	"strconv"
)

// ListURL собирает URL страницы списка по шаблону v1 (пути не менялись,
// хост — yandex.com, живой факт Ф7): query кодируется url.QueryEscape,
// параметр page присутствует всегда (включая 1).
func ListURL(region, citySlug, query string, page int) string {
	return "https://yandex.com/maps/" + region + "/" + citySlug +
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
// начинается с /maps/org/ — шаблон вшит; хост — yandex.com, живой факт Ф7).
func DetailURL(slug, id string) string {
	return "https://yandex.com/maps/org/" + slug + "/" + id + "/"
}
