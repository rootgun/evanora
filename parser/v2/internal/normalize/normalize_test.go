package normalize

import (
	"math"
	"slices"
	"testing"
)

// TestName проверяет нормализацию имени по RECON §2: регистр, ё→е, кавычки,
// посимвольная чистка, стоп-слова и схлопывание пробелов.
func TestName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Шоколад", "шоколад"},
		{"ООО Ёлка", "елка"},
		{"  ООО «Ёлка»  ", "елка"},
		{`Салон "Красоты"`, "салон красоты"},
		{"ИП Иванов`", "иванов"},
		{"ЁЛКА", "елка"},
		{"Салон-2", "салон 2"},
		{"hello_world", "hello world"},
		{"ООО ОАО ЗАО ПАО АО ИП НКО ФГУП МУП ГУП", ""},
		{"ООО Салон ОАО Красоты", "салон красоты"},
		{"", ""},
		{"   ", ""},
	}
	for _, c := range cases {
		if got := Name(c.in); got != c.want {
			t.Errorf("Name(%q) = %q, ожидалось %q", c.in, got, c.want)
		}
	}
}

// TestAddress проверяет нормализацию адреса по RECON §2: 24 пары-синонима
// удаляются, «Казань» и «Улица» выпадают, офис остаётся.
func TestAddress(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Улица Адоратского, 27, Казань", "адоратского 27"},
		{"ул. Адоратского, 27", "адоратского 27"},
		{"ул. Салиха Батыева, 17, офис 1007", "салиха батыева 17 офис 1007"},
		{"Республика Татарстан, г. Казань, ул. Баумана, д. 5, корп. 2, стр. 1, литер А", "баумана 5 2 1 а"},
		{"пр. Победы, 10", "победы 10"},
		{"Набережная реки Казанки, 1", "реки казанки 1"},
		{"б-р Славы, 1", "славы 1"},
		{"", ""},
		{"   ", ""},
	}
	for _, c := range cases {
		if got := Address(c.in); got != c.want {
			t.Errorf("Address(%q) = %q, ожидалось %q", c.in, got, c.want)
		}
	}
}

// TestAddressPairsAll проверяет, что каждая из 24 пар RECON §2 действительно
// удаляется: список в брифе должен совпадать с RECON дословно.
func TestAddressPairsAll(t *testing.T) {
	pairs := []string{
		"республика татарстан", "казань", "г.", "ул.", "улица", "пр.", "проспект",
		"пер.", "переулок", "б-р", "бульвар", "ш.", "шоссе", "наб.", "набережная",
		"пл.", "площадь", "проезд", "тупик", "аллея", "д.", "корп.", "стр.", "литер",
	}
	for _, p := range pairs {
		in := p + " Ленина, 5"
		if got := Address(in); got != "ленина 5" {
			t.Errorf("Address(%q) = %q, ожидалось %q (пара %q не удалена)", in, got, "ленина 5", p)
		}
	}
}

// TestPhone проверяет все ветки нормализации телефона (RECON §2).
//
// Вход «7903305239» из брифа — опечатка: ожидаемое там «79033052390» требует
// лишнего нуля, которого нет во входе. Дизассемблер v1 подтверждает RECON:
// 10 цифр → «7»+номер, т.е. «77903305239». 10-значный национальный номер
// 9033052390 даёт ожидаемое «79033052390».
func TestPhone(t *testing.T) {
	cases := []struct{ in, want string }{
		{"89033052390", "79033052390"},
		{"779625627086", "79625627086"},
		{"9033052390", "79033052390"},
		{"7903305239", "77903305239"},
		{"+7 (903) 305-23-90", "79033052390"},
		{"8 903 305 23 90", "79033052390"},
		{"abc", ""},
		{"", ""},
		{"812345678901", ""}, // 12 цифр, но не «77»
		{"790330523901", ""}, // 12 цифр, но не «77»
	}
	for _, c := range cases {
		if got := Phone(c.in); got != c.want {
			t.Errorf("Phone(%q) = %q, ожидалось %q", c.in, got, c.want)
		}
	}
}

