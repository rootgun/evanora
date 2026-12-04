// Package config — чтение config.yaml парсера v2.
//
// Конфиг v2 — это конфиг v1 плюс добавления V2-SPEC §9 (domains, rate.robots,
// storage v2, score_path). Секции v1, которых в v2 нет (browser, telegram,
// quality, storage.raw_jsonl), загрузку не прерывают: они пропускаются, а Load
// возвращает список предупреждений о них (§2 спеки).
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config — настройки парсера v2. Storage.DB, Storage.ExportDir и ScorePath
// уже разрешены относительно каталога конфига.
type Config struct {
	City         string
	CitySlug     string
	YandexRegion string
	UserAgent    string
	ScorePath    string
	Districts    []string
	// Фильтр района по координатам (решение человека 2026-12-04, живой
	// факт Ф7: 3/15 сниппетов Вахитовского — подмес соседних районов
	// Яндекса). При районном запросе сниппеты с координатами дальше
	// DistrictRadiusKm от DistrictCenter отбрасываются (см.
	// cli/district.go). Выключен: radius_km <= 0 или центр не задан.
	DistrictCenter struct {
		Lat float64
		Lon float64
	}
	DistrictRadiusKm float64
	Niches           map[string][]string // ниша → рубрики
	Sources          struct {
		Yandex bool
		Twogis bool
	}
	Filters struct {
		MinReviews         int
		MinRating          float64
		MaxPages           int
		IgnoreBookingSites bool
	}
	Domains struct {
		Booking    []string
		Socials    []string
		IgnoreSite []string
	}
	Rate struct {
		DelayMS   int
		JitterMS  int
		TimeoutMS int
		Retries   int
		Robots    bool
	}
	Verify struct {
		Enabled   bool
		DelayMS   int
		TimeoutMS int
		MaxPerRun int
		CacheDays int
	}
	Matching struct {
		CoordMeters   int
		NameThreshold float64
	}
	Storage struct {
		DB        string
		ExportDir string
	}
}

// rawConfig — YAML-схема конфига, включая секции v1, которые v2 игнорирует.
// Указатели нужны, чтобы отличить отсутствующий ключ от нулевого значения.
type rawConfig struct {
	City         string   `yaml:"city"`
	CitySlug     string   `yaml:"city_slug"`
	YandexRegion string   `yaml:"yandex_region"`
	UserAgent    string   `yaml:"user_agent"`
	ScorePath    string   `yaml:"score_path"`
	Districts    []string `yaml:"districts"`
	// Фильтр района по координатам: центр — {lat, lon}, радиус в км.
	// Указатели: отсутствующий ключ ≠ нулевое значение.
	DistrictCenter *struct {
		Lat float64 `yaml:"lat"`
		Lon float64 `yaml:"lon"`
	} `yaml:"district_center"`
	DistrictRadiusKm *float64 `yaml:"district_radius_km"`
	Niches           []struct {
		Name    string   `yaml:"name"`
		Rubrics []string `yaml:"rubrics"`
	} `yaml:"niches"`
	Sources struct {
		Yandex bool `yaml:"yandex"`
		Twogis bool `yaml:"2gis"`
	} `yaml:"sources"`
	Filters struct {
		MinReviews         int     `yaml:"min_reviews"`
		MinRating          float64 `yaml:"min_rating"`
		MaxPages           int     `yaml:"max_pages"`
		IgnoreBookingSites bool    `yaml:"ignore_booking_sites"`
	} `yaml:"filters"`
	Domains struct {
		Booking    []string `yaml:"booking"`
		Socials    []string `yaml:"socials"`
		IgnoreSite []string `yaml:"ignore_site"`
	} `yaml:"domains"`
	Rate struct {
		DelayMS   int  `yaml:"delay_ms"`
		JitterMS  int  `yaml:"jitter_ms"`
		TimeoutMS int  `yaml:"timeout_ms"`
		Retries   int  `yaml:"retries"`
		Robots    bool `yaml:"robots"`
	} `yaml:"rate"`
	Verify struct {
		Enabled   bool `yaml:"enabled"`
		DelayMS   int  `yaml:"delay_ms"`
		TimeoutMS int  `yaml:"timeout_ms"`
		MaxPerRun int  `yaml:"max_per_run"`
		CacheDays int  `yaml:"cache_days"`
	} `yaml:"verify"`
	Matching struct {
		CoordMeters   int     `yaml:"coord_meters"`
		NameThreshold float64 `yaml:"name_threshold"`
	} `yaml:"matching"`
	Storage struct {
		DB        string `yaml:"db"`
		ExportDir string `yaml:"export_dir"`
		RawJSONL  *bool  `yaml:"raw_jsonl"`
	} `yaml:"storage"`

	// Игнорируемые секции v1 — нужны только для предупреждений.
	Quality struct {
		TierAScore     *float64           `yaml:"tier_a_score"`
		TierBScore     *float64           `yaml:"tier_b_score"`
		TelegramLimit  *int               `yaml:"telegram_limit"`
		MaxSharedPhone *int               `yaml:"max_shared_phone"`
		NicheValue     map[string]float64 `yaml:"niche_value"`
	} `yaml:"quality"`
	Browser  *yaml.Node `yaml:"browser"`
	Telegram *yaml.Node `yaml:"telegram"`
}

