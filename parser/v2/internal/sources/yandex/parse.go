// Файл parse.go — разбор страницы списка Яндекс.Карт (Ф3, Task 3).
// Базовые селекторы — ФАКТ бинарника v1 (RECON §4); селектор сниппета и
// порядок координат изменены живой сверкой Ф7 (2026-12-04, PARITY §6).
// Функции чистые: I/O нет, HTML приходит строкой, сеть (fetch) — Ф4.

package yandex

import (
	"regexp"
	"strconv"
	"strings"

	"evanora/parser/v2/internal/normalize"
	"evanora/parser/v2/internal/sources"
	"evanora/parser/v2/internal/sources/dom"
	"golang.org/x/net/html"
)

// Селекторы списка — ФАКТ v1 (RECON §4). Селектор .business-verified-badge
// тоже известен (бейдж верификации), но поле под него в ListItem НЕ заводится:
// бейдж не сохраняется (бриф §Task 3).
const (
	snippetClass   = "search-snippet-view"                     // класс li-обёртки сниппета (селектор — на __body, см. ниже)
	snippetObject  = "search-list-item"                        // значение data-object
	snippetObjAttr = "data-object"                             // атрибут-маркер сниппета
	snippetIDAttr  = "data-id"                                 // идентификатор сниппета
	coordsAttr     = "data-coordinates"                        // координаты "lon,lat"
	titleClass     = "search-business-snippet-view__title"     // имя
	addressClass   = "search-business-snippet-view__address"   // адрес
	ratingClass    = "business-rating-badge-view__rating-text" // рейтинг
	reviewsClass   = "business-rating-with-text-view__count"   // число отзывов
	categoryClass  = "search-business-snippet-view__category"  // рубрики
	overlayTag     = "a"                                       // ссылка на карточку
	overlayClass   = "link-overlay"
	overlayPrefix  = "/maps/org/" // карточный href начинается с него
	yandexBase     = "https://yandex.com"
	// snippetBodyClass — маркер сниппета на живой странице (Ф7, 2026-12-04):
	// data-object/data-id/data-coordinates и ВСЕ поля сниппета лежат внутри
	// div.search-snippet-view__body; реконструкция v1 «оба условия на одном
	// li» живой сверкой опровергнута (PARITY §6).
	snippetBodyClass = "search-snippet-view__body"
)

// blockedMarkers — маркеры анти-бот страницы Яндекса (RECON §4); проверяются
// строковым вхождением до любого разбора. Сравнение регистронезависимое
// (ruling R-ф1): регистр живой капчи неизвестен, контракт ErrBlocked — не
// дать Ф4 молча потерять прогон — приоритетнее точного совпадения.
var blockedMarkers = []string{
	"unusual traffic",
	"are you a robot",
	"подтвердите, что вы не робот",
}

// digitsRe — первая последовательность цифр (число отзывов, RECON §4).
var digitsRe = regexp.MustCompile(`\d+`)

// ListItem — строка списка организаций Яндекс.Карт (RECON §4).
type ListItem struct {
	SourceID string
	Name     string
	Address  string
	// Lat, Lon — attr data-coordinates "lon,lat" (Ф7: первый компонент —
	// долгота); нет → 0,0.
	Lat, Lon float64
	Rating   float64
	Reviews  int
	Rubrics  []string
	CardURL  string
}

// blocked проверяет наличие любого маркера анти-бота в HTML. Страница
// приводится к нижнему регистру один раз до цикла маркеров; сравнение
// регистронезависимое (ruling R-ф1, см. blockedMarkers).
func blocked(pageHTML string) bool {
	lower := strings.ToLower(pageHTML)
	for _, m := range blockedMarkers {
		if strings.Contains(lower, strings.ToLower(m)) {
			return true
		}
	}
	return false
}

