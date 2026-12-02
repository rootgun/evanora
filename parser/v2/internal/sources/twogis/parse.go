// Файл parse.go — разбор страницы списка 2ГИС (Ф3, Task 5).
// Регэкспы — ФАКТ бинарника v1 (RECON §4), взяты дословно; список v1
// реконструирован частично — алгоритм ниже есть зафиксированный выбор v2.
// Функции чистые: I/O нет, HTML приходит строкой, сеть (fetch) — Ф4.
//
// У 2ГИС капча-строк нет (RECON §4): ErrBlocked здесь НЕ возвращается
// никогда (502 — уровень fetch, Ф4). Rubrics 2ГИС НЕ извлекаются:
// parseRubrics v1 не реконструирован (RECON §14), поле не заводится —
// фиксация в PARITY на этапе Task 11.

package twogis

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"evanora/parser/v2/internal/normalize"
	"evanora/parser/v2/internal/sources/dom"
	"golang.org/x/net/html"
)

// nameMaxRunes — лимит длины имени ссылки: правило v1 — скип пустых
// и >160 символов (RECON §4).
const nameMaxRunes = 160

// Регэкспы списка — ФАКТ v1 (RECON §4), дословно.
var (
	// firmIDRe — захват source_id из href; нет захвата → ссылка
	// пропускается (пагинация и навигация отфильтровываются здесь).
	firmIDRe = regexp.MustCompile(`/firm/(\d+)`)
	// ratingRe — текст рейтинга: цифра 0–5, опционально [.,]цифра.
	ratingRe = regexp.MustCompile(`^[0-5](?:[.,]\d)?$`)
	// reviewsRe — число отзывов/оценок: цифры (допускаются пробелы
	// и NBSP внутри) перед «оценк…/отзыв…».
	reviewsRe = regexp.MustCompile(`^(\d[\d\s\x{00a0}]*)\s*(?:оценк|отзыв)`)
	// branchRe — «N филиал…»: узловая форма v2 (якорь на начало
	// текстового узла); исходная форма v1 `\s+\d+\s+филиал.*$` была
	// для вырезания из середины полной строки — ПРЕДПОЛОЖЕНИЕ RECON §4.
	branchRe = regexp.MustCompile(`^\d+\s+филиал.*$`)
	// branchNumRe — ведущие цифры совпадения branchRe → число филиалов.
	branchNumRe = regexp.MustCompile(`^\d+`)
)

// ListItem — строка списка организаций 2ГИС (RECON §4).
type ListItem struct {
	SourceID string // захват /firm/(\d+) из href
	Name     string // чистка normalize.Clean
	Rating   float64
	Reviews  int
	// BranchCount — число филиалов из текста ссылки «N филиал…»;
	// текста нет → nil. В карточке (ParseDetail) поле не определяется.
	BranchCount *int
}

// ParseList разбирает страницу списка 2ГИС (RECON §4). Кандидаты — ссылки
// a с непустым href, содержащим /search/ или начинающимся с
// /{citySlug}/firm/; без захвата firm-id ссылка пропускается (пагинация и
// навигация). Мусорный HTML html.Parse чинит сам — ошибкой не считается:
// ссылок нет → пустой список и nil error.
func ParseList(pageHTML, citySlug string) ([]ListItem, error) {
	root, err := dom.Parse(pageHTML)
	if err != nil {
		return nil, err
	}
	links := dom.Elements(root, "a")
	items := make([]ListItem, 0, len(links))
	for _, a := range links {
		href := dom.Attr(a, "href")
		if href == "" {
			continue
		}
		// Кандидаты v1: href содержит /search/ ИЛИ начинается с
		// /{citySlug}/firm/ (обе строки — ФАКТ v1, RECON §4).
		if !strings.Contains(href, "/search/") &&
			!strings.HasPrefix(href, "/"+citySlug+"/firm/") {
			continue
		}
		m := firmIDRe.FindStringSubmatch(href)
		if m == nil {
			continue // firm-id нет: пагинация и навигация
		}
		it, ok := linkItem(a, m[1])
		if !ok {
			continue // имя пустое или >160 рун (правило v1)
		}
		items = append(items, it)
	}
	return items, nil
}

// linkItem собирает ListItem из текстовых потомков ссылки (каждый
// TrimSpace): первый, матчащий ratingRe → Rating (запятая → точка);
// первый, матчащий reviewsRe → Reviews (пробелы/NBSP из цифр убираются);
// первый, матчащий branchRe → BranchCount. Любой узел, матчащий
// rating-/reviews-/branch-регэксп, исключается из имени независимо от
// того, первый он или повторный: повторный узел отбрасывается, а не
// попадает в nameParts (ruling R-ф2, иначе Name = «Шоколад 4,8»).
// Имя пустое или >160 рун → ok=false (правило v1).
func linkItem(a *html.Node, sourceID string) (it ListItem, ok bool) {
	var (
		nameParts                        []string
		ratingSet, reviewsSet, branchSet bool
	)
	for _, tn := range dom.FindAll(a, isTextNode) {
		t := strings.TrimSpace(tn.Data)
		if t == "" {
			continue
		}
		switch {
		case ratingRe.MatchString(t):
			// Совпадение с ratingRe гарантирует ParseFloat.
			if !ratingSet {
				if r, err := strconv.ParseFloat(strings.ReplaceAll(t, ",", "."), 64); err == nil {
					it.Rating, ratingSet = r, true
				}
			}
			continue
		case reviewsRe.MatchString(t):
			if !reviewsSet {
				if v, err := strconv.Atoi(stripSpaceDigits(reviewsRe.FindStringSubmatch(t)[1])); err == nil {
					it.Reviews, reviewsSet = v, true
				}
			}
			continue
		case branchRe.MatchString(t):
			if !branchSet {
				if n, err := strconv.Atoi(branchNumRe.FindString(t)); err == nil {
					it.BranchCount, branchSet = &n, true
				}
			}
			continue
		}
		nameParts = append(nameParts, t)
	}
	it.SourceID = sourceID
	it.Name = normalize.Clean(strings.Join(nameParts, " "))
	if it.Name == "" || utf8.RuneCountInString(it.Name) > nameMaxRunes {
		return ListItem{}, false
	}
	return it, true
}

// isTextNode — предикат: текстовый узел (потомки ссылки).
func isTextNode(n *html.Node) bool {
	return n.Type == html.TextNode
}

// stripSpaceDigits убирает пробельные символы (включая NBSP) из захвата
// числа отзывов: регэксп v1 допускает \d, \s и \u00a0 внутри цифр
// (RECON §4).
func stripSpaceDigits(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}