// Load читает config.yaml по пути path и возвращает настройки и предупреждения:
// о секциях, которые v2 игнорирует, и о пустых списках, деградирующих
// функциональность (§2 спеки). После разбора значения валидируются (M12):
// невалидный конфиг — ошибка fail-fast формата «config: <поле>: <причина>»,
// cfg при ошибке не возвращается. Пути storage и score_path разрешаются
// относительно каталога конфига.
func Load(path string) (*Config, []string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("config: чтение %s: %w", path, err)
	}
	raw := rawConfig{}
	raw.Rate.Robots = true // R3: robots.txt уважается по умолчанию
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, nil, fmt.Errorf("config: разбор %s: %w", path, err)
	}

	base := filepath.Dir(path)
	cfg := &Config{
		City:         raw.City,
		CitySlug:     raw.CitySlug,
		YandexRegion: raw.YandexRegion,
		UserAgent:    raw.UserAgent,
		// Путевые поля триммим ДО resolvePath: пробельное raw-значение без
		// трима стало бы «абсолютным путём с мусором» и проскочило мимо
		// ошибки «значение не заполнено» (остаток ревью Ф3); в resolvePath
		// попадает уже обрезанное значение.
		ScorePath: resolvePath(base, strings.TrimSpace(raw.ScorePath)),
		Districts: raw.Districts,
		Niches:    make(map[string][]string, len(raw.Niches)),
	}
	if raw.DistrictCenter != nil {
		cfg.DistrictCenter.Lat = raw.DistrictCenter.Lat
		cfg.DistrictCenter.Lon = raw.DistrictCenter.Lon
	}
	if raw.DistrictRadiusKm != nil {
		cfg.DistrictRadiusKm = *raw.DistrictRadiusKm
	}
	for _, n := range raw.Niches {
		cfg.Niches[n.Name] = n.Rubrics
	}
	cfg.Sources.Yandex = raw.Sources.Yandex
	cfg.Sources.Twogis = raw.Sources.Twogis
	cfg.Filters.MinReviews = raw.Filters.MinReviews
	cfg.Filters.MinRating = raw.Filters.MinRating
	cfg.Filters.MaxPages = raw.Filters.MaxPages
	cfg.Filters.IgnoreBookingSites = raw.Filters.IgnoreBookingSites
	cfg.Domains.Booking = raw.Domains.Booking
	cfg.Domains.Socials = raw.Domains.Socials
	cfg.Domains.IgnoreSite = raw.Domains.IgnoreSite
	cfg.Rate.DelayMS = raw.Rate.DelayMS
	cfg.Rate.JitterMS = raw.Rate.JitterMS
	cfg.Rate.TimeoutMS = raw.Rate.TimeoutMS
	cfg.Rate.Retries = raw.Rate.Retries
	cfg.Rate.Robots = raw.Rate.Robots
	cfg.Verify.Enabled = raw.Verify.Enabled
	cfg.Verify.DelayMS = raw.Verify.DelayMS
	cfg.Verify.TimeoutMS = raw.Verify.TimeoutMS
	cfg.Verify.MaxPerRun = raw.Verify.MaxPerRun
	cfg.Verify.CacheDays = raw.Verify.CacheDays
	cfg.Matching.CoordMeters = raw.Matching.CoordMeters
	cfg.Matching.NameThreshold = raw.Matching.NameThreshold
	cfg.Storage.DB = resolvePath(base, strings.TrimSpace(raw.Storage.DB))
	cfg.Storage.ExportDir = resolvePath(base, strings.TrimSpace(raw.Storage.ExportDir))

	if err := cfg.validate(); err != nil {
		return nil, nil, err
	}
	return cfg, append(raw.warnings(), cfg.warnings()...), nil
}

