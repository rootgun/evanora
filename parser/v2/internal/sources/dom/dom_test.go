package dom

import "testing"

// Тестовые значения - бриф Ф3 Tasks 1+2 (синтетический HTML, без сети и эталонной БД).

const pageHTML = `<ul><li class="a b">X</li></ul>`

// TestParseFindFirstText - Parse → FindFirst по WithTagClass("li","b") находит
// узел, Text()=="X" (бриф §Task 1, шаг 1).
func TestParseFindFirstText(t *testing.T) {
	root, err := Parse(pageHTML)
	if err != nil {
		t.Fatalf("Parse: неожиданная ошибка: %v", err)
	}
	n := FindFirst(root, WithTagClass("li", "b"))
	if n == nil {
		t.Fatal("FindFirst: узел li.b не найден")
	}
	if got := Text(n); got != "X" {
		t.Errorf("Text = %q, ожидается %q", got, "X")
	}
}

// TestHasClass - class-атрибут разбит по пробелам, точное слово:
// "search-snippet-view2" НЕ содержит слова "search-snippet-view" (бриф §Task 1).
func TestHasClass(t *testing.T) {
	root, err := Parse(pageHTML)
	if err != nil {
		t.Fatalf("Parse: неожиданная ошибка: %v", err)
	}
	li := FindFirst(root, WithTag("li"))
	if li == nil {
		t.Fatal("FindFirst: узел li не найден")
	}
	for _, c := range []string{"a", "b"} {
		if !HasClass(li, c) {
			t.Errorf("HasClass(li, %q) = false, ожидается true", c)
		}
	}
	if HasClass(li, "c") {
		t.Error(`HasClass(li, "c") = true, ожидается false`)
	}
	// Точное слово: префикс другого слова не считается совпадением.
	doc := `<div class="search-snippet-view2"></div>`
	root2, err := Parse(doc)
	if err != nil {
		t.Fatalf("Parse: неожиданная ошибка: %v", err)
	}
	div := FindFirst(root2, WithTag("div"))
	if div == nil {
		t.Fatal("FindFirst: узел div не найден")
	}
	if HasClass(div, "search-snippet-view") {
		t.Error(`HasClass: "search-snippet-view2" содержит "search-snippet-view" — должно быть точное слово`)
	}
	if !HasClass(div, "search-snippet-view2") {
		t.Error(`HasClass: "search-snippet-view2" не найдено как точное слово`)
	}
	// Без class-атрибута.
	doc3 := `<div></div>`
	root3, err := Parse(doc3)
	if err != nil {
		t.Fatalf("Parse: неожиданная ошибка: %v", err)
	}
	div3 := FindFirst(root3, WithTag("div"))
	if div3 != nil && HasClass(div3, "a") {
		t.Error(`HasClass: узел без class-атрибута не должен содержать классов`)
	}
}

// TestAttr - Attr nil-безопасен: узла нет или атрибута нет → "" (бриф §Task 1).
func TestAttr(t *testing.T) {
	root, err := Parse(pageHTML)
	if err != nil {
		t.Fatalf("Parse: неожиданная ошибка: %v", err)
	}
	li := FindFirst(root, WithTag("li"))
	if li == nil {
		t.Fatal("FindFirst: узел li не найден")
	}
	if got := Attr(li, "class"); got != "a b" {
		t.Errorf("Attr(li, class) = %q, ожидается %q", got, "a b")
	}
	if got := Attr(li, "id"); got != "" {
		t.Errorf("Attr(li, id) = %q, ожидается пустая строка (атрибута нет)", got)
	}
	if got := Attr(nil, "class"); got != "" {
		t.Errorf("Attr(nil, class) = %q, ожидается пустая строка (узла нет)", got)
	}
}

// TestParseGarbage - мусорный HTML не должен приводить к панике; мусор ошибкой
// не считается (бриф §Task 1: html.Parse всё чинит сам).
func TestParseGarbage(t *testing.T) {
	root, err := Parse("<<<")
	if err != nil {
		t.Fatalf("Parse(<<<): неожиданная ошибка: %v", err)
	}
	if root == nil {
		t.Fatal("Parse(<<<): корень nil")
	}
}