// TestPhones проверяет разбор списка телефонов: разделитель — запятая,
// пустые и мусорные значения выбрасываются.
func TestPhones(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"79297614777, 79033052390", []string{"79297614777", "79033052390"}},
		{"89297614777,abc,,89033052390", []string{"79297614777", "79033052390"}},
		{"abc", nil},
		{"", nil},
	}
	for _, c := range cases {
		got := Phones(c.in)
		if len(got) != len(c.want) {
			t.Errorf("Phones(%q) = %v, ожидалось %v", c.in, got, c.want)
			continue
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("Phones(%q) = %v, ожидалось %v", c.in, got, c.want)
		}
	}
}

// TestUnique проверяет дедупликацию с сохранением порядка первого вхождения.
func TestUnique(t *testing.T) {
	got := Unique([]string{"a", "b", "a", "c", "b"})
	want := []string{"a", "b", "c"}
	if !slices.Equal(got, want) {
		t.Errorf("Unique = %v, ожидалось %v", got, want)
	}
	if n := len(Unique(nil)); n != 0 {
		t.Errorf("len(Unique(nil)) = %d, ожидалось 0", n)
	}
}

// TestSimilarity проверяет нормированное расстояние Левенштейна (выбор v2).
func TestSimilarity(t *testing.T) {
	cases := []struct {
		a, b string
		want float64
	}{
		{"шоколад", "шоколад", 1},
		{"", "", 1},
		{"", "салон", 0},
		{"салон", "салун", 0.8},
		{"ёлка", "елка", 0.75},
	}
	for _, c := range cases {
		if got := Similarity(c.a, c.b); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Similarity(%q, %q) = %v, ожидалось %v", c.a, c.b, got, c.want)
		}
	}
}

// TestFingerprintV1 проверяет формулу v1 (RECON §2) на эталонах из БД.
func TestFingerprintV1(t *testing.T) {
	cases := []struct{ name, address, phone, want string }{
		{"Шоколад", "ул. Салиха Батыева, 17, офис 1007", "79172349313", "07642b7cd6593a38a1a1652afbb1a0e0"},
		{"Aitan Babayeva", "Улица Адоратского, 27, Казань", "79179259436", "bbffa0a86025abcf774df266278ce06f"},
		{"Aitan Babayeva", "Улица Адоратского, 27, Казань", "79625627086", "56d9860a557fcfc4033118acb23decb5"},
		{"Аймеди", "село Усады, Счастливая ул., 11", "79297614777", "0b0a903a87c6057684bff5bb6aca2fa5"},
	}
	for _, c := range cases {
		if got := FingerprintV1(c.name, c.address, c.phone); got != c.want {
			t.Errorf("FingerprintV1(%q, %q, %q) = %q, ожидалось %q", c.name, c.address, c.phone, got, c.want)
		}
	}
}

// TestFingerprintR4 проверяет канонизацию R4: телефон — лексикографический
// минимум нормализованных телефонов, поэтому ни порядок, ни формат не влияют;
// одиночный телефон даёт тот же ключ, что v1.
func TestFingerprintR4(t *testing.T) {
	const name, address = "Аймеди", "село Усады, Счастливая ул., 11"
	phones := []string{"79297614777", "79033052390"}
	got := Fingerprint(name, address, phones)
	// R4-ключ вычислен по формуле, не из эталонной БД (min нормализованных
	// телефонов = «79033052390»).
	if got != "306ef52c224f5b0b059a5277f14ae10c" {
		t.Errorf("Fingerprint(Аймеди) = %q, ожидалось %q", got, "306ef52c224f5b0b059a5277f14ae10c")
	}
	if rev := Fingerprint(name, address, []string{"79033052390", "79297614777"}); rev != got {
		t.Errorf("порядок телефонов изменил результат: %q != %q", rev, got)
	}
	v1 := FingerprintV1(name, address, "79297614777")
	if v1 != "0b0a903a87c6057684bff5bb6aca2fa5" {
		t.Fatalf("v1-эталон Аймеди = %q, ожидалось %q", v1, "0b0a903a87c6057684bff5bb6aca2fa5")
	}
	if got == v1 {
		t.Errorf("Fingerprint R4 совпал с v1-эталоном %q, ожидалось отличие", v1)
	}

	const chocolate = "Шоколад"
	const chocolateAddress = "ул. Салиха Батыева, 17, офис 1007"
	if one := Fingerprint(chocolate, chocolateAddress, []string{"79172349313"}); one != "07642b7cd6593a38a1a1652afbb1a0e0" {
		t.Errorf("Fingerprint(Шоколад) = %q, ожидалось %q", one, "07642b7cd6593a38a1a1652afbb1a0e0")
	}
}