// validate проверяет заполненность и допустимость значений конфига (M12):
// первая же ошибка прерывает загрузку (fail-fast) и имеет формат
// «config: <поле>: <причина>». Отсутствие значения здесь — это нулевые
// значения Go (пустая и пробельная строка, пустой список), а не нулевые
// координаты (0,0) из M6; значения по умолчанию (например rate.robots:
// true) задаются до разбора. Диапазоны проверяются через отрицание
// сравнения: форма !(x >= lo && x <= hi) отсекает и NaN, которую
// x < lo || x > hi пропускала бы.
func (c *Config) validate() error {
	fail := func(field, reason string) error {
		return fmt.Errorf("config: %s: %s", field, reason)
	}
	for _, f := range []struct {
		field, value string
	}{
		{"city", c.City},
		{"city_slug", c.CitySlug},
		{"yandex_region", c.YandexRegion},
		{"user_agent", c.UserAgent},
		{"score_path", c.ScorePath},
		{"storage.db", c.Storage.DB},
		{"storage.export_dir", c.Storage.ExportDir},
	} {
		if strings.TrimSpace(f.value) == "" {
			return fail(f.field, "значение не заполнено")
		}
	}
	if !c.Sources.Yandex && !c.Sources.Twogis {
		return fail("sources", "должен быть включён хотя бы один источник (yandex, 2gis)")
	}
	if c.Filters.MinReviews < 0 {
		return fail("filters.min_reviews", "значение не может быть отрицательным")
	}
	if !(c.Filters.MinRating >= 0 && c.Filters.MinRating <= 5) {
		return fail("filters.min_rating", "значение должно быть в диапазоне [0, 5]")
	}
	if c.Filters.MaxPages < 1 {
		return fail("filters.max_pages", "значение должно быть не меньше 1")
	}
	// Фильтр района: отрицательный радиус невозможен; радиус > 0 требует
	// заданный центр; заданный центр проверяется на диапазоны координат
	// даже при выключенном фильтре — опечатка не должна всплыть при
	// включении. Форма !(lo <= x && x <= hi) отсекает и NaN.
	if c.DistrictRadiusKm < 0 {
		return fail("district_radius_km", "значение не может быть отрицательным")
	}
	if c.DistrictRadiusKm > 0 && c.DistrictCenter.Lat == 0 && c.DistrictCenter.Lon == 0 {
		return fail("district_center", "district_radius_km > 0 требует координат district_center")
	}
	if c.DistrictCenter.Lat != 0 || c.DistrictCenter.Lon != 0 {
		if !(c.DistrictCenter.Lat >= -90 && c.DistrictCenter.Lat <= 90) {
			return fail("district_center.lat", "широта должна быть в диапазоне [-90, 90]")
		}
		if !(c.DistrictCenter.Lon >= -180 && c.DistrictCenter.Lon <= 180) {
			return fail("district_center.lon", "долгота должна быть в диапазоне [-180, 180]")
		}
	}
	if c.Rate.TimeoutMS <= 0 {
		return fail("rate.timeout_ms", "значение должно быть больше 0")
	}
	for _, r := range []struct {
		field string
		value int
	}{
		{"rate.delay_ms", c.Rate.DelayMS},
		{"rate.jitter_ms", c.Rate.JitterMS},
		{"rate.retries", c.Rate.Retries},
		{"verify.delay_ms", c.Verify.DelayMS},
		{"verify.max_per_run", c.Verify.MaxPerRun},
		{"verify.cache_days", c.Verify.CacheDays},
	} {
		if r.value < 0 {
			return fail(r.field, "значение не может быть отрицательным")
		}
	}
	// verify.timeout_ms > 0: TimeoutMS <= 0 у http.Client означает «без
	// таймаута», а не нулевой — проверка зависала бы вечно (§11a: 12s).
	if c.Verify.TimeoutMS <= 0 {
		return fail("verify.timeout_ms", "значение должно быть больше 0")
	}
	if c.Matching.CoordMeters <= 0 {
		return fail("matching.coord_meters", "значение должно быть больше 0")
	}
	if !(c.Matching.NameThreshold > 0 && c.Matching.NameThreshold <= 1) {
		return fail("matching.name_threshold", "значение должно быть в диапазоне (0, 1]")
	}
	return nil
}

