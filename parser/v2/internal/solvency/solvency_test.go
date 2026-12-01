package solvency

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"evanora/parser/v2/internal/score"
)

// fixtureTime — фиксированное «сейчас» для тестов (UTC, без DST-сдвигов).
var fixtureTime = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// loadReal читает реальный score.yaml из корня репозитория: fixture-тесты
// обязаны совпадать с текущими весами файла, а не с константами теста.
func loadReal(t *testing.T) *score.Spec {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "score.yaml")
	sp, _, err := score.Load(path)
	if err != nil {
		t.Fatalf("score.Load(%q): %v", path, err)
	}
	return sp
}

// loadSpec пишет yaml во временный каталог теста и загружает его.
func loadSpec(t *testing.T, body string) *score.Spec {
	t.Helper()
	path := filepath.Join(t.TempDir(), "score.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	sp, _, err := score.Load(path)
	if err != nil {
		t.Fatalf("score.Load(%q): %v", path, err)
	}
	return sp
}

func intPtr(n int) *int { return &n }
func dayAgo(from time.Time, days int) *time.Time {
	t := from.AddDate(0, 0, -days)
	return &t
}

// близко — сравнение float с допуском.
func близко(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, ожидалось %v (±%v)", what, got, want, tol)
	}
}

// TestComputeFixture — главный fixture из брифа на реальном score.yaml:
// Reviews=59, Rating=4.9, свежесть nil, точек 2, телефон, соцсети живые,
// своего сайта нет → 61.8/115, тир A; почему содержит финал и объяснения.
func TestComputeFixture(t *testing.T) {
	sp := loadReal(t)
	in := Input{
		Reviews:      59,
		Rating:       4.9,
		LastReviewAt: nil,
		Niche:        "",
		BranchCount:  intPtr(2),
		HasPhone:     true,
		HasMessenger: false,
		SocialsTotal: 2, SocialsLive: 1, SocialsChecked: 2,
		SiteYandex: false, Site2gis: false,
	}
	res := Compute(in, sp, fixtureTime)

	близко(t, "Value", res.Value, 61.8, 0.05)
	близко(t, "Max", res.Max, 115, 1e-9)
	if res.Tier != "A" {
		t.Errorf("Tier = %q, ожидалось A", res.Tier)
	}

	for _, want := range []string{
		"solvency 61.8/115",
		"нет своего сайта ×1.15",
		"свежесть — нет данных о дате последнего отзыва (0)",
		"ниша «» отсутствует в score.yaml — 0",
		"точки 0.60×0.10 (2 точки)",
		"доступность 0.60×0.10 (только телефон)",
		"соцсети 1.00×0.10 (живые)",
	} {
		if !strings.Contains(res.Why, want) {
			t.Errorf("Why не содержит %q:\n%s", want, res.Why)
		}
	}

	// Порядок частей: отзывы · рейтинг · свежесть · ниша · точки ·
	// доступность · соцсети · множитель · финал.
	order := []string{"отзывы", "рейтинг", "свежесть", "ниша", "точки",
		"доступность", "соцсети", "нет своего сайта", "solvency"}
	prev := -1
	for _, w := range order {
		i := strings.Index(res.Why, w)
		if i < 0 {
			t.Fatalf("Why не содержит %q:\n%s", w, res.Why)
		}
		if i < prev {
			t.Errorf("часть %q стоит раньше предыдущей:\n%s", w, res.Why)
		}
		prev = i
	}

	// Тот же ввод без телефона — всегда C (R2).
	in.HasPhone = false
	if res := Compute(in, sp, fixtureTime); res.Tier != "C" {
		t.Errorf("Tier без телефона = %q, ожидалось C", res.Tier)
	}
}

// TestTierBoundaries — границы тира R2 на порогах work=60, queue=45:
// A ≥ work (включительно), B в [queue, work), C ниже queue; без телефона — C.
func TestTierBoundaries(t *testing.T) {
	sp := loadSpec(t, `
features:
  reviews:
    weight: 0.25
multiplier:
  no_own_site: 1.15
scale: 100
thresholds:
  work: 60
  queue: 45
`)
	cases := []struct {
		name  string
		value float64
		phone bool
		want  string
	}{
		{"ровно work — A", 60.0, true, "A"},
		{"чуть ниже work — B", 59.9, true, "B"},
		{"ровно queue — B", 45.0, true, "B"},
		{"чуть ниже queue — C", 44.9, true, "C"},
		{"выше work без телефона — C", 100.0, false, "C"},
		{"ниже queue без телефона — C", 10.0, false, "C"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := tier(c.value, c.phone, sp); got != c.want {
				t.Errorf("tier(%v, %v) = %q, ожидалось %q", c.value, c.phone, got, c.want)
			}
		})
	}
}