// TestFingerprintR4MixedFormats проверяет, что Fingerprint нормализует телефоны
// внутри (V2-SPEC §4): ключ инвариантен к формату и порядку, минимум берётся
// по нормализованным значениям.
func TestFingerprintR4MixedFormats(t *testing.T) {
	const name, address = "Aitan Babayeva", "Улица Адоратского, 27, Казань"
	mixed := Fingerprint(name, address, []string{"779625627086", "89033052390"})
	normalized := Fingerprint(name, address, []string{"79033052390", "79625627086"})
	if mixed != normalized {
		t.Errorf("формат/порядок телефонов изменил результат: %q != %q", mixed, normalized)
	}
	// Минимальный нормализованный телефон — «79033052390».
	if want := FingerprintV1(name, address, "79033052390"); mixed != want {
		t.Errorf("Fingerprint = %q, ожидался ключ от min-телефона %q", mixed, want)
	}
}

// TestFingerprintCommaElement проверяет §4: элемент списка телефонов может
// сам содержать «tel1, tel2» — один такой элемент даёт тот же ключ, что
// два раздельных элемента (раньше такой элемент терялся через Phone).
func TestFingerprintCommaElement(t *testing.T) {
	const name, address = "Аймеди", "село Усады, Счастливая ул., 11"
	joined := Fingerprint(name, address, []string{"79297614777, 79033052390"})
	split := Fingerprint(name, address, []string{"79297614777", "79033052390"})
	if joined == "" {
		t.Fatal("Fingerprint вернул пустой ключ для элемента «tel1, tel2»")
	}
	if joined != split {
		t.Errorf("элемент «79297614777, 79033052390» дал ключ %q, два раздельных — %q",
			joined, split)
	}
	// И при перестановке внутри элемента — тот же ключ (R4).
	rev := Fingerprint(name, address, []string{"79033052390, 79297614777"})
	if rev != joined {
		t.Errorf("перестановка телефонов внутри элемента изменила ключ: %q != %q", rev, joined)
	}
}

// TestFingerprintDegenerate проверяет вырожденный вход: все части пусты →
// склейка «||», хэш считается по формуле без фолбэков (RECON §2).
func TestFingerprintDegenerate(t *testing.T) {
	// hex(sha256("||")[:16]) — вычислено по формуле, не из эталонной БД.
	got := Fingerprint("ООО", "", []string{""})
	if want := "565d240f5343e625ae579a4d45a770f1"; got != want {
		t.Errorf("Fingerprint(пустые части) = %q, ожидалось %q", got, want)
	}
}

