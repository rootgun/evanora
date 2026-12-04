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

// TestParseListCardScope — структура живой страницы 2ГИС (Ф7,
// testdata/list_card.html): внутри firm-ссылки только имя, рейтинг и
// счётчик — текстовые узлы соседних div карточки; добор из карточки.
// Пять карточек: «оценок», «отзывов», «отзыва», без числа, рейтинг 5
// с NBSP-числом; «N филиала» из карточки, имя не разрастается.
func TestParseListCardScope(t *testing.T) {
	items, err := ParseList(readFixture(t, "list_card.html"), "kazan")
	if err != nil {
		t.Fatalf("ParseList: неожиданная ошибка: %v", err)
	}
	if len(items) != 5 {
		t.Fatalf("ParseList: len(items) = %d, ожидается 5", len(items))
	}
	cases := []struct {
		name        string
		rating      float64
		reviews     int
		branchCount *int
	}{
		{"OHOTNIKOV", 5, 519, ptrInt(4)}, // «519 оценок» (стем «оценк» не брал)
		{"Топган", 4.9, 128, nil},        // «128 отзывов»
		{"BarberMAFIA", 4.9, 3, nil},     // «3 отзыва»
		{"Шипр", 0, 0, nil},              // без числа и рейтинга
		{"Rock`n`cut", 5, 1592, nil},     // NBSP внутри цифр
	}
	for i, c := range cases {
		it := items[i]
		if it.Name != c.name {
			t.Errorf("items[%d].Name = %q, ожидается %q (имя из ссылки, не из карточки)", i, it.Name, c.name)
		}
		if it.Rating != c.rating {
			t.Errorf("items[%d].Rating = %v, ожидается %v", i, it.Rating, c.rating)
		}
		if it.Reviews != c.reviews {
			t.Errorf("items[%d].Reviews = %d, ожидается %d", i, it.Reviews, c.reviews)
		}
		if c.branchCount == nil && it.BranchCount != nil {
			t.Errorf("items[%d].BranchCount = %d, ожидается nil", i, *it.BranchCount)
		}
		if c.branchCount != nil && (it.BranchCount == nil || *it.BranchCount != *c.branchCount) {
			t.Errorf("items[%d].BranchCount = %v, ожидается %d («4 филиала» из карточки)", i, it.BranchCount, *c.branchCount)
		}
	}
}

func ptrInt(n int) *int { return &n }

