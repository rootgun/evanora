## Commits
6c66915 fix(v2): FingerprintV1 ╨▒╨╡╨╖ ╤ä╨╛╨╗╨▒╤ì╨║╨░ + R4-╤ü╨╡╨╝╨░╨╜╤é╨╕╨║╨░ (╤Ç╨╡╨▓╤î╤Ä Task 3)

## Stat
 parser/v2/internal/normalize/normalize.go      | 14 ++++-------
 parser/v2/internal/normalize/normalize_test.go | 35 +++++++++++++++++++-------
 2 files changed, 31 insertions(+), 18 deletions(-)

## Diff
diff --git a/parser/v2/internal/normalize/normalize.go b/parser/v2/internal/normalize/normalize.go
index fe68f30..8145987 100644
--- a/parser/v2/internal/normalize/normalize.go
+++ b/parser/v2/internal/normalize/normalize.go
@@ -203,44 +203,40 @@ func min3(a, b, c int) int {
 	m := a
 	if b < m {
 		m = b
 	}
 	if c < m {
 		m = c
 	}
 	return m
 }
 
-// Fingerprint — канонизация R4: firstPhone — лексикографический минимум
-// нормализованных телефонов, поэтому порядок списка не влияет на ключ.
+// Fingerprint — канонизация R4: firstPhone — лексикографический минимум по
+// нормализованным телефонам (входные телефоны прогоняются через Phone;
+// V2-SPEC §4), поэтому ни формат, ни порядок списка не влияют на ключ.
 // Формула хэша — та же, что v1 (FingerprintV1).
 func Fingerprint(name, address string, phones []string) string {
 	first := ""
 	for _, p := range phones {
 		if v := Phone(p); v != "" && (first == "" || v < first) {
 			first = v
 		}
 	}
 	return FingerprintV1(name, address, first)
 }
 
-// FingerprintV1 — формула v1 (RECON §2):
+// FingerprintV1 — формула v1 (RECON §2) без фолбэков:
 // hex(sha256(Name(name)+"|"+Address(address)+"|"+Phone(firstPhone))[0:16]),
 // 32 hex-символа. firstPhoneRaw — первый телефон источника (до нормализации).
-//
-// Краевой случай из дизассемблера v1: если склейка состоит только из
-// разделителей «| », хэшируется lower(trimspace(raw-склейка)).
+// Вырожденный вход (все части пусты) даёт sha256("||") — детерминированно.
 func FingerprintV1(name, address, firstPhoneRaw string) string {
 	src := strings.Join([]string{Name(name), Address(address), Phone(firstPhoneRaw)}, "|")
-	if strings.Trim(src, "| ") == "" {
-		src = strings.ToLower(strings.TrimSpace(name + "|" + address + "|" + firstPhoneRaw))
-	}
 	sum := sha256.Sum256([]byte(src))
 	return hex.EncodeToString(sum[:16])
 }
 
 // Kind — класс ссылки карточки (RECON §5).
 type Kind int
 
 const (
 	// KindOwn — свой сайт (хост не попал ни в один список).
 	KindOwn Kind = iota
diff --git a/parser/v2/internal/normalize/normalize_test.go b/parser/v2/internal/normalize/normalize_test.go
index 0714fd3..4ab5d96 100644
--- a/parser/v2/internal/normalize/normalize_test.go
+++ b/parser/v2/internal/normalize/normalize_test.go
@@ -157,26 +157,28 @@ func TestFingerprintV1(t *testing.T) {
 		{"Аймеди", "село Усады, Счастливая ул., 11", "79297614777", "0b0a903a87c6057684bff5bb6aca2fa5"},
 	}
 	for _, c := range cases {
 		if got := FingerprintV1(c.name, c.address, c.phone); got != c.want {
 			t.Errorf("FingerprintV1(%q, %q, %q) = %q, ожидалось %q", c.name, c.address, c.phone, got, c.want)
 		}
 	}
 }
 
 // TestFingerprintR4 проверяет канонизацию R4: телефон — лексикографический
