package verify

import (
	"regexp"
	"strings"
	"testing"
)

// Эталонные строки — RECON §1 (site_checks.query) / V2-SPEC §11a, вшиты
// в тест независимо от реализации; эталонная БД v1 не читается.

// TestQuery — формат query `"{name} {+7 XXX XXX-XX-XX}"`: телефон —
// лексикографический минимум списка (sortedPhones[0], R4/§11a), формат
// FormatPhone; без телефона — только имя.
func TestQuery(t *testing.T) {
	cases := []struct {
		name   string
		title  string
		phones []string
		want   string
	}{
		{"эталон RECON §1", "Межрегиональный клинико-диагностический центр",
			[]string{"78432911016", "78432911023", "78432911024"},
			"Межрегиональный клинико-диагностический центр +7 843 291-10-16"},
		{"перестановка телефонов не меняет минимум (R4)", "X",
			[]string{"78432911024", "78432911016", "78432911023"},
			"X +7 843 291-10-16"},
		{"один телефон", "Salon", []string{"78432111111"}, "Salon +7 843 211-11-11"},
		{"без телефона — только имя", "X", nil, "X"},
		{"пустой список — только имя", "X", []string{}, "X"},
		{"сырые телефоны: пустой элемент и форматы нормализуются (§4)", "X",
			[]string{"", "+7 (843) 291-10-16", "78432911023"},
			"X +7 843 291-10-16"},
		{"восьмёрка и плюс-формат дают один минимум", "X",
			[]string{"88432911023", "+7 (843) 291-10-16"},
			"X +7 843 291-10-16"},
		{"одни мусорные элементы — только имя", "X",
			[]string{"", "abc"}, "X"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Query(c.title, c.phones); got != c.want {
				t.Errorf("Query(%q, %v) = %q, ожидалось %q", c.title, c.phones, got, c.want)
			}
		})
	}
}

// TestFormatPhone — формат "7XXXXXXXXXX" → "+7 XXX XXX-XX-XX"; всё, что не
// 11 цифр с ведущей «7», даёт пустую строку.
func TestFormatPhone(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"эталон брифа", "78432911016", "+7 843 291-10-16"},
		{"буквы — пусто", "abc", ""},
		{"10 цифр — пусто", "7843291101", ""},
		{"12 цифр — пусто", "784329110161", ""},
		{"восьмёрка — пусто", "88432911016", ""},
		{"пустая строка — пусто", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := FormatPhone(c.in); got != c.want {
				t.Errorf("FormatPhone(%q) = %q, ожидалось %q", c.in, got, c.want)
			}
		})
	}
}

// Тестовые векторы SHA-256 (RFC 6234 / FIPS 180): etalon — hex(sha256(s)[:16]),
// 32 hex-символа (R1). Значения вычислены независимо от реализации.
var keyVectors = []struct {
	in   string
	want string
}{
	{"", "e3b0c44298fc1c149afbf4c8996fb924"},
	{"a", "ca978112ca1bbdcafac231b39a23dc4d"},
}

// TestKey — длина 32 hex-символа, совпадение с векторами SHA-256,
// стабильность (повторный вызов — тот же результат).
func TestKey(t *testing.T) {
	hexRe := regexp.MustCompile(`^[0-9a-f]{32}$`)
	for _, v := range keyVectors {
		got := Key(v.in)
		if got != v.want {
			t.Errorf("Key(%q) = %q, ожидалось %q", v.in, got, v.want)
		}
		if !hexRe.MatchString(got) {
			t.Errorf("Key(%q) = %q — не 32 hex-символа", v.in, got)
		}
		if again := Key(v.in); again != got {
			t.Errorf("Key(%q) нестабилен: %q и %q", v.in, got, again)
		}
	}
	// Разные входы дают разные ключи.
	if Key("") == Key("a") {
		t.Error("Key(\"\") == Key(\"a\") — коллизия на разных входах")
	}
	// Кириллица тоже даёт 32 hex-символа.
	if got := Key("Межрегиональный клинико-диагностический центр +7 843 291-10-16"); len(got) != 32 || !hexRe.MatchString(got) {
		t.Errorf("Key(кириллица) = %q — не 32 hex-символа", got)
	}
	// Hex в нижнем регистре.
	if got := Key("x"); got != strings.ToLower(got) {
		t.Errorf("Key не в нижнем регистре hex: %q", got)
	}
}
