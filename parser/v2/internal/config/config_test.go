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

// TestLoadDefaultsAndErrors проверяет поведение Load на валидном конфиге и
// ошибки чтения/разбора: rate.robots по умолчанию true, лишних предупреждений
// нет. Конфиг должен быть полным: с M12 недозаполненный конфиг — ошибка
// fail-fast (см. TestLoadValidationErrors).
func TestLoadDefaultsAndErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	body := validConfigBody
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

// validConfigBody — полный валидный конфиг: все обязательные поля заполнены,
// значения в допустимых диапазонах, списки niches/districts/domains непусты
// (предупреждений о деградации нет).
const validConfigBody = `city: Тест
city_slug: test
yandex_region: "43"
user_agent: TestAgent/1.0
score_path: ../score.yaml
districts:
  - Район
niches:
  - name: Ниша
    rubrics:
      - рубрика
sources:
  yandex: true
  2gis: false
filters:
  min_reviews: 10
  min_rating: 3.5
  max_pages: 5
domains:
  booking:
    - book.example
  socials:
    - social.example
  ignore_site:
    - agg.example
rate:
  delay_ms: 100
  jitter_ms: 50
  timeout_ms: 5000
  retries: 2
verify:
  enabled: false
  delay_ms: 1000
  timeout_ms: 12000
  max_per_run: 10
  cache_days: 7
matching:
  coord_meters: 40
  name_threshold: 0.8
storage:
  db: data/test.db
  export_dir: out
`

// writeConfig пишет yaml (UTF-8) во временный каталог и возвращает путь.
func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestLoadValidationErrors — M12: невалидные значения конфига — ошибки
// fail-fast формата «config: <поле>: <причина>», cfg при ошибке nil.
func TestLoadValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		old     string // заменяемый фрагмент validConfigBody
		new     string // чем заменяем
		wantMsg string // что должно быть в сообщении ошибки
	}{
		{"оба источника false", "  yandex: true", "  yandex: false", "config: sources:"},
		{"пустой city", "city: Тест", `city: ""`, "config: city:"},
		{"пустой city_slug", "city_slug: test", `city_slug: ""`, "config: city_slug:"},
		{"пустой yandex_region", `yandex_region: "43"`, `yandex_region: ""`, "config: yandex_region:"},
		{"пустой user_agent", "user_agent: TestAgent/1.0", `user_agent: ""`, "config: user_agent:"},
		{"пустой score_path", "score_path: ../score.yaml", `score_path: ""`, "config: score_path:"},
		{"пробельный score_path", "score_path: ../score.yaml", `score_path: "   "`, "config: score_path:"},
		{"пустой storage.db", "  db: data/test.db", `  db: ""`, "config: storage.db:"},
		{"пробельный storage.db", "  db: data/test.db", `  db: "   "`, "config: storage.db:"},
		{"пустой storage.export_dir", "  export_dir: out", `  export_dir: ""`, "config: storage.export_dir:"},
		{"пробельный storage.export_dir", "  export_dir: out", `  export_dir: "   "`, "config: storage.export_dir:"},
		{"min_reviews < 0", "min_reviews: 10", "min_reviews: -1", "config: filters.min_reviews:"},
		{"min_rating: 5.5", "min_rating: 3.5", "min_rating: 5.5", "config: filters.min_rating:"},
		{"min_rating: .nan", "min_rating: 3.5", "min_rating: .nan", "config: filters.min_rating:"},
		{"city: пробелы", "city: Тест", `city: "   "`, "config: city:"},
		{"max_pages: 0", "max_pages: 5", "max_pages: 0", "config: filters.max_pages:"},
		{"timeout_ms: 0", "timeout_ms: 5000", "timeout_ms: 0", "config: rate.timeout_ms:"},
		{"delay_ms < 0", "delay_ms: 100", "delay_ms: -1", "config: rate.delay_ms:"},
		{"jitter_ms < 0", "jitter_ms: 50", "jitter_ms: -1", "config: rate.jitter_ms:"},
		{"retries < 0", "retries: 2", "retries: -1", "config: rate.retries:"},
		{"verify delay_ms < 0", "delay_ms: 1000", "delay_ms: -1", "config: verify.delay_ms:"},
		{"verify timeout_ms: 0", "timeout_ms: 12000", "timeout_ms: 0", "config: verify.timeout_ms:"},
		{"max_per_run < 0", "max_per_run: 10", "max_per_run: -1", "config: verify.max_per_run:"},
		{"cache_days < 0", "cache_days: 7", "cache_days: -1", "config: verify.cache_days:"},
		{"coord_meters: 0", "coord_meters: 40", "coord_meters: 0", "config: matching.coord_meters:"},
		{"name_threshold: 0", "name_threshold: 0.8", "name_threshold: 0", "config: matching.name_threshold:"},
		{"name_threshold: 1.5", "name_threshold: 0.8", "name_threshold: 1.5", "config: matching.name_threshold:"},
		{"name_threshold: .nan", "name_threshold: 0.8", "name_threshold: .nan", "config: matching.name_threshold:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, _, err := Load(writeConfig(t, strings.Replace(validConfigBody, tt.old, tt.new, 1)))
			if err == nil {
				t.Fatalf("Load: ошибок не было, ожидалась ошибка %q", tt.wantMsg)
			}
			if cfg != nil {
				t.Errorf("Load вернул не-nil cfg при ошибке: %+v", cfg)
			}
			if !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("ошибка %q не содержит %q", err.Error(), tt.wantMsg)
			}
		})
	}
}

