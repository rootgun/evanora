// Package solvency — платёжеспособность лида v0 по весам score.yaml.
//
// Формула: итог = сумма(признак × вес) × множитель(no_own_site) × scale,
// признаки 0..1. Признак с неизвестным значением (нет данных) НЕ заменяется
// нулём молча: он исключается из расчёта, его вес уходит, сумма нормируется
// на сумму весов известных признаков, а причина фиксируется в solvency_why
// и выводится предупреждением.
package solvency

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"evanora/postproc/internal/score"
)

// Input — факты по лиду, нужные для расчёта.
type Input struct {
	Reviews    int
	Rating     float64
	Niche      string            // ниша лида (из config.yaml, попадает в leads.niche)
	Socials    []string          // ссылки из leads.socials
	HasPhone   bool              // leads.has_phone
	SiteYandex bool              // leads.site_yandex
	Site2GIS   bool              // leads.site_2gis
}

// Result — значение и текстовое разложение.
type Result struct {
	Value   *float64 // nil = не удалось посчитать (нет ни одного известного признака)
	Why     string
	Missing []string // признаки, исключённые из-за отсутствия данных
}

// isMessenger — мессенджер определяем по ссылкам в socials (wa.me, t.me).
func isMessenger(u string) bool {
	return strings.Contains(u, "wa.me") || strings.Contains(u, "t.me")
}

// Compute считает solvency по одному лиду.
func Compute(spec *score.Spec, in Input) Result {
	type feat struct {
		name   string
		value  *float64
		weight float64
		note   string
	}
	get := func(v float64, known bool) *float64 {
		if !known {
			return nil
		}
		x := v
		return &x
	}
	missing := []string{}

	// reviews: log10(n)/2.5, потолок 1.0
	rv := 0.0
	if in.Reviews > 0 {
		rv = math.Min(1.0, math.Log10(float64(in.Reviews))/2.5)
	}
	reviews := feat{"reviews", get(rv, true), spec.Weight("reviews"), fmt.Sprintf("отзывов %d", in.Reviews)}

	// rating: (r − 3.5)/1.5, признак зажимается в 0..1
	ra := (in.Rating - 3.5) / 1.5
	ra = math.Max(0, math.Min(1, ra))
	rating := feat{"rating", get(ra, true), spec.Weight("rating"), fmt.Sprintf("рейтинг %.1f", in.Rating)}

	// freshness: в БД и raw_jsonl нет дат отзывов — не выдумываем.
	fresh := feat{"freshness", nil, spec.Weight("freshness"), "нет данных о свежести"}
	missing = append(missing, "freshness")

	// niche: значение из секции niches score.yaml; пустая секция — не молчим.
	nv := 0.0
	nKnown := false
	nNote := ""
	if v, ok := spec.Niches[in.Niche]; ok {
		nv, nKnown = v, true
		nNote = fmt.Sprintf("ниша «%s» из score.yaml", in.Niche)
	} else if spec.NichesEmpty {
		nNote = fmt.Sprintf("секция niches в score.yaml пуста — нет значения для «%s»", in.Niche)
	} else {
		nNote = fmt.Sprintf("ниша «%s» отсутствует в score.yaml", in.Niche)
	}
	if !nKnown {
		missing = append(missing, "niche")
	}
	niche := feat{"niche", get(nv, nKnown), spec.Weight("niche"), nNote}

	// size: явного числа точек в данных нет — не выдумываем.
	size := feat{"size", nil, spec.Weight("size"), "нет данных о числе точек"}
	missing = append(missing, "size")

	// reachability: телефон + мессенджер = 1.0; только телефон = 0.6;
	// только мессенджер = 0.6; нет ни того ни другого = 0.
	mess := false
	for _, u := range in.Socials {
		if isMessenger(u) {
			mess = true
			break
		}
	}
	var rc float64
	rNote := ""
	switch {
	case in.HasPhone && mess:
		rc, rNote = 1.0, "телефон + мессенджер"
	case in.HasPhone:
		rc, rNote = 0.6, "только телефон"
	case mess:
		rc, rNote = 0.6, "только мессенджер, телефона нет"
	default:
		rc, rNote = 0.0, "нет телефона и мессенджера"
	}
	reach := feat{"reachability", get(rc, true), spec.Weight("reachability"), rNote}

	// socials: живые = 1.0; мёртвые = 0.4; нет = 0.
	// Проверка доступности ссылок не выполняется (без сети/браузера):
	// непустые считаем живыми с явной пометкой, «мёртвые» не используем.
	sc := 0.0
	sNote := "нет социальных ссылок"
	if len(in.Socials) > 0 {
		sc, sNote = 1.0, fmt.Sprintf("%d ссылок, живость не проверялась", len(in.Socials))
	}
	socials := feat{"socials", get(sc, true), spec.Weight("socials"), sNote}

	feats := []feat{reviews, rating, fresh, niche, size, reach, socials}

	var sumKnownW, sumProduct float64
	parts := []string{}
	for _, f := range feats {
		if f.value == nil {
			parts = append(parts, fmt.Sprintf("%s — %s (исключено)", label(f.name), f.note))
			continue
		}
		sumKnownW += f.weight
		sumProduct += *f.value * f.weight
		parts = append(parts, fmt.Sprintf("%s %.2f×%.2f (%s)", label(f.name), *f.value, f.weight, f.note))
	}

	// «нет своего сайта»: site_yandex и site_2gis пусты → ×1.15.
	mult := 1.0
	if !in.SiteYandex && !in.Site2GIS {
		mult = spec.Multiplier.NoOwnSite
		parts = append(parts, fmt.Sprintf("нет своего сайта ×%.2f", mult))
	} else {
		parts = append(parts, "свой сайт есть ×1.00")
	}

	res := Result{Missing: missing}
	if sumKnownW <= 0 {
		parts = append(parts, "нет ни одного известного признака — итог null")
		res.Why = strings.Join(parts, " · ")
		return res
	}

	v := sumProduct / sumKnownW * mult * spec.Scale
	// формула v0 с множителем no_own_site даёт максимум до 115 (1×1.15×100),
	// по требованию solvency ∈ 0..100 — зажимаем.
	v = math.Max(0, math.Min(spec.Scale, v))
	v = math.Round(v*10) / 10
	res.Value = &v
	parts = append(parts, fmt.Sprintf("вес известных признаков %.2f из %.2f", sumKnownW, totalWeight(spec)))
	parts = append(parts, fmt.Sprintf("итог %.1f/%.0f", v, spec.Scale))
	res.Why = strings.Join(parts, " · ")
	return res
}

func totalWeight(spec *score.Spec) float64 {
	names := make([]string, 0, len(spec.Features))
	for n := range spec.Features {
		names = append(names, n)
	}
	sort.Strings(names)
	var t float64
	for _, n := range names {
		t += spec.Weight(n)
	}
	return t
}

// label — русские подписи признаков для solvency_why.
func label(name string) string {
	switch name {
	case "reviews":
		return "отзывы"
	case "rating":
		return "рейтинг"
	case "freshness":
		return "свежесть"
	case "niche":
		return "ниша"
	case "size":
		return "точки"
	case "reachability":
		return "доступность"
	case "socials":
		return "соцсети"
	default:
		return name
	}
}
