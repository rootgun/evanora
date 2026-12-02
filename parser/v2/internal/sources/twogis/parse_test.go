package twogis

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Тестовые значения — бриф Ф3 Tasks 5+6: фикстуры синтетические, в testdata,
// без сети и эталонных файлов v1.

// readFixture читает HTML-фикстуру из testdata.
func readFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("фикстура %s не читается: %v", name, err)
	}
	return string(b)
}

// TestParseList — полный разбор списка (бриф §Task 5): две firm-ссылки,
// пагинационная ссылка /search/.../page/2 пропускается (firm-id нет); все
// поля items[0] и items[1] сверяются с ожиданиями брифа дословно.
func TestParseList(t *testing.T) {
	items, err := ParseList(readFixture(t, "list.html"), "kazan")
	if err != nil {
		t.Fatalf("ParseList: неожиданная ошибка: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("ParseList: len(items) = %d, ожидается 2 (пагинация отфильтровывается)", len(items))
	}

	it := items[0]
	if it.SourceID != "70000001012345678" {
		t.Errorf("items[0].SourceID = %q, ожидается %q", it.SourceID, "70000001012345678")
	}
	if it.Name != "Шоколад" {
		t.Errorf("items[0].Name = %q, ожидается %q", it.Name, "Шоколад")
	}
	if it.Rating != 4.8 {
		t.Errorf("items[0].Rating = %v, ожидается 4.8 (запятая → точка)", it.Rating)
	}
	if it.Reviews != 59 {
		t.Errorf("items[0].Reviews = %d, ожидается 59", it.Reviews)
	}
	if it.BranchCount != nil {
		t.Errorf("items[0].BranchCount = %d, ожидается nil (текста «филиал» нет)", *it.BranchCount)
	}

	it = items[1]
	if it.SourceID != "70000001012345679" {
		t.Errorf("items[1].SourceID = %q, ожидается %q", it.SourceID, "70000001012345679")
	}
	if it.Name != "Аймеди" {
		t.Errorf("items[1].Name = %q, ожидается %q", it.Name, "Аймеди")
	}
	if it.Rating != 0 || it.Reviews != 0 {
		t.Errorf("items[1].Rating/Reviews = %v/%d, ожидается 0/0", it.Rating, it.Reviews)
	}
	if it.BranchCount == nil || *it.BranchCount != 2 {
		t.Errorf("items[1].BranchCount = %v, ожидается 2 («2 филиала»)", it.BranchCount)
	}
}

// TestParseListEmpty — пустая страница: 0 items, nil error (ErrBlocked
// twogis не возвращает никогда — капча-строк у 2ГИС нет, бриф §Task 5).
func TestParseListEmpty(t *testing.T) {
	items, err := ParseList("", "kazan")
	if err != nil {
		t.Errorf("ParseList(\"\"): err = %v, ожидается nil", err)
	}
	if len(items) != 0 {
		t.Errorf("ParseList(\"\"): len(items) = %d, ожидается 0", len(items))
	}
}

// TestParseListSkips — ссылки с пустым текстом и именем >160 рун пропускаются
// (правило v1: скип пустых и >160; кейсы 4–5 брифа, инлайн-строки).
func TestParseListSkips(t *testing.T) {
	page := `<html><body>
<a href="/kazan/firm/70000001012345680"><span></span></a>
<a href="/kazan/firm/70000001012345681"><span>` + strings.Repeat("Ж", 161) + `</span></a>
</body></html>`
	items, err := ParseList(page, "kazan")
	if err != nil {
		t.Fatalf("ParseList: неожиданная ошибка: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("ParseList: len(items) = %d, ожидается 0 (пустой текст и имя >160 рун)", len(items))
	}
}

// TestParseListFormats — форматные варианты текста ссылки (регэкспы v1
// дословно, RECON §4): число отзывов с NBSP внутри цифр; рейтинг без дробной
// части; имя из остатка текстовых узлов.
func TestParseListFormats(t *testing.T) {
	page := `<html><body>
<a href="/kazan/firm/70000001012345682"><span>Ателье</span><span>5</span><span>1` + "\u00a0" + `592 отзыва</span></a>
</body></html>`
	items, err := ParseList(page, "kazan")
	if err != nil {
		t.Fatalf("ParseList: неожиданная ошибка: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("ParseList: len(items) = %d, ожидается 1", len(items))
	}
	if items[0].Rating != 5 {
		t.Errorf("Rating = %v, ожидается 5", items[0].Rating)
	}
	if items[0].Reviews != 1592 {
		t.Errorf("Reviews = %d, ожидается 1592 (NBSP внутри цифр убирается)", items[0].Reviews)
	}
	if items[0].Name != "Ателье" {
		t.Errorf("Name = %q, ожидается %q", items[0].Name, "Ателье")
	}
}
