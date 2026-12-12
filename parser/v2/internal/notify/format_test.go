// Тесты HTML-карточки и дайджеста (веха M4 плана «Доставка лидов в
// Telegram»): экранирование HTML (R10), имя файла leads/<slug>.json,
// телефон/рейтинг/отзывы, ссылки только при непустом URL, строка
// «осталось N» и алерт.
package notify

import (
	"strings"
	"testing"

	"evanora/parser/v2/internal/store"
)

// testCardLead — лид из образца §7.3.
func testCardLead() store.Lead {
	branches := 1
	return store.Lead{
		ID: 11, Kind: "single", Name: "Барбершоп «Тип-Топ»",
		Niche: "Красота и уход", Address: "Казань, ул. Баумана, 12",
		Phone: "+7 999 123-45-67", Rating: 4.9, Reviews: 127,
		Tier: "A", Score: 63.1, Value: 63.1, Solvency: 63.1,
		Why:      "отзывов много, рейтинг высокий, сайта нет",
		HasPhone: true, Fingerprint: "7f3a2b1c9d8e7f6a", BranchCount: &branches,
	}
}

// TestCardContainsFields — карточка: имя файла leads/<slug>.json обязательна,
// телефон, рейтинг, число отзывов, ссылки на Яндекс/2ГИС.
func TestCardContainsFields(t *testing.T) {
	l := testCardLead()
	l.YandexURL = "https://yandex.ru/maps/org/1"
	l.TwogisURL = "https://2gis.ru/kazan/firm/2"

	card := Card(l, Slug(l))
	wantParts := []string{
		"leads/" + Slug(l) + ".json",
		"+7 999 123-45-67",
		"4.9",
		"127 отзывов",
		"1 филиал",
		"Яндекс",
		"2ГИС",
		"https://yandex.ru/maps/org/1",
		"https://2gis.ru/kazan/firm/2",
		"своего сайта нет",
	}
	for _, part := range wantParts {
		if !strings.Contains(card, part) {
			t.Errorf("карточка не содержит %q:\n%s", part, card)
		}
	}
}

// TestCardEscapesHTML — имя и «почему» с <, >, & экранируются, сырых тегов
// в карточке нет (parse_mode=HTML).
func TestCardEscapesHTML(t *testing.T) {
	l := testCardLead()
	l.Name = `Бар <b>Тип & Топ</b>`
	l.Why = "сайт <нет> & рейтинг > 4"

	card := Card(l, "bar-7f3a2b1c")
	if strings.Contains(card, "<b>") {
		t.Errorf("в карточке сырой тег <b>:\n%s", card)
	}
	for _, escaped := range []string{"&lt;b&gt;", "&amp;", "&lt;нет&gt;", "&gt;"} {
		if !strings.Contains(card, escaped) {
			t.Errorf("карточка не содержит экранированное %q:\n%s", escaped, card)
		}
	}
}

// TestCardLinksOnlyWhenURL — пустые URL не дают ссылок; при непустом URL
// ссылка HTML с подписью.
func TestCardLinksOnlyWhenURL(t *testing.T) {
	card := Card(testCardLead(), "bar-7f3a2b1c")
	if strings.Contains(card, "<a href") {
		t.Errorf("в карточке ссылка при пустых URL:\n%s", card)
	}

	l := testCardLead()
	l.TwogisURL = "https://2gis.ru/kazan/firm/2"
	card = Card(l, "bar-7f3a2b1c")
	if strings.Contains(card, ">Яндекс<") {
		t.Errorf("ссылка «Яндекс» при пустом URL:\n%s", card)
	}
	if !strings.Contains(card, `>2ГИС<`) {
		t.Errorf("нет ссылки «2ГИС» при непустом URL:\n%s", card)
	}
}

// TestDigestRemaining — 1–2 лида: карточки и строка «осталось N» (§7.6).
func TestDigestRemaining(t *testing.T) {
	leads := []store.Lead{
		testCardLead(),
		{ID: 12, Name: "Стоматология", Niche: "Медицина", Phone: "+7 843 200-00-00",
			Rating: 4.7, Reviews: 2, Tier: "B", Score: 58.4, Fingerprint: "aaaaaaaaaaaaaaa2"},
	}
	slugs := map[string]string{
		leads[0].Fingerprint: Slug(leads[0]),
		leads[1].Fingerprint: Slug(leads[1]),
	}
	digest := Digest(leads, slugs, 0, &store.Run{ID: 7, Status: "finished"})
	for _, l := range leads {
		if !strings.Contains(digest, "leads/"+Slug(l)+".json") {
			t.Errorf("дайджест без карточки %q:\n%s", l.Name, digest)
		}
	}
	if !strings.Contains(digest, "осталось 0") {
		t.Errorf("в дайджесте нет строки «осталось 0»:\n%s", digest)
	}
}

// TestDigestFailedRun — упавший прогон: строка «последний прогон упал:
// <error>», ошибка экранирована.
func TestDigestFailedRun(t *testing.T) {
	run := &store.Run{ID: 7, Status: "finished", Error: "таймаут <2h> & 500"}
	digest := Digest(nil, nil, 5, run)
	if !strings.Contains(digest, "последний прогон упал") {
		t.Errorf("в дайджесте нет строки про упавший прогон:\n%s", digest)
	}
	if strings.Contains(digest, "<2h>") {
		t.Errorf("ошибка прогона не экранирована:\n%s", digest)
	}
	if !strings.Contains(digest, "&lt;2h&gt; &amp; 500") {
		t.Errorf("в дайджесте нет экранированной ошибки:\n%s", digest)
	}
}

// TestAlert — алерт не пустой, текст экранирован, разметка HTML.
func TestAlert(t *testing.T) {
	got := Alert("очередь <пуста>")
	if got == "" {
		t.Fatal("Alert вернул пустую строку")
	}
	if strings.Contains(got, "<пуста>") {
		t.Errorf("текст алерта не экранирован: %q", got)
	}
	if !strings.Contains(got, "&lt;пуста&gt;") {
		t.Errorf("алерт без экранированного текста: %q", got)
	}
}
