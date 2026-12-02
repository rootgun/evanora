package yandex

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"evanora/parser/v2/internal/sources"
)

// Тестовые значения — бриф Ф3 Tasks 3+4: фикстуры синтетические, в testdata,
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

// TestParseList — полный разбор списка (бриф §Task 3): два сниппета с
// data-id, сниппет без data-id пропускается; все поля items[0] и items[1]
// сверяются с ожиданиями брифа дословно.
func TestParseList(t *testing.T) {
	items, err := ParseList(readFixture(t, "list.html"))
	if err != nil {
		t.Fatalf("ParseList: неожиданная ошибка: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("ParseList: len(items) = %d, ожидается 2 (сниппет без data-id пропускается)", len(items))
	}

	it := items[0]
	if it.SourceID != "yndx-001" {
		t.Errorf("items[0].SourceID = %q, ожидается %q", it.SourceID, "yndx-001")
	}
	if it.Name != "Барбершоп Шоколад" {
		t.Errorf("items[0].Name = %q, ожидается %q", it.Name, "Барбершоп Шоколад")
	}
	if it.Address != "ул. Салиха Батыева, 17" {
		t.Errorf("items[0].Address = %q, ожидается %q", it.Address, "ул. Салиха Батыева, 17")
	}
	if it.Lat != 55.8721 || it.Lon != 49.1082 {
		t.Errorf("items[0].Lat/Lon = %v/%v, ожидается 55.8721/49.1082", it.Lat, it.Lon)
	}
	if it.Rating != 4.8 {
		t.Errorf("items[0].Rating = %v, ожидается 4.8", it.Rating)
	}
	if it.Reviews != 59 {
		t.Errorf("items[0].Reviews = %d, ожидается 59", it.Reviews)
	}
	if len(it.Rubrics) != 2 || it.Rubrics[0] != "Барбершоп" || it.Rubrics[1] != "Салон красоты" {
		t.Errorf("items[0].Rubrics = %q, ожидается [Барбершоп Салон красоты]", it.Rubrics)
	}
	if it.CardURL != "https://yandex.ru/maps/org/barbershop_shokolad/123/" {
		t.Errorf("items[0].CardURL = %q, ожидается %q",
			it.CardURL, "https://yandex.ru/maps/org/barbershop_shokolad/123/")
	}

	it = items[1]
	if it.SourceID != "yndx-002" {
		t.Errorf("items[1].SourceID = %q, ожидается %q", it.SourceID, "yndx-002")
	}
	if it.Name != "Маникюрная студия Аймеди" {
		t.Errorf("items[1].Name = %q, ожидается %q", it.Name, "Маникюрная студия Аймеди")
	}
	if it.Address != "" {
		t.Errorf("items[1].Address = %q, ожидается пустая строка", it.Address)
	}
	if it.Rating != 0 || it.Reviews != 0 {
		t.Errorf("items[1].Rating/Reviews = %v/%d, ожидается 0/0", it.Rating, it.Reviews)
	}
	if len(it.Rubrics) != 0 {
		t.Errorf("items[1].Rubrics = %q, ожидается пустой список", it.Rubrics)
	}
	if it.Lat != 0 || it.Lon != 0 {
		t.Errorf("items[1].Lat/Lon = %v/%v, ожидается 0/0", it.Lat, it.Lon)
	}
	if it.CardURL != "" {
		t.Errorf("items[1].CardURL = %q, ожидается пустая строка", it.CardURL)
	}
}

// TestParseListBlocked — анти-бот страница → sources.ErrBlocked до разбора
// (бриф §Task 3): сверка через errors.Is (контракт Ф4).
func TestParseListBlocked(t *testing.T) {
	items, err := ParseList(readFixture(t, "list_blocked.html"))
	if !errors.Is(err, sources.ErrBlocked) {
		t.Fatalf("ParseList(list_blocked): err = %v, ожидается sources.ErrBlocked", err)
	}
	if len(items) != 0 {
		t.Errorf("ParseList(list_blocked): len(items) = %d, ожидается 0", len(items))
	}
}

// TestParseListEmpty — пустая и мусорная страницы: 0 items, nil error
// (НЕ ErrBlocked) (бриф §Task 3).
func TestParseListEmpty(t *testing.T) {
	for _, page := range []string{"", "<div>нет сниппетов</div>"} {
		items, err := ParseList(page)
		if err != nil {
			t.Errorf("ParseList(%q): err = %v, ожидается nil", page, err)
		}
		if len(items) != 0 {
			t.Errorf("ParseList(%q): len(items) = %d, ожидается 0", page, len(items))
		}
	}
}

// TestParseListFormats — форматные варианты полей списка (бриф §Task 3):
// рейтинг с запятой → ParseFloat после замены на точку; число отзывов —
// первая последовательность цифр в тексте.
func TestParseListFormats(t *testing.T) {
	page := `<html><body><ul>
<li class="search-snippet-view" data-object="search-list-item" data-id="yndx-010" data-coordinates="55.1,49.2">
  <div class="search-business-snippet-view__title">Салон Пример</div>
  <div class="business-rating-badge-view__rating-text">4,7</div>
  <div class="business-rating-with-text-view__count">Отзывов: 132</div>
</li>
</ul></body></html>`
	items, err := ParseList(page)
	if err != nil {
		t.Fatalf("ParseList: неожиданная ошибка: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("ParseList: len(items) = %d, ожидается 1", len(items))
	}
	if items[0].Rating != 4.7 {
		t.Errorf("Rating = %v, ожидается 4.7 (запятая → точка)", items[0].Rating)
	}
	if items[0].Reviews != 132 {
		t.Errorf("Reviews = %d, ожидается 132 (первая последовательность цифр)", items[0].Reviews)
	}
}