// Списки доменов — дословно из RECON §5.
var (
	bookingDomains = []string{
		"yclients.com", "yclients.ru", "dikidi.ru", "dikidi.net",
		"navse360.ru", "beautypro.ru", "sberhealth.ru",
	}
	socialDomains = []string{
		"vk.com", "vk.ru", "t.me", "telegram.me", "wa.me", "whatsapp.com",
		"max.ru", "instagram.com", "facebook.com", "ok.ru", "youtube.com",
		"youtu.be", "tiktok.com", "taplink.cc", "linktr.ee",
	}
	ignoreDomains = []string{
		"yclients.com", "yclients.ru", "navse360.ru", "dikidi.ru", "dikidi.net",
		"beautypro.ru", "vk.com", "vk.ru", "t.me", "telegram.me", "wa.me",
		"whatsapp.com", "max.ru", "instagram.com", "facebook.com", "ok.ru",
		"youtube.com", "youtu.be", "tiktok.com", "2gis.ru", "flamp.ru",
		"yandex.ru", "ya.ru", "google.com", "goo.gl", "zoon.ru", "prodoctorov.ru",
		"napopravku.ru", "docdoc.ru", "sberhealth.ru", "yell.ru", "otzovik.com",
		"avito.ru", "youla.ru", "taplink.cc", "linktr.ee", "link.2gis.ru",
		"rubri.co", "mydash.ru", "spr.ru", "orgpage.ru", "orgportal.ru",
		"wikimapia.org", "wikipedia.org", "tripadvisor.ru", "tripadvisor.com",
		"hh.ru", "rabota.ru", "dzen.ru", "mail.ru", "livejournal.com",
		"pinterest.com", "tumblr.com", "viber.com", "telegram.org", "medportal.ru",
		"kp.ru", "ria.ru", "rbc.ru", "whocalls.me", "spravportal.ru",
		"zvonili.com", "kto-zvonil.com", "phonebook.ru", "telpoisk.ru", "nums.ru",
	}
)

// TestLinkKind проверяет классификацию хоста по RECON §5: точное совпадение
// или суффикс *.{домен}; приоритет booking → social → ignore → own.
func TestLinkKind(t *testing.T) {
	cases := []struct {
		host string
		want Kind
	}{
		{"yclients.com", KindBooking},
		{"foo.yclients.com", KindBooking},
		{"sberhealth.ru", KindBooking}, // есть и в booking, и в ignore — booking приоритетнее
		{"vk.com", KindSocial},
		{"VK.COM", KindSocial},
		{"t.me", KindSocial},
		{"2gis.ru", KindIgnore},
		{"zoon.ru", KindIgnore},
		{"my-salon-kzn.ru", KindOwn},
		{"notyclients.com", KindOwn},
		{"yclients.com.evil.ru", KindOwn},
		{"", KindIgnore}, // M7: пустой хост — не «свой сайт»
	}
	for _, c := range cases {
		if got := LinkKind(c.host, bookingDomains, socialDomains, ignoreDomains); got != c.want {
			t.Errorf("LinkKind(%q) = %v, ожидалось %v", c.host, got, c.want)
		}
	}
}

// TestLinkKindEmptyHost проверяет фикс M7: пустой хост не является «своим
// сайтом», LinkKind("") обязан возвращать KindIgnore.
func TestLinkKindEmptyHost(t *testing.T) {
	if got := LinkKind("", bookingDomains, socialDomains, ignoreDomains); got != KindIgnore {
		t.Errorf("LinkKind(\"\") = %v, ожидалось %v", got, KindIgnore)
	}
}