// TestParseListDuplicateRating — повторный узел, матчащий rating-регэксп,
// не попадает в имя (ruling R-ф2): «4,8» дважды → Rating 4.8 один раз,
// Name без «4,8»; ссылка не скипается.
func TestParseListDuplicateRating(t *testing.T) {
	page := `<html><body>
<a href="/kazan/firm/70000001012345683"><span>Шоколад</span><span>4,8</span><span>4,8</span></a>
</body></html>`
	items, err := ParseList(page, "kazan")
	if err != nil {
		t.Fatalf("ParseList: неожиданная ошибка: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("ParseList: len(items) = %d, ожидается 1", len(items))
	}
	if items[0].Rating != 4.8 {
		t.Errorf("Rating = %v, ожидается 4.8 (дубль не переопределяет)", items[0].Rating)
	}
	if items[0].Name != "Шоколад" {
		t.Errorf("Name = %q, ожидается %q (дубль rating-узла не в имя)", items[0].Name, "Шоколад")
	}
}

// TestParseDetail — полный разбор карточки (бриф §Task 6): координаты из
// point-регэкспа v1, Rating/Reviews/Address/URLs — cardjson (привязка к
// 2ГИС — ПРЕДПОЛОЖЕНИЕ RECON §4); телефоны — только объекты с
// type:"phone" (fax-объект игнорируется, contact_groups не используется);
// LastReviewAt/BranchCount в Ф3 всегда nil.
func TestParseDetail(t *testing.T) {
	d, err := ParseDetail(readFixture(t, "detail.html"))
	if err != nil {
		t.Fatalf("ParseDetail: неожиданная ошибка: %v", err)
	}
	if d.Lat != 55.7965 || d.Lon != 49.1082 {
		t.Errorf("Lat/Lon = %v/%v, ожидается 55.7965/49.1082", d.Lat, d.Lon)
	}
	if d.Rating != 4.8 {
		t.Errorf("Rating = %v, ожидается 4.8", d.Rating)
	}
	if d.Reviews != 59 {
		t.Errorf("Reviews = %d, ожидается 59", d.Reviews)
	}
	if d.Address != "ул. Баумана, 44" {
		t.Errorf("Address = %q, ожидается %q", d.Address, "ул. Баумана, 44")
	}
	wantPhones := []string{"+7 (843) 291-10-16"}
	if len(d.Phones) != len(wantPhones) {
		t.Fatalf("Phones = %q, ожидается %q (fax-объект игнорируется)", d.Phones, wantPhones)
	}
	for i, p := range wantPhones {
		if d.Phones[i] != p {
			t.Errorf("Phones[%d] = %q, ожидается %q", i, d.Phones[i], p)
		}
	}
	wantURLs := []string{"https://vk.com/aasalon3d", "https://aasalon3d.ru"}
	if len(d.URLs) != len(wantURLs) {
		t.Fatalf("URLs = %q, ожидается %q", d.URLs, wantURLs)
	}
	for i, u := range wantURLs {
		if d.URLs[i] != u {
			t.Errorf("URLs[%d] = %q, ожидается %q", i, d.URLs[i], u)
		}
	}
	if d.LastReviewAt != nil {
		t.Errorf("LastReviewAt = %v, ожидается nil (Ф3: поле всегда nil)", *d.LastReviewAt)
	}
	if d.BranchCount != nil {
		t.Errorf("BranchCount = %v, ожидается nil (branch — только список)", *d.BranchCount)
	}
}

// TestParseDetailNoJSON — страница без встроенного JSON → нулевой Detail,
// nil error (бриф §Task 6).
func TestParseDetailNoJSON(t *testing.T) {
	d, err := ParseDetail("<html><body><h1>Карточка организации</h1></body></html>")
	if err != nil {
		t.Fatalf("ParseDetail: err = %v, ожидается nil", err)
	}
	if d.Lat != 0 || d.Lon != 0 || d.Rating != 0 || d.Reviews != 0 || d.Address != "" ||
		len(d.Phones) != 0 || len(d.URLs) != 0 ||
		d.LastReviewAt != nil || d.BranchCount != nil {
		t.Errorf("ParseDetail: Detail = %+v, ожидается нулевой", d)
	}
}

// TestParseDetailStateFormat — живой формат карточки 2ГИС (2026-12-04,
// PARITY §6, testdata/detail_state.html): initialState через JSON.parse;
// адрес — строка address_name (address — объект, v1-регэксп не матчит);
// телефоны — contact_groups → контакты с "type":"phone", значение из
// "value" (машинный формат без NBSP); whatsapp/telegram НЕ телефоны;
// point/reviews — регэкспы v1 живы.
func TestParseDetailStateFormat(t *testing.T) {
	d, err := ParseDetail(readFixture(t, "detail_state.html"))
	if err != nil {
		t.Fatalf("ParseDetail: неожиданная ошибка: %v", err)
	}
	if d.Lat != 55.7965 || d.Lon != 49.1082 {
		t.Errorf("Lat/Lon = %v/%v, ожидается 55.7965/49.1082", d.Lat, d.Lon)
	}
	if d.Rating != 4.8 {
		t.Errorf("Rating = %v, ожидается 4.8", d.Rating)
	}
	if d.Reviews != 59 {
		t.Errorf("Reviews = %d, ожидается 59", d.Reviews)
	}
	if d.Address != "ул. Баумана, 44" {
		t.Errorf("Address = %q, ожидается %q (address_name живого формата)", d.Address, "ул. Баумана, 44")
	}
	wantPhones := []string{"+78432911016"}
	if len(d.Phones) != len(wantPhones) {
		t.Fatalf("Phones = %q, ожидается %q (whatsapp/telegram не попали, value без NBSP)", d.Phones, wantPhones)
	}
	if d.Phones[0] != wantPhones[0] {
		t.Errorf("Phones[0] = %q, ожидается %q", d.Phones[0], wantPhones[0])
	}
	if d.LastReviewAt != nil {
		t.Errorf("LastReviewAt = %v, ожидается nil (Ф3: поле всегда nil)", *d.LastReviewAt)
	}
	if d.BranchCount != nil {
		t.Errorf("BranchCount = %v, ожидается nil (branch — только список)", *d.BranchCount)
	}

	// Негатив (инлайн): contact_groups есть, контактов type:"phone" нет
	// (website/email/whatsapp/telegram) → Phones пустой; при этом адрес и
	// телефонный блок структуру не ломают.
	page := `<html><body><script>var initialState = JSON.parse('{"data":{"entity":{"profile":{"70000001067386772":{"data":` +
		`{"address_name":"ул. Баумана, 45","address":{"building_id":"x","components":[]},` +
		`"contact_groups":[{"contacts":[{"text":"https://link.2gis.ru/xyz","type":"website","value":"https://link.2gis.ru/xyz"},` +
		`{"text":"WhatsApp","type":"whatsapp","value":"https://wa.me/78432911016"}]}],` +
		`"point":{"lat":55.7966,"lon":49.1083},"reviews":{"general_rating":4.5,"general_review_count":12}}}}}}}');</script></body></html>`
	dn, err := ParseDetail(page)
	if err != nil {
		t.Fatalf("ParseDetail(neg): неожиданная ошибка: %v", err)
	}
	if len(dn.Phones) != 0 {
		t.Errorf("Phones = %q, ожидается пустой (type:phone нет)", dn.Phones)
	}
	if dn.Address != "ул. Баумана, 45" {
		t.Errorf("Address = %q, ожидается %q (негатив не ломает адрес)", dn.Address, "ул. Баумана, 45")
	}
}
