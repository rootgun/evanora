// Файл live_fixture_test.go — тесты на живые страницы-фикстуры yandex.com
// от 2026-12-04 (VPS и RU-IP; PARITY §6). Фикстуры в git НЕ входят:
// каталог задаётся env-переменной YANDEX_LIVE_FIXTURES; переменная пуста
// или файл недоступен → тест пропускается (t.Skip). Сети нет: файлы читаются
// с диска, ParseList/ParseDetail остаются чистыми (сеть — Ф4).

package yandex

import (
	"os"
	"path/filepath"
	"testing"
)

// liveFixture читает файл name из каталога env YANDEX_LIVE_FIXTURES;
// каталога нет или файл недоступен → ok=false (вызывающий делает t.Skip).
func liveFixture(t *testing.T, name string) (page string, ok bool) {
	t.Helper()
	dir := os.Getenv("YANDEX_LIVE_FIXTURES")
	if dir == "" {
		return "", false
	}
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return "", false
	}
	return string(b), true
}

// TestLiveFixtureList — живой список ya-com-list.html: 5 сниппетов, порядок
// идентификаторов живой страницы; поля items[0] дословно. data-coordinates —
// «lon,lat» (первый компонент — долгота, PARITY §6).
func TestLiveFixtureList(t *testing.T) {
	page, ok := liveFixture(t, "ya-com-list.html")
	if !ok {
		t.Skip("YANDEX_LIVE_FIXTURES не задан или файл недоступен")
	}
	items, err := ParseList(page)
	if err != nil {
		t.Fatalf("ParseList: неожиданная ошибка: %v", err)
	}
	if len(items) != 5 {
		t.Fatalf("ParseList: len(items) = %d, ожидается 5", len(items))
	}
	wantIDs := []string{
		"154061548383",
		"53006747915",
		"214347452145",
		"164856152306",
		"234306409498",
	}
	for i, want := range wantIDs {
		if items[i].SourceID != want {
			t.Errorf("items[%d].SourceID = %q, ожидается %q", i, items[i].SourceID, want)
		}
	}
	it := items[0]
	if it.Lat != 55.765919 || it.Lon != 49.148743 {
		t.Errorf("items[0].Lat/Lon = %v/%v, ожидается 55.765919/49.148743", it.Lat, it.Lon)
	}
	if it.Address != "Pavlyukhina Street, 99" {
		t.Errorf("items[0].Address = %q, ожидается %q", it.Address, "Pavlyukhina Street, 99")
	}
}

// TestLiveFixtureDetail — живая карточка ya-com-detail.html: ratingData
// (Ф7: reviews = ratingCount), адрес, телефоны и urls; захват urls сырой —
// JSON-эскейпы \u0026 не разворачиваются.
func TestLiveFixtureDetail(t *testing.T) {
	page, ok := liveFixture(t, "ya-com-detail.html")
	if !ok {
		t.Skip("YANDEX_LIVE_FIXTURES не задан или файл недоступен")
	}
	d, err := ParseDetail(page)
	if err != nil {
		t.Fatalf("ParseDetail: неожиданная ошибка: %v", err)
	}
	if d.Rating != 5.0 {
		t.Errorf("Rating = %v, ожидается 5.0", d.Rating)
	}
	if d.Reviews != 514 {
		t.Errorf("Reviews = %d, ожидается 514 (ratingData.ratingCount — Ф7)", d.Reviews)
	}
	if d.Address != "City of Kazan, Dzerzhinskogo Street, 5" {
		t.Errorf("Address = %q, ожидается %q", d.Address, "City of Kazan, Dzerzhinskogo Street, 5")
	}
	hasPhone := false
	for _, p := range d.Phones {
		if p == "+78435777477" {
			hasPhone = true
		}
	}
	if !hasPhone {
		t.Errorf("Phones = %q, не содержит %q", d.Phones, "+78435777477")
	}
	// Сырой захват: \u0026 остаётся эскейпом (не разворачивается в «&»).
	hasURL := false
	for _, u := range d.URLs {
		if u == `https://m3barber.ru/?utm_campaign=card_dzerzhinskogo\u0026utm_medium=organic\u0026utm_source=yandex_maps` {
			hasURL = true
		}
	}
	if !hasURL {
		t.Errorf("URLs = %q, не содержит urls карточки с \\u0026 (сырой захват)", d.URLs)
	}
}
