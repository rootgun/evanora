// Package dom — обход HTML-дерева для парсера v2 (Ф3): парсинг страницы и
// предикаты поиска узлов на golang.org/x/net/html.
//
// Решение §10: goquery/cascadia НЕ используются — голое дерево x/net/html с
// простыми предикатами-функциями. Пакет не выполняет I/O и не импортирует
// net/http: Parse принимает строку HTML, сеть — Ф4. Мусорный HTML ошибкой не
// считается — html.Parse чинит его сам.
package dom

import (
	"strings"

	"golang.org/x/net/html"
)

// Parse разбирает страницу в дерево x/net/html. Мусорный HTML ошибкой не
// считается: html.Parse восстанавливает документ сам (ошибка — только от
// ридера, у строки её не бывает).
func Parse(pageHTML string) (*html.Node, error) {
	return html.Parse(strings.NewReader(pageHTML))
}

// FindAll возвращает всех потомков (включая сам root), подходящих под pred,
// в порядке документа. Пустое дерево → nil.
func FindAll(root *html.Node, pred func(*html.Node) bool) []*html.Node {
	var out []*html.Node
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n == nil {
			return
		}
		if pred(n) {
			out = append(out, n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	if root != nil {
		walk(root)
	}
	return out
}

// FindFirst возвращает первый в порядке документа узел, подходящий под pred,
// или nil, если совпадений нет.
func FindFirst(root *html.Node, pred func(*html.Node) bool) *html.Node {
	for _, n := range FindAll(root, pred) {
		return n
	}
	return nil
}

// Elements возвращает потомков (включая root) с тегом tag, в порядке
// документа. tag сравнивается как есть (в дереве x/net/html имена тегов
// уже в нижнем регистре).
func Elements(root *html.Node, tag string) []*html.Node {
	return FindAll(root, WithTag(tag))
}

// HasClass проверяет наличие точного слова class в атрибуте class узла:
// значение разбивается по пробелам, префиксы и подстроки не считаются
// совпадением ("search-snippet-view2" не содержит "search-snippet-view").
func HasClass(n *html.Node, class string) bool {
	for _, a := range n.Attr {
		if a.Key == "class" {
			for _, w := range strings.Fields(a.Val) {
				if w == class {
					return true
				}
			}
		}
	}
	return false
}

// Attr возвращает значение атрибута key узла или пустую строку, если узла
// нет или атрибута нет.
func Attr(n *html.Node, key string) string {
	if n == nil {
		return ""
	}
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// Text конкатенирует данные всех текстовых потомков узла без чистки
// (пробелы, переводы строк сохраняются как есть).
func Text(n *html.Node) string {
	var b strings.Builder
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n == nil {
			return
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// WithTag — предикат: узел-элемент с тегом tag.
func WithTag(tag string) func(*html.Node) bool {
	return func(n *html.Node) bool {
		return n.Type == html.ElementNode && n.Data == tag
	}
}

// WithTagClass — предикат: узел-элемент с тегом tag, у которого в class есть
// точное слово class.
func WithTagClass(tag, class string) func(*html.Node) bool {
	return func(n *html.Node) bool {
		return n.Type == html.ElementNode && n.Data == tag && HasClass(n, class)
	}
}
