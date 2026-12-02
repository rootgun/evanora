// site_checks (V2-SPEC §11a): классификация выдачи DDG Lite, одиночная
// сетевая проверка (БЕЗ ретраев — сбой даёт inconclusive) и свежесть кэша.
// Сетевые примитивы — только это: кэш-логика и бюджет — Runner (Task 6).
package verify

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"evanora/parser/v2/internal/normalize"
	"evanora/parser/v2/internal/sources/dom"
)

// Константы статусов site_checks (колонка site_checks.status).
const (
	StatusFound        = "found"
	StatusNotFound     = "not_found"
	StatusInconclusive = "inconclusive"
)

// ddgLiteURL — фиксированный адрес выдачи DDG Lite (ruling диспетчера:
// хардкод в коде; в тестах запрос уходит на httptest.Server инъекцией
// транспорта). Query дописывается как url.QueryEscape(q).
const ddgLiteURL = "https://lite.duckduckgo.com/lite/?q="

// inconclusiveMarkers — маркеры анти-бота в HTML выдачи (ПРЕДПОЛОЖЕНИЕ
// §11a — PARITY): подстрока в нижнем регистре → статус inconclusive.
var inconclusiveMarkers = []string{"anomaly", "captcha", "challenge"}

// classifySite — ЧИСТАЯ функция: HTML выдачи DDG Lite + списки доменов
// (booking/socials/ignore_site) → (статус, найденный URL).
//
//	found — первый URL в порядке выдачи, чей хост вне всех списков (URL
//	       сохраняется как есть);
//	not_found — выдача пуста ИЛИ все хосты из списков;
//	inconclusive — маркеры анти-бота в HTML (strings.Contains по нижнему
//	       регистру) — проверяется ПЕРВЫМ, даже при наличии ссылок.
func classifySite(pageHTML string, booking, socials, ignoreSite []string) (status, foundURL string) {
	lower := strings.ToLower(pageHTML)
	for _, marker := range inconclusiveMarkers {
		if strings.Contains(lower, marker) {
			return StatusInconclusive, ""
		}
	}

	root, err := dom.Parse(pageHTML)
	if err != nil {
		// html.Parse чинит мусор сам; ошибка возможна только от ридера,
		// которого здесь нет. Guard ради статуса not_found.
		return StatusNotFound, ""
	}
	for _, a := range dom.Elements(root, "a") {
		href := dom.Attr(a, "href")
		host := normalize.HostOf(href)
		if host == "" {
			continue
		}
		if normalize.LinkKind(host, booking, socials, ignoreSite) == normalize.KindOwn {
			return StatusFound, href
		}
	}
	return StatusNotFound, ""
}

// fetchDDG — ОДИН запрос к DDG Lite без ретраев: пауза delayMS (через
// инъекцию sleep) → GET ddgLiteURL+QueryEscape(query). UA/timeout заданы в
// client (его строит Runner). 2xx → (HTML, true); сетевой сбой/не-2xx →
// ("", false): inconclusive любой ценой (§11a — ретраев нет, в errors не
// пишется).
func fetchDDG(ctx context.Context, client *http.Client, sleep func(time.Duration), delayMS int, query string) (pageHTML string, ok bool) {
	// Пауза verify.delay_ms перед СЕТЕВОЙ проверкой (включая первую:
	// при последовательных проверках это и есть «между проверками»).
	sleep(time.Duration(delayMS) * time.Millisecond)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ddgLiteURL+url.QueryEscape(query), nil)
	if err != nil {
		return "", false
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", false
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", false
	}
	return string(body), true
}

// fresh — запись кэша свежее cacheDays: checkedAt + cacheDays·24ч ≥ now →
// кэш-хит. cacheDays <= 0 → всегда несвежий (выбор v2, PARITY: v1 без
// configure кэш не использовал).
func fresh(checkedAt, now time.Time, cacheDays int) bool {
	if cacheDays <= 0 {
		return false
	}
	return !checkedAt.Add(time.Duration(cacheDays) * 24 * time.Hour).Before(now)
}
