## Commits
4323b80 feat(v2): dedup ΓÇö fingerprint-╨║╨╗╤Ä╤ç ╤ü╤â╤ë╨╜╨╛╤ü╤é╨╕ (R4)
ec98184 feat(v2): score.Load ΓÇö ╨▓╨╡╤ü╨░ score.yaml ╨┐╨╛ ╨╕╨╝╨╡╨╜╨╕
ec531b3 feat(v2): threshold.Pass ΓÇö ╨╡╨┤╨╕╨╜╤ï╨╣ ╨┐╨╛╤Ç╨╛╨│ R5

## Stat
 parser/v2/internal/dedup/dedup.go              |  13 ++
 parser/v2/internal/dedup/dedup_test.go         |  35 ++++++
 parser/v2/internal/score/score.go              | 118 +++++++++++++++++++
 parser/v2/internal/score/score_test.go         | 157 +++++++++++++++++++++++++
 parser/v2/internal/threshold/threshold.go      |  28 +++++
 parser/v2/internal/threshold/threshold_test.go |  64 ++++++++++
 6 files changed, 415 insertions(+)

## Diff
diff --git a/parser/v2/internal/dedup/dedup.go b/parser/v2/internal/dedup/dedup.go
new file mode 100644
index 0000000..7de57a8
--- /dev/null
+++ b/parser/v2/internal/dedup/dedup.go
@@ -0,0 +1,13 @@
+// Package dedup — ключ идемпотентности сущности для дедупликации (R4,
+// V2-SPEC §10). Отдельный пакет ради границы: Ф2 зависит только от
+// normalize.Fingerprint, других функций дедупликации в Ф2 нет.
+package dedup
+
+import "evanora/parser/v2/internal/normalize"
+
+// EntityKey возвращает fingerprint-ключ сущности: normalize.Fingerprint.
+// Порядок и формат телефонов на ключ не влияют (R4): первый телефон —
+// лексикографический минимум по нормализованным номерам.
+func EntityKey(name, address string, phones []string) string {
+	return normalize.Fingerprint(name, address, phones)
+}
diff --git a/parser/v2/internal/dedup/dedup_test.go b/parser/v2/internal/dedup/dedup_test.go
new file mode 100644
index 0000000..bff7011
--- /dev/null
+++ b/parser/v2/internal/dedup/dedup_test.go
@@ -0,0 +1,35 @@
+package dedup
+
+import "testing"
+
+// Фикстуры Ф2: реальные карточки Шоколад (2ГИС) и Аймеди (Яндекс).
+const (
+	chocolateName    = "Шоколад"
+	chocolateAddress = "ул. Салиха Батыева, 17, офис 1007"
+	aimediName       = "Аймеди"
+	aimediAddress    = "село Усады, Счастливая ул., 11"
+)
+
+// TestEntityKeyChocolate проверяет ключ ЭКО на фикстуре Шоколада: значение
+// совпадает с эталоном v1 (FingerprintV1).
+func TestEntityKeyChocolate(t *testing.T) {
+	got := EntityKey(chocolateName, chocolateAddress, []string{"79172349313"})
+	if got != "07642b7cd6593a38a1a1652afbb1a0e0" {
+		t.Errorf("EntityKey(Шоколад) = %q, ожидалось %q",
+			got, "07642b7cd6593a38a1a1652afbb1a0e0")
+	}
+}
+
+// TestEntityKeyPhoneOrderAgnostic проверяет R4: перестановка телефонов в
+// списке не меняет ключ (первый телефон — лексикографический минимум).
+func TestEntityKeyPhoneOrderAgnostic(t *testing.T) {
+	phones := []string{"79297614777", "79033052390"}
+	want := EntityKey(aimediName, aimediAddress, phones)
+	if want == "" {
+		t.Fatal("EntityKey вернул пустой ключ")
+	}
+	if rev := EntityKey(aimediName, aimediAddress,
+		[]string{"79033052390", "79297614777"}); rev != want {
+		t.Errorf("EntityKey при перестановке телефонов = %q, ожидалось %q", rev, want)
+	}
+}
diff --git a/parser/v2/internal/score/score.go b/parser/v2/internal/score/score.go
new file mode 100644
index 0000000..58a302f
--- /dev/null
+++ b/parser/v2/internal/score/score.go
@@ -0,0 +1,118 @@
+// Package score — чтение score.yaml: веса признаков, множитель no_own_site,
+// scale, пороги work/queue и значения ниш (V2-SPEC §6, R2).
+//
+// Ничего не хардкодится: все значения берутся из файла, признак, которого нет
+// в features, получает вес 0 (Spec.Weight). Load возвращает предупреждения
+// о неполных секциях — их выводит вызывающий код один раз при старте,
+// включая предупреждение о пустой niches (один раз, не на каждый лид).
+package score
+
+import (
+	"fmt"
+	"os"
+
+	"gopkg.in/yaml.v3"
+)
+
+// Spec — разобранный score.yaml. Features — вес по имени признака;Niches —
+// ниша → 0..1 по среднему чеку; NichesEmpty фиксирует пустую секцию niches.
+type Spec struct {
+	Features    map[string]float64 // вес по имени признака
+	Multiplier  float64            // multiplier.no_own_site
+	Scale       float64
+	Work, Queue float64 // thresholds: итог ≥Work — в работу, ≥Queue — очередь
+	Niches      map[string]float64
+	NichesEmpty bool
+}
+
+// featureYAML — элемент features: имя признака → {weight}.
+type featureYAML struct {
+	Weight *float64 `yaml:"weight"`
+}
+
+// rawSpec — YAML-схема score.yaml; указатели отличают отсутствующий ключ
+// от нулевого значения.
+type rawSpec struct {
+	Features   map[string]featureYAML `yaml:"features"`
+	Multiplier struct {
+		NoOwnSite *float64 `yaml:"no_own_site"`
+	} `yaml:"multiplier"`
+	Scale      *float64 `yaml:"scale"`
+	Thresholds struct {
+		Work  *float64 `yaml:"work"`
+		Queue *float64 `yaml:"queue"`
+	} `yaml:"thresholds"`
+	Niches map[string]float64 `yaml:"niches"`
+}
+
+// Load читает score.yaml по пути path и возвращает спецификацию и список
+// предупреждений о неполных секциях (§6: thresholds, features, niches,
+// множитель, scale). Отсутствующий multiplier/scale считается нейтральной 1
+// — с предупреждением; отсутствующие пороги остаются нулями.
+func Load(path string) (*Spec, []string, error) {
+	data, err := os.ReadFile(path)
+	if err != nil {
+		return nil, nil, fmt.Errorf("score: чтение %s: %w", path, err)
+	}
+	raw := rawSpec{}
+	if err := yaml.Unmarshal(data, &raw); err != nil {
+		return nil, nil, fmt.Errorf("score: разбор %s: %w", path, err)
+	}
+
+	spec := &Spec{
+		Features:    make(map[string]float64, len(raw.Features)),
+		Niches:      make(map[string]float64, len(raw.Niches)),
+		NichesEmpty: len(raw.Niches) == 0,
+	}
+	for name, f := range raw.Features {
+		if f.Weight != nil {
+			spec.Features[name] = *f.Weight
+		}
+	}
+	spec.Multiplier = 1
+	if raw.Multiplier.NoOwnSite != nil {
+		spec.Multiplier = *raw.Multiplier.NoOwnSite
+	}
+	spec.Scale = 1
+	if raw.Scale != nil {
+		spec.Scale = *raw.Scale
+	}
+	if raw.Thresholds.Work != nil {
+		spec.Work = *raw.Thresholds.Work
+	}
+	if raw.Thresholds.Queue != nil {
+		spec.Queue = *raw.Thresholds.Queue
+	}
+	for niche, v := range raw.Niches {
+		spec.Niches[niche] = v
+	}
+	return spec, raw.warnings(), nil
+}
+
+// Weight возвращает вес признака по имени; признака нет в features → 0,
+// без ошибки (§6).
+func (s *Spec) Weight(name string) float64 {
+	return s.Features[name]
+}
+
+// warnings перечисляет неполные секции score.yaml (§6: предупреждение
+// при старте; niches — одно предупреждение, не на каждый лид).
+func (r *rawSpec) warnings() []string {
+	var w []string
+	if r.Thresholds.Work == nil || r.Thresholds.Queue == nil {
+		w = append(w, "thresholds: не заданы work/queue — пороги считают 0")
+	}
+	if r.Multiplier.NoOwnSite == nil {
+		w = append(w, "multiplier: не задан no_own_site — множитель считается 1")
+	}
+	if r.Scale == nil {
+		w = append(w, "scale: не задан — итог не масштабируется")
+	}
+	if len(r.Features) == 0 {
+		w = append(w, "features: секция отсутствует или пуста — все веса 0")
+	}
+	if len(r.Niches) == 0 {
+		w = append(w, "niches: секция пуста — признак niche всегда 0")
+	}
+	return w
+}
diff --git a/parser/v2/internal/score/score_test.go b/parser/v2/internal/score/score_test.go
new file mode 100644
index 0000000..418fa15
--- /dev/null
+++ b/parser/v2/internal/score/score_test.go
@@ -0,0 +1,157 @@
+package score
+
+import (
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+)
+
+// TestLoadRealScoreYAML проверяет загрузку реального score.yaml из корня
+// репозитория: веса по имени признака, множитель, scale, пороги и пустая
+// секция niches (V2-SPEC §6).
+func TestLoadRealScoreYAML(t *testing.T) {
+	path := filepath.Join("..", "..", "..", "..", "score.yaml")
+	spec, warnings, err := Load(path)
+	if err != nil {
+		t.Fatalf("Load(%q): %v", path, err)
+	}
+
+	if got := spec.Weight("reviews"); got != 0.25 {
+		t.Errorf("Weight(reviews) = %v, ожидалось 0.25", got)
+	}
+	if got := spec.Weight("rating"); got != 0.15 {
+		t.Errorf("Weight(rating) = %v, ожидалось 0.15", got)
+	}
+	if got := spec.Weight("bogus"); got != 0 {
+		t.Errorf("Weight(bogus) = %v, ожидалось 0 без ошибки", got)
+	}
+	if spec.Multiplier != 1.15 {
+		t.Errorf("Multiplier = %v, ожидалось 1.15", spec.Multiplier)
+	}
+	if spec.Scale != 100 {
+		t.Errorf("Scale = %v, ожидалось 100", spec.Scale)
+	}
+	if spec.Work != 60 || spec.Queue != 45 {
+		t.Errorf("Work/Queue = %v/%v, ожидалось 60/45", spec.Work, spec.Queue)
+	}
+	if !spec.NichesEmpty {
+		t.Error("NichesEmpty = false, ожидалось true (секция niches в файле пуста)")
+	}
+	if len(spec.Niches) != 0 {
+		t.Errorf("Niches = %v, ожидалось пусто", spec.Niches)
+	}
+
+	// Неполных секций в реальном файле нет, niches пуста — одно предупреждение.
+	joined := strings.Join(warnings, "\n")
+	if !strings.Contains(joined, "niches") {
+		t.Errorf("в warnings нет предупреждения о пустой niches: %q", joined)
+	}
+	for _, forbidden := range []string{"thresholds", "features", "multiplier", "scale"} {
+		if strings.Contains(joined, forbidden) {
+			t.Errorf("warnings содержит %q при полном score.yaml: %q", forbidden, joined)
+		}
+	}
+}
+
+// TestLoadMissingFeature проверяет, что отсутствие признака в features даёт
+// вес 0 без ошибки (§6): признаки считаются по имени, ничего не хардкодится.
+func TestLoadMissingFeature(t *testing.T) {
+	body := `
+features:
+  reviews:
+    weight: 0.25
+multiplier:
+  no_own_site: 1.15
+scale: 100
+thresholds:
+  work: 60
+  queue: 45
+`
+	spec, _, err := Load(writeTemp(t, body))
+	if err != nil {
+		t.Fatalf("Load: %v", err)
+	}
+	if got := spec.Weight("freshness"); got != 0 {
+		t.Errorf("Weight(freshness) = %v, ожидалось 0 (признака нет в features)", got)
+	}
+	if got := spec.Weight("reviews"); got != 0.25 {
+		t.Errorf("Weight(reviews) = %v, ожидалось 0.25", got)
+	}
+}
+
+// TestLoadNiches проверяет заполненную секцию niches: значения читаются,
+// NichesEmpty сбрасывается.
+func TestLoadNiches(t *testing.T) {
+	body := `
+features:
+  reviews:
+    weight: 0.25
+multiplier:
+  no_own_site: 1.15
+scale: 100
+thresholds:
+  work: 60
+  queue: 45
+niches:
+  barbershop: 0.6
+`
+	spec, warnings, err := Load(writeTemp(t, body))
+	if err != nil {
+		t.Fatalf("Load: %v", err)
+	}
+	if got := spec.Niches["barbershop"]; got != 0.6 {
+		t.Errorf("Niches[barbershop] = %v, ожидалось 0.6", got)
+	}
+	if spec.NichesEmpty {
+		t.Error("NichesEmpty = true, ожидалось false при заполненной niches")
+	}
+	if len(warnings) != 0 {
+		t.Errorf("warnings = %v, ожидалось пусто (конфиг полный)", warnings)
+	}
+}
+
+// TestLoadIncomplete проверяет предупреждения при неполных thresholds и
+// features (§6: предупреждение при старте).
+func TestLoadIncomplete(t *testing.T) {
+	body := `
+features:
+  reviews:
+    weight: 0.25
+`
+	spec, warnings, err := Load(writeTemp(t, body))
+	if err != nil {
+		t.Fatalf("Load: %v", err)
+	}
+	joined := strings.Join(warnings, "\n")
+	if !strings.Contains(joined, "thresholds") {
+		t.Errorf("в warnings нет предупреждения о thresholds: %q", joined)
+	}
+	if spec.Work != 0 || spec.Queue != 0 {
+		t.Errorf("Work/Queue = %v/%v, ожидалось 0/0 (в файле нет)", spec.Work, spec.Queue)
+	}
+}
+
+// TestLoadErrors проверяет ошибки чтения и разбора score.yaml.
+func TestLoadErrors(t *testing.T) {
+	if _, _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
+		t.Error("Load несуществующего файла вернул nil-error")
+	}
+	bad := filepath.Join(t.TempDir(), "bad.yaml")
+	if err := os.WriteFile(bad, []byte("features: [не закрыт"), 0o600); err != nil {
+		t.Fatal(err)
+	}
+	if _, _, err := Load(bad); err == nil {
+		t.Error("Load битого YAML вернул nil-error")
+	}
+}
+
+// writeTemp пишет yaml в временный каталог теста.
+func writeTemp(t *testing.T, body string) string {
+	t.Helper()
+	path := filepath.Join(t.TempDir(), "score.yaml")
+	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
+		t.Fatal(err)
+	}
+	return path
+}
diff --git a/parser/v2/internal/threshold/threshold.go b/parser/v2/internal/threshold/threshold.go
new file mode 100644
index 0000000..42fc414
--- /dev/null
+++ b/parser/v2/internal/threshold/threshold.go
@@ -0,0 +1,28 @@
+// Package threshold — единый порог допуска R5 (V2-SPEC §3): лид проходит в
+// разбор, если отзывов не меньше minReviews И рейтинг не меньше minRating.
+// Обе границы включительные: ровно minReviews отзывов и ровно minRating
+// проходят. Пакет чистый, I/O не выполняет.
+package threshold
+
+import "fmt"
+
+// Pass сообщает, проходит ли лид порог R5: обе границы включительные.
+func Pass(reviews int, rating float64, minReviews int, minRating float64) bool {
+	return reviews >= minReviews && rating >= minRating
+}
+
+// RejectReason возвращает "" для проходящего порог лида, иначе причину отсева
+// по-русски (для why/логов). Если нарушены оба условия, перечисляются оба.
+func RejectReason(reviews int, rating float64, minReviews int, minRating float64) string {
+	reason := ""
+	if reviews < minReviews {
+		reason = fmt.Sprintf("отзывов %d < порога %d", reviews, minReviews)
+	}
+	if rating < minRating {
+		if reason != "" {
+			reason += "; "
+		}
+		reason += fmt.Sprintf("рейтинг %.2f ниже порога %.2f", rating, minRating)
+	}
+	return reason
+}
diff --git a/parser/v2/internal/threshold/threshold_test.go b/parser/v2/internal/threshold/threshold_test.go
new file mode 100644
index 0000000..1f82e2d
--- /dev/null
+++ b/parser/v2/internal/threshold/threshold_test.go
@@ -0,0 +1,64 @@
+package threshold
+
+import "testing"
+
+// TestPass — табличный тест порога R5 на min_reviews=50, min_rating=4.0:
+// обе границы включительные (ровно 50 отзывов и ровно 4.0 проходят).
+func TestPass(t *testing.T) {
+	const minReviews = 50
+	const minRating = 4.0
+
+	cases := []struct {
+		name     string
+		reviews  int
+		rating   float64
+		wantPass bool
+	}{
+		{"ровно на границе — проходит", 50, 4.0, true},
+		{"на один отзыв меньше порога — отсев", 49, 4.0, false},
+		{"рейтинг ниже порога — отсев", 50, 3.99, false},
+		{"запас по обоим — проходит", 100, 5.0, true},
+		{"нулевые значения — отсев", 0, 0, false},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := Pass(c.reviews, c.rating, minReviews, minRating); got != c.wantPass {
+				t.Errorf("Pass(%d, %.2f) = %v, ожидалось %v",
+					c.reviews, c.rating, got, c.wantPass)
+			}
+		})
+	}
+}
+
+// TestRejectReason проверяет парность Pass/RejectReason: для проходящих —
+// пустая строка, для отсева — непустая причина по-русски.
+func TestRejectReason(t *testing.T) {
+	const minReviews = 50
+	const minRating = 4.0
+
+	cases := []struct {
+		name    string
+		reviews int
+		rating  float64
+		want    string // "" — причина должна быть пустой
+	}{
+		{"проходит — без причины", 50, 4.0, ""},
+		{"проходит с запасом — без причины", 100, 5.0, ""},
+		{"мало отзывов — причина", 49, 4.0, "непусто"},
+		{"низкий рейтинг — причина", 50, 3.99, "непусто"},
+		{"оба условия нарушены — причина", 0, 0, "непусто"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			got := RejectReason(c.reviews, c.rating, minReviews, minRating)
+			if c.want == "" && got != "" {
+				t.Errorf("RejectReason(%d, %.2f) = %q, ожидалось пусто",
+					c.reviews, c.rating, got)
+			}
+			if c.want != "" && got == "" {
+				t.Errorf("RejectReason(%d, %.2f) пуст, ожидалась причина",
+					c.reviews, c.rating)
+			}
+		})
+	}
+}

