// Тесты site_checks (V2-SPEC §11a): классификация выдачи DDG Lite,
// одиночная сетевая проверка (без ретраев) и свежесть кэша. Внешней сети
// нет: реальные запросы к lite.duckduckgo.com направляются на
// httptest.Server через RoundTripper-инъекцию (ruling диспетчера).
package verify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// liteResultsPage — мини-выдача DDG Lite: свой сайт + агрегатор (2gis).
const liteResultsPage = `<!DOCTYPE html><html><body>
<div class="result"><a rel="nofollow" href="https://shokolad-kzn.ru/contact" class="result__a">Шоколад — контакты</a></div>
<div class="result"><a rel="nofollow" href="https://2gis.ru/foo" class="result__a">2ГИС</a></div>
</body></html>`

// liteListsOnlyPage — выдача только из списков (агрегатор).
const liteListsOnlyPage = `<!DOCTYPE html><html><body>
<div class="result"><a rel="nofollow" href="https://2gis.ru/foo" class="result__a">2ГИС</a></div>
</body></html>`

// liteNoResultsPage — пустая выдача: ссылок нет.
const liteNoResultsPage = `<!DOCTYPE html><html><body><p>По запросу ничего не найдено</p></body></html>`

// TestClassifySiteFound — первый URL с хостом вне booking/socials/ignore_site
// даёт (found, URL); хосты из списков пропускаются, порядок выдачи respected.
func TestClassifySiteFound(t *testing.T) {
	ignore := []string{"2gis.ru"}
	status, foundURL := classifySite(liteResultsPage, nil, nil, ignore)
	if status != StatusFound {
		t.Errorf("status = %q, ожидалось %q", status, StatusFound)
	}
	if foundURL != "https://shokolad-kzn.ru/contact" {
		t.Errorf("foundURL = %q, ожидалось %q", foundURL, "https://shokolad-kzn.ru/contact")
	}

	// Агрегатор первым — пропускается, found всё равно берёт свой сайт.
	aggregatorFirst := `<!DOCTYPE html><html><body>
<div class="result"><a rel="nofollow" href="https://2gis.ru/foo" class="result__a">2ГИС</a></div>
<div class="result"><a rel="nofollow" href="https://shokolad-kzn.ru/contact" class="result__a">Шоколад</a></div>
</body></html>`
	_ = aggregatorFirst
	status, foundURL = classifySite(aggregatorFirst, nil, nil, ignore)
	if status != StatusFound || foundURL != "https://shokolad-kzn.ru/contact" {
		t.Errorf("(status, foundURL) = (%q, %q), ожидалось (%q, %q)",
			status, foundURL, StatusFound, "https://shokolad-kzn.ru/contact")
	}
}

// TestClassifySiteNotFound — выдача только из списков и пустая выдача дают
// not_found с пустым URL.
func TestClassifySiteNotFound(t *testing.T) {
	ignore := []string{"2gis.ru"}

	status, foundURL := classifySite(liteListsOnlyPage, nil, nil, ignore)
	if status != StatusNotFound || foundURL != "" {
		t.Errorf("(status, foundURL) = (%q, %q), ожидалось (%q, %q)", status, foundURL, StatusNotFound, "")
	}

	// Пустая выдача (строка без ссылок).
	status, foundURL = classifySite(liteNoResultsPage, nil, nil, ignore)
	if status != StatusNotFound || foundURL != "" {
		t.Errorf("(status, foundURL) = (%q, %q), ожидалось (%q, %q)", status, foundURL, StatusNotFound, "")
	}

	// Совсем пустой HTML.
	status, foundURL = classifySite("", nil, nil, ignore)
	if status != StatusNotFound || foundURL != "" {
		t.Errorf("(status, foundURL) = (%q, %q), ожидалось (%q, %q)", status, foundURL, StatusNotFound, "")
	}

	// Все хосты из списков: booking + socials + ignore — свой сайта нет.
	page := `<!DOCTYPE html><html><body>
<a href="https://n137718.yclients.com/booking">booking</a>
<a href="https://vk.com/shokolad">vk</a>
<a href="https://zoon.ru/x">zoon</a>
</body></html>`
	status, foundURL = classifySite(page,
		[]string{"yclients.com"}, []string{"vk.com"}, []string{"zoon.ru"})
	if status != StatusNotFound || foundURL != "" {
		t.Errorf("(status, foundURL) = (%q, %q), ожидалось (%q, %q)", status, foundURL, StatusNotFound, "")
	}
}

// TestClassifySiteInconclusive — маркеры анти-бота («anomaly», «captcha»,
// «challenge», любой регистр) дают inconclusive даже при наличии ссылок.
func TestClassifySiteInconclusive(t *testing.T) {
	ignore := []string{"2gis.ru"}
	cases := []string{
		"Anomaly detected",
		"Please solve the CAPTCHA",
		"browser CHALLENGE required",
	}
	for _, marker := range cases {
		page := `<!DOCTYPE html><html><body><p>` + marker + `</p>` +
			`<a href="https://shokolad-kzn.ru/contact">Шоколад</a></body></html>`
		status, foundURL := classifySite(page, nil, nil, ignore)
		if status != StatusInconclusive || foundURL != "" {
			t.Errorf("classifySite(%q) = (%q, %q), ожидалось (%q, %q)",
				marker, status, foundURL, StatusInconclusive, "")
		}
	}
}

