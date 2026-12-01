package dedup

import "testing"

// Фикстуры Ф2: реальные карточки Шоколад (2ГИС) и Аймеди (Яндекс).
const (
	chocolateName    = "Шоколад"
	chocolateAddress = "ул. Салиха Батыева, 17, офис 1007"
	aimediName       = "Аймеди"
	aimediAddress    = "село Усады, Счастливая ул., 11"
)

// TestEntityKeyChocolate проверяет ключ ЭКО на фикстуре Шоколада: значение
// совпадает с эталоном v1 (FingerprintV1).
func TestEntityKeyChocolate(t *testing.T) {
	got := EntityKey(chocolateName, chocolateAddress, []string{"79172349313"})
	if got != "07642b7cd6593a38a1a1652afbb1a0e0" {
		t.Errorf("EntityKey(Шоколад) = %q, ожидалось %q",
			got, "07642b7cd6593a38a1a1652afbb1a0e0")
	}
}

// TestEntityKeyPhoneOrderAgnostic проверяет R4: перестановка телефонов в
// списке не меняет ключ (первый телефон — лексикографический минимум).
func TestEntityKeyPhoneOrderAgnostic(t *testing.T) {
	phones := []string{"79297614777", "79033052390"}
	want := EntityKey(aimediName, aimediAddress, phones)
	if want == "" {
		t.Fatal("EntityKey вернул пустой ключ")
	}
	if rev := EntityKey(aimediName, aimediAddress,
		[]string{"79033052390", "79297614777"}); rev != want {
		t.Errorf("EntityKey при перестановке телефонов = %q, ожидалось %q", rev, want)
	}
}

// TestEntityKeyCommaElement проверяет §4 через dedup: элемент списка
// телефонов «tel1, tel2» (источник отдаёт телефоны одной строкой) даёт тот
// же ключ, что два раздельных элемента — dedup делегирует
// normalize.Fingerprint, отдельной логики здесь нет и быть не должно.
func TestEntityKeyCommaElement(t *testing.T) {
	joined := EntityKey(aimediName, aimediAddress, []string{"79297614777, 79033052390"})
	split := EntityKey(aimediName, aimediAddress, []string{"79297614777", "79033052390"})
	if joined == "" {
		t.Fatal("EntityKey вернул пустой ключ для элемента «tel1, tel2»")
	}
	if joined != split {
		t.Errorf("EntityKey от элемента «tel1, tel2» = %q, от двух элементов = %q",
			joined, split)
	}
}
