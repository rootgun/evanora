## Commits
6b3c00b feat(v2): config + ╨║╨╛╨╜╤ä╨╕╨│ v2 ╤ü domains/robots (┬º9)

## Stat
 parser/v2/config.yaml                    | 225 +++++++++++++++++++++++++++++++
 parser/v2/internal/config/config.go      | 210 +++++++++++++++++++++++++++++
 parser/v2/internal/config/config_test.go | 183 +++++++++++++++++++++++++
 3 files changed, 618 insertions(+)

## Diff
diff --git a/parser/v2/config.yaml b/parser/v2/config.yaml
new file mode 100644
index 0000000..c0adcff
--- /dev/null
+++ b/parser/v2/config.yaml
@@ -0,0 +1,225 @@
+# Конфиг парсера v2.
+#
+# Значения секций city/districts/niches/sources/filters/verify/rate/matching/
+# user_agent взяты из parser/config.yaml (живой конфиг v1-бинарника).
+# Добавления v2 (V2-SPEC §9): rate.robots, domains, storage v2, score_path.
+# Секции browser/telegram/quality/storage.raw_jsonl в v2 не используются —
+# при загрузке Load предупреждает о них (V2-SPEC §2).
+
+city: Казань
+city_slug: kazan
+yandex_region: "43"
+
+# Яндекс отдаёт максимум ~75 организаций на один поисковый запрос.
+# Районные варианты умножают покрытие, 2ГИС остаётся без изменений.
+districts:
+  - Вахитовский
+  - Приволжский
+  - Советский
+  - Ново-Савиновский
+  - Авиастроительный
+  - Кировский
+  - Московский
+
+niches:
+  - name: Красота и уход
+    rubrics:
+      - барбершоп
+      - салон красоты
+      - ногтевая студия
+      - массаж
+      - косметология
+      - брови и ресницы
+      - тату салон
+      - эпиляция
+      - парикмахерская
+      - шугаринг
+      - лазерная эпиляция
+      - спа
+  - name: Медицина
+    rubrics:
+      - стоматология
+      - медицинский центр
+      - клиника
+      - лаборатория
+      - узи
+      - офтальмология
+      - имплантация зубов
+      - ортодонтия
+      - пластическая хирургия
+      - дерматология
+  - name: Ремонт и стройка
+    rubrics:
+      - ремонт квартир
+      - натяжные потолки
+      - окна
+      - кухни на заказ
+      - шкафы-купе
+      - электрик
+      - сантехника
+      - дизайн интерьера
+      - ремонт под ключ
+      - клининг
+      - заборы
+      - кондиционеры
+
+sources:
+  yandex: true
+  2gis: true
+
+# Путь к score.yaml (веса solvency) — относительно каталога этого конфига.
+score_path: ../../score.yaml
+
+filters:
+  min_reviews: 50
+  min_rating: 4.0
+  max_pages: 80
+  ignore_booking_sites: true
+
+# Секция v1: в v2 tier считается по score.yaml.thresholds (R2), поля
+# игнорируются с предупреждением при загрузке.
+quality:
+  tier_a_score: 70
+  tier_b_score: 45
+  telegram_limit: 30
+  max_shared_phone: 3
+  niche_value:
+    Красота и уход: 1.0
+    Медицина: 1.25
+    Ремонт и стройка: 1.35
+    Прочее: 0.7
+
+verify:
+  enabled: true
+  delay_ms: 2000
+  timeout_ms: 12000
+  max_per_run: 100
+  cache_days: 30
+
+rate:
+  delay_ms: 1100
+  jitter_ms: 400
+  timeout_ms: 30000
+  retries: 3
+  robots: true # NEW (R3): уважать robots.txt
+
+# NEW (LinkKind/has_site): классификация хостов. Совпадение — точное имя хоста
+# или суффикс-домен (*.{домен}). Списки перенесены из бинарника v1 (RECON §5),
+# изменение списка — правкой конфига, без кода.
+domains:
+  booking: # онлайн-запись (filters.ignore_booking_sites)
+    - yclients.com
+    - yclients.ru
+    - dikidi.ru
+    - dikidi.net
+    - navse360.ru
+    - beautypro.ru
+    - sberhealth.ru
+  socials: # соцсети/мессенджеры → orgs.socials
+    - vk.com
+    - vk.ru
+    - t.me
+    - telegram.me
+    - wa.me
+    - whatsapp.com
+    - max.ru
+    - instagram.com
+    - facebook.com
+    - ok.ru
+    - youtube.com
+    - youtu.be
+    - tiktok.com
+    - taplink.cc
+    - linktr.ee
+  ignore_site: # не «свой сайт» (агрегаторы, справочники, СМИ) — 66 доменов
+    - yclients.com
+    - yclients.ru
+    - navse360.ru
+    - dikidi.ru
+    - dikidi.net
+    - beautypro.ru
+    - vk.com
+    - vk.ru
+    - t.me
+    - telegram.me
+    - wa.me
+    - whatsapp.com
+    - max.ru
+    - instagram.com
+    - facebook.com
+    - ok.ru
+    - youtube.com
+    - youtu.be
+    - tiktok.com
+    - 2gis.ru
+    - flamp.ru
+    - yandex.ru
+    - ya.ru
+    - google.com
+    - goo.gl
+    - zoon.ru
+    - prodoctorov.ru
+    - napopravku.ru
+    - docdoc.ru
+    - sberhealth.ru
+    - yell.ru
+    - otzovik.com
+    - avito.ru
+    - youla.ru
+    - taplink.cc
+    - linktr.ee
+    - link.2gis.ru
+    - rubri.co
+    - mydash.ru
+    - spr.ru
+    - orgpage.ru
+    - orgportal.ru
+    - wikimapia.org
+    - wikipedia.org
+    - tripadvisor.ru
+    - tripadvisor.com
+    - hh.ru
+    - rabota.ru
+    - dzen.ru
+    - mail.ru
+    - livejournal.com
+    - pinterest.com
+    - tumblr.com
+    - viber.com
+    - telegram.org
+    - medportal.ru
+    - kp.ru
+    - ria.ru
+    - rbc.ru
+    - whocalls.me
+    - spravportal.ru
+    - zvonili.com
+    - kto-zvonil.com
+    - phonebook.ru
+    - telpoisk.ru
+    - nums.ru
+
+# storage v2 до приёмки: своя БД и свой каталог экспорта (эталонные
+# parser/data/scraper.db и parser/data/export не трогаются).
+storage:
+  db: ../data/v2.db
+  export_dir: ../data/export-v2
+  raw_jsonl: true # v1-поле, в v2 игнорируется с предупреждением
+
+# Секция v1: в v2 браузера нет, игнорируется с предупреждением.
+browser:
+  fallback: true
+  headless: true
+  profile_dir: data/browser
+  binary: ""
+  timeout_ms: 45000
+
+matching:
+  coord_meters: 40
+  name_threshold: 0.8
+
+# Секция v1: Telegram в v2 отсутствует, игнорируется с предупреждением.
+telegram:
+  delay_ms: 1200
+
+user_agent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36"
diff --git a/parser/v2/internal/config/config.go b/parser/v2/internal/config/config.go
new file mode 100644
index 0000000..7922904
--- /dev/null
+++ b/parser/v2/internal/config/config.go
@@ -0,0 +1,210 @@
+// Package config — чтение config.yaml парсера v2.
+//
+// Конфиг v2 — это конфиг v1 плюс добавления V2-SPEC §9 (domains, rate.robots,
+// storage v2, score_path). Секции v1, которых в v2 нет (browser, telegram,
+// quality, storage.raw_jsonl), загрузку не прерывают: они пропускаются, а Load
+// возвращает список предупреждений о них (§2 спеки).
+package config
+
+import (
+	"fmt"
+	"os"
+	"path/filepath"
+
+	"gopkg.in/yaml.v3"
+)
+
+// Config — настройки парсера v2. Storage.DB, Storage.ExportDir и ScorePath
+// уже разрешены относительно каталога конфига.
+type Config struct {
+	City         string
+	CitySlug     string
+	YandexRegion string
+	UserAgent    string
+	ScorePath    string
+	Districts    []string
+	Niches       map[string][]string // ниша → рубрики
+	Sources      struct {
+		Yandex bool
+		Twogis bool
+	}
+	Filters struct {
+		MinReviews         int
+		MinRating          float64
+		MaxPages           int
+		IgnoreBookingSites bool
+	}
+	Domains struct {
+		Booking    []string
+		Socials    []string
+		IgnoreSite []string
+	}
+	Rate struct {
+		DelayMS   int
+		JitterMS  int
+		TimeoutMS int
+		Retries   int
+		Robots    bool
+	}
+	Verify struct {
+		Enabled   bool
+		DelayMS   int
+		TimeoutMS int
+		MaxPerRun int
+		CacheDays int
+	}
+	Matching struct {
+		CoordMeters   int
+		NameThreshold float64
+	}
+	Storage struct {
+		DB        string
+		ExportDir string
+	}
+}
+
+// rawConfig — YAML-схема конфига, включая секции v1, которые v2 игнорирует.
+// Указатели нужны, чтобы отличить отсутствующий ключ от нулевого значения.
+type rawConfig struct {
+	City         string   `yaml:"city"`
+	CitySlug     string   `yaml:"city_slug"`
+	YandexRegion string   `yaml:"yandex_region"`
+	UserAgent    string   `yaml:"user_agent"`
+	ScorePath    string   `yaml:"score_path"`
+	Districts    []string `yaml:"districts"`
+	Niches       []struct {
+		Name    string   `yaml:"name"`
+		Rubrics []string `yaml:"rubrics"`
+	} `yaml:"niches"`
+	Sources struct {
+		Yandex bool `yaml:"yandex"`
+		Twogis bool `yaml:"2gis"`
+	} `yaml:"sources"`
+	Filters struct {
+		MinReviews         int     `yaml:"min_reviews"`
+		MinRating          float64 `yaml:"min_rating"`
+		MaxPages           int     `yaml:"max_pages"`
+		IgnoreBookingSites bool    `yaml:"ignore_booking_sites"`
+	} `yaml:"filters"`
+	Domains struct {
+		Booking    []string `yaml:"booking"`
+		Socials    []string `yaml:"socials"`
+		IgnoreSite []string `yaml:"ignore_site"`
+	} `yaml:"domains"`
+	Rate struct {
+		DelayMS   int  `yaml:"delay_ms"`
+		JitterMS  int  `yaml:"jitter_ms"`
+		TimeoutMS int  `yaml:"timeout_ms"`
+		Retries   int  `yaml:"retries"`
+		Robots    bool `yaml:"robots"`
+	} `yaml:"rate"`
+	Verify struct {
+		Enabled   bool `yaml:"enabled"`
+		DelayMS   int  `yaml:"delay_ms"`
+		TimeoutMS int  `yaml:"timeout_ms"`
+		MaxPerRun int  `yaml:"max_per_run"`
+		CacheDays int  `yaml:"cache_days"`
+	} `yaml:"verify"`
+	Matching struct {
+		CoordMeters   int     `yaml:"coord_meters"`
+		NameThreshold float64 `yaml:"name_threshold"`
+	} `yaml:"matching"`
+	Storage struct {
+		DB        string `yaml:"db"`
+		ExportDir string `yaml:"export_dir"`
+		RawJSONL  *bool  `yaml:"raw_jsonl"`
+	} `yaml:"storage"`
+
+	// Игнорируемые секции v1 — нужны только для предупреждений.
+	Quality struct {
+		TierAScore     *float64           `yaml:"tier_a_score"`
+		TierBScore     *float64           `yaml:"tier_b_score"`
+		TelegramLimit  *int               `yaml:"telegram_limit"`
+		MaxSharedPhone *int               `yaml:"max_shared_phone"`
+		NicheValue     map[string]float64 `yaml:"niche_value"`
+	} `yaml:"quality"`
+	Browser  *yaml.Node `yaml:"browser"`
+	Telegram *yaml.Node `yaml:"telegram"`
+}
+
+// Load читает config.yaml по пути path и возвращает настройки и предупреждения
+// о секциях, которые v2 игнорирует. Пути storage и score_path разрешаются
+// относительно каталога конфига.
+func Load(path string) (*Config, []string, error) {
+	data, err := os.ReadFile(path)
+	if err != nil {
+		return nil, nil, fmt.Errorf("config: чтение %s: %w", path, err)
+	}
+	raw := rawConfig{}
+	raw.Rate.Robots = true // R3: robots.txt уважается по умолчанию
+	if err := yaml.Unmarshal(data, &raw); err != nil {
+		return nil, nil, fmt.Errorf("config: разбор %s: %w", path, err)
+	}
+
+	base := filepath.Dir(path)
+	cfg := &Config{
+		City:         raw.City,
+		CitySlug:     raw.CitySlug,
+		YandexRegion: raw.YandexRegion,
+		UserAgent:    raw.UserAgent,
+		ScorePath:    resolvePath(base, raw.ScorePath),
+		Districts:    raw.Districts,
+		Niches:       make(map[string][]string, len(raw.Niches)),
+	}
+	for _, n := range raw.Niches {
+		cfg.Niches[n.Name] = n.Rubrics
+	}
+	cfg.Sources.Yandex = raw.Sources.Yandex
+	cfg.Sources.Twogis = raw.Sources.Twogis
+	cfg.Filters.MinReviews = raw.Filters.MinReviews
+	cfg.Filters.MinRating = raw.Filters.MinRating
+	cfg.Filters.MaxPages = raw.Filters.MaxPages
+	cfg.Filters.IgnoreBookingSites = raw.Filters.IgnoreBookingSites
+	cfg.Domains.Booking = raw.Domains.Booking
+	cfg.Domains.Socials = raw.Domains.Socials
+	cfg.Domains.IgnoreSite = raw.Domains.IgnoreSite
+	cfg.Rate.DelayMS = raw.Rate.DelayMS
+	cfg.Rate.JitterMS = raw.Rate.JitterMS
+	cfg.Rate.TimeoutMS = raw.Rate.TimeoutMS
+	cfg.Rate.Retries = raw.Rate.Retries
+	cfg.Rate.Robots = raw.Rate.Robots
+	cfg.Verify.Enabled = raw.Verify.Enabled
+	cfg.Verify.DelayMS = raw.Verify.DelayMS
+	cfg.Verify.TimeoutMS = raw.Verify.TimeoutMS
+	cfg.Verify.MaxPerRun = raw.Verify.MaxPerRun
+	cfg.Verify.CacheDays = raw.Verify.CacheDays
+	cfg.Matching.CoordMeters = raw.Matching.CoordMeters
+	cfg.Matching.NameThreshold = raw.Matching.NameThreshold
+	cfg.Storage.DB = resolvePath(base, raw.Storage.DB)
+	cfg.Storage.ExportDir = resolvePath(base, raw.Storage.ExportDir)
+
+	return cfg, raw.warnings(), nil
+}
+
+// warnings перечисляет секции v1, которые v2 не использует (§2 спеки).
+func (r *rawConfig) warnings() []string {
+	var w []string
+	add := func(condition bool, msg string) {
+		if condition {
+			w = append(w, msg)
+		}
+	}
+	add(r.Browser != nil, "browser: секция игнорируется в v2 (браузер не используется)")
+	add(r.Telegram != nil, "telegram: секция игнорируется в v2 (Telegram отсутствует)")
+	add(r.Storage.RawJSONL != nil, "storage.raw_jsonl: игнорируется в v2")
+	add(r.Quality.TierAScore != nil, "quality.tier_a_score: игнорируется в v2, tier считается по score.yaml.thresholds")
+	add(r.Quality.TierBScore != nil, "quality.tier_b_score: игнорируется в v2, tier считается по score.yaml.thresholds")
+	add(len(r.Quality.NicheValue) > 0, "quality.niche_value: игнорируется в v2, solvency считается строго по score.yaml")
+	add(r.Quality.TelegramLimit != nil, "quality.telegram_limit: не переносится в v2 (Telegram отсутствует)")
+	add(r.Quality.MaxSharedPhone != nil, "quality.max_shared_phone: не переносится в v2 (Telegram отсутствует)")
+	return w
+}
+
+// resolvePath разрешает путь p относительно каталога конфига base.
+// Пустое значение и абсолютный путь возвращаются как есть.
+func resolvePath(base, p string) string {
+	if p == "" || filepath.IsAbs(p) {
+		return p
+	}
+	return filepath.Join(base, p)
+}
diff --git a/parser/v2/internal/config/config_test.go b/parser/v2/internal/config/config_test.go
new file mode 100644
index 0000000..bac165d
--- /dev/null
+++ b/parser/v2/internal/config/config_test.go
@@ -0,0 +1,183 @@
+package config
+
+import (
+	"os"
+	"path/filepath"
+	"strings"
+	"testing"
+)
+
+// TestLoadV2Config проверяет реальный конфиг модуля: значения из v1-конфига,
+// добавления §9 спеки (domains/robots/storage/score_path) и предупреждения
+// об игнорируемых секциях.
+func TestLoadV2Config(t *testing.T) {
+	path := filepath.Join("..", "..", "config.yaml")
+	cfg, warnings, err := Load(path)
+	if err != nil {
+		t.Fatalf("Load(%q): %v", path, err)
+	}
+
+	// Город и общие скаляры — значения parser/config.yaml (v1).
+	if cfg.City != "Казань" {
+		t.Errorf("City = %q, ожидалось %q", cfg.City, "Казань")
+	}
+	if cfg.CitySlug != "kazan" {
+		t.Errorf("CitySlug = %q, ожидалось %q", cfg.CitySlug, "kazan")
+	}
+	if cfg.YandexRegion != "43" {
+		t.Errorf("YandexRegion = %q, ожидалось %q", cfg.YandexRegion, "43")
+	}
+	if !strings.Contains(cfg.UserAgent, "Mozilla/5.0") {
+		t.Errorf("UserAgent = %q, ожидалась строка Mozilla/5.0", cfg.UserAgent)
+	}
+
+	wantDistricts := []string{
+		"Вахитовский", "Приволжский", "Советский", "Ново-Савиновский",
+		"Авиастроительный", "Кировский", "Московский",
+	}
+	if len(cfg.Districts) != len(wantDistricts) {
+		t.Fatalf("Districts = %v, ожидалось %v", cfg.Districts, wantDistricts)
+	}
+	for i, d := range wantDistricts {
+		if cfg.Districts[i] != d {
+			t.Errorf("Districts[%d] = %q, ожидалось %q", i, cfg.Districts[i], d)
+		}
+	}
+
+	// niches: name → rubrics (§2).
+	if len(cfg.Niches) != 3 {
+		t.Fatalf("len(Niches) = %d, ожидалось 3", len(cfg.Niches))
+	}
+	if got := cfg.Niches["Красота и уход"]; len(got) != 12 || got[0] != "барбершоп" {
+		t.Errorf("Niches[Красота и уход] = %v, ожидалось 12 рубрик начиная с барбершоп", got)
+	}
+	if got := cfg.Niches["Медицина"]; len(got) != 10 || got[0] != "стоматология" {
+		t.Errorf("Niches[Медицина] = %v, ожидалось 10 рубрик начиная со стоматологии", got)
+	}
+	if got := cfg.Niches["Ремонт и стройка"]; len(got) != 12 || got[0] != "ремонт квартир" {
+		t.Errorf("Niches[Ремонт и стройка] = %v, ожидалось 12 рубрик начиная с ремонта квартир", got)
+	}
+
+	// Источники, фильтры, matching — значения v1.
+	if !cfg.Sources.Yandex || !cfg.Sources.Twogis {
+		t.Errorf("Sources = %+v, ожидались оба источника включёнными", cfg.Sources)
+	}
+	if cfg.Filters.MinReviews != 50 || cfg.Filters.MinRating != 4.0 ||
+		cfg.Filters.MaxPages != 80 || !cfg.Filters.IgnoreBookingSites {
+		t.Errorf("Filters = %+v, ожидалось {50 4 80 true}", cfg.Filters)
+	}
+	if cfg.Matching.CoordMeters != 40 || cfg.Matching.NameThreshold != 0.8 {
+		t.Errorf("Matching = %+v, ожидалось {40 0.8}", cfg.Matching)
+	}
+
+	// rate: значения v1 + robots: true (§9, R3).
+	if cfg.Rate.DelayMS != 1100 || cfg.Rate.JitterMS != 400 ||
+		cfg.Rate.TimeoutMS != 30000 || cfg.Rate.Retries != 3 {
+		t.Errorf("Rate = %+v, ожидалось {1100 400 30000 3}", cfg.Rate)
+	}
+	if !cfg.Rate.Robots {
+		t.Error("Rate.Robots = false, ожидалось true (§9)")
+	}
+
+	// verify — значения v1.
+	if !cfg.Verify.Enabled || cfg.Verify.DelayMS != 2000 || cfg.Verify.TimeoutMS != 12000 ||
+		cfg.Verify.MaxPerRun != 100 || cfg.Verify.CacheDays != 30 {
+		t.Errorf("Verify = %+v, ожидалось {true 2000 12000 100 30}", cfg.Verify)
+	}
+
+	// domains — дословные списки V2-SPEC §9.
+	if len(cfg.Domains.Booking) != 7 {
+		t.Errorf("len(Domains.Booking) = %d, ожидалось 7", len(cfg.Domains.Booking))
+	}
+	if len(cfg.Domains.Socials) != 15 {
+		t.Errorf("len(Domains.Socials) = %d, ожидалось 15", len(cfg.Domains.Socials))
+	}
+	if len(cfg.Domains.IgnoreSite) != 66 {
+		t.Errorf("len(Domains.IgnoreSite) = %d, ожидалось 66", len(cfg.Domains.IgnoreSite))
+	}
+	for _, c := range []struct {
+		list []string
+		want string
+	}{
+		{cfg.Domains.Booking, "yclients.com"},
+		{cfg.Domains.Socials, "t.me"},
+		{cfg.Domains.IgnoreSite, "2gis.ru"},
+		{cfg.Domains.IgnoreSite, "nums.ru"},
+	} {
+		if !contains(c.list, c.want) {
+			t.Errorf("в списке доменов нет %q: %v", c.want, c.list)
+		}
+	}
+
+	// storage и score_path разрешены относительно каталога конфига.
+	base := filepath.Dir(path)
+	if want := filepath.Join(base, "../data/v2.db"); cfg.Storage.DB != want {
+		t.Errorf("Storage.DB = %q, ожидалось %q", cfg.Storage.DB, want)
+	}
+	if want := filepath.Join(base, "../data/export-v2"); cfg.Storage.ExportDir != want {
+		t.Errorf("Storage.ExportDir = %q, ожидалось %q", cfg.Storage.ExportDir, want)
+	}
+	if want := filepath.Join(base, "../../score.yaml"); cfg.ScorePath != want {
+		t.Errorf("ScorePath = %q, ожидалось %q", cfg.ScorePath, want)
+	}
+	if _, err := os.Stat(cfg.ScorePath); err != nil {
+		t.Errorf("ScorePath %q недоступен: %v", cfg.ScorePath, err)
+	}
+
+	// Игнорируемые секции v1 должны попасть в предупреждения (§2).
+	joined := strings.Join(warnings, "\n")
+	for _, name := range []string{"browser", "telegram", "raw_jsonl", "tier_a_score", "niche_value"} {
+		if !strings.Contains(joined, name) {
+			t.Errorf("в warnings нет %q: %q", name, joined)
+		}
+	}
+}
+
+// TestLoadDefaultsAndErrors проверяет поведение на минимальном конфиге и ошибки
+// чтения/разбора: rate.robots по умолчанию true, лишних предупреждений нет.
+func TestLoadDefaultsAndErrors(t *testing.T) {
+	dir := t.TempDir()
+	path := filepath.Join(dir, "config.yaml")
+	body := "city: Тест\nrate:\n  delay_ms: 100\nstorage:\n  db: data/test.db\n"
+	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
+		t.Fatal(err)
+	}
+
+	cfg, warnings, err := Load(path)
+	if err != nil {
+		t.Fatalf("Load: %v", err)
+	}
+	if !cfg.Rate.Robots {
+		t.Error("Rate.Robots = false при отсутствии ключа, ожидалось true (default R3)")
+	}
+	if cfg.Rate.DelayMS != 100 {
+		t.Errorf("Rate.DelayMS = %d, ожидалось 100", cfg.Rate.DelayMS)
+	}
+	if len(warnings) != 0 {
+		t.Errorf("warnings = %v, ожидалось пусто", warnings)
+	}
+	if want := filepath.Join(dir, "data/test.db"); cfg.Storage.DB != want {
+		t.Errorf("Storage.DB = %q, ожидалось %q", cfg.Storage.DB, want)
+	}
+
+	if _, _, err := Load(filepath.Join(dir, "missing.yaml")); err == nil {
+		t.Error("Load несуществующего файла вернул nil-error")
+	}
+
+	bad := filepath.Join(dir, "bad.yaml")
+	if err := os.WriteFile(bad, []byte("city: [не закрыт"), 0o600); err != nil {
+		t.Fatal(err)
+	}
+	if _, _, err := Load(bad); err == nil {
+		t.Error("Load битого YAML вернул nil-error")
+	}
+}
+
+func contains(list []string, want string) bool {
+	for _, v := range list {
+		if v == want {
+			return true
+		}
+	}
+	return false
+}

