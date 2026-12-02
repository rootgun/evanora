// Package normalize — чистые нормализаторы полей v1 и канонизация ключей
// идемпотентности v2.
//
// Формулы Name/Address/Phone/Fingerprint восстановлены из бинарника v1
// (RECON §2, дизассемблировано), классификация ссылок — RECON §5. Пакет не
// выполняет I/O и не зависит от других пакетов проекта.
package normalize

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

var (
	// nonDigit — \D+ из v1 Phone: всё, кроме ASCII-цифр.
	nonDigit = regexp.MustCompile(`\D+`)
	// spaces — \s+ из v1 Name/Address/Clean.
	spaces = regexp.MustCompile(`\s+`)
)

// nameStopWords — стоп-слова Name (слайс из бинарника v1, RECON §2).
var nameStopWords = map[string]struct{}{
	"ооо":  {},
	"оао":  {},
	"зао":  {},
	"пао":  {},
	"ао":   {},
	"ип":   {},
	"нко":  {},
	"фгуп": {},
	"муп":  {},
	"гуп":  {},
}

// nameQuotesReplacer заменяет кавычки на пробел до посимвольной чистки.
var nameQuotesReplacer = strings.NewReplacer(
	"«", " ",
	"»", " ",
	`"`, " ",
	"'", " ",
	"`", " ",
)

// addressPairs — 24 пары-синонима Address (RECON §2), каждая → " ".
var addressPairs = []string{
	"республика татарстан", "казань", "г.", "ул.", "улица", "пр.",
	"проспект", "пер.", "переулок", "б-р", "бульвар", "ш.", "шоссе",
	"наб.", "набережная", "пл.", "площадь", "проезд", "тупик", "аллея",
	"д.", "корп.", "стр.", "литер",
}

// addressReplacer — один Replacer на все пары (порядок как в RECON §2).
var addressReplacer = newReplacer(addressPairs, " ")

// newReplacer строит strings.Replacer: каждый элемент old заменяется на repl.
func newReplacer(old []string, repl string) *strings.Replacer {
	pairs := make([]string, 0, len(old)*2)
	for _, s := range old {
		pairs = append(pairs, s, repl)
	}
	return strings.NewReplacer(pairs...)
}

// Name нормализует имя по формуле v1 (RECON §2):
// TrimSpace → lower → ё→е → кавычки → пробел → не-буква/цифра → пробел →
// Fields → удалить стоп-слова → Join → \s+ → " ".
func Name(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "ё", "е")
	s = nameQuotesReplacer.Replace(s)
	s = keepLettersDigits(s)

	fields := strings.Fields(s)
	words := make([]string, 0, len(fields))
	for _, f := range fields {
		if _, stop := nameStopWords[f]; stop {
			continue
		}
		words = append(words, f)
	}
	return spaces.ReplaceAllString(strings.Join(words, " "), " ")
}

// Address нормализует адрес по формуле v1 (RECON §2): как Name, но перед
// посимвольной чисткой 24 пары-синонима заменяются пробелом, стоп-слов нет.
func Address(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "ё", "е")
	s = addressReplacer.Replace(s)
	s = keepLettersDigits(s)
	return spaces.ReplaceAllString(strings.TrimSpace(s), " ")
}

// keepLettersDigits оставляет буквы и цифры Unicode, остальное меняет на
// пробел (посимвольная чистка v1).
func keepLettersDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return b.String()
}

// Phone нормализует телефон по формуле v1 (RECON §2): \D+ → ""; 11 цифр с
// первой 7|8 → «7»+хвост10; 12 цифр и первые «77» → срез первой «7»;
// 10 цифр → «7»+номер; иначе пустая строка.
func Phone(s string) string {
	d := nonDigit.ReplaceAllString(s, "")
	switch {
	case len(d) == 11 && (d[0] == '7' || d[0] == '8'):
		return "7" + d[1:]
	case len(d) == 12 && strings.HasPrefix(d, "77"):
		return d[1:]
	case len(d) == 10:
		return "7" + d
	}
	return ""
}

// Phones разбирает строку телефонов источника: разделитель — запятая (как в v1
// Fingerprint), каждое значение нормализуется Phone, мусор выбрасывается.
func Phones(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := Phone(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// Unique убирает повторы, сохраняя порядок первого вхождения.
func Unique(ss []string) []string {
	seen := make(map[string]struct{}, len(ss))
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// Similarity — нормированное расстояние Левенштейна: 1 - dist/maxLen,
// по рунам. Выбор v2: формула v1 не восстановлена, сверка на Ф7 в PARITY.
// Обе пустые строки дают 1.
func Similarity(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	maxLen := len(ra)
	if len(rb) > maxLen {
		maxLen = len(rb)
	}
	if maxLen == 0 {
		return 1
	}
	return 1 - float64(levenshtein(ra, rb))/float64(maxLen)
}

// levenshtein считает расстояние редактирования по рунам (две строки DP).
func levenshtein(a, b []rune) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			curr[j] = min3(prev[j]+1, curr[j-1]+1, prev[j-1]+cost)
		}
		prev, curr = curr, prev
	}
	return prev[len(b)]
}

// min3 возвращает минимум из трёх значений.
func min3(a, b, c int) int {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}