// TestLoadValidationWarnings — M12: пустые niches/districts и пустые списки
// domains — ПРЕДУПРЕЖДЕНИЯ, а не ошибки (работа возможна, функциональность
// деградирует); каждый список — отдельное предупреждение.
// TestDistrictFilterConfig — фильтр района по координатам (решение
// 2026-12-04): секция разбирается, DistrictFilter даёт центр/радиус и
// признак «включён»; по умолчанию выключен; невалидные комбинации —
// ошибки fail-fast (радиус без центра, отрицательный радиус, центр вне
// диапазонов координат — даже при выключенном фильтре).
func TestDistrictFilterConfig(t *testing.T) {
	// Валидный: центр + радиус — фильтр включён, значения на месте.
	on := strings.Replace(validConfigBody,
		"filters:",
		"district_center:\n  lat: 55.7887\n  lon: 49.1231\ndistrict_radius_km: 5\nfilters:", 1)
	cfg, _, err := Load(writeConfig(t, on))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	lat, lon, radiusKm, ok := cfg.DistrictFilter()
	if !ok {
		t.Error("фильтр с центром и radius_km=5 должен быть включён")
	}
	if lat != 55.7887 || lon != 49.1231 || radiusKm != 5 {
		t.Errorf("DistrictFilter = %v/%v/%v, хочу 55.7887/49.1231/5", lat, lon, radiusKm)
	}

	// По умолчанию (секций нет) — выключен.
	off, _, err := Load(writeConfig(t, validConfigBody))
	if err != nil {
		t.Fatalf("Load (без секций): %v", err)
	}
	if _, _, radiusKm, ok := off.DistrictFilter(); ok || radiusKm != 0 {
		t.Errorf("DistrictFilter без секций = ok=%v radius=%v, хочу выключено", ok, radiusKm)
	}

	errs := []struct {
		name    string
		body    string
		wantMsg string
	}{
		{"радиус без центра", "district_radius_km: 5", "config: district_center:"},
		{"отрицательный радиус", "district_radius_km: -1", "config: district_radius_km:"},
		{"широта вне диапазона",
			"district_center:\n  lat: 95\n  lon: 49.1\ndistrict_radius_km: 5", "config: district_center.lat:"},
		{"долгота вне диапазона",
			"district_center:\n  lat: 55.7\n  lon: 200\ndistrict_radius_km: 5", "config: district_center.lon:"},
		{"широта вне диапазона при выключенном фильтре",
			"district_center:\n  lat: 95\n  lon: 49.1", "config: district_center.lat:"},
	}
	for _, tc := range errs {
		body := strings.Replace(validConfigBody, "filters:", tc.body+"\nfilters:", 1)
		_, _, err := Load(writeConfig(t, body))
		if err == nil {
			t.Errorf("%s: Load должен ошибиться", tc.name)
			continue
		}
		if !strings.Contains(err.Error(), tc.wantMsg) {
			t.Errorf("%s: ошибка = %v, хочу префикс %q", tc.name, err, tc.wantMsg)
		}
	}
}

func TestLoadValidationWarnings(t *testing.T) {
	tests := []struct {
		name    string
		old     string
		wantMsg string
	}{
		{"пустые districts", "districts:\n  - Район\n", "districts"},
		{"пустые niches", "niches:\n  - name: Ниша\n    rubrics:\n      - рубрика\n", "niches"},
		{"пустой domains.booking", "  booking:\n    - book.example\n", "domains.booking"},
		{"пустой domains.socials", "  socials:\n    - social.example\n", "domains.socials"},
		{"пустой domains.ignore_site", "  ignore_site:\n    - agg.example\n", "domains.ignore_site"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, warnings, err := Load(writeConfig(t, strings.Replace(validConfigBody, tt.old, "", 1)))
			if err != nil {
				t.Fatalf("Load: %v — предупреждение не должно быть ошибкой", err)
			}
			if cfg == nil {
				t.Fatal("Load вернул nil cfg без ошибки")
			}
			joined := strings.Join(warnings, "\n")
			if !strings.Contains(joined, tt.wantMsg) {
				t.Errorf("в warnings нет %q: %q", tt.wantMsg, joined)
			}
		})
	}
}

// TestLoadTrimPathFields — остаток ревью Ф3: raw-значения путевых полей
// обрезаются strings.TrimSpace ДО resolvePath — обрамлённые пробелы не
// превращают относительный путь в «абсолютный с мусором», а пробельно-пустое
// значение попадает под существующую ошибку «значение не заполнено».
func TestLoadTrimPathFields(t *testing.T) {
	body := strings.Replace(validConfigBody, "score_path: ../score.yaml", `score_path: "  ../score.yaml  "`, 1)
	body = strings.Replace(body, "  db: data/test.db", `  db: "  data/test.db  "`, 1)
	body = strings.Replace(body, "  export_dir: out", `  export_dir: "  out  "`, 1)
	path := writeConfig(t, body)

	cfg, _, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	dir := filepath.Dir(path)
	if want := filepath.Join(dir, "../score.yaml"); cfg.ScorePath != want {
		t.Errorf("ScorePath = %q, ожидалось %q (без пробелов)", cfg.ScorePath, want)
	}
	if want := filepath.Join(dir, "data/test.db"); cfg.Storage.DB != want {
		t.Errorf("Storage.DB = %q, ожидалось %q (без пробелов)", cfg.Storage.DB, want)
	}
	if want := filepath.Join(dir, "out"); cfg.Storage.ExportDir != want {
		t.Errorf("Storage.ExportDir = %q, ожидалось %q (без пробелов)", cfg.Storage.ExportDir, want)
	}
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