// TestComputeTiersE2E — тиры через полный Compute на реальном score.yaml.
func TestComputeTiersE2E(t *testing.T) {
	sp := loadReal(t)

	// Сумма 0.50 (рейтинг 5.0 + свежесть 1.0 + 4 точки + тел/месс) ×1×100 = 50 → B.
	in := Input{
		Rating:       5.0,
		LastReviewAt: dayAgo(fixtureTime, 10),
		BranchCount:  intPtr(4),
		HasPhone:     true, HasMessenger: true,
		SiteYandex: true,
	}
	res := Compute(in, sp, fixtureTime)
	близко(t, "Value (B)", res.Value, 50.0, 0.05)
	if res.Tier != "B" {
		t.Errorf("Tier = %q, ожидалось B (value %v)", res.Tier, res.Value)
	}

	// Плюс отзывы 59 и живая соцсеть → заметно выше work → A.
	in.Reviews = 59
	in.SocialsTotal, in.SocialsLive, in.SocialsChecked = 1, 1, 1
	res = Compute(in, sp, fixtureTime)
	близко(t, "Value (A)", res.Value, 77.7, 0.5)
	if res.Tier != "A" {
		t.Errorf("Tier = %q, ожидалось A (value %v)", res.Tier, res.Value)
	}

	// Всё пусто → 0 → C; рейтинг ниже 3.5 не клэмплся — значение уходит в минус.
	res = Compute(Input{Rating: 3.5, SiteYandex: true}, sp, fixtureTime)
	if res.Tier != "C" {
		t.Errorf("Tier пустого лида = %q, ожидалось C", res.Tier)
	}
	res = Compute(Input{Rating: 2.0, SiteYandex: true}, sp, fixtureTime)
	if res.Value >= 0 {
		t.Errorf("Value при рейтинге 2.0 = %v, ожидалось отрицательное (без клэмпа)", res.Value)
	}
	if res.Tier != "C" {
		t.Errorf("Tier при отрицательном значении = %q, ожидалось C", res.Tier)
	}
}

// TestFreshness — свежесть: ≤30 дн = 1.0; ≤90 = 0.6; ≤180 = 0.3; иначе 0;
// nil → 0 с объяснением. Вклад = значение × вес 0.15 × scale 100 (свой сайт).
func TestFreshness(t *testing.T) {
	sp := loadReal(t)
	cases := []struct {
		name   string
		days   int
		noDate bool
		want   float64
	}{
		{"нет даты", 0, true, 0},
		{"10 дней", 10, false, 15.0},
		{"ровно 30 дней", 30, false, 15.0},
		{"31 день", 31, false, 9.0},
		{"ровно 90 дней", 90, false, 9.0},
		{"91 день", 91, false, 4.5},
		{"ровно 180 дней", 180, false, 4.5},
		{"181 день", 181, false, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := Input{Rating: 3.5, SiteYandex: true}
			if !c.noDate {
				in.LastReviewAt = dayAgo(fixtureTime, c.days)
			}
			res := Compute(in, sp, fixtureTime)
			близко(t, "Value", res.Value, c.want, 1e-9)
			if c.noDate && !strings.Contains(res.Why, "свежесть — нет данных о дате последнего отзыва (0)") {
				t.Errorf("Why не объясняет отсутствие даты:\n%s", res.Why)
			}
		})
	}
}

// TestSocials — соцсети по R12: ≥1 живая → 1.0; все проверенные мёртвые → 0.4;
// ссылок нет → 0; проверены не все → 0 + предупреждение. Вклад = ×0.10×100.
func TestSocials(t *testing.T) {
	sp := loadReal(t)
	cases := []struct {
		name                 string
		total, live, checked int
		want                 float64
		whyContains          string
	}{
		{"нет ссылок", 0, 0, 0, 0, "соцсети — нет ссылок (0)"},
		{"есть живая", 2, 1, 2, 10.0, "(живые)"},
		{"все проверенные мертвы", 3, 0, 3, 4.0, "все проверенные мертвы"},
		{"проверены не все", 3, 0, 2, 0, "проверены не все"},
		{"ничего не проверено", 3, 0, 0, 0, "проверены не все"},
		{"живая есть — непроверенные не мешают", 5, 1, 4, 10.0, "(живые)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := Input{
				Rating: 3.5, SiteYandex: true,
				SocialsTotal: c.total, SocialsLive: c.live, SocialsChecked: c.checked,
			}
			res := Compute(in, sp, fixtureTime)
			близко(t, "Value", res.Value, c.want, 1e-9)
			if !strings.Contains(res.Why, c.whyContains) {
				t.Errorf("Why не содержит %q:\n%s", c.whyContains, res.Why)
			}
		})
	}

	// Текст предупреждения с числами: живых 0, мёртвых 2, непроверенных 1 из 3.
	in := Input{Rating: 3.5, SiteYandex: true, SocialsTotal: 3, SocialsChecked: 2}
	res := Compute(in, sp, fixtureTime)
	if !strings.Contains(res.Why, "живых 0, мёртвых 2, непроверенных 1 из 3") {
		t.Errorf("Why без предупреждения с числами:\n%s", res.Why)
	}
}