-// минимум списка, поэтому порядок телефонов не влияет; одиночный телефон
-// даёт тот же ключ, что v1.
+// минимум нормализованных телефонов, поэтому ни порядок, ни формат не влияют;
+// одиночный телефон даёт тот же ключ, что v1.
 func TestFingerprintR4(t *testing.T) {
 	const name, address = "Аймеди", "село Усады, Счастливая ул., 11"
 	phones := []string{"79297614777", "79033052390"}
 	got := Fingerprint(name, address, phones)
+	// R4-ключ вычислен по формуле, не из эталонной БД (min нормализованных
+	// телефонов = «79033052390»).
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
@@ -184,28 +186,43 @@ func TestFingerprintR4(t *testing.T) {
 		t.Errorf("Fingerprint R4 совпал с v1-эталоном %q, ожидалось отличие", v1)
 	}
 
 	const chocolate = "Шоколад"
 	const chocolateAddress = "ул. Салиха Батыева, 17, офис 1007"
 	if one := Fingerprint(chocolate, chocolateAddress, []string{"79172349313"}); one != "07642b7cd6593a38a1a1652afbb1a0e0" {
 		t.Errorf("Fingerprint(Шоколад) = %q, ожидалось %q", one, "07642b7cd6593a38a1a1652afbb1a0e0")
 	}
 }
 
-// TestFingerprintEmptyFallback проверяет фолбэк v1 для пустой нормализованной
-// склейки (дизассемблер Fingerprint): hash(lower(trimspace(raw-склейка))).
-func TestFingerprintEmptyFallback(t *testing.T) {
-	// Name("ООО") = "", Address("") = "", Phone("") = "" → склейка "||"
-	// состоит из разделителей, поэтому хэшируется lower("ООО||") = "ооо||".
+// TestFingerprintR4MixedFormats проверяет, что Fingerprint нормализует телефоны
+// внутри (V2-SPEC §4): ключ инвариантен к формату и порядку, минимум берётся
+// по нормализованным значениям.
+func TestFingerprintR4MixedFormats(t *testing.T) {
+	const name, address = "Aitan Babayeva", "Улица Адоратского, 27, Казань"
+	mixed := Fingerprint(name, address, []string{"779625627086", "89033052390"})
+	normalized := Fingerprint(name, address, []string{"79033052390", "79625627086"})
+	if mixed != normalized {
+		t.Errorf("формат/порядок телефонов изменил результат: %q != %q", mixed, normalized)
+	}
+	// Минимальный нормализованный телефон — «79033052390».
+	if want := FingerprintV1(name, address, "79033052390"); mixed != want {
+		t.Errorf("Fingerprint = %q, ожидался ключ от min-телефона %q", mixed, want)
+	}
+}
+
+// TestFingerprintDegenerate проверяет вырожденный вход: все части пусты →
+// склейка «||», хэш считается по формуле без фолбэков (RECON §2).
+func TestFingerprintDegenerate(t *testing.T) {
+	// hex(sha256("||")[:16]) — вычислено по формуле, не из эталонной БД.
 	got := Fingerprint("ООО", "", []string{""})
-	if want := "798020ecce0dd6cb5e3602d7160cd492"; got != want {
-		t.Errorf("Fingerprint(пустое имя) = %q, ожидалось %q", got, want)
+	if want := "565d240f5343e625ae579a4d45a770f1"; got != want {
+		t.Errorf("Fingerprint(пустые части) = %q, ожидалось %q", got, want)
 	}
 }
 
 // Списки доменов — дословно из RECON §5.
 var (
 	bookingDomains = []string{
 		"yclients.com", "yclients.ru", "dikidi.ru", "dikidi.net",
 		"navse360.ru", "beautypro.ru", "sberhealth.ru",
 	}
 	socialDomains = []string{

