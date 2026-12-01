package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoadV2Config проверяет реальный конфиг модуля: значения из v1-конфига,
// добавления §9 спеки (domains/robots/storage/score_path) и предупреждения
// об игнорируемых секциях.
func TestLoadV2Config(t *testing.T) {
	path := filepath.Join("..", "..", "config.yaml")
	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load(%q): %v", path, err)
	}

	// Город и общие скаляры — значения parser/config.yaml (v1).
	if cfg.City != "Казань" {
		t.Errorf("City = %q, ожидалось %q", cfg.City, "Казань")
	}
	if cfg.CitySlug != "kazan" {
		t.Errorf("CitySlug = %q, ожидалось %q", cfg.CitySlug, "kazan")
	}
	if cfg.YandexRegion != "43" {
		t.Errorf("YandexRegion = %q, ожидалось %q", cfg.YandexRegion, "43")
	}
	if !strings.Contains(cfg.UserAgent, "Mozilla/5.0") {
		t.Errorf("UserAgent = %q, ожидалась строка Mozilla/5.0", cfg.UserAgent)
	}

	wantDistricts := []string{
		"Вахитовский", "Приволжский", "Советский", "Ново-Савиновский",
		"Авиастроительный", "Кировский", "Московский",
	}
	if len(cfg.Districts) != len(wantDistricts) {
		t.Fatalf("Districts = %v, ожидалось %v", cfg.Districts, wantDistricts)
	}
	for i, d := range wantDistricts {
		if cfg.Districts[i] != d {
			t.Errorf("Districts[%d] = %q, ожидалось %q", i, cfg.Districts[i], d)
		}
	}

	// niches: name → rubrics (§2).
	if len(cfg.Niches) != 3 {
		t.Fatalf("len(Niches) = %d, ожидалось 3", len(cfg.Niches))
	}
	if got := cfg.Niches["Красота и уход"]; len(got) != 12 || got[0] != "барбершоп" {
		t.Errorf("Niches[Красота и уход] = %v, ожидалось 12 рубрик начиная с барбершоп", got)
	}
	if got := cfg.Niches["Медицина"]; len(got) != 10 || got[0] != "стоматология" {
		t.Errorf("Niches[Медицина] = %v, ожидалось 10 рубрик начиная со стоматологии", got)
	}
	if got := cfg.Niches["Ремонт и стройка"]; len(got) != 12 || got[0] != "ремонт квартир" {
		t.Errorf("Niches[Ремонт и стройка] = %v, ожидалось 12 рубрик начиная с ремонта квартир", got)
	}

	// Источники, фильтры, matching — значения v1.
	if !cfg.Sources.Yandex || !cfg.Sources.Twogis {
		t.Errorf("Sources = %+v, ожидались оба источника включёнными", cfg.Sources)
	}
	if cfg.Filters.MinReviews != 50 || cfg.Filters.MinRating != 4.0 ||
		cfg.Filters.MaxPages != 80 || !cfg.Filters.IgnoreBookingSites {
		t.Errorf("Filters = %+v, ожидалось {50 4 80 true}", cfg.Filters)
	}
	if cfg.Matching.CoordMeters != 40 || cfg.Matching.NameThreshold != 0.8 {
		t.Errorf("Matching = %+v, ожидалось {40 0.8}", cfg.Matching)
	}

	// rate: значения v1 + robots: true (§9, R3).
	if cfg.Rate.DelayMS != 1100 || cfg.Rate.JitterMS != 400 ||
		cfg.Rate.TimeoutMS != 30000 || cfg.Rate.Retries != 3 {
		t.Errorf("Rate = %+v, ожидалось {1100 400 30000 3}", cfg.Rate)
	}
	if !cfg.Rate.Robots {
		t.Error("Rate.Robots = false, ожидалось true (§9)")
	}

	// verify — значения v1.
	if !cfg.Verify.Enabled || cfg.Verify.DelayMS != 2000 || cfg.Verify.TimeoutMS != 12000 ||
		cfg.Verify.MaxPerRun != 100 || cfg.Verify.CacheDays != 30 {
		t.Errorf("Verify = %+v, ожидалось {true 2000 12000 100 30}", cfg.Verify)
	}

	// domains — дословные списки V2-SPEC §9.
	if len(cfg.Domains.Booking) != 7 {
		t.Errorf("len(Domains.Booking) = %d, ожидалось 7", len(cfg.Domains.Booking))
	}
	if len(cfg.Domains.Socials) != 15 {
		t.Errorf("len(Domains.Socials) = %d, ожидалось 15", len(cfg.Domains.Socials))
	}
	if len(cfg.Domains.IgnoreSite) != 66 {
		t.Errorf("len(Domains.IgnoreSite) = %d, ожидалось 66", len(cfg.Domains.IgnoreSite))
	}
	for _, c := range []struct {
		list []string
		want string
	}{
		{cfg.Domains.Booking, "yclients.com"},
		{cfg.Domains.Socials, "t.me"},
		{cfg.Domains.IgnoreSite, "2gis.ru"},
		{cfg.Domains.IgnoreSite, "nums.ru"},
	} {
		if !contains(c.list, c.want) {
			t.Errorf("в списке доменов нет %q: %v", c.want, c.list)
		}
	}

	// storage и score_path разрешены относительно каталога конфига —
	// результат абсолютный (не зависит от CWD процесса).
	absBase, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		t.Fatalf("Abs: %v", err)
	}
	if want := filepath.Join(absBase, "../data/v2.db"); cfg.Storage.DB != want {
		t.Errorf("Storage.DB = %q, ожидалось %q", cfg.Storage.DB, want)
	}
	if want := filepath.Join(absBase, "../data/export-v2"); cfg.Storage.ExportDir != want {
		t.Errorf("Storage.ExportDir = %q, ожидалось %q", cfg.Storage.ExportDir, want)
	}
	if want := filepath.Join(absBase, "../../score.yaml"); cfg.ScorePath != want {
		t.Errorf("ScorePath = %q, ожидалось %q", cfg.ScorePath, want)
	}
	if _, err := os.Stat(cfg.ScorePath); err != nil {
		t.Errorf("ScorePath %q недоступен: %v", cfg.ScorePath, err)
	}

	// Игнорируемые секции v1 должны попасть в предупреждения (§2).
	joined := strings.Join(warnings, "\n")
	for _, name := range []string{"browser", "telegram", "raw_jsonl", "tier_a_score", "niche_value"} {
		if !strings.Contains(joined, name) {
			t.Errorf("в warnings нет %q: %q", name, joined)
		}
	}
}

