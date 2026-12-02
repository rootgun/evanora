package score

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoadRealScoreYAML проверяет загрузку реального score.yaml из корня
// репозитория: веса по имени признака, множитель, scale, пороги и заполненную
// секцию niches (V2-SPEC §6).
func TestLoadRealScoreYAML(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "score.yaml")
	spec, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load(%q): %v", path, err)
	}

	if got := spec.Weight("reviews"); got != 0.25 {
		t.Errorf("Weight(reviews) = %v, ожидалось 0.25", got)
	}
	if got := spec.Weight("rating"); got != 0.15 {
		t.Errorf("Weight(rating) = %v, ожидалось 0.15", got)
	}
	if got := spec.Weight("bogus"); got != 0 {
		t.Errorf("Weight(bogus) = %v, ожидалось 0 без ошибки", got)
	}
	if spec.Multiplier != 1.15 {
		t.Errorf("Multiplier = %v, ожидалось 1.15", spec.Multiplier)
	}
	if spec.Scale != 100 {
		t.Errorf("Scale = %v, ожидалось 100", spec.Scale)
	}
	if spec.Work != 60 || spec.Queue != 45 {
		t.Errorf("Work/Queue = %v/%v, ожидалось 60/45", spec.Work, spec.Queue)
	}
	if spec.NichesEmpty {
		t.Error("NichesEmpty = true, ожидалось false (секция niches в файле заполнена)")
	}
	wantNiches := map[string]float64{
		"Красота и уход":   0.6,
		"Медицина":         0.75,
		"Ремонт и стройка": 0.85,
	}
	if len(spec.Niches) != len(wantNiches) {
		t.Errorf("len(Niches) = %d, ожидалось %d: %v", len(spec.Niches), len(wantNiches), spec.Niches)
	}
	for niche, want := range wantNiches {
		if got := spec.Niches[niche]; got != want {
			t.Errorf("Niches[%q] = %v, ожидалось %v", niche, got, want)
		}
	}

	// Неполных секций в реальном файле нет, niches заполнена — предупреждений нет.
	joined := strings.Join(warnings, "\n")
	if strings.Contains(joined, "niches") {
		t.Errorf("warnings содержит предупреждение о niches при заполненной секции: %q", joined)
	}
	for _, forbidden := range []string{"thresholds", "features", "multiplier", "scale"} {
		if strings.Contains(joined, forbidden) {
			t.Errorf("warnings содержит %q при полном score.yaml: %q", forbidden, joined)
		}
	}
}

// TestLoadMissingFeature проверяет, что отсутствие признака в features даёт
// вес 0 без ошибки (§6): признаки считаются по имени, ничего не хардкодится.
func TestLoadMissingFeature(t *testing.T) {
	body := `
features:
  reviews:
    weight: 0.25
multiplier:
  no_own_site: 1.15
scale: 100
thresholds:
  work: 60
  queue: 45
`
	spec, _, err := Load(writeTemp(t, body))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := spec.Weight("freshness"); got != 0 {
		t.Errorf("Weight(freshness) = %v, ожидалось 0 (признака нет в features)", got)
	}
	if got := spec.Weight("reviews"); got != 0.25 {
		t.Errorf("Weight(reviews) = %v, ожидалось 0.25", got)
	}
}

// TestLoadNiches проверяет заполненную секцию niches: значения читаются,
// NichesEmpty сбрасывается.
func TestLoadNiches(t *testing.T) {
	body := `
features:
  reviews:
    weight: 0.25
multiplier:
  no_own_site: 1.15
scale: 100
thresholds:
  work: 60
  queue: 45
niches:
  barbershop: 0.6
`
	spec, warnings, err := Load(writeTemp(t, body))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := spec.Niches["barbershop"]; got != 0.6 {
		t.Errorf("Niches[barbershop] = %v, ожидалось 0.6", got)
	}
	if spec.NichesEmpty {
		t.Error("NichesEmpty = true, ожидалось false при заполненной niches")
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, ожидалось пусто (конфиг полный)", warnings)
	}
}

// TestLoadIncomplete проверяет предупреждения при неполных thresholds и
// features (§6: предупреждение при старте).
func TestLoadIncomplete(t *testing.T) {
	body := `
features:
  reviews:
    weight: 0.25
multiplier:
  no_own_site: 1.15
scale: 100
`
	spec, warnings, err := Load(writeTemp(t, body))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	joined := strings.Join(warnings, "\n")
	if !strings.Contains(joined, "thresholds") {
		t.Errorf("в warnings нет предупреждения о thresholds: %q", joined)
	}
	if spec.Work != 0 || spec.Queue != 0 {
		t.Errorf("Work/Queue = %v/%v, ожидалось 0/0 (в файле нет)", spec.Work, spec.Queue)
	}
}

// TestLoadMissingMultiplierScale проверяет fail-fast (§6, ревью I1): отсутствие
// multiplier.no_own_site или scale в score.yaml — ошибка Load, подстановок
// из кода нет.
func TestLoadMissingMultiplierScale(t *testing.T) {
	base := `
features:
  reviews:
    weight: 0.25
thresholds:
  work: 60
  queue: 45
`
	if _, _, err := Load(writeTemp(t, base+"scale: 100\n")); err == nil {
		t.Error("Load без multiplier вернул nil-error, ожидалась ошибка")
	}
	if _, _, err := Load(writeTemp(t, base+"multiplier:\n  no_own_site: 1.15\n")); err == nil {
		t.Error("Load без scale вернул nil-error, ожидалась ошибка")
	}
}

// TestLoadErrors проверяет ошибки чтения и разбора score.yaml.
func TestLoadErrors(t *testing.T) {
	if _, _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("Load несуществующего файла вернул nil-error")
	}
	bad := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(bad, []byte("features: [не закрыт"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(bad); err == nil {
		t.Error("Load битого YAML вернул nil-error")
	}
}

// writeTemp пишет yaml в временный каталог теста.
func writeTemp(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "score.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
