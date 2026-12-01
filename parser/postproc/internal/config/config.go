// Package config — чтение config.yaml и score.yaml.
//
// Веса и параметры платёжеспособности берутся ТОЛЬКО из score.yaml
// (единственный источник весов по спеке) — хардкодить их запрещено.
// Путь к score.yaml — параметр config.yaml (score_path), по умолчанию
// ../score.yaml от репозитория (то есть рядом с parser/).
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config — зеркало config.yaml парсера (читаем только нужные секции).
type Config struct {
	City      string `yaml:"city"`
	CitySlug  string `yaml:"city_slug"`
	Filters   Filters
	Quality   Quality
	Storage   Storage
	ScorePath string `yaml:"score_path"` // новый параметр: путь к score.yaml
}

type Filters struct {
	MinReviews int     `yaml:"min_reviews"`
	MinRating  float64 `yaml:"min_rating"`
	MaxPages   int     `yaml:"max_pages"`
}

type Quality struct {
	TierAScore float64 `yaml:"tier_a_score"`
	TierBScore float64 `yaml:"tier_b_score"`
}

type Storage struct {
	DB        string `yaml:"db"`
	ExportDir string `yaml:"export_dir"`
}

// Load читает config.yaml. Все относительные пути в конфиге считаются
// относительно каталога самого конфига (как это делает парсер).
func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	var c Config
	if err := yaml.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	c.resolve(filepath.Dir(path))
	return &c, nil
}

func (c *Config) resolve(base string) {
	abs := func(p string) string {
		if p == "" || filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(base, p)
	}
	c.Storage.DB = abs(c.Storage.DB)
	c.Storage.ExportDir = abs(c.Storage.ExportDir)
	if c.ScorePath == "" {
		// по умолчанию ../score.yaml от репозитория (конфиг лежит в parser/)
		c.ScorePath = "../score.yaml"
	}
	c.ScorePath = abs(c.ScorePath)
}

// Limits возвращает единый порог для threshold.Limits.
func (c *Config) Limits() (int, float64) { return c.Filters.MinReviews, c.Filters.MinRating }