// ParseList разбирает страницу списка Яндекс.Карт (RECON §4). Анти-бот
// страница → sources.ErrBlocked (проверка до разбора). Сниппетов нет или
// HTML мусорный → пустой список и nil error: мусорный HTML html.Parse чинит
// сам, ошибкой это не считается.
func ParseList(pageHTML string) ([]ListItem, error) {
	if blocked(pageHTML) {
		return nil, sources.ErrBlocked
	}
	root, err := dom.Parse(pageHTML)
	if err != nil {
		return nil, err
	}
	snippets := dom.FindAll(root, func(n *html.Node) bool {
		// Селектор изменён живой сверкой Ф7 (2026-12-04): на живой странице
		// сниппет — это div.search-snippet-view__body с
		// data-object="search-list-item" внутри li.search-snippet-view;
		// data-id/data-coordinates лежат на __body. Реконструкция v1 «оба
		// условия на одном li» опровергнута (PARITY §6). Предикат строгий:
		// класс __body встречается вне сниппетов.
		return n.Type == html.ElementNode &&
			dom.HasClass(n, snippetBodyClass) &&
			dom.Attr(n, snippetObjAttr) == snippetObject
	})
	items := make([]ListItem, 0, len(snippets))
	for _, sn := range snippets {
		id := dom.Attr(sn, snippetIDAttr)
		if id == "" {
			continue // сниппет без data-id пропускается
		}
		it := ListItem{SourceID: id}
		it.Name = firstClassText(sn, titleClass)
		it.Address = firstClassText(sn, addressClass)
		it.Rating = ratingOf(sn)
		it.Reviews = reviewsOf(sn)
		it.Rubrics = rubricsOf(sn)
		it.Lat, it.Lon = parseCoordinates(dom.Attr(sn, coordsAttr))
		it.CardURL = cardURLOf(sn)
		items = append(items, it)
	}
	return items, nil
}

// withClass — предикат: элемент, у которого в class есть точное слово class.
// Вызывается только на реальных узлах дерева (nil не проходит).
func withClass(class string) func(*html.Node) bool {
	return func(n *html.Node) bool {
		return n.Type == html.ElementNode && dom.HasClass(n, class)
	}
}

// firstClassText — текст первого потомка с классом class после
// normalize.Clean; потомка нет → пустая строка.
func firstClassText(root *html.Node, class string) string {
	n := dom.FindFirst(root, withClass(class))
	if n == nil {
		return ""
	}
	return normalize.Clean(dom.Text(n))
}

// ratingOf — рейтинг из текста элемента ratingClass: запятая → точка,
// ParseFloat; элемента нет или число не парсится → 0.
func ratingOf(snippet *html.Node) float64 {
	n := dom.FindFirst(snippet, withClass(ratingClass))
	if n == nil {
		return 0
	}
	raw := strings.ReplaceAll(normalize.Clean(dom.Text(n)), ",", ".")
	r, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0
	}
	return r
}

// reviewsOf — число отзывов: первая последовательность цифр в тексте
// элемента reviewsClass; элемента или цифр нет → 0.
func reviewsOf(snippet *html.Node) int {
	n := dom.FindFirst(snippet, withClass(reviewsClass))
	if n == nil {
		return 0
	}
	if m := digitsRe.FindString(normalize.Clean(dom.Text(n))); m != "" {
		if v, err := strconv.Atoi(m); err == nil {
			return v
		}
	}
	return 0
}

// rubricsOf — тексты (Clean) всех потомков categoryClass в порядке документа.
func rubricsOf(snippet *html.Node) []string {
	nodes := dom.FindAll(snippet, withClass(categoryClass))
	rubrics := make([]string, 0, len(nodes))
	for _, n := range nodes {
		rubrics = append(rubrics, normalize.Clean(dom.Text(n)))
	}
	return rubrics
}

// parseCoordinates разбирает значение атрибута data-coordinates "lon,lat"
// (живой факт Ф7: первый компонент — долгота, второй — широта; якорь:
// data-id 1184768154 → «49.113678,55.796130», эталонная БД orgs:
// lat=55.79613, lon=49.113678). Значения нет или части не парсятся → 0,0.
func parseCoordinates(s string) (lat, lon float64) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return 0, 0
	}
	var err error
	lon, err = strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return 0, 0
	}
	lat, err = strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return 0, 0
	}
	return lat, lon
}

// cardURLOf — href первой ссылки overlayClass: карточный href с префиксом
// overlayPrefix дополняется базой Яндекса, иначе берётся как есть; ссылки
// нет → пустая строка.
func cardURLOf(snippet *html.Node) string {
	a := dom.FindFirst(snippet, dom.WithTagClass(overlayTag, overlayClass))
	if a == nil {
		return ""
	}
	href := dom.Attr(a, "href")
	if strings.HasPrefix(href, overlayPrefix) {
		return yandexBase + href
	}
	return href
}
