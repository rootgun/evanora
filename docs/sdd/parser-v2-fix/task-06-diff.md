## Commits
2822e35 feat(v2): solvency ΓÇö ╤ä╨╛╤Ç╨╝╤â╨╗╨░ score.yaml, why, tier (R2/R9/R12/R13)

## Stat
 parser/v2/internal/solvency/solvency.go      | 210 +++++++++++++++
 parser/v2/internal/solvency/solvency_test.go | 378 +++++++++++++++++++++++++++
 2 files changed, 588 insertions(+)

## Diff
diff --git a/parser/v2/internal/solvency/solvency.go b/parser/v2/internal/solvency/solvency.go
new file mode 100644
index 0000000..1581b42
--- /dev/null
+++ b/parser/v2/internal/solvency/solvency.go
@@ -0,0 +1,210 @@
+// Package solvency — единственная точка расчёта платёжеспособности лида
+// по V2-SPEC §6 (R2): формула строго по score.yaml, без нормализации на
+// известные веса и без клэмпа; признак без данных = 0 с объяснением в why;
+// тир по порогам work/queue (R2), множитель no_own_site (R9), соцсети по
+// R12, максимум для why по R13. Все числа — из score.yaml, не из кода.
+package solvency
+
+import (
+	"fmt"
+	"math"
+	"sort"
+	"strings"
+	"time"
+
+	"evanora/parser/v2/internal/score"
+)
+
+// Input — факты по лиду, нужные для расчёта solvency (§6).
+type Input struct {
+	Reviews      int
+	Rating       float64
+	LastReviewAt *time.Time // nil — даты последнего отзыва нет
+	Niche        string
+	BranchCount  *int // nil — числа точек нет
+	// HasPhone/HasMessenger — каналы связи (признак reachability).
+	HasPhone, HasMessenger bool
+	// SocialsTotal — найдено ссылок; SocialsChecked — проверено HTTP
+	// (живые + мёртвые, R12/П5); SocialsLive — из них живых (2xx/3xx).
+	SocialsTotal, SocialsLive, SocialsChecked int
+	// SiteYandex/Site2gis — «свой сайт» (R9: строго оба false → множитель).
+	SiteYandex, Site2gis bool
+}
+
+// Result — значение, тир, текстовое разложение и максимум по score.yaml.
+type Result struct {
+	Value float64
+	Tier  string // "A", "B" или "C"
+	Why   string // части через « · », русский текст
+	Max   float64
+}
+
+// Compute считает solvency по одному лиду (§6):
+// Σ(признак × вес) × множитель no_own_site × scale, без клэмпа.
+func Compute(in Input, sp *score.Spec, now time.Time) Result {
+	var sum float64
+	parts := make([]string, 0, 9)
+
+	// add — признак со значением: и в сумму, и в why.
+	add := func(label string, value, weight float64, note string) {
+		sum += value * weight
+		parts = append(parts, fmt.Sprintf("%s %.2f×%.2f (%s)", label, value, weight, note))
+	}
+	// miss — признак без данных: 0 (веса нет) и объяснение в why.
+	miss := func(label, reason string) {
+		parts = append(parts, fmt.Sprintf("%s — %s (0)", label, reason))
+	}
+
+	// reviews: log10(n)/2.5, потолок 1.0; n=0 → 0.
+	rv := 0.0
+	if in.Reviews > 0 {
+		rv = math.Min(1.0, math.Log10(float64(in.Reviews))/2.5)
+	}
+	add("отзывы", rv, sp.Weight("reviews"), fmt.Sprintf("отзывов %d", in.Reviews))
+
+	// rating: (r − 3.5)/1.5 без клэмпа (§6; min_rating=4.0 гарантирует >0).
+	ra := (in.Rating - 3.5) / 1.5
+	add("рейтинг", ra, sp.Weight("rating"), fmt.Sprintf("рейтинг %.1f", in.Rating))
+
+	// freshness: ≤30 дн = 1.0; ≤90 = 0.6; ≤180 = 0.3; иначе 0; nil → 0.
+	if in.LastReviewAt == nil {
+		miss("свежесть", "нет данных о дате последнего отзыва")
+	} else {
+		hours := now.Sub(*in.LastReviewAt).Hours()
+		var fv float64
+		var note string
+		switch {
+		case hours <= 24*30:
+			fv, note = 1.0, "последний отзыв не старше 30 дней"
+		case hours <= 24*90:
+			fv, note = 0.6, "последний отзыв не старше 90 дней"
+		case hours <= 24*180:
+			fv, note = 0.3, "последний отзыв не старше 180 дней"
+		default:
+			fv, note = 0.0, fmt.Sprintf("последний отзыв %d дней назад", int(hours/24))
+		}
+		add("свежесть", fv, sp.Weight("freshness"), note)
+	}
+
+	// niche: значение из секции niches score.yaml; нет значения → 0.
+	if v, ok := sp.Niches[in.Niche]; ok {
+		add("ниша", v, sp.Weight("niche"), fmt.Sprintf("«%s» из score.yaml", in.Niche))
+	} else {
+		parts = append(parts, fmt.Sprintf("ниша «%s» отсутствует в score.yaml — 0", in.Niche))
+	}
+
+	// size: 1 точка = 0.3; 2–3 = 0.6; ≥4 = 1.0; nil → 0.
+	if in.BranchCount == nil {
+		miss("точки", "нет данных о числе точек")
+	} else {
+		n := *in.BranchCount
+		var sv float64
+		switch {
+		case n >= 4:
+			sv = 1.0
+		case n >= 2:
+			sv = 0.6
+		case n >= 1:
+			sv = 0.3
+		}
+		add("точки", sv, sp.Weight("size"), fmt.Sprintf("%d %s", n, pointsWord(n)))
+	}
+
+	// reachability: телефон+мессенджер = 1.0; только один из них = 0.6; нет = 0.
+	var rc float64
+	var rnote string
+	switch {
+	case in.HasPhone && in.HasMessenger:
+		rc, rnote = 1.0, "телефон и мессенджер"
+	case in.HasPhone:
+		rc, rnote = 0.6, "только телефон"
+	case in.HasMessenger:
+		rc, rnote = 0.6, "только мессенджер"
+	default:
+		rc, rnote = 0.0, "нет телефона и мессенджера"
+	}
+	add("доступность", rc, sp.Weight("reachability"), rnote)
+
+	// socials (R12): есть ≥1 живая → 1.0; все проверенные мёртвые → 0.4;
+	// ссылок нет → 0; проверены не все → 0 + предупреждение в why.
+	switch {
+	case in.SocialsTotal == 0:
+		parts = append(parts, "соцсети — нет ссылок (0)")
+	case in.SocialsLive >= 1:
+		add("соцсети", 1.0, sp.Weight("socials"), "живые")
+	case in.SocialsTotal > in.SocialsChecked:
+		// Есть непроверенные (403/429/таймаут/verify выключен) — вывода нет,
+		// молча считать нельзя: 0 и предупреждение (R12).
+		dead := in.SocialsChecked - in.SocialsLive // здесь live=0
+		parts = append(parts, fmt.Sprintf(
+			"соцсети — проверены не все (живых %d, мёртвых %d, непроверенных %d из %d) (0)",
+			in.SocialsLive, dead, in.SocialsTotal-in.SocialsChecked, in.SocialsTotal))
+	default: // checked > 0, живых нет — все проверенные мёртвые (404/410/NXDOMAIN)
+		add("соцсети", 0.4, sp.Weight("socials"), "живых нет, все проверенные мертвы")
+	}
+
+	// Множитель no_own_site (R9): строго site_yandex=0 && site_2gis=0;
+	// site_checks в условие не входит.
+	mult := 1.0
+	if !in.SiteYandex && !in.Site2gis {
+		mult = sp.Multiplier
+		parts = append(parts, fmt.Sprintf("нет своего сайта ×%.2f", mult))
+	}
+
+	value := sum * mult * sp.Scale
+
+	// Max (R13): scale × множитель × Σвесов — из файла, не хардкод.
+	maxValue := sp.Scale * mult * totalWeight(sp)
+
+	parts = append(parts, fmt.Sprintf("solvency %.1f/%.0f", value, maxValue))
+	return Result{
+		Value: value,
+		Tier:  tier(value, in.HasPhone, sp),
+		Why:   strings.Join(parts, " · "),
+		Max:   maxValue,
+	}
+}
+
+// tier — тир по R2: A ≥ work; B в [queue, work); C ниже queue; лид без
+// телефона — всегда C. Пороги берутся из score.yaml (sp.Work/sp.Queue).
+func tier(value float64, hasPhone bool, sp *score.Spec) string {
+	if !hasPhone {
+		return "C"
+	}
+	switch {
+	case value >= sp.Work:
+		return "A"
+	case value >= sp.Queue:
+		return "B"
+	default:
+		return "C"
+	}
+}
+
+// totalWeight — сумма весов всех признаков score.yaml; имена сортируются,
+// чтобы сумма не зависела от порядка ключей карты.
+func totalWeight(sp *score.Spec) float64 {
+	names := make([]string, 0, len(sp.Features))
+	for name := range sp.Features {
+		names = append(names, name)
+	}
+	sort.Strings(names)
+	var total float64
+	for _, name := range names {
+		total += sp.Features[name]
+	}
+	return total
+}
+
+// pointsWord — русское склонение числа точек: 1 точка, 2 точки, 5 точек.
+func pointsWord(n int) string {
+	mod10, mod100 := n%10, n%100
+	switch {
+	case mod10 == 1 && mod100 != 11:
+		return "точка"
+	case mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14):
+		return "точки"
+	default:
+		return "точек"
+	}
+}
diff --git a/parser/v2/internal/solvency/solvency_test.go b/parser/v2/internal/solvency/solvency_test.go
new file mode 100644
index 0000000..6737875
--- /dev/null
+++ b/parser/v2/internal/solvency/solvency_test.go
@@ -0,0 +1,378 @@
+package solvency
+
+import (
+	"math"
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+	"time"
+
+	"evanora/parser/v2/internal/score"
+)
+
+// fixtureTime — фиксированное «сейчас» для тестов (UTC, без DST-сдвигов).
+var fixtureTime = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
+
+// loadReal читает реальный score.yaml из корня репозитория: fixture-тесты
+// обязаны совпадать с текущими весами файла, а не с константами теста.
+func loadReal(t *testing.T) *score.Spec {
+	t.Helper()
+	path := filepath.Join("..", "..", "..", "..", "score.yaml")
+	sp, _, err := score.Load(path)
+	if err != nil {
+		t.Fatalf("score.Load(%q): %v", path, err)
+	}
+	return sp
+}
+
+// loadSpec пишет yaml во временный каталог теста и загружает его.
+func loadSpec(t *testing.T, body string) *score.Spec {
+	t.Helper()
+	path := filepath.Join(t.TempDir(), "score.yaml")
+	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
+		t.Fatal(err)
+	}
+	sp, _, err := score.Load(path)
+	if err != nil {
+		t.Fatalf("score.Load(%q): %v", path, err)
+	}
+	return sp
+}
+
+func intPtr(n int) *int { return &n }
+func dayAgo(from time.Time, days int) *time.Time {
+	t := from.AddDate(0, 0, -days)
+	return &t
+}
+
+// близко — сравнение float с допуском.
+func близко(t *testing.T, what string, got, want, tol float64) {
+	t.Helper()
+	if math.Abs(got-want) > tol {
+		t.Errorf("%s = %v, ожидалось %v (±%v)", what, got, want, tol)
+	}
+}
+
+// TestComputeFixture — главный fixture из брифа на реальном score.yaml:
+// Reviews=59, Rating=4.9, свежесть nil, точек 2, телефон, соцсети живые,
+// своего сайта нет → 61.8/115, тир A; почему содержит финал и объяснения.
+func TestComputeFixture(t *testing.T) {
+	sp := loadReal(t)
+	in := Input{
+		Reviews:      59,
+		Rating:       4.9,
+		LastReviewAt: nil,
+		Niche:        "",
+		BranchCount:  intPtr(2),
+		HasPhone:     true,
+		HasMessenger: false,
+		SocialsTotal: 2, SocialsLive: 1, SocialsChecked: 2,
+		SiteYandex: false, Site2gis: false,
+	}
+	res := Compute(in, sp, fixtureTime)
+
+	близко(t, "Value", res.Value, 61.8, 0.05)
+	близко(t, "Max", res.Max, 115, 1e-9)
+	if res.Tier != "A" {
+		t.Errorf("Tier = %q, ожидалось A", res.Tier)
+	}
+
+	for _, want := range []string{
+		"solvency 61.8/115",
+		"нет своего сайта ×1.15",
+		"свежесть — нет данных о дате последнего отзыва (0)",
+		"ниша «» отсутствует в score.yaml — 0",
+		"точки 0.60×0.10 (2 точки)",
+		"доступность 0.60×0.10 (только телефон)",
+		"соцсети 1.00×0.10 (живые)",
+	} {
+		if !strings.Contains(res.Why, want) {
+			t.Errorf("Why не содержит %q:\n%s", want, res.Why)
+		}
+	}
+
+	// Порядок частей: отзывы · рейтинг · свежесть · ниша · точки ·
+	// доступность · соцсети · множитель · финал.
+	order := []string{"отзывы", "рейтинг", "свежесть", "ниша", "точки",
+		"доступность", "соцсети", "нет своего сайта", "solvency"}
+	prev := -1
+	for _, w := range order {
+		i := strings.Index(res.Why, w)
+		if i < 0 {
+			t.Fatalf("Why не содержит %q:\n%s", w, res.Why)
+		}
+		if i < prev {
+			t.Errorf("часть %q стоит раньше предыдущей:\n%s", w, res.Why)
+		}
+		prev = i
+	}
+
+	// Тот же ввод без телефона — всегда C (R2).
+	in.HasPhone = false
+	if res := Compute(in, sp, fixtureTime); res.Tier != "C" {
+		t.Errorf("Tier без телефона = %q, ожидалось C", res.Tier)
+	}
+}
+
+// TestTierBoundaries — границы тира R2 на порогах work=60, queue=45:
+// A ≥ work (включительно), B в [queue, work), C ниже queue; без телефона — C.
+func TestTierBoundaries(t *testing.T) {
+	sp := loadSpec(t, `
+features:
+  reviews:
+    weight: 0.25
+multiplier:
+  no_own_site: 1.15
+scale: 100
+thresholds:
+  work: 60
+  queue: 45
+`)
+	cases := []struct {
+		name  string
+		value float64
+		phone bool
+		want  string
+	}{
+		{"ровно work — A", 60.0, true, "A"},
+		{"чуть ниже work — B", 59.9, true, "B"},
+		{"ровно queue — B", 45.0, true, "B"},
+		{"чуть ниже queue — C", 44.9, true, "C"},
+		{"выше work без телефона — C", 100.0, false, "C"},
+		{"ниже queue без телефона — C", 10.0, false, "C"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := tier(c.value, c.phone, sp); got != c.want {
+				t.Errorf("tier(%v, %v) = %q, ожидалось %q", c.value, c.phone, got, c.want)
+			}
+		})
+	}
+}
+
+// TestComputeTiersE2E — тиры через полный Compute на реальном score.yaml.
+func TestComputeTiersE2E(t *testing.T) {
+	sp := loadReal(t)
+
+	// Сумма 0.50 (рейтинг 5.0 + свежесть 1.0 + 4 точки + тел/месс) ×1×100 = 50 → B.
+	in := Input{
+		Rating:       5.0,
+		LastReviewAt: dayAgo(fixtureTime, 10),
+		BranchCount:  intPtr(4),
+		HasPhone:     true, HasMessenger: true,
+		SiteYandex: true,
+	}
+	res := Compute(in, sp, fixtureTime)
+	близко(t, "Value (B)", res.Value, 50.0, 0.05)
+	if res.Tier != "B" {
+		t.Errorf("Tier = %q, ожидалось B (value %v)", res.Tier, res.Value)
+	}
+
+	// Плюс отзывы 59 и живая соцсеть → заметно выше work → A.
+	in.Reviews = 59
+	in.SocialsTotal, in.SocialsLive, in.SocialsChecked = 1, 1, 1
+	res = Compute(in, sp, fixtureTime)
+	близко(t, "Value (A)", res.Value, 77.7, 0.5)
+	if res.Tier != "A" {
+		t.Errorf("Tier = %q, ожидалось A (value %v)", res.Tier, res.Value)
+	}
+
+	// Всё пусто → 0 → C; рейтинг ниже 3.5 не клэмплся — значение уходит в минус.
+	res = Compute(Input{Rating: 3.5, SiteYandex: true}, sp, fixtureTime)
+	if res.Tier != "C" {
+		t.Errorf("Tier пустого лида = %q, ожидалось C", res.Tier)
+	}
+	res = Compute(Input{Rating: 2.0, SiteYandex: true}, sp, fixtureTime)
+	if res.Value >= 0 {
+		t.Errorf("Value при рейтинге 2.0 = %v, ожидалось отрицательное (без клэмпа)", res.Value)
+	}
+	if res.Tier != "C" {
+		t.Errorf("Tier при отрицательном значении = %q, ожидалось C", res.Tier)
+	}
+}
+
+// TestFreshness — свежесть: ≤30 дн = 1.0; ≤90 = 0.6; ≤180 = 0.3; иначе 0;
+// nil → 0 с объяснением. Вклад = значение × вес 0.15 × scale 100 (свой сайт).
+func TestFreshness(t *testing.T) {
+	sp := loadReal(t)
+	cases := []struct {
+		name   string
+		days   int
+		noDate bool
+		want   float64
+	}{
+		{"нет даты", 0, true, 0},
+		{"10 дней", 10, false, 15.0},
+		{"ровно 30 дней", 30, false, 15.0},
+		{"31 день", 31, false, 9.0},
+		{"ровно 90 дней", 90, false, 9.0},
+		{"91 день", 91, false, 4.5},
+		{"ровно 180 дней", 180, false, 4.5},
+		{"181 день", 181, false, 0},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			in := Input{Rating: 3.5, SiteYandex: true}
+			if !c.noDate {
+				in.LastReviewAt = dayAgo(fixtureTime, c.days)
+			}
+			res := Compute(in, sp, fixtureTime)
+			близко(t, "Value", res.Value, c.want, 1e-9)
+			if c.noDate && !strings.Contains(res.Why, "свежесть — нет данных о дате последнего отзыва (0)") {
+				t.Errorf("Why не объясняет отсутствие даты:\n%s", res.Why)
+			}
+		})
+	}
+}
+
+// TestSocials — соцсети по R12: ≥1 живая → 1.0; все проверенные мёртвые → 0.4;
+// ссылок нет → 0; проверены не все → 0 + предупреждение. Вклад = ×0.10×100.
+func TestSocials(t *testing.T) {
+	sp := loadReal(t)
+	cases := []struct {
+		name                 string
+		total, live, checked int
+		want                 float64
+		whyContains          string
+	}{
+		{"нет ссылок", 0, 0, 0, 0, "соцсети — нет ссылок (0)"},
+		{"есть живая", 2, 1, 2, 10.0, "(живые)"},
+		{"все проверенные мертвы", 3, 0, 3, 4.0, "все проверенные мертвы"},
+		{"проверены не все", 3, 0, 2, 0, "проверены не все"},
+		{"ничего не проверено", 3, 0, 0, 0, "проверены не все"},
+		{"живая есть — непроверенные не мешают", 5, 1, 4, 10.0, "(живые)"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			in := Input{
+				Rating: 3.5, SiteYandex: true,
+				SocialsTotal: c.total, SocialsLive: c.live, SocialsChecked: c.checked,
+			}
+			res := Compute(in, sp, fixtureTime)
+			близко(t, "Value", res.Value, c.want, 1e-9)
+			if !strings.Contains(res.Why, c.whyContains) {
+				t.Errorf("Why не содержит %q:\n%s", c.whyContains, res.Why)
+			}
+		})
+	}
+
+	// Текст предупреждения с числами: живых 0, мёртвых 2, непроверенных 1 из 3.
+	in := Input{Rating: 3.5, SiteYandex: true, SocialsTotal: 3, SocialsChecked: 2}
+	res := Compute(in, sp, fixtureTime)
+	if !strings.Contains(res.Why, "живых 0, мёртвых 2, непроверенных 1 из 3") {
+		t.Errorf("Why без предупреждения с числами:\n%s", res.Why)
+	}
+}
+
+// TestReviewsCap — отзывы: log10(n)/2.5 с потолком 1.0; n=0 → 0.
+func TestReviewsCap(t *testing.T) {
+	sp := loadReal(t)
+
+	// 1000 отзывов: log10=3 → 1.2 → потолок 1.0; вклад 1.0×0.25×1.15×100 = 28.75.
+	res := Compute(Input{Reviews: 1000, Rating: 3.5}, sp, fixtureTime)
+	близко(t, "Value (потолок)", res.Value, 28.75, 1e-9)
+	if !strings.Contains(res.Why, "отзывы 1.00×0.25 (отзывов 1000)") {
+		t.Errorf("Why не показывает потолок:\n%s", res.Why)
+	}
+
+	// Ноль отзывов → 0.
+	res = Compute(Input{Rating: 3.5}, sp, fixtureTime)
+	близко(t, "Value (0 отзывов)", res.Value, 0, 1e-9)
+}
+
+// TestNicheFromSpec — ниша есть в score.yaml: её значение × вес.
+func TestNicheFromSpec(t *testing.T) {
+	sp := loadSpec(t, `
+features:
+  niche:
+    weight: 0.15
+multiplier:
+  no_own_site: 1.15
+scale: 100
+thresholds:
+  work: 60
+  queue: 45
+niches:
+  barbershop: 0.6
+`)
+	res := Compute(Input{Rating: 3.5, Niche: "barbershop", SiteYandex: true}, sp, fixtureTime)
+	близко(t, "Value", res.Value, 9.0, 1e-9) // 0.6 × 0.15 × 100
+	if !strings.Contains(res.Why, "«barbershop» из score.yaml") {
+		t.Errorf("Why не называет нишу:\n%s", res.Why)
+	}
+}
+
+// TestMultiplierAndMax — R9/R13: множитель только при site_yandex=0 && site_2gis=0;
+// Max = scale × множитель × Σвесов из файла (115 без сайта, 100 с сайтом).
+func TestMultiplierAndMax(t *testing.T) {
+	sp := loadReal(t)
+
+	// Нет своего сайта: ×1.15, Max = 115.
+	res := Compute(Input{Rating: 3.5}, sp, fixtureTime)
+	близко(t, "Max без сайта", res.Max, 115, 1e-9)
+	if !strings.Contains(res.Why, "нет своего сайта ×1.15") {
+		t.Errorf("Why без множителя:\n%s", res.Why)
+	}
+
+	// site_2gis=1 — свой сайт: множитель 1, Max = 100, части множителя нет.
+	res = Compute(Input{Rating: 3.5, Site2gis: true}, sp, fixtureTime)
+	близко(t, "Max (site_2gis)", res.Max, 100, 1e-9)
+	if strings.Contains(res.Why, "нет своего сайта") {
+		t.Errorf("Why упоминает множитель при наличии сайта:\n%s", res.Why)
+	}
+
+	// site_yandex=1 — то же.
+	res = Compute(Input{Rating: 3.5, SiteYandex: true}, sp, fixtureTime)
+	близко(t, "Max (site_yandex)", res.Max, 100, 1e-9)
+}
+
+// TestSize — точки: 1 = 0.3; 2–3 = 0.6; ≥4 = 1.0; nil → 0 с объяснением.
+func TestSize(t *testing.T) {
+	sp := loadReal(t)
+	cases := []struct {
+		name     string
+		branches *int
+		want     float64
+	}{
+		{"нет данных", nil, 0},
+		{"одна точка", intPtr(1), 3.0}, // 0.3 × 0.10 × 100
+		{"две точки", intPtr(2), 6.0},  // 0.6 × 0.10 × 100
+		{"три точки", intPtr(3), 6.0},
+		{"четыре точки", intPtr(4), 10.0}, // 1.0 × 0.10 × 100
+		{"ноль точек", intPtr(0), 0},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			in := Input{Rating: 3.5, SiteYandex: true, BranchCount: c.branches}
+			res := Compute(in, sp, fixtureTime)
+			близко(t, "Value", res.Value, c.want, 1e-9)
+			if c.branches == nil && !strings.Contains(res.Why, "точки — нет данных о числе точек (0)") {
+				t.Errorf("Why не объясняет отсутствие точек:\n%s", res.Why)
+			}
+		})
+	}
+}
+
+// TestReachability — доступность: телефон+мессенджер = 1.0; один из них = 0.6;
+// ни одного = 0. Вклад = ×0.10×100.
+func TestReachability(t *testing.T) {
+	sp := loadReal(t)
+	cases := []struct {
+		name             string
+		phone, messenger bool
+		want             float64
+	}{
+		{"телефон и мессенджер", true, true, 10.0},
+		{"только телефон", true, false, 6.0},
+		{"только мессенджер", false, true, 6.0},
+		{"ни того ни другого", false, false, 0},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			in := Input{Rating: 3.5, SiteYandex: true, HasPhone: c.phone, HasMessenger: c.messenger}
+			res := Compute(in, sp, fixtureTime)
+			близко(t, "Value", res.Value, c.want, 1e-9)
+		})
+	}
+}

