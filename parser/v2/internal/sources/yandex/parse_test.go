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

// TestParseList — полный разбор списка (бриф §Task 3, разметка обновлена
// живой сверкой Ф7 2026-12-04): сниппет — li.search-snippet-view >
// div.search-snippet-view__body(data-object, data-id, data-coordinates) >
// поля; data-coordinates — «lon,lat». Два сниппета с data-id, div.__body без
// data-object пропускается, сниппет без data-id пропускается; все поля
// items[0] и items[1] сверяются дословно.
func TestParseList(t *testing.T) {
	// Структура скопирована с живого фрагмента yandex.com (Ф7); decoy —
	// div.__body вне сниппета (такая разметка встречается на странице).
	page := `<!DOCTYPE html><html><body><ul>
<li aria-current="false" class="search-snippet-view"><div role="presentation" class="search-snippet-view__body _type_business" data-object="search-list-item" data-id="yndx-001" data-log-id="log-1" data-coordinates="49.1082,55.8721">
  <div class="search-business-snippet-view__title">Барбершоп Шоколад</div>
  <div class="search-business-snippet-view__address">ул. Салиха Батыева, 17</div>
  <div class="business-rating-badge-view__rating-text">4.8</div>
  <div class="business-rating-with-text-view__count">59 оценок</div>
  <div class="search-business-snippet-view__category">Барбершоп</div>
  <div class="search-business-snippet-view__category">Салон красоты</div>
  <a class="link-overlay" href="/maps/org/barbershop_shokolad/123/"></a>
</div></li>
<div class="search-snippet-view__body" data-id="yndx-decoy" data-coordinates="1,2">
  <div class="search-business-snippet-view__title">Кусок разметки вне списка</div>
</div>
<li aria-current="false" class="search-snippet-view"><div role="presentation" class="search-snippet-view__body _type_business" data-object="search-list-item" data-id="yndx-002" data-log-id="log-2">
  <div class="search-business-snippet-view__title">Маникюрная студия Аймеди</div>
</div></li>
<li aria-current="false" class="search-snippet-view"><div role="presentation" class="search-snippet-view__body _type_business" data-object="search-list-item">
  <div class="search-business-snippet-view__title">Сниппет без идентификатора</div>
</div></li>
</ul></body></html>`
	items, err := ParseList(page)
	if err != nil {
		t.Fatalf("ParseList: неожиданная ошибка: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("ParseList: len(items) = %d, ожидается 2 (div без data-object и сниппет без data-id пропускаются)", len(items))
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
	if it.CardURL != "https://yandex.com/maps/org/barbershop_shokolad/123/" {
		t.Errorf("items[0].CardURL = %q, ожидается %q",
			it.CardURL, "https://yandex.com/maps/org/barbershop_shokolad/123/")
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

// TestParseBlockedMarkers — табличный тест: каждый анти-бот маркер даёт
// sources.ErrBlocked до разбора, и в list, и в detail; ЗАГЛАВНАЯ форма тоже
// («Are you a robot?») — регистр маркера не влияет (ruling R-ф1).
func TestParseBlockedMarkers(t *testing.T) {
	markers := []string{
		"unusual traffic",
		"are you a robot",
		"подтвердите, что вы не робот",
		"Are you a robot?",
	}
	for _, m := range markers {
		page := `<html><body><h1>` + m + `</h1></body></html>`
		t.Run(m, func(t *testing.T) {
			items, err := ParseList(page)
			if !errors.Is(err, sources.ErrBlocked) {
				t.Errorf("ParseList(%q): err = %v, ожидается sources.ErrBlocked", m, err)
			}
			if len(items) != 0 {
				t.Errorf("ParseList(%q): len(items) = %d, ожидается 0", m, len(items))
			}
			d, err := ParseDetail(page)
			if !errors.Is(err, sources.ErrBlocked) {
				t.Errorf("ParseDetail(%q): err = %v, ожидается sources.ErrBlocked", m, err)
			}
			if d.Rating != 0 || d.Reviews != 0 || d.Address != "" || d.SiteURL != "" ||
				len(d.Phones) != 0 || len(d.URLs) != 0 {
				t.Errorf("ParseDetail(%q): Detail = %+v, ожидается нулевой", m, d)
			}
		})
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
// первая последовательность цифр в тексте; data-coordinates — «lon,lat»
// (Ф7). Разметка — живая структура (Ф7, 2026-12-04): сниппет —
// div.search-snippet-view__body(data-object, data-id, data-coordinates)
// внутри li.search-snippet-view, как в TestParseList.
func TestParseListFormats(t *testing.T) {
	page := `<html><body><ul>
<li class="search-snippet-view"><div role="presentation" class="search-snippet-view__body _type_business" data-object="search-list-item" data-id="yndx-010" data-coordinates="49.2,55.1">
  <div class="search-business-snippet-view__title">Салон Пример</div>
  <div class="business-rating-badge-view__rating-text">4,7</div>
  <div class="business-rating-with-text-view__count">Отзывов: 132</div>
</div></li>
</ul></body></html>`
	items, err := ParseList(page)
	if err != nil {
		t.Fatalf("ParseList: неожиданная ошибка: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("ParseList: len(items) = %d, ожидается 1", len(items))
	}
	if items[0].SourceID != "yndx-010" {
		t.Errorf("SourceID = %q, ожидается %q", items[0].SourceID, "yndx-010")
	}
	if items[0].Rating != 4.7 {
		t.Errorf("Rating = %v, ожидается 4.7 (запятая → точка)", items[0].Rating)
	}
	if items[0].Reviews != 132 {
		t.Errorf("Reviews = %d, ожидается 132 (первая последовательность цифр)", items[0].Reviews)
	}
	if items[0].Lat != 55.1 || items[0].Lon != 49.2 {
		t.Errorf("Lat/Lon = %v/%v, ожидается 55.1/49.2 (data-coordinates «lon,lat»)",
			items[0].Lat, items[0].Lon)
	}
}

// TestParseDetail — полный разбор карточки (бриф §Task 4): все поля сверяются
// с ожиданиями брифа дословно; LastReviewAt/BranchCount в Ф3 всегда nil.
func TestParseDetail(t *testing.T) {
	d, err := ParseDetail(readFixture(t, "detail.html"))
	if err != nil {
		t.Fatalf("ParseDetail: неожиданная ошибка: %v", err)
	}
	if d.Rating != 4.8 {
		t.Errorf("Rating = %v, ожидается 4.8", d.Rating)
	}
	if d.Reviews != 59 {
		t.Errorf("Reviews = %d, ожидается 59", d.Reviews)
	}
	if d.Address != "ул. Салиха Батыева, 17" {
		t.Errorf("Address = %q, ожидается %q", d.Address, "ул. Салиха Батыева, 17")
	}
	wantPhones := []string{"+7 (917) 234-93-13", "+78432911016"}
	if len(d.Phones) != len(wantPhones) {
		t.Fatalf("Phones = %q, ожидается %q (JSON-значения, затем tel:-href)", d.Phones, wantPhones)
	}
	for i, p := range wantPhones {
		if d.Phones[i] != p {
			t.Errorf("Phones[%d] = %q, ожидается %q", i, d.Phones[i], p)
		}
	}
	wantURLs := []string{"https://vk.com/shokolad", "https://shokolad-kzn.ru", "https://2gis.ru/shokolad"}
	if len(d.URLs) != len(wantURLs) {
		t.Fatalf("URLs = %q, ожидается %q", d.URLs, wantURLs)
	}
	for i, u := range wantURLs {
		if d.URLs[i] != u {
			t.Errorf("URLs[%d] = %q, ожидается %q", i, d.URLs[i], u)
		}
	}
	if d.SiteURL != "https://shokolad-kzn.ru" {
		t.Errorf("SiteURL = %q, ожидается %q", d.SiteURL, "https://shokolad-kzn.ru")
	}
	if d.LastReviewAt != nil {
		t.Errorf("LastReviewAt = %v, ожидается nil (Ф3: поле всегда nil)", *d.LastReviewAt)
	}
	if d.BranchCount != nil {
		t.Errorf("BranchCount = %v, ожидается nil (Ф3: поле всегда nil)", *d.BranchCount)
	}
}

// TestParseDetailBlocked — анти-бот страница → sources.ErrBlocked до разбора
// (бриф §Task 4).
func TestParseDetailBlocked(t *testing.T) {
	d, err := ParseDetail(readFixture(t, "detail_blocked.html"))
	if !errors.Is(err, sources.ErrBlocked) {
		t.Fatalf("ParseDetail(detail_blocked): err = %v, ожидается sources.ErrBlocked", err)
	}
	if d.Rating != 0 || d.Reviews != 0 || d.Address != "" || d.SiteURL != "" ||
		len(d.Phones) != 0 || len(d.URLs) != 0 ||
		d.LastReviewAt != nil || d.BranchCount != nil {
		t.Errorf("ParseDetail(detail_blocked): Detail = %+v, ожидается нулевой", d)
	}
}

// TestParseDetailNoJSON — страница без JSON-блоков → нулевой Detail, nil
// error (бриф §Task 4).
func TestParseDetailNoJSON(t *testing.T) {
	d, err := ParseDetail("<html><body><h1>Карточка организации</h1></body></html>")
	if err != nil {
		t.Fatalf("ParseDetail: err = %v, ожидается nil", err)
	}
	if d.Rating != 0 || d.Reviews != 0 || d.Address != "" || d.SiteURL != "" ||
		len(d.Phones) != 0 || len(d.URLs) != 0 ||
		d.LastReviewAt != nil || d.BranchCount != nil {
		t.Errorf("ParseDetail: Detail = %+v, ожидается нулевой", d)
	}
}

// TestParseDetailPhonesDedup — телефоны без дубликатов по СЫРОМУ сравнению:
// значение «value» и tel:-href совпали → остаётся один элемент (бриф §Task 4).
func TestParseDetailPhonesDedup(t *testing.T) {
	page := `{"phones":[{"value":"+78432911016"}]}<a href="tel:+78432911016"></a>`
	d, err := ParseDetail(page)
	if err != nil {
		t.Fatalf("ParseDetail: неожиданная ошибка: %v", err)
	}
	if len(d.Phones) != 1 || d.Phones[0] != "+78432911016" {
		t.Errorf("Phones = %q, ожидается [+78432911016] (один элемент)", d.Phones)
	}
}
