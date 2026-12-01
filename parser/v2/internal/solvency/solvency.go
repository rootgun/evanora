// Package solvency — единственная точка расчёта платёжеспособности лида
// по V2-SPEC §6 (R2): формула строго по score.yaml, без нормализации на
// известные веса и без клэмпа; признак без данных = 0 с объяснением в why;
// тир по порогам work/queue (R2), множитель no_own_site (R9), соцсети по
// R12, максимум для why по R13. Все числа — из score.yaml, не из кода.
package solvency

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"evanora/parser/v2/internal/score"
)

// Input — факты по лиду, нужные для расчёта solvency (§6).
type Input struct {
	Reviews      int
	Rating       float64
	LastReviewAt *time.Time // nil — даты последнего отзыва нет
	Niche        string
	BranchCount  *int // nil — числа точек нет
	// HasPhone/HasMessenger — каналы связи (признак reachability).
	HasPhone, HasMessenger bool
	// SocialsTotal — найдено ссылок; SocialsChecked — проверено HTTP
	// (живые + мёртвые, R12/П5); SocialsLive — из них живых (2xx/3xx).
	SocialsTotal, SocialsLive, SocialsChecked int
	// SiteYandex/Site2gis — «свой сайт» (R9: строго оба false → множитель).
	SiteYandex, Site2gis bool
}

// Result — значение, тир, текстовое разложение и максимум по score.yaml.
type Result struct {
	Value float64
	Tier  string // "A", "B" или "C"
	Why   string // части через « · », русский текст
	Max   float64
}