// TestReviewsCap — отзывы: log10(n)/2.5 с потолком 1.0; n=0 → 0.
func TestReviewsCap(t *testing.T) {
	sp := loadReal(t)

	// 1000 отзывов: log10=3 → 1.2 → потолок 1.0; вклад 1.0×0.25×1.15×100 = 28.75.
	res := Compute(Input{Reviews: 1000, Rating: 3.5}, sp, fixtureTime)
	близко(t, "Value (потолок)", res.Value, 28.75, 1e-9)
	if !strings.Contains(res.Why, "отзывы 1.00×0.25 (отзывов 1000)") {
		t.Errorf("Why не показывает потолок:\n%s", res.Why)
	}

	// Ноль отзывов → 0.
	res = Compute(Input{Rating: 3.5}, sp, fixtureTime)
	близко(t, "Value (0 отзывов)", res.Value, 0, 1e-9)
}

// TestNicheFromSpec — ниша есть в score.yaml: её значение × вес.
func TestNicheFromSpec(t *testing.T) {
	sp := loadSpec(t, `
features:
  niche:
    weight: 0.15
multiplier:
  no_own_site: 1.15
scale: 100
thresholds:
  work: 60
  queue: 45
niches:
  barbershop: 0.6
`)
	res := Compute(Input{Rating: 3.5, Niche: "barbershop", SiteYandex: true}, sp, fixtureTime)
	близко(t, "Value", res.Value, 9.0, 1e-9) // 0.6 × 0.15 × 100
	if !strings.Contains(res.Why, "«barbershop» из score.yaml") {
		t.Errorf("Why не называет нишу:\n%s", res.Why)
	}
}

// TestMultiplierAndMax — R9/R13: множитель только при site_yandex=0 && site_2gis=0;
// Max = scale × множитель × Σвесов из файла (115 без сайта, 100 с сайтом).
func TestMultiplierAndMax(t *testing.T) {
	sp := loadReal(t)

	// Нет своего сайта: ×1.15, Max = 115.
	res := Compute(Input{Rating: 3.5}, sp, fixtureTime)
	близко(t, "Max без сайта", res.Max, 115, 1e-9)
	if !strings.Contains(res.Why, "нет своего сайта ×1.15") {
		t.Errorf("Why без множителя:\n%s", res.Why)
	}

	// site_2gis=1 — свой сайт: множитель 1, Max = 100, части множителя нет.
	res = Compute(Input{Rating: 3.5, Site2gis: true}, sp, fixtureTime)
	близко(t, "Max (site_2gis)", res.Max, 100, 1e-9)
	if strings.Contains(res.Why, "нет своего сайта") {
		t.Errorf("Why упоминает множитель при наличии сайта:\n%s", res.Why)
	}

	// site_yandex=1 — то же.
	res = Compute(Input{Rating: 3.5, SiteYandex: true}, sp, fixtureTime)
	близко(t, "Max (site_yandex)", res.Max, 100, 1e-9)
}

// TestSize — точки: 1 = 0.3; 2–3 = 0.6; ≥4 = 1.0; nil → 0 с объяснением.
func TestSize(t *testing.T) {
	sp := loadReal(t)
	cases := []struct {
		name     string
		branches *int
		want     float64
	}{
		{"нет данных", nil, 0},
		{"одна точка", intPtr(1), 3.0}, // 0.3 × 0.10 × 100
		{"две точки", intPtr(2), 6.0},  // 0.6 × 0.10 × 100
		{"три точки", intPtr(3), 6.0},
		{"четыре точки", intPtr(4), 10.0}, // 1.0 × 0.10 × 100
		{"ноль точек", intPtr(0), 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := Input{Rating: 3.5, SiteYandex: true, BranchCount: c.branches}
			res := Compute(in, sp, fixtureTime)
			близко(t, "Value", res.Value, c.want, 1e-9)
			if c.branches == nil && !strings.Contains(res.Why, "точки — нет данных о числе точек (0)") {
				t.Errorf("Why не объясняет отсутствие точек:\n%s", res.Why)
			}
		})
	}
}

// TestReachability — доступность: телефон+мессенджер = 1.0; один из них = 0.6;
// ни одного = 0. Вклад = ×0.10×100.
func TestReachability(t *testing.T) {
	sp := loadReal(t)
	cases := []struct {
		name             string
		phone, messenger bool
		want             float64
	}{
		{"телефон и мессенджер", true, true, 10.0},
		{"только телефон", true, false, 6.0},
		{"только мессенджер", false, true, 6.0},
		{"ни того ни другого", false, false, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := Input{Rating: 3.5, SiteYandex: true, HasPhone: c.phone, HasMessenger: c.messenger}
			res := Compute(in, sp, fixtureTime)
			близко(t, "Value", res.Value, c.want, 1e-9)
		})
	}
}