// TestLoadDefaultsAndErrors проверяет поведение на минимальном конфиге и ошибки
// чтения/разбора: rate.robots по умолчанию true, лишних предупреждений нет.
func TestLoadDefaultsAndErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	body := "city: Тест\nrate:\n  delay_ms: 100\nstorage:\n  db: data/test.db\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.Rate.Robots {
		t.Error("Rate.Robots = false при отсутствии ключа, ожидалось true (default R3)")
	}
	if cfg.Rate.DelayMS != 100 {
		t.Errorf("Rate.DelayMS = %d, ожидалось 100", cfg.Rate.DelayMS)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, ожидалось пусто", warnings)
	}
	if want := filepath.Join(dir, "data/test.db"); cfg.Storage.DB != want {
		t.Errorf("Storage.DB = %q, ожидалось %q", cfg.Storage.DB, want)
	}

	if _, _, err := Load(filepath.Join(dir, "missing.yaml")); err == nil {
		t.Error("Load несуществующего файла вернул nil-error")
	}

	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, []byte("city: [не закрыт"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(bad); err == nil {
		t.Error("Load битого YAML вернул nil-error")
	}
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// TestResolvePathCWDIndependent проверяет M4: база приводится к абсолютному
// виду (filepath.Abs), поэтому результат не зависит от рабочего каталога
// процесса; пустое и абсолютное значения возвращаются как есть.
func TestResolvePathCWDIndependent(t *testing.T) {
	got := resolvePath(filepath.Join("relative", "config", "dir"), filepath.Join("data", "db.sqlite"))
	if !filepath.IsAbs(got) {
		t.Errorf("resolvePath вернул относительный путь %q — зависимости от CWD нет быть не должно", got)
	}
	want, err := filepath.Abs(filepath.Join("relative", "config", "dir", "data", "db.sqlite"))
	if err != nil {
		t.Fatalf("Abs: %v", err)
	}
	if got != want {
		t.Errorf("resolvePath = %q, ожидалось %q", got, want)
	}

	if got := resolvePath("dir", ""); got != "" {
		t.Errorf("пустой путь должен возвращаться как есть, получено %q", got)
	}
	abs := t.TempDir()
	if !filepath.IsAbs(abs) {
		t.Fatalf("TempDir не абсолютный: %q", abs)
	}
	if got := resolvePath("dir", filepath.Join(abs, "db.sqlite")); got != filepath.Join(abs, "db.sqlite") {
		t.Errorf("абсолютный путь должен возвращаться как есть: %q != %q", got, filepath.Join(abs, "db.sqlite"))
	}
}