// TestFindAllEmptyTree - FindAll на пустом дереве даёт 0 узлов (бриф §Task 1).
func TestFindAllEmptyTree(t *testing.T) {
	if got := FindAll(nil, WithTag("li")); len(got) != 0 {
		t.Errorf("FindAll(nil, ...) = %d узлов, ожидается 0", len(got))
	}
}

// TestFindAllOrderAndRoot - FindAll обходит всех потомков в порядке документа,
// включая сам root.
func TestFindAllOrderAndRoot(t *testing.T) {
	root, err := Parse(`<div><p>a</p><p>b</p></div>`)
	if err != nil {
		t.Fatalf("Parse: неожиданная ошибка: %v", err)
	}
	all := FindAll(root, WithTag("p"))
	if len(all) != 2 {
		t.Fatalf("FindAll: %d узлов, ожидается 2", len(all))
	}
	if got := Text(all[0]); got != "a" {
		t.Errorf("FindAll[0].Text = %q, ожидается %q (порядок документа)", got, "a")
	}
	if got := Text(all[1]); got != "b" {
		t.Errorf("FindAll[1].Text = %q, ожидается %q (порядок документа)", got, "b")
	}
	// Root сам подходит под предикат.
	div := FindFirst(root, WithTag("div"))
	if len(FindAll(div, WithTag("div"))) != 1 {
		t.Error("FindAll: сам root, подходящий под предикат, не включён")
	}
}

// TestElements - Elements возвращает потомков с тегом tag в порядке документа.
func TestElements(t *testing.T) {
	root, err := Parse(`<ul><li>1</li><li>2</li></ul>`)
	if err != nil {
		t.Fatalf("Parse: неожиданная ошибка: %v", err)
	}
	lis := Elements(root, "li")
	if len(lis) != 2 {
		t.Fatalf("Elements(li) = %d узлов, ожидается 2", len(lis))
	}
	if got := Text(lis[0]); got != "1" {
		t.Errorf("Elements[0].Text = %q, ожидается %q", got, "1")
	}
	if got := Text(lis[1]); got != "2" {
		t.Errorf("Elements[1].Text = %q, ожидается %q", got, "2")
	}
	if got := Elements(root, "div"); len(got) != 0 {
		t.Errorf("Elements(div) = %d узлов, ожидается 0", len(got))
	}
	if got := Elements(nil, "li"); len(got) != 0 {
		t.Errorf("Elements(nil, ...) = %d узлов, ожидается 0", len(got))
	}
}

// TestFindFirstNoMatch - FindFirst без совпадения даёт nil (бриф §Task 1).
func TestFindFirstNoMatch(t *testing.T) {
	root, err := Parse(pageHTML)
	if err != nil {
		t.Fatalf("Parse: неожиданная ошибка: %v", err)
	}
	if n := FindFirst(root, WithTag("table")); n != nil {
		t.Error("FindFirst(table) вернул узел, ожидается nil")
	}
	if n := FindFirst(nil, WithTag("li")); n != nil {
		t.Error("FindFirst(nil, ...) вернул узел, ожидается nil")
	}
}

// TestWithTagClass - предикат требует и тег, и класс одновременно.
func TestWithTagClass(t *testing.T) {
	root, err := Parse(`<ul><li class="a">1</li><li class="b">2</li><p class="b">3</p></ul>`)
	if err != nil {
		t.Fatalf("Parse: неожиданная ошибка: %v", err)
	}
	n := FindFirst(root, WithTagClass("li", "b"))
	if n == nil {
		t.Fatal("FindFirst(li.b): узел не найден")
	}
	if got := Text(n); got != "2" {
		t.Errorf("WithTagClass нашёл %q, ожидается li с текстом %q (не p.b)", got, "2")
	}
	if n := FindFirst(root, WithTagClass("li", "c")); n != nil {
		t.Error("WithTagClass(li, c): лишний узел, ожидается nil")
	}
}

// TestText - конкатенация текстовых потомков без чистки (пробелы сохраняются).
func TestText(t *testing.T) {
	root, err := Parse(`<p>  a <b>b</b> c  </p>`)
	if err != nil {
		t.Fatalf("Parse: неожиданная ошибка: %v", err)
	}
	p := FindFirst(root, WithTag("p"))
	if p == nil {
		t.Fatal("FindFirst: узел p не найден")
	}
	if got := Text(p); got != "  a b c  " {
		t.Errorf("Text = %q, ожидается %q (без чистки)", got, "  a b c  ")
	}
}
