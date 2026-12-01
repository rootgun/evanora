package solvency

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"evanora/postproc/internal/score"
)

func testSpec(t *testing.T) *score.Spec {
	t.Helper()
	// веса — точная копия score.yaml репозитория (v0)
	yamlText := `version: v0
features:
  reviews:
    weight: 0.25
  rating:
    weight: 0.15
  freshness:
    weight: 0.15
  niche:
    weight: 0.15
  size:
    weight: 0.10
  reachability:
    weight: 0.10
  socials:
    weight: 0.10
multiplier:
  no_own_site: 1.15
scale: 100
thresholds:
  work: 60
  queue: 45
niches:
  manicure: 0.5
`
	dir := t.TempDir()
	p := filepath.Join(dir, "score.yaml")
	if err := os.WriteFile(p, []byte(yamlText), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := score.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Ручная арифметическая сверка формулы (лид со всеми известными признаками).
func TestComputeArithmetic(t *testing.T) {
	spec := testSpec(t)
	// reviews=593: log10(593)/2.5 = 2.7731/2.5 = 1.109 → потолок 1.0
	// rating=5.0: (5-3.5)/1.5 = 1.0
	// reachability: телефон + мессенджер = 1.0
	// socials: 2 живые ссылки = 1.0 (niche manicure = 0.5 известен)
	in := Input{
		Reviews:  593, Rating: 5.0, Niche: "manicure",
		Socials: []string{"https://t.me/x", "https://vk.ru/y"},
		HasPhone: true,
	}
	res := Compute(spec, in)
	if res.Value == nil {
		t.Fatalf("solvency null, why: %s", res.Why)
	}
	// известные: reviews .25 + rating .15 + niche .15 + reach .10 + socials .10 = 0.75
	// произведение: 1*.25 + 1*.15 + .5*.15 + 1*.10 + 1*.10 = 0.675
	// сырое: 0.675/0.75 * 1.15 * 100 = 103.5 → зажим в 0..100 даёт 100.0
	want := 100.0
	if *res.Value != want {
		t.Errorf("solvency = %.1f, хочу %.1f; why: %s", *res.Value, want, res.Why)
	}
}

// Ручная сверка: только телефон, без мессенджера, без соцсетей, без ниши.
func TestComputePhoneOnlyNoNiche(t *testing.T) {
	spec := testSpec(t)
	// reviews=10: log10(10)/2.5 = 0.4; rating=4.0: (4-3.5)/1.5 = 0.3333
	// niche «прочее» отсутствует в spec → исключено
	in := Input{Reviews: 10, Rating: 4.0, Niche: "что-то другое", HasPhone: true}
	res := Compute(spec, in)
	if res.Value == nil {
		t.Fatalf("solvency null, why: %s", res.Why)
	}
	// известные: reviews .25 + rating .15 + reach .10 + socials .10 = 0.60
	// произведение: .4*.25 + .333333*.15 + .6*.10 + 0*.10 = 0.1 + 0.05 + 0.06 = 0.21
	// итог: 0.21/0.60 * 1.15 * 100 = 40.25 → 40.3 (округление 0.5 вверх)
	want := 40.3
	if *res.Value != want {
		t.Errorf("solvency = %.1f, хочу %.1f; why: %s", *res.Value, want, res.Why)
	}
	for _, m := range []string{"свежесть", "ниша", "точки"} {
		if !contains(res.Why, m) {
			t.Errorf("why не содержит «%s»: %s", m, res.Why)
		}
	}
}

// Свежесть: нет данных — не выдумывать, признак исключён.
func TestFreshnessNeverInvented(t *testing.T) {
	spec := testSpec(t)
	res := Compute(spec, Input{Reviews: 100, Rating: 4.5, Niche: "manicure", HasPhone: true})
	if !contains(res.Why, "нет данных о свежести") {
		t.Errorf("why не содержит «нет данных о свежести»: %s", res.Why)
	}
	if !contains(res.Why, "(исключено)") {
		t.Errorf("why не помечает свежесть как исключённую: %s", res.Why)
	}
}

// Мессенджер по ссылкам wa.me / t.me.
func TestMessengerDetection(t *testing.T) {
	spec := testSpec(t)
	in := Input{Reviews: 100, Rating: 5.0, Niche: "manicure",
		Socials: []string{"https://wa.me/79001234567"}, HasPhone: true}
	res := Compute(spec, in)
	// reach=1.0; известные: .25+.15+.15+.10+.10=0.75
	// произв: 0.8*.25 + 1*.15 + .5*.15 + 1*.10 + 1*.10 = .2+.15+.075+.1+.1 = 0.625
	// итог: 0.625/0.75*1.15*100 = 95.8333 → 95.8
	if *res.Value != 95.8 {
		t.Errorf("solvency с мессенджером = %.1f, хочу 95.8; why: %s", *res.Value, res.Why)
	}
	if !contains(res.Why, "телефон + мессенджер") {
		t.Errorf("why не содержит «телефон + мессенджер»: %s", res.Why)
	}
}

// «нет своего сайта»: множитель 1.15; при наличии сайта — 1.0.
func TestNoOwnSiteMultiplier(t *testing.T) {
	spec := testSpec(t)
	withSite := Compute(spec, Input{Reviews: 100, Rating: 5.0, Niche: "manicure", HasPhone: true, SiteYandex: true})
	noSite := Compute(spec, Input{Reviews: 100, Rating: 5.0, Niche: "manicure", HasPhone: true})
	if *withSite.Value >= *noSite.Value {
		t.Errorf("множитель no_own_site не применился: с сайтом %.1f, без сайта %.1f", *withSite.Value, *noSite.Value)
	}
	if !contains(noSite.Why, "×1.15") {
		t.Errorf("why без сайта не содержит ×1.15: %s", noSite.Why)
	}
}

// Ниша: пустая секция niches — предупреждение в why, не молчаливый ноль.
func TestNichesEmptyWarns(t *testing.T) {
	spec := testSpec(t)
	spec.Niches = nil
	spec.NichesEmpty = true
	res := Compute(spec, Input{Reviews: 100, Rating: 5.0, Niche: "что угодно", HasPhone: true})
	if !contains(res.Why, "секция niches в score.yaml пуста") {
		t.Errorf("why не предупреждает о пустой секции niches: %s", res.Why)
	}
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func ExampleCompute_why() {
	spec, _ := score.Load("../../../../score.yaml")
	res := Compute(spec, Input{Reviews: 593, Rating: 5.0, Niche: "Красота и уход", HasPhone: true,
		Socials: []string{"https://t.me/x"}})
	if res.Value != nil {
		fmt.Printf("%.1f", *res.Value)
	}
	// известные признаки: отзывы 1×.25, рейтинг 1×.15, доступность 1×.10, соцсети 1×.10 = 0.60
	// ниша «Красота и уход» отсутствует в niches score.yaml → исключена
	// итог: 0.60/0.60 × 1.15 × 100 = 115 → зажим в 0..100
	// Output: 100.0
}