// Compute считает solvency по одному лиду (§6):
// Σ(признак × вес) × множитель no_own_site × scale, без клэмпа.
func Compute(in Input, sp *score.Spec, now time.Time) Result {
	var sum float64
	parts := make([]string, 0, 9)

	// add — признак со значением: и в сумму, и в why.
	add := func(label string, value, weight float64, note string) {
		sum += value * weight
		parts = append(parts, fmt.Sprintf("%s %.2f×%.2f (%s)", label, value, weight, note))
	}
	// miss — признак без данных: 0 (веса нет) и объяснение в why.
	miss := func(label, reason string) {
		parts = append(parts, fmt.Sprintf("%s — %s (0)", label, reason))
	}

	// reviews: log10(n)/2.5, потолок 1.0; n=0 → 0.
	rv := 0.0
	if in.Reviews > 0 {
		rv = math.Min(1.0, math.Log10(float64(in.Reviews))/2.5)
	}
	add("отзывы", rv, sp.Weight("reviews"), fmt.Sprintf("отзывов %d", in.Reviews))

	// rating: (r − 3.5)/1.5 без клэмпа (§6; min_rating=4.0 гарантирует >0).
	ra := (in.Rating - 3.5) / 1.5
	add("рейтинг", ra, sp.Weight("rating"), fmt.Sprintf("рейтинг %.1f", in.Rating))

	// freshness: ≤30 дн = 1.0; ≤90 = 0.6; ≤180 = 0.3; иначе 0; nil → 0.
	if in.LastReviewAt == nil {
		miss("свежесть", "нет данных о дате последнего отзыва")
	} else {
		hours := now.Sub(*in.LastReviewAt).Hours()
		var fv float64
		var note string
		switch {
		case hours <= 24*30:
			fv, note = 1.0, "последний отзыв не старше 30 дней"
		case hours <= 24*90:
			fv, note = 0.6, "последний отзыв не старше 90 дней"
		case hours <= 24*180:
			fv, note = 0.3, "последний отзыв не старше 180 дней"
		default:
			fv, note = 0.0, fmt.Sprintf("последний отзыв %d дней назад", int(hours/24))
		}
		add("свежесть", fv, sp.Weight("freshness"), note)
	}

	// niche: значение из секции niches score.yaml; нет значения → 0.
	if v, ok := sp.Niches[in.Niche]; ok {
		add("ниша", v, sp.Weight("niche"), fmt.Sprintf("«%s» из score.yaml", in.Niche))
	} else {
		parts = append(parts, fmt.Sprintf("ниша «%s» отсутствует в score.yaml — 0", in.Niche))
	}

	// size: 1 точка = 0.3; 2–3 = 0.6; ≥4 = 1.0; nil → 0.
	if in.BranchCount == nil {
		miss("точки", "нет данных о числе точек")
	} else {
		n := *in.BranchCount
		var sv float64
		switch {
		case n >= 4:
			sv = 1.0
		case n >= 2:
			sv = 0.6
		case n >= 1:
			sv = 0.3
		}
		add("точки", sv, sp.Weight("size"), fmt.Sprintf("%d %s", n, pointsWord(n)))
	}

	// reachability: телефон+мессенджер = 1.0; только один из них = 0.6; нет = 0.
	var rc float64
	var rnote string
	switch {
	case in.HasPhone && in.HasMessenger:
		rc, rnote = 1.0, "телефон и мессенджер"
	case in.HasPhone:
		rc, rnote = 0.6, "только телефон"
	case in.HasMessenger:
		rc, rnote = 0.6, "только мессенджер"
	default:
		rc, rnote = 0.0, "нет телефона и мессенджера"
	}
	add("доступность", rc, sp.Weight("reachability"), rnote)

	// socials (R12): есть ≥1 живая → 1.0; все проверенные мёртвые → 0.4;
	// ссылок нет → 0; проверены не все → 0 + предупреждение в why.
	switch {
	case in.SocialsTotal == 0:
		parts = append(parts, "соцсети — нет ссылок (0)")
	case in.SocialsLive >= 1:
		add("соцсети", 1.0, sp.Weight("socials"), "живые")
	case in.SocialsTotal > in.SocialsChecked:
		// Есть непроверенные (403/429/таймаут/verify выключен) — вывода нет,
		// молча считать нельзя: 0 и предупреждение (R12).
		dead := in.SocialsChecked - in.SocialsLive // здесь live=0
		parts = append(parts, fmt.Sprintf(
			"соцсети — проверены не все (живых %d, мёртвых %d, непроверенных %d из %d) (0)",
			in.SocialsLive, dead, in.SocialsTotal-in.SocialsChecked, in.SocialsTotal))
	default: // checked > 0, живых нет — все проверенные мёртвые (404/410/NXDOMAIN)
		add("соцсети", 0.4, sp.Weight("socials"), "живых нет, все проверенные мертвы")
	}

	// Множитель no_own_site (R9): строго site_yandex=0 && site_2gis=0;
	// site_checks в условие не входит.
	mult := 1.0
	if !in.SiteYandex && !in.Site2gis {
		mult = sp.Multiplier
		parts = append(parts, fmt.Sprintf("нет своего сайта ×%.2f", mult))
	}

	value := sum * mult * sp.Scale

	// Max (R13): scale × множитель × Σвесов — из файла, не хардкод.
	maxValue := sp.Scale * mult * totalWeight(sp)

	parts = append(parts, fmt.Sprintf("solvency %.1f/%.0f", value, maxValue))
	return Result{
		Value: value,
		Tier:  tier(value, in.HasPhone, sp),
		Why:   strings.Join(parts, " · "),
		Max:   maxValue,
	}
}

// tier — тир по R2: A ≥ work; B в [queue, work); C ниже queue; лид без
// телефона — всегда C. Пороги берутся из score.yaml (sp.Work/sp.Queue).
func tier(value float64, hasPhone bool, sp *score.Spec) string {
	if !hasPhone {
		return "C"
	}
	switch {
	case value >= sp.Work:
		return "A"
	case value >= sp.Queue:
		return "B"
	default:
		return "C"
	}
}

// totalWeight — сумма весов всех признаков score.yaml; имена сортируются,
// чтобы сумма не зависела от порядка ключей карты.
func totalWeight(sp *score.Spec) float64 {
	names := make([]string, 0, len(sp.Features))
	for name := range sp.Features {
		names = append(names, name)
	}
	sort.Strings(names)
	var total float64
	for _, name := range names {
		total += sp.Features[name]
	}
	return total
}

// pointsWord — русское склонение числа точек: 1 точка, 2 точки, 5 точек.
func pointsWord(n int) string {
	mod10, mod100 := n%10, n%100
	switch {
	case mod10 == 1 && mod100 != 11:
		return "точка"
	case mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14):
		return "точки"
	default:
		return "точек"
	}
}