// TestClassifyURLs проверяет расклад ссылок карточки по классам (RECON §5):
// siteURL — первый хост НЕ из списков, socials/bookings — в порядке входа
// с Unique, ignore-хосты и пустые хосты отбрасываются.
func TestClassifyURLs(t *testing.T) {
	booking := []string{"yclients.com"}
	socials := []string{"vk.com"}
	ignoreSite := []string{"2gis.ru"}

	// 1. Основной расклад: пустая строка и ignore-хост отброшены.
	in := []string{
		"https://shokolad-kzn.ru", "",
		"https://vk.com/shokolad", "https://yclients.com/shokolad",
		"https://2gis.ru/foo",
	}
	site, gotSocials, gotBookings := ClassifyURLs(in, booking, socials, ignoreSite)
	if site != "https://shokolad-kzn.ru" {
		t.Errorf("siteURL = %q, ожидалось %q", site, "https://shokolad-kzn.ru")
	}
	if want := []string{"https://vk.com/shokolad"}; !slices.Equal(gotSocials, want) {
		t.Errorf("socials = %v, ожидалось %v", gotSocials, want)
	}
	if want := []string{"https://yclients.com/shokolad"}; !slices.Equal(gotBookings, want) {
		t.Errorf("bookings = %v, ожидалось %v", gotBookings, want)
	}

	// 2. Все ссылки из ignore → ничего; пустой вход → ничего.
	if site, gotSocials, gotBookings = ClassifyURLs([]string{"https://2gis.ru/foo"}, booking, socials, ignoreSite); site != "" || gotSocials != nil || gotBookings != nil {
		t.Errorf("все ignore: (%q, %v, %v), ожидалось (%q, nil, nil)", site, gotSocials, gotBookings, "")
	}
	if site, gotSocials, gotBookings = ClassifyURLs(nil, booking, socials, ignoreSite); site != "" || gotSocials != nil || gotBookings != nil {
		t.Errorf("пустой вход: (%q, %v, %v), ожидалось (%q, nil, nil)", site, gotSocials, gotBookings, "")
	}

	// Unique: повторные ссылки схлопываются, порядок первого вхождения.
	dupSite, dupSocials, dupBookings := ClassifyURLs(
		[]string{"https://vk.com/a", "https://vk.com/a", "https://yclients.com/b", "https://yclients.com/b"},
		booking, socials, ignoreSite)
	if dupSite != "" || !slices.Equal(dupSocials, []string{"https://vk.com/a"}) || !slices.Equal(dupBookings, []string{"https://yclients.com/b"}) {
		t.Errorf("дубликаты: (%q, %v, %v)", dupSite, dupSocials, dupBookings)
	}
}

// TestHostOf проверяет извлечение хоста из URL по правилам v1: подстановка
// схемы, без пути/порта, нижний регистр, срез префикса www.
func TestHostOf(t *testing.T) {
	cases := []struct{ in, want string }{
		{"https://foo.yclients.com/path?x=1#frag", "foo.yclients.com"},
		{"https://VK.COM", "vk.com"},
		{"http://example.com:8443/x", "example.com"},
		{"https://yclients.com", "yclients.com"},
		{"vk.com/path", "vk.com"},
		{"https://www.yclients.com/x", "yclients.com"},
		{"www.vk.com", "vk.com"},
		{"", ""},
		{"not a url", ""},
	}
	for _, c := range cases {
		if got := HostOf(c.in); got != c.want {
			t.Errorf("HostOf(%q) = %q, ожидалось %q", c.in, got, c.want)
		}
	}
}

// TestDistanceMeters проверяет хаверсин: нулевая дистанция для одной точки и
// ~40 м при разнице широты 0.00036°.
func TestDistanceMeters(t *testing.T) {
	if d := DistanceMeters(55.75, 49.10, 55.75, 49.10); d != 0 {
		t.Errorf("DistanceMeters(та же точка) = %v, ожидалось 0", d)
	}
	d := DistanceMeters(55.75, 49.10, 55.75036, 49.10)
	if math.Abs(d-40) > 1 {
		t.Errorf("DistanceMeters(+0.00036°) = %v, ожидалось ~40 м", d)
	}
}

// TestClean проверяет очистку текста сайтов (дизассемблер v1 Clean):
// NBSP/zero-width/BOM → пробел, TrimSpace, \s+ → " ".
func TestClean(t *testing.T) {
	cases := []struct{ in, want string }{
		{"  a\tb\nc  ", "a b c"},
		{"a\u00a0b", "a b"},
		{"a\u200bb", "a b"},
		{"\ufeff x \ufeff", "x"},
		{"", ""},
	}
	for _, c := range cases {
		if got := Clean(c.in); got != c.want {
			t.Errorf("Clean(%q) = %q, ожидалось %q", c.in, got, c.want)
		}
	}
}