// Fingerprint — канонизация R4 (V2-SPEC §4): список телефонов сначала
// склеивается запятой и разбирается Phones — элемент списка может сам быть
// «tel1, tel2» (источник отдаёт телефоны одной строкой, §4:
// phones := normalize.Phones(org.phones)). Первый телефон —
// лексикографический минимум по нормализованным номерам, поэтому ни формат,
// ни порядок списка не влияют на ключ. Формула хэша — та же, что v1
// (FingerprintV1).
func Fingerprint(name, address string, phones []string) string {
	first := ""
	for _, v := range Phones(strings.Join(phones, ",")) {
		if first == "" || v < first {
			first = v
		}
	}
	return FingerprintV1(name, address, first)
}

// FingerprintV1 — формула v1 (RECON §2) без фолбэков:
// hex(sha256(Name(name)+"|"+Address(address)+"|"+Phone(firstPhone))[0:16]),
// 32 hex-символа. firstPhoneRaw — первый телефон источника (до нормализации).
// Вырожденный вход (все части пусты) даёт sha256("||") — детерминированно.
func FingerprintV1(name, address, firstPhoneRaw string) string {
	src := strings.Join([]string{Name(name), Address(address), Phone(firstPhoneRaw)}, "|")
	sum := sha256.Sum256([]byte(src))
	return hex.EncodeToString(sum[:16])
}

// Kind — класс ссылки карточки (RECON §5).
type Kind int

const (
	// KindOwn — свой сайт (хост не попал ни в один список).
	KindOwn Kind = iota
	// KindBooking — домен сервиса онлайн-записи.
	KindBooking
	// KindSocial — соцсеть или мессенджер.
	KindSocial
	// KindIgnore — агрегатор/справочник, «своим сайтом» не считается.
	KindIgnore
)

// LinkKind классифицирует хост по RECON §5: точное совпадение с доменом ИЛИ
// суффикс *.{домен}. Приоритет: пустой хост → ignore, затем booking → social →
// ignore → own. Пустой хост — не «свой сайт» (M7).
func LinkKind(host string, booking, socials, ignoreSite []string) Kind {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return KindIgnore
	}
	switch {
	case hostMatches(host, booking):
		return KindBooking
	case hostMatches(host, socials):
		return KindSocial
	case hostMatches(host, ignoreSite):
		return KindIgnore
	}
	return KindOwn
}

// hostMatches проверяет точное совпадение хоста с доменом или его поддомен.
func hostMatches(host string, domains []string) bool {
	for _, d := range domains {
		d = strings.ToLower(strings.TrimSpace(d))
		if d == "" {
			continue
		}
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

// ClassifyURLs: siteURL — первый URL с хостом KindOwn; socials — KindSocial;
// bookings — KindBooking (в порядке входа, Unique). KindIgnore и пустые хосты
// отбрасываются. «Свой сайт» = первый хост НЕ из списков (RECON §5).
// Именованные результаты из брифа (socials, bookings) совпали бы по имени с
// параметром socials — в Go это одна область видимости, поэтому результаты
// безымянные; типы вызова не меняются.
func ClassifyURLs(rawURLs []string, booking, socials, ignoreSite []string) (string, []string, []string) {
	var site string
	var socialRaw, bookingRaw []string
	for _, raw := range rawURLs {
		host := HostOf(raw)
		if host == "" {
			continue
		}
		switch LinkKind(host, booking, socials, ignoreSite) {
		case KindOwn:
			if site == "" {
				site = raw
			}
		case KindSocial:
			socialRaw = append(socialRaw, raw)
		case KindBooking:
			bookingRaw = append(bookingRaw, raw)
		}
	}
	var socialOut, bookingOut []string
	if len(socialRaw) > 0 {
		socialOut = Unique(socialRaw)
	}
	if len(bookingRaw) > 0 {
		bookingOut = Unique(bookingRaw)
	}
	return site, socialOut, bookingOut
}

// HostOf извлекает хост из URL по правилам v1 (дизассемблер hostOf):
// TrimSpace, при отсутствии схемы подставляется http://, хост без порта,
// нижний регистр, префикс www. отбрасывается. Некорректный URL → "".
func HostOf(rawURL string) string {
	s := strings.TrimSpace(rawURL)
	if s == "" {
		return ""
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	return strings.TrimPrefix(host, "www.")
}

// earthRadiusM — средний радиус Земли в метрах.
const earthRadiusM = 6371000.0

// DistanceMeters считает расстояние между точками по формуле хаверсина.
func DistanceMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const rad = math.Pi / 180
	phi1, phi2 := lat1*rad, lat2*rad
	dPhi := (lat2 - lat1) * rad
	dLambda := (lon2 - lon1) * rad

	sinPhi := math.Sin(dPhi / 2)
	sinLambda := math.Sin(dLambda / 2)
	a := sinPhi*sinPhi + math.Cos(phi1)*math.Cos(phi2)*sinLambda*sinLambda
	return 2 * earthRadiusM * math.Asin(math.Sqrt(a))
}

// Clean очищает текст сайта (дизассемблер v1 Clean): NBSP, zero-width
// U+200B..U+200D и BOM → пробел, затем TrimSpace и \s+ → " ".
func Clean(s string) string {
	s = strings.Map(cleanSpaceRune, s)
	s = strings.TrimSpace(s)
	return spaces.ReplaceAllString(s, " ")
}

// cleanSpaceRune заменяет невидимые пробельные спецсимволы на обычный пробел.
func cleanSpaceRune(r rune) rune {
	switch {
	case r == '\u00a0', r >= '\u200b' && r <= '\u200d', r == '\ufeff':
		return ' '
	}
	return r
}
