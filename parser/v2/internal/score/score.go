// Package score — чтение score.yaml: веса признаков, множитель no_own_site,
// scale, пороги work/queue и значения ниш (V2-SPEC §6, R2).
//
// Ничего не хардкодится: все значения берутся из файла, признак, которого нет
// в features, получает вес 0 (Spec.Weight). Load возвращает предупреждения
// о неполных секциях — их выводит вызывающий код один раз при старте,
// включая предупреждение о пустой niches (один раз, не на каждый лид).
package score

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Spec — разобранный score.yaml. Features — вес по имени признака;Niches —
// ниша → 0..1 по среднему чеку; NichesEmpty фиксирует пустую секцию niches.
type Spec struct {
	Features    map[string]float64 // вес по имени признака
	Multiplier  float64            // multiplier.no_own_site
	Scale       float64
	Work, Queue float64 // thresholds: итог ≥Work — в работу, ≥Queue — очередь
	Niches      map[string]float64
	NichesEmpty bool
}

// featureYAML — элемент features: имя признака → {weight}.
type featureYAML struct {
	Weight *float64 `yaml:"weight"`
}

// rawSpec — YAML-схема score.yaml; указатели отличают отсутствующий ключ
// от нулевого значения.
type rawSpec struct {
	Features   map[string]featureYAML `yaml:"features"`
	Multiplier struct {
		NoOwnSite *float64 `yaml:"no_own_site"`
	} `yaml:"multiplier"`
	Scale      *float64 `yaml:"scale"`
	Thresholds struct {
		Work  *float64 `yaml:"work"`
		Queue *float64 `yaml:"queue"`
	} `yaml:"thresholds"`
	Niches map[string]float64 `yaml:"niches"`
}

// Load читает score.yaml по пути path и возвращает спецификацию и список
// предупреждений о неполных секциях (§6: thresholds, features, niches).
// Отсутствующий multiplier.no_own_site или scale — ошибка: подставлять
// значения из кода запрещено (§6), конфиг неполон.
func Load(path string) (*Spec, []string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("score: чтение %s: %w", path, err)
	}
	raw := rawSpec{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, nil, fmt.Errorf("score: разбор %s: %w", path, err)
	}

	spec := &Spec{
		Features:    make(map[string]float64, len(raw.Features)),
		Niches:      make(map[string]float64, len(raw.Niches)),
		NichesEmpty: len(raw.Niches) == 0,
	}
	for name, f := range raw.Features {
		if f.Weight != nil {
			spec.Features[name] = *f.Weight
		}
	}
	// §6 (R2): ничего не подставляется из кода — multiplier/scale обязаны
	// быть в score.yaml, иначе конфиг неполон и запуск невозможен (fail-fast).
	if raw.Multiplier.NoOwnSite == nil {
		return nil, nil, fmt.Errorf("score: %s: отсутствует multiplier.no_own_site", path)
	}
	spec.Multiplier = *raw.Multiplier.NoOwnSite
	if raw.Scale == nil {
		return nil, nil, fmt.Errorf("score: %s: отсутствует scale", path)
	}
	spec.Scale = *raw.Scale
	if raw.Thresholds.Work != nil {
		spec.Work = *raw.Thresholds.Work
	}
	if raw.Thresholds.Queue != nil {
		spec.Queue = *raw.Thresholds.Queue
	}
	for niche, v := range raw.Niches {
		spec.Niches[niche] = v
	}
	return spec, raw.warnings(), nil
}

// Weight возвращает вес признака по имени; признака нет в features → 0,
// без ошибки (§6).
func (s *Spec) Weight(name string) float64 {
	return s.Features[name]
}

// warnings перечисляет неполные секции score.yaml (§6: предупреждение
// при старте; niches — одно предупреждение, не на каждый лид). Отсутствие
// multiplier/scale здесь не перечислено: это ошибка Load, не предупреждение.
func (r *rawSpec) warnings() []string {
	var w []string
	if r.Thresholds.Work == nil || r.Thresholds.Queue == nil {
		w = append(w, "thresholds: не заданы work/queue — пороги считают 0")
	}
	if len(r.Features) == 0 {
		w = append(w, "features: секция отсутствует или пуста — все веса 0")
	}
	if len(r.Niches) == 0 {
		w = append(w, "niches: секция пуста — признак niche всегда 0")
	}
	return w
}
