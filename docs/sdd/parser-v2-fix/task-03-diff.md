## Commits
5aac8a9 feat(v2): normalize ΓÇö ╤ä╨╛╤Ç╨╝╤â╨╗╤ï v1 + ╨║╨░╨╜╨╛╨╜╨╕╨╖╨░╤å╨╕╤Å R4

## Stat
 parser/v2/internal/normalize/normalize.go      | 334 +++++++++++++++++++++++++
 parser/v2/internal/normalize/normalize_test.go | 308 +++++++++++++++++++++++
 2 files changed, 642 insertions(+)

## Diff
diff --git a/parser/v2/internal/normalize/normalize.go b/parser/v2/internal/normalize/normalize.go
new file mode 100644
index 0000000..fe68f30
--- /dev/null
+++ b/parser/v2/internal/normalize/normalize.go
@@ -0,0 +1,334 @@
+// Package normalize — чистые нормализаторы полей v1 и канонизация ключей
+// идемпотентности v2.
+//
+// Формулы Name/Address/Phone/Fingerprint восстановлены из бинарника v1
+// (RECON §2, дизассемблировано), классификация ссылок — RECON §5. Пакет не
+// выполняет I/O и не зависит от других пакетов проекта.
+package normalize
+
+import (
+	"crypto/sha256"
+	"encoding/hex"
+	"math"
+	"net/url"
+	"regexp"
+	"strings"
+	"unicode"
+)
+
+var (
+	// nonDigit — \D+ из v1 Phone: всё, кроме ASCII-цифр.
+	nonDigit = regexp.MustCompile(`\D+`)
+	// spaces — \s+ из v1 Name/Address/Clean.
+	spaces = regexp.MustCompile(`\s+`)
+)
+
+// nameStopWords — стоп-слова Name (слайс из бинарника v1, RECON §2).
+var nameStopWords = map[string]struct{}{
+	"ооо":  {},
+	"оао":  {},
+	"зао":  {},
+	"пао":  {},
+	"ао":   {},
+	"ип":   {},
+	"нко":  {},
+	"фгуп": {},
+	"муп":  {},
+	"гуп":  {},
+}
+
+// nameQuotesReplacer заменяет кавычки на пробел до посимвольной чистки.
+var nameQuotesReplacer = strings.NewReplacer(
+	"«", " ",
+	"»", " ",
+	`"`, " ",
+	"'", " ",
+	"`", " ",
+)
+
+// addressPairs — 24 пары-синонима Address (RECON §2), каждая → " ".
+var addressPairs = []string{
+	"республика татарстан", "казань", "г.", "ул.", "улица", "пр.",
+	"проспект", "пер.", "переулок", "б-р", "бульвар", "ш.", "шоссе",
+	"наб.", "набережная", "пл.", "площадь", "проезд", "тупик", "аллея",
+	"д.", "корп.", "стр.", "литер",
+}
+
+// addressReplacer — один Replacer на все пары (порядок как в RECON §2).
+var addressReplacer = newReplacer(addressPairs, " ")
+
+// newReplacer строит strings.Replacer: каждый элемент old заменяется на repl.
+func newReplacer(old []string, repl string) *strings.Replacer {
+	pairs := make([]string, 0, len(old)*2)
+	for _, s := range old {
+		pairs = append(pairs, s, repl)
+	}
+	return strings.NewReplacer(pairs...)
+}
+
+// Name нормализует имя по формуле v1 (RECON §2):
+// TrimSpace → lower → ё→е → кавычки → пробел → не-буква/цифра → пробел →
+// Fields → удалить стоп-слова → Join → \s+ → " ".
+func Name(s string) string {
+	s = strings.TrimSpace(s)
+	s = strings.ToLower(s)
+	s = strings.ReplaceAll(s, "ё", "е")
+	s = nameQuotesReplacer.Replace(s)
+	s = keepLettersDigits(s)
+
+	fields := strings.Fields(s)
+	words := make([]string, 0, len(fields))
+	for _, f := range fields {
+		if _, stop := nameStopWords[f]; stop {
+			continue
+		}
+		words = append(words, f)
+	}
+	return spaces.ReplaceAllString(strings.Join(words, " "), " ")
+}
+
+// Address нормализует адрес по формуле v1 (RECON §2): как Name, но перед
+// посимвольной чисткой 24 пары-синонима заменяются пробелом, стоп-слов нет.
+func Address(s string) string {
+	s = strings.TrimSpace(s)
+	s = strings.ToLower(s)
+	s = strings.ReplaceAll(s, "ё", "е")
+	s = addressReplacer.Replace(s)
+	s = keepLettersDigits(s)
+	return spaces.ReplaceAllString(strings.TrimSpace(s), " ")
+}
+
+// keepLettersDigits оставляет буквы и цифры Unicode, остальное меняет на
+// пробел (посимвольная чистка v1).
+func keepLettersDigits(s string) string {
+	var b strings.Builder
+	b.Grow(len(s))
+	for _, r := range s {
+		if unicode.IsLetter(r) || unicode.IsDigit(r) {
+			b.WriteRune(r)
+		} else {
+			b.WriteRune(' ')
+		}
+	}
+	return b.String()
+}
+
+// Phone нормализует телефон по формуле v1 (RECON §2): \D+ → ""; 11 цифр с
+// первой 7|8 → «7»+хвост10; 12 цифр и первые «77» → срез первой «7»;
+// 10 цифр → «7»+номер; иначе пустая строка.
+func Phone(s string) string {
+	d := nonDigit.ReplaceAllString(s, "")
+	switch {
+	case len(d) == 11 && (d[0] == '7' || d[0] == '8'):
+		return "7" + d[1:]
+	case len(d) == 12 && strings.HasPrefix(d, "77"):
+		return d[1:]
+	case len(d) == 10:
+		return "7" + d
+	}
+	return ""
+}
+
+// Phones разбирает строку телефонов источника: разделитель — запятая (как в v1
+// Fingerprint), каждое значение нормализуется Phone, мусор выбрасывается.
+func Phones(raw string) []string {
+	parts := strings.Split(raw, ",")
+	out := make([]string, 0, len(parts))
+	for _, p := range parts {
+		if v := Phone(p); v != "" {
+			out = append(out, v)
+		}
+	}
+	return out
+}
+
+// Unique убирает повторы, сохраняя порядок первого вхождения.
+func Unique(ss []string) []string {
+	seen := make(map[string]struct{}, len(ss))
+	out := make([]string, 0, len(ss))
+	for _, s := range ss {
+		if _, ok := seen[s]; ok {
+			continue
+		}
+		seen[s] = struct{}{}
+		out = append(out, s)
+	}
+	return out
+}
+
+// Similarity — нормированное расстояние Левенштейна: 1 - dist/maxLen,
+// по рунам. Выбор v2: формула v1 не восстановлена, сверка на Ф7 в PARITY.
+// Обе пустые строки дают 1.
+func Similarity(a, b string) float64 {
+	ra, rb := []rune(a), []rune(b)
+	maxLen := len(ra)
+	if len(rb) > maxLen {
+		maxLen = len(rb)
+	}
+	if maxLen == 0 {
+		return 1
+	}
+	return 1 - float64(levenshtein(ra, rb))/float64(maxLen)
+}
+
+// levenshtein считает расстояние редактирования по рунам (две строки DP).
+func levenshtein(a, b []rune) int {
+	if len(a) == 0 {
+		return len(b)
+	}
+	if len(b) == 0 {
+		return len(a)
+	}
+	prev := make([]int, len(b)+1)
+	curr := make([]int, len(b)+1)
+	for j := range prev {
+		prev[j] = j
+	}
+	for i := 1; i <= len(a); i++ {
+		curr[0] = i
+		for j := 1; j <= len(b); j++ {
+			cost := 1
+			if a[i-1] == b[j-1] {
+				cost = 0
+			}
+			curr[j] = min3(prev[j]+1, curr[j-1]+1, prev[j-1]+cost)
+		}
+		prev, curr = curr, prev
+	}
+	return prev[len(b)]
+}
+
+// min3 возвращает минимум из трёх значений.
+func min3(a, b, c int) int {
+	m := a
+	if b < m {
+		m = b
+	}
+	if c < m {
+		m = c
+	}
+	return m
+}
+
+// Fingerprint — канонизация R4: firstPhone — лексикографический минимум
+// нормализованных телефонов, поэтому порядок списка не влияет на ключ.
+// Формула хэша — та же, что v1 (FingerprintV1).
+func Fingerprint(name, address string, phones []string) string {
+	first := ""
+	for _, p := range phones {
+		if v := Phone(p); v != "" && (first == "" || v < first) {
+			first = v
+		}
+	}
+	return FingerprintV1(name, address, first)
+}
+
+// FingerprintV1 — формула v1 (RECON §2):
+// hex(sha256(Name(name)+"|"+Address(address)+"|"+Phone(firstPhone))[0:16]),
+// 32 hex-символа. firstPhoneRaw — первый телефон источника (до нормализации).
+//
+// Краевой случай из дизассемблера v1: если склейка состоит только из
+// разделителей «| », хэшируется lower(trimspace(raw-склейка)).
+func FingerprintV1(name, address, firstPhoneRaw string) string {
+	src := strings.Join([]string{Name(name), Address(address), Phone(firstPhoneRaw)}, "|")
+	if strings.Trim(src, "| ") == "" {
+		src = strings.ToLower(strings.TrimSpace(name + "|" + address + "|" + firstPhoneRaw))
+	}
+	sum := sha256.Sum256([]byte(src))
+	return hex.EncodeToString(sum[:16])
+}
+
+// Kind — класс ссылки карточки (RECON §5).
+type Kind int
+
+const (
+	// KindOwn — свой сайт (хост не попал ни в один список).
+	KindOwn Kind = iota
+	// KindBooking — домен сервиса онлайн-записи.
+	KindBooking
+	// KindSocial — соцсеть или мессенджер.
+	KindSocial
+	// KindIgnore — агрегатор/справочник, «своим сайтом» не считается.
+	KindIgnore
+)
+
+// LinkKind классифицирует хост по RECON §5: точное совпадение с доменом ИЛИ
+// суффикс *.{домен}. Приоритет: booking → social → ignore → own.
+func LinkKind(host string, booking, socials, ignoreSite []string) Kind {
+	host = strings.ToLower(strings.TrimSpace(host))
+	switch {
+	case hostMatches(host, booking):
+		return KindBooking
+	case hostMatches(host, socials):
+		return KindSocial
+	case hostMatches(host, ignoreSite):
+		return KindIgnore
+	}
+	return KindOwn
+}
+
+// hostMatches проверяет точное совпадение хоста с доменом или его поддомен.
+func hostMatches(host string, domains []string) bool {
+	for _, d := range domains {
+		d = strings.ToLower(strings.TrimSpace(d))
+		if d == "" {
+			continue
+		}
+		if host == d || strings.HasSuffix(host, "."+d) {
+			return true
+		}
+	}
+	return false
+}
+
+// HostOf извлекает хост из URL по правилам v1 (дизассемблер hostOf):
+// TrimSpace, при отсутствии схемы подставляется http://, хост без порта,
+// нижний регистр, префикс www. отбрасывается. Некорректный URL → "".
+func HostOf(rawURL string) string {
+	s := strings.TrimSpace(rawURL)
+	if s == "" {
+		return ""
+	}
+	if !strings.Contains(s, "://") {
+		s = "http://" + s
+	}
+	u, err := url.Parse(s)
+	if err != nil {
+		return ""
+	}
+	host := strings.ToLower(u.Hostname())
+	return strings.TrimPrefix(host, "www.")
+}
+
+// earthRadiusM — средний радиус Земли в метрах.
+const earthRadiusM = 6371000.0
+
+// DistanceMeters считает расстояние между точками по формуле хаверсина.
+func DistanceMeters(lat1, lon1, lat2, lon2 float64) float64 {
+	const rad = math.Pi / 180
+	phi1, phi2 := lat1*rad, lat2*rad
+	dPhi := (lat2 - lat1) * rad
+	dLambda := (lon2 - lon1) * rad
+
+	sinPhi := math.Sin(dPhi / 2)
+	sinLambda := math.Sin(dLambda / 2)
+	a := sinPhi*sinPhi + math.Cos(phi1)*math.Cos(phi2)*sinLambda*sinLambda
+	return 2 * earthRadiusM * math.Asin(math.Sqrt(a))
+}
+
+// Clean очищает текст сайта (дизассемблер v1 Clean): NBSP, zero-width
+// U+200B..U+200D и BOM → пробел, затем TrimSpace и \s+ → " ".
+func Clean(s string) string {
+	s = strings.Map(cleanSpaceRune, s)
+	s = strings.TrimSpace(s)
+	return spaces.ReplaceAllString(s, " ")
+}
+
+// cleanSpaceRune заменяет невидимые пробельные спецсимволы на обычный пробел.
+func cleanSpaceRune(r rune) rune {
+	switch {
+	case r == '\u00a0', r >= '\u200b' && r <= '\u200d', r == '\ufeff':
+		return ' '
+	}
+	return r
+}
diff --git a/parser/v2/internal/normalize/normalize_test.go b/parser/v2/internal/normalize/normalize_test.go
new file mode 100644
index 0000000..0714fd3
--- /dev/null
+++ b/parser/v2/internal/normalize/normalize_test.go
@@ -0,0 +1,308 @@
+package normalize
+
+import (
+	"math"
+	"slices"
+	"testing"
+)
+
+// TestName проверяет нормализацию имени по RECON §2: регистр, ё→е, кавычки,
+// посимвольная чистка, стоп-слова и схлопывание пробелов.
+func TestName(t *testing.T) {
+	cases := []struct{ in, want string }{
+		{"Шоколад", "шоколад"},
+		{"ООО Ёлка", "елка"},
+		{"  ООО «Ёлка»  ", "елка"},
+		{`Салон "Красоты"`, "салон красоты"},
+		{"ИП Иванов`", "иванов"},
+		{"ЁЛКА", "елка"},
+		{"Салон-2", "салон 2"},
+		{"hello_world", "hello world"},
+		{"ООО ОАО ЗАО ПАО АО ИП НКО ФГУП МУП ГУП", ""},
+		{"ООО Салон ОАО Красоты", "салон красоты"},
+		{"", ""},
+		{"   ", ""},
+	}
+	for _, c := range cases {
+		if got := Name(c.in); got != c.want {
+			t.Errorf("Name(%q) = %q, ожидалось %q", c.in, got, c.want)
+		}
+	}
+}
+
+// TestAddress проверяет нормализацию адреса по RECON §2: 24 пары-синонима
+// удаляются, «Казань» и «Улица» выпадают, офис остаётся.
+func TestAddress(t *testing.T) {
+	cases := []struct{ in, want string }{
+		{"Улица Адоратского, 27, Казань", "адоратского 27"},
+		{"ул. Адоратского, 27", "адоратского 27"},
+		{"ул. Салиха Батыева, 17, офис 1007", "салиха батыева 17 офис 1007"},
+		{"Республика Татарстан, г. Казань, ул. Баумана, д. 5, корп. 2, стр. 1, литер А", "баумана 5 2 1 а"},
+		{"пр. Победы, 10", "победы 10"},
+		{"Набережная реки Казанки, 1", "реки казанки 1"},
+		{"б-р Славы, 1", "славы 1"},
+		{"", ""},
+		{"   ", ""},
+	}
+	for _, c := range cases {
+		if got := Address(c.in); got != c.want {
+			t.Errorf("Address(%q) = %q, ожидалось %q", c.in, got, c.want)
+		}
+	}
+}
+
+// TestAddressPairsAll проверяет, что каждая из 24 пар RECON §2 действительно
+// удаляется: список в брифе должен совпадать с RECON дословно.
+func TestAddressPairsAll(t *testing.T) {
+	pairs := []string{
+		"республика татарстан", "казань", "г.", "ул.", "улица", "пр.", "проспект",
+		"пер.", "переулок", "б-р", "бульвар", "ш.", "шоссе", "наб.", "набережная",
+		"пл.", "площадь", "проезд", "тупик", "аллея", "д.", "корп.", "стр.", "литер",
+	}
+	for _, p := range pairs {
+		in := p + " Ленина, 5"
+		if got := Address(in); got != "ленина 5" {
+			t.Errorf("Address(%q) = %q, ожидалось %q (пара %q не удалена)", in, got, "ленина 5", p)
+		}
+	}
+}
+
+// TestPhone проверяет все ветки нормализации телефона (RECON §2).
+//
+// Вход «7903305239» из брифа — опечатка: ожидаемое там «79033052390» требует
+// лишнего нуля, которого нет во входе. Дизассемблер v1 подтверждает RECON:
+// 10 цифр → «7»+номер, т.е. «77903305239». 10-значный национальный номер
+// 9033052390 даёт ожидаемое «79033052390».
+func TestPhone(t *testing.T) {
+	cases := []struct{ in, want string }{
+		{"89033052390", "79033052390"},
+		{"779625627086", "79625627086"},
+		{"9033052390", "79033052390"},
+		{"7903305239", "77903305239"},
+		{"+7 (903) 305-23-90", "79033052390"},
+		{"8 903 305 23 90", "79033052390"},
+		{"abc", ""},
+		{"", ""},
+		{"812345678901", ""}, // 12 цифр, но не «77»
+		{"790330523901", ""}, // 12 цифр, но не «77»
+	}
+	for _, c := range cases {
+		if got := Phone(c.in); got != c.want {
+			t.Errorf("Phone(%q) = %q, ожидалось %q", c.in, got, c.want)
+		}
+	}
+}
+
+// TestPhones проверяет разбор списка телефонов: разделитель — запятая,
+// пустые и мусорные значения выбрасываются.
+func TestPhones(t *testing.T) {
+	cases := []struct {
+		in   string
+		want []string
+	}{
+		{"79297614777, 79033052390", []string{"79297614777", "79033052390"}},
+		{"89297614777,abc,,89033052390", []string{"79297614777", "79033052390"}},
+		{"abc", nil},
+		{"", nil},
+	}
+	for _, c := range cases {
+		got := Phones(c.in)
+		if len(got) != len(c.want) {
+			t.Errorf("Phones(%q) = %v, ожидалось %v", c.in, got, c.want)
+			continue
+		}
+		if !slices.Equal(got, c.want) {
+			t.Errorf("Phones(%q) = %v, ожидалось %v", c.in, got, c.want)
+		}
+	}
+}
+
+// TestUnique проверяет дедупликацию с сохранением порядка первого вхождения.
+func TestUnique(t *testing.T) {
+	got := Unique([]string{"a", "b", "a", "c", "b"})
+	want := []string{"a", "b", "c"}
+	if !slices.Equal(got, want) {
+		t.Errorf("Unique = %v, ожидалось %v", got, want)
+	}
+	if n := len(Unique(nil)); n != 0 {
+		t.Errorf("len(Unique(nil)) = %d, ожидалось 0", n)
+	}
+}
+
+// TestSimilarity проверяет нормированное расстояние Левенштейна (выбор v2).
+func TestSimilarity(t *testing.T) {
+	cases := []struct {
+		a, b string
+		want float64
+	}{
+		{"шоколад", "шоколад", 1},
+		{"", "", 1},
+		{"", "салон", 0},
+		{"салон", "салун", 0.8},
+		{"ёлка", "елка", 0.75},
+	}
+	for _, c := range cases {
+		if got := Similarity(c.a, c.b); math.Abs(got-c.want) > 1e-9 {
+			t.Errorf("Similarity(%q, %q) = %v, ожидалось %v", c.a, c.b, got, c.want)
+		}
+	}
+}
+
+// TestFingerprintV1 проверяет формулу v1 (RECON §2) на эталонах из БД.
+func TestFingerprintV1(t *testing.T) {
+	cases := []struct{ name, address, phone, want string }{
+		{"Шоколад", "ул. Салиха Батыева, 17, офис 1007", "79172349313", "07642b7cd6593a38a1a1652afbb1a0e0"},
+		{"Aitan Babayeva", "Улица Адоратского, 27, Казань", "79179259436", "bbffa0a86025abcf774df266278ce06f"},
+		{"Aitan Babayeva", "Улица Адоратского, 27, Казань", "79625627086", "56d9860a557fcfc4033118acb23decb5"},
+		{"Аймеди", "село Усады, Счастливая ул., 11", "79297614777", "0b0a903a87c6057684bff5bb6aca2fa5"},
+	}
+	for _, c := range cases {
+		if got := FingerprintV1(c.name, c.address, c.phone); got != c.want {
+			t.Errorf("FingerprintV1(%q, %q, %q) = %q, ожидалось %q", c.name, c.address, c.phone, got, c.want)
+		}
+	}
+}
+
+// TestFingerprintR4 проверяет канонизацию R4: телефон — лексикографический
+// минимум списка, поэтому порядок телефонов не влияет; одиночный телефон
+// даёт тот же ключ, что v1.
+func TestFingerprintR4(t *testing.T) {
+	const name, address = "Аймеди", "село Усады, Счастливая ул., 11"
+	phones := []string{"79297614777", "79033052390"}
+	got := Fingerprint(name, address, phones)
+	if got != "306ef52c224f5b0b059a5277f14ae10c" {
+		t.Errorf("Fingerprint(Аймеди) = %q, ожидалось %q", got, "306ef52c224f5b0b059a5277f14ae10c")
+	}
+	if rev := Fingerprint(name, address, []string{"79033052390", "79297614777"}); rev != got {
+		t.Errorf("порядок телефонов изменил результат: %q != %q", rev, got)
+	}
+	v1 := FingerprintV1(name, address, "79297614777")
+	if v1 != "0b0a903a87c6057684bff5bb6aca2fa5" {
+		t.Fatalf("v1-эталон Аймеди = %q, ожидалось %q", v1, "0b0a903a87c6057684bff5bb6aca2fa5")
+	}
+	if got == v1 {
+		t.Errorf("Fingerprint R4 совпал с v1-эталоном %q, ожидалось отличие", v1)
+	}
+
+	const chocolate = "Шоколад"
+	const chocolateAddress = "ул. Салиха Батыева, 17, офис 1007"
+	if one := Fingerprint(chocolate, chocolateAddress, []string{"79172349313"}); one != "07642b7cd6593a38a1a1652afbb1a0e0" {
+		t.Errorf("Fingerprint(Шоколад) = %q, ожидалось %q", one, "07642b7cd6593a38a1a1652afbb1a0e0")
+	}
+}
+
+// TestFingerprintEmptyFallback проверяет фолбэк v1 для пустой нормализованной
+// склейки (дизассемблер Fingerprint): hash(lower(trimspace(raw-склейка))).
+func TestFingerprintEmptyFallback(t *testing.T) {
+	// Name("ООО") = "", Address("") = "", Phone("") = "" → склейка "||"
+	// состоит из разделителей, поэтому хэшируется lower("ООО||") = "ооо||".
+	got := Fingerprint("ООО", "", []string{""})
+	if want := "798020ecce0dd6cb5e3602d7160cd492"; got != want {
+		t.Errorf("Fingerprint(пустое имя) = %q, ожидалось %q", got, want)
+	}
+}
+
+// Списки доменов — дословно из RECON §5.
+var (
+	bookingDomains = []string{
+		"yclients.com", "yclients.ru", "dikidi.ru", "dikidi.net",
+		"navse360.ru", "beautypro.ru", "sberhealth.ru",
+	}
+	socialDomains = []string{
+		"vk.com", "vk.ru", "t.me", "telegram.me", "wa.me", "whatsapp.com",
+		"max.ru", "instagram.com", "facebook.com", "ok.ru", "youtube.com",
+		"youtu.be", "tiktok.com", "taplink.cc", "linktr.ee",
+	}
+	ignoreDomains = []string{
+		"yclients.com", "yclients.ru", "navse360.ru", "dikidi.ru", "dikidi.net",
+		"beautypro.ru", "vk.com", "vk.ru", "t.me", "telegram.me", "wa.me",
+		"whatsapp.com", "max.ru", "instagram.com", "facebook.com", "ok.ru",
+		"youtube.com", "youtu.be", "tiktok.com", "2gis.ru", "flamp.ru",
+		"yandex.ru", "ya.ru", "google.com", "goo.gl", "zoon.ru", "prodoctorov.ru",
+		"napopravku.ru", "docdoc.ru", "sberhealth.ru", "yell.ru", "otzovik.com",
+		"avito.ru", "youla.ru", "taplink.cc", "linktr.ee", "link.2gis.ru",
+		"rubri.co", "mydash.ru", "spr.ru", "orgpage.ru", "orgportal.ru",
+		"wikimapia.org", "wikipedia.org", "tripadvisor.ru", "tripadvisor.com",
+		"hh.ru", "rabota.ru", "dzen.ru", "mail.ru", "livejournal.com",
+		"pinterest.com", "tumblr.com", "viber.com", "telegram.org", "medportal.ru",
+		"kp.ru", "ria.ru", "rbc.ru", "whocalls.me", "spravportal.ru",
+		"zvonili.com", "kto-zvonil.com", "phonebook.ru", "telpoisk.ru", "nums.ru",
+	}
+)
+
+// TestLinkKind проверяет классификацию хоста по RECON §5: точное совпадение
+// или суффикс *.{домен}; приоритет booking → social → ignore → own.
+func TestLinkKind(t *testing.T) {
+	cases := []struct {
+		host string
+		want Kind
+	}{
+		{"yclients.com", KindBooking},
+		{"foo.yclients.com", KindBooking},
+		{"sberhealth.ru", KindBooking}, // есть и в booking, и в ignore — booking приоритетнее
+		{"vk.com", KindSocial},
+		{"VK.COM", KindSocial},
+		{"t.me", KindSocial},
+		{"2gis.ru", KindIgnore},
+		{"zoon.ru", KindIgnore},
+		{"my-salon-kzn.ru", KindOwn},
+		{"notyclients.com", KindOwn},
+		{"yclients.com.evil.ru", KindOwn},
+		{"", KindOwn},
+	}
+	for _, c := range cases {
+		if got := LinkKind(c.host, bookingDomains, socialDomains, ignoreDomains); got != c.want {
+			t.Errorf("LinkKind(%q) = %v, ожидалось %v", c.host, got, c.want)
+		}
+	}
+}
+
+// TestHostOf проверяет извлечение хоста из URL по правилам v1: подстановка
+// схемы, без пути/порта, нижний регистр, срез префикса www.
+func TestHostOf(t *testing.T) {
+	cases := []struct{ in, want string }{
+		{"https://foo.yclients.com/path?x=1#frag", "foo.yclients.com"},
+		{"https://VK.COM", "vk.com"},
+		{"http://example.com:8443/x", "example.com"},
+		{"https://yclients.com", "yclients.com"},
+		{"vk.com/path", "vk.com"},
+		{"https://www.yclients.com/x", "yclients.com"},
+		{"www.vk.com", "vk.com"},
+		{"", ""},
+		{"not a url", ""},
+	}
+	for _, c := range cases {
+		if got := HostOf(c.in); got != c.want {
+			t.Errorf("HostOf(%q) = %q, ожидалось %q", c.in, got, c.want)
+		}
+	}
+}
+
+// TestDistanceMeters проверяет хаверсин: нулевая дистанция для одной точки и
+// ~40 м при разнице широты 0.00036°.
+func TestDistanceMeters(t *testing.T) {
+	if d := DistanceMeters(55.75, 49.10, 55.75, 49.10); d != 0 {
+		t.Errorf("DistanceMeters(та же точка) = %v, ожидалось 0", d)
+	}
+	d := DistanceMeters(55.75, 49.10, 55.75036, 49.10)
+	if math.Abs(d-40) > 1 {
+		t.Errorf("DistanceMeters(+0.00036°) = %v, ожидалось ~40 м", d)
+	}
+}
+
+// TestClean проверяет очистку текста сайтов (дизассемблер v1 Clean):
+// NBSP/zero-width/BOM → пробел, TrimSpace, \s+ → " ".
+func TestClean(t *testing.T) {
+	cases := []struct{ in, want string }{
+		{"  a\tb\nc  ", "a b c"},
+		{"a\u00a0b", "a b"},
+		{"a\u200bb", "a b"},
+		{"\ufeff x \ufeff", "x"},
+		{"", ""},
+	}
+	for _, c := range cases {
+		if got := Clean(c.in); got != c.want {
+			t.Errorf("Clean(%q) = %q, ожидалось %q", c.in, got, c.want)
+		}
+	}
+}

