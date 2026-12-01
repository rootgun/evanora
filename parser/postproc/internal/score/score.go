// Package score — чтение score.yaml: единственного источника весов solvency v0.
//
// Формула (v0): итог = сумма(признак × вес) × множитель(no_own_site) × scale.
// Каждый признак 0..1. Пороги (work/queue) — справочно, solvency их не применяет.
package score

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Spec — содержимое score.yaml.
type Spec struct {
	Version    string             `yaml:"version"`
	Features   map[string]Feature `yaml:"features"`
	Multiplier struct {
		NoOwnSite float64 `yaml:"no_own_site"`
	} `yaml:"multiplier"`
	Scale       float64            `yaml:"scale"`
	Thresholds  map[string]float64 `yaml:"thresholds"`
	Niches      map[string]float64 `yaml:"niches"`
	NichesEmpty bool
}

// Feature — вес одного признака.
type Feature struct {
	Weight float64 `yaml:"weight"`
	Desc   string  `yaml:"-"`
}

// Load читает и валидирует score.yaml.
func Load(path string) (*Spec, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("score.yaml: %w", err)
	}
	var s Spec
	if err := yaml.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("score.yaml: %w", err)
	}
	if len(s.Features) == 0 {
		return nil, fmt.Errorf("score.yaml: секция features пуста")
	}
	if s.Scale == 0 {
		s.Scale = 100
	}
	if s.Multiplier.NoOwnSite == 0 {
		s.Multiplier.NoOwnSite = 1
	}
	s.NichesEmpty = len(s.Niches) == 0
	return &s, nil
}

// Weight — вес признака по имени.
func (s *Spec) Weight(name string) float64 {
	if f, ok := s.Features[name]; ok {
		return f.Weight
	}
	return 0
}
