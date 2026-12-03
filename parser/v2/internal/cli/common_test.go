// Тесты общей инфраструктуры CLI (common.go): openApp — конфиг/score/
// БД из фикстуры во временном каталоге; resolveRun — выбор прогона
// (§11: -run N или последний). Реальных сети и файлов конфига из
// репозитория тест не касается — только t.TempDir().
package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testConfigBody — минимальный валидный config.yaml (§9): пути db/
// export_dir подставляются абсолютными (resolvePath вернёт как есть).
const testConfigBody = `city: Тест
city_slug: test
yandex_region: "43"
user_agent: TestAgent/1.0
score_path: score.yaml
districts:
  - Район
niches:
  - name: Кофейни
    rubrics:
      - кофе
sources:
  yandex: true
  2gis: true
filters:
  min_reviews: 1
  min_rating: 1.0
  max_pages: 2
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
  db: %s
  export_dir: %s
`

// testScoreBody — минимальный score.yaml: multiplier/scale обязательны
// (§6, R2), остальное — по одному значению на секцию.
const testScoreBody = `features:
  reviews:
    weight: 0.25
multiplier:
  no_own_site: 1.15
scale: 100
thresholds:
  work: 60
  queue: 45
niches:
  Кофейни: 0.5
`

// writeFixtures пишет config.yaml + score.yaml во временный каталог;
// db кладётся в подкаталог data (родитель должен существовать для
// sqlite). Возвращает путь конфига, путь БД и каталог экспорта.
func writeFixtures(t *testing.T) (configPath, dbPath, exportDir string) {
	t.Helper()
	dir := t.TempDir()
	dbPath = filepath.Join(dir, "data", "test.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	exportDir = filepath.Join(dir, "out")
	configPath = filepath.Join(dir, "config.yaml")
	body := fmt.Sprintf(testConfigBody, dbPath, exportDir)
	if err := os.WriteFile(configPath, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "score.yaml"), []byte(testScoreBody), 0o600); err != nil {
		t.Fatal(err)
	}
	return configPath, dbPath, exportDir
}

// TestOpenApp — openApp валиден: конфиг прочитан, score загружен, БД открыта.
func TestOpenApp(t *testing.T) {
	configPath, _, _ := writeFixtures(t)

	a, err := openApp(configPath)
	if err != nil {
		t.Fatalf("openApp: %v", err)
	}
	defer a.st.Close()

	if a.cfg.City != "Тест" || a.cfg.CitySlug != "test" {
		t.Errorf("cfg city/slug = %q/%q", a.cfg.City, a.cfg.CitySlug)
	}
	if a.cfg.Filters.MinReviews != 1 || a.cfg.Filters.MinRating != 1.0 {
		t.Errorf("cfg пороги = %d/%v", a.cfg.Filters.MinReviews, a.cfg.Filters.MinRating)
	}
	if a.sc == nil || a.sc.Work != 60 || a.sc.Queue != 45 {
		t.Errorf("score spec не загружен: %+v", a.sc)
	}
	if a.st == nil {
		t.Error("st = nil, БД не открыта")
	}
}

// TestOpenAppBadConfig — ошибка чтения конфига: ошибка завёрнута, app нет.
func TestOpenAppBadConfig(t *testing.T) {
	a, err := openApp(filepath.Join(t.TempDir(), "нет.yaml"))
	if err == nil {
		t.Fatal("openApp без конфига должен ошибиться")
	}
	if a != nil {
		t.Errorf("app при ошибке = %v, хочу nil", a)
	}
	if !strings.Contains(err.Error(), "config") {
		t.Errorf("в ошибке нет «config»: %v", err)
	}
}

// TestResolveRunNoRuns — прогонов нет: ошибка «прогонов нет».
func TestResolveRunNoRuns(t *testing.T) {
	configPath, _, _ := writeFixtures(t)
	a, err := openApp(configPath)
	if err != nil {
		t.Fatalf("openApp: %v", err)
	}
	defer a.st.Close()

	if _, err := resolveRun(a, 0); err == nil {
		t.Fatal("resolveRun без прогонов должен ошибиться")
	} else if !strings.Contains(err.Error(), "прогонов нет") {
		t.Errorf("ошибка = %v, хочу «прогонов нет»", err)
	}
}

// TestResolveRunLast — без флага: самый новый прогон (последний созданный).
func TestResolveRunLast(t *testing.T) {
	configPath, _, _ := writeFixtures(t)
	a, err := openApp(configPath)
	if err != nil {
		t.Fatalf("openApp: %v", err)
	}
	defer a.st.Close()

	first, err := a.st.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun 1: %v", err)
	}
	second, err := a.st.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun 2: %v", err)
	}

	run, err := resolveRun(a, 0)
	if err != nil {
		t.Fatalf("resolveRun: %v", err)
	}
	if run.ID != second {
		t.Errorf("resolveRun(0) = %d, хочу последний %d (первый %d)", run.ID, second, first)
	}
}

// TestResolveRunFlag — флаг -run N: указанный прогон; несуществующий — ошибка.
func TestResolveRunFlag(t *testing.T) {
	configPath, _, _ := writeFixtures(t)
	a, err := openApp(configPath)
	if err != nil {
		t.Fatalf("openApp: %v", err)
	}
	defer a.st.Close()

	first, err := a.st.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if _, err := a.st.CreateRun("Казань"); err != nil {
		t.Fatalf("CreateRun 2: %v", err)
	}

	run, err := resolveRun(a, int(first))
	if err != nil {
		t.Fatalf("resolveRun(%d): %v", first, err)
	}
	if run.ID != first {
		t.Errorf("resolveRun(%d) = %d, хочу %d", first, run.ID, first)
	}

	if _, err := resolveRun(a, 999); err == nil {
		t.Error("resolveRun(999) должен ошибиться: прогона нет")
	}
}