// TestFetchDDGSuccess — один GET на lite.duckduckgo.com/lite/?q=… (запрос
// уходит на тест-сервер через инъекцию транспорта): 2xx → (HTML, true),
// query кодирован и сервер видит исходную строку, пауза delayMS записана
// sleep-инъекцией.
func TestFetchDDGSuccess(t *testing.T) {
	var gotQ []string
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQ = append(gotQ, r.URL.Query().Get("q"))
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(liteResultsPage))
	}))
	defer srv.Close()

	client := &http.Client{Transport: rewriteTransport{target: mustParseURL(t, srv.URL)}}
	var pauses []time.Duration
	sleep := func(d time.Duration) { pauses = append(pauses, d) }

	query := "Шоколад +7 843 291-10-16"
	pageHTML, ok := fetchDDG(context.Background(), client, sleep, 150, query)
	if !ok {
		t.Fatalf("fetchDDG = ok=false, ожидалось true")
	}
	if !strings.Contains(pageHTML, "shokolad-kzn.ru") {
		t.Errorf("pageHTML без результата выдачи: %q", pageHTML)
	}
	if gotPath != "/lite/" {
		t.Errorf("путь запроса = %q, ожидалось %q", gotPath, "/lite/")
	}
	if len(gotQ) != 1 || gotQ[0] != query {
		t.Errorf("сервер видел q = %v, ожидалось [%q] (исходная строка)", gotQ, query)
	}
	if len(pauses) != 1 || pauses[0] != 150*time.Millisecond {
		t.Errorf("паузы = %v, ожидалось [150ms]", pauses)
	}
}

// TestFetchDDGServerError — не-2xx → ("", false): inconclusive любой ценой,
// ретраев нет (§11a).
func TestFetchDDGServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := &http.Client{Transport: rewriteTransport{target: mustParseURL(t, srv.URL)}}
	var pauses []time.Duration
	pageHTML, ok := fetchDDG(context.Background(), client,
		func(d time.Duration) { pauses = append(pauses, d) }, 10, "query")
	if ok || pageHTML != "" {
		t.Errorf("fetchDDG = (%q, %v), ожидалось (\"\", false)", pageHTML, ok)
	}
	if len(pauses) != 1 {
		t.Errorf("пауз перед запросом = %d, ожидалось 1", len(pauses))
	}
}

// TestFetchDDGConnectionFailure — сбой соединения (сервер закрыт) →
// ("", false), без паники и ретраев.
func TestFetchDDGConnectionFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	closedURL := srv.URL
	srv.Close()

	client := &http.Client{Transport: rewriteTransport{target: mustParseURL(t, closedURL)}}
	pageHTML, ok := fetchDDG(context.Background(), client,
		func(time.Duration) {}, 0, "query")
	if ok || pageHTML != "" {
		t.Errorf("fetchDDG = (%q, %v), ожидалось (\"\", false)", pageHTML, ok)
	}
}

// TestFresh — свежесть кэша: checkedAt + cacheDays·24ч ≥ now → кэш-хит;
// cacheDays=0 → всегда несвежий (выбор v2, PARITY).
func TestFresh(t *testing.T) {
	checked := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	cases := []struct {
		name      string
		nowOffset time.Duration
		cacheDays int
		want      bool
	}{
		{"29 дней при cacheDays=30 — свежий", 29 * day, 30, true},
		{"31 день при cacheDays=30 — несвежий", 31 * day, 30, false},
		{"граница: ровно 30 дней — свежий (≥)", 30 * day, 30, true},
		{"cacheDays=0 — всегда несвежий", 0, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now := checked.Add(c.nowOffset)
			if got := fresh(checked, now, c.cacheDays); got != c.want {
				t.Errorf("fresh(checked, now, %d) = %v, ожидалось %v", c.cacheDays, got, c.want)
			}
		})
	}
}

// rewriteTransport — тестовая инъекция (ruling диспетчера): перед
// RoundTrip переписывает req.URL.Scheme/Host на тест-сервер, оставляя
// Path/Query. base — нижележащий RoundTripper (nil → http.DefaultTransport);
// так редирект можно наслоить ПОД обёртку дефолтного клиента (например,
// uaTransport с User-Agent). Реальная сеть не используется.
type rewriteTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (tr rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	r.URL.Scheme = tr.target.Scheme
	r.URL.Host = tr.target.Host
	base := tr.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(r)
}

// mustParseURL — разбор URL тест-сервера; ошибка ломает тест.
func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse(%q): %v", raw, err)
	}
	return u
}