// warnings перечисляет деградацию функциональности из-за пустых списков
// (M12) — это НЕ ошибки: без niches/districts работа возможна (list-джобы
// только из CLI -rubric), а с пустым domains-списком LinkKind не распознаёт
// часть хостов. Каждый список — отдельное предупреждение.
func (c *Config) warnings() []string {
	var w []string
	add := func(condition bool, msg string) {
		if condition {
			w = append(w, msg)
		}
	}
	add(len(c.Niches) == 0, "niches: список пуст — list-джобы будут только из CLI -rubric")
	add(len(c.Districts) == 0, "districts: список пуст — будут только базовые джобы")
	add(len(c.Domains.Booking) == 0, "domains.booking: список пуст — LinkKind не распознает сервисы онлайн-записи")
	add(len(c.Domains.Socials) == 0, "domains.socials: список пуст — LinkKind не распознает соцсети и мессенджеры")
	add(len(c.Domains.IgnoreSite) == 0, "domains.ignore_site: список пуст — LinkKind не распознает агрегаторы")
	return w
}

// warnings перечисляет секции v1, которые v2 не использует (§2 спеки).
func (r *rawConfig) warnings() []string {
	var w []string
	add := func(condition bool, msg string) {
		if condition {
			w = append(w, msg)
		}
	}
	add(r.Browser != nil, "browser: секция игнорируется в v2 (браузер не используется)")
	add(r.Telegram != nil, "telegram: секция игнорируется в v2 (Telegram отсутствует)")
	add(r.Storage.RawJSONL != nil, "storage.raw_jsonl: игнорируется в v2")
	add(r.Quality.TierAScore != nil, "quality.tier_a_score: игнорируется в v2, tier считается по score.yaml.thresholds")
	add(r.Quality.TierBScore != nil, "quality.tier_b_score: игнорируется в v2, tier считается по score.yaml.thresholds")
	add(len(r.Quality.NicheValue) > 0, "quality.niche_value: игнорируется в v2, solvency считается строго по score.yaml")
	add(r.Quality.TelegramLimit != nil, "quality.telegram_limit: не переносится в v2 (Telegram отсутствует)")
	add(r.Quality.MaxSharedPhone != nil, "quality.max_shared_phone: не переносится в v2 (Telegram отсутствует)")
	return w
}

// DistrictFilter — параметры фильтра района по координатам: центр
// (lat/lon), радиус в км и признак «включён» (радиус > 0 и центр не
// (0,0) — нулевые координаты означают «не задан», семантика M6).
func (c *Config) DistrictFilter() (lat, lon, radiusKm float64, ok bool) {
	lat, lon, radiusKm = c.DistrictCenter.Lat, c.DistrictCenter.Lon, c.DistrictRadiusKm
	ok = radiusKm > 0 && (lat != 0 || lon != 0)
	return lat, lon, radiusKm, ok
}

// resolvePath разрешает путь p относительно каталога конфига base.
// База приводится к абсолютному виду (filepath.Abs): результат не зависит от
// текущего рабочего каталога процесса. Пустое значение и абсолютный путь
// возвращаются как есть.
func resolvePath(base, p string) string {
	if p == "" || filepath.IsAbs(p) {
		return p
	}
	joined := filepath.Join(base, p)
	abs, err := filepath.Abs(joined)
	if err != nil {
		return joined
	}
	return abs
}
