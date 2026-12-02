// Тесты Runner site_checks (V2-SPEC §11a, R1): порядок входа, бюджет
// НОВЫХ сетевых проверок, кэш (свежий — бесплатно, inconclusive — с тем же
// TTL), skipped при выключенном verify. Внешней сети нет: DDG —
// httptest.Server через RoundTripper-инъекцию; времени/пауз — инъекция.
package verify

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"evanora/parser/v2/internal/store"
)

// runNow — фиксированное «сейчас» для всех тестов Runner.
var runNow = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

// openTestStore — временная БД по образцу store_test.go (t.TempDir()).
func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// ddgStub — тестовый DDG Lite: считает запросы, запоминает порядок q и
// отдаёт ответ по содержимому q. Без мьютексов: Runner проверяет лидов
// последовательно.
type ddgStub struct {
	queries []string
	respond func(q string) (int, string)
}

func (d *ddgStub) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		d.queries = append(d.queries, q)
		code, body := d.respond(q)
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
	})
}

// newTestRunner — Runner с дефолтами NewRunner и инъекциями теста:
// фиксированное Now, test-транспорт на httptest-DDG, паузы — тест
// подставляет сам (запись длительностей).
func newTestRunner(t *testing.T, s *store.Store, srvURL string, timeoutMS, delayMS, maxPerRun, cacheDays int, enabled bool) *Runner {
	t.Helper()
	r := NewRunner(s, "parser-v2-test", timeoutMS, delayMS, maxPerRun, cacheDays, enabled,
		[]string{"yclients.com"}, []string{"vk.com"}, []string{"2gis.ru"})
	r.Now = func() time.Time { return runNow }
	r.HTTP = &http.Client{Transport: rewriteTransport{target: mustParseURL(t, srvURL)}}
	return r
}

// seedCache — пишет свежую запись кэша (вчера) по query лида.
func seedCache(t *testing.T, s *store.Store, lead LeadRef, status, url string) {
	t.Helper()
	query := Query(lead.Name, lead.Phones)
	err := s.PutSiteCheck(store.SiteCheck{
		Key: Key(query), Query: query, Status: status, URL: url,
		CheckedAt: runNow.Add(-24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("seedCache(%q): %v", query, err)
	}
}

// siteLeads — пара лидов с разными query (порядок проверки наблюдаем).
func siteLeads() []LeadRef {
	return []LeadRef{
		{ID: 1, Name: "Шоколад", Phones: []string{"78432911016"}},
		{ID: 2, Name: "Кофейня", Phones: []string{"78432111111"}},
	}
}

// TestNewRunnerDefaultClientUserAgent — дефолтный клиент NewRunner (НЕ
// подменённый r.HTTP) отправляет заданный User-Agent (§11a анти-бот: не
// «Go-http-client/1.1»). Редирект на тест-сервер — слоем ПОД транспортом
// дефолтного клиента, чтобы заголовок реально выставлялся его обёрткой.
func TestNewRunnerDefaultClientUserAgent(t *testing.T) {
	s := openTestStore(t)
	leads := []LeadRef{{ID: 1, Name: "Шоколад", Phones: []string{"78432911016"}}}

	var gotUA []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		gotUA = append(gotUA, req.Header.Get("User-Agent"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(liteResultsPage))
	}))
	defer srv.Close()

	// Runner через NewRunner: HTTP остаётся ДЕФОЛТНЫМ от конструктора,
	// подменяются только Now/Sleep и транспорт-редирект под ним.
	r := NewRunner(s, "TestUA/1.0", 5000, 100, 10, 30, true,
		[]string{"yclients.com"}, []string{"vk.com"}, []string{"2gis.ru"})
	r.Now = func() time.Time { return runNow }
	r.Sleep = func(time.Duration) {}
	r.HTTP.Transport = rewriteTransport{target: mustParseURL(t, srv.URL), base: r.HTTP.Transport}

	st, err := r.RunSiteChecks(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSiteChecks: %v", err)
	}
	if st.Found != 1 {
		t.Errorf("Found = %d, ожидалось 1", st.Found)
	}
	if len(gotUA) != 1 || gotUA[0] != "TestUA/1.0" {
		t.Errorf("User-Agent на сервере = %v, ожидалось [TestUA/1.0] (дефолтный клиент NewRunner)", gotUA)
	}
}

// TestRunSiteChecksAllCached — свежий кэш у обоих лидов → Cached=2,
// сетевых запросов 0, бюджет не тронут, пауз нет.
func TestRunSiteChecksAllCached(t *testing.T) {
	s := openTestStore(t)
	leads := siteLeads()
	for _, l := range leads {
		seedCache(t, s, l, StatusFound, "https://shokolad-kzn.ru")
	}

	stub := &ddgStub{respond: func(string) (int, string) {
		t.Error("сетевой запрос при свежем кэше")
		return http.StatusOK, liteResultsPage
	}}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	r := newTestRunner(t, s, srv.URL, 5000, 100, 10, 30, true)
	var pauses []time.Duration
	r.Sleep = func(d time.Duration) { pauses = append(pauses, d) }

	st, err := r.RunSiteChecks(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSiteChecks: %v", err)
	}
	if st.Cached != 2 {
		t.Errorf("Cached = %d, ожидалось 2", st.Cached)
	}
	if st.Found+st.NotFound+st.Inconclusive+st.Skipped != 0 {
		t.Errorf("прочие счётчики = %+v, ожидались нули", st)
	}
	if len(stub.queries) != 0 {
		t.Errorf("сетевых запросов = %d, ожидалось 0", len(stub.queries))
	}
	if r.budget != 0 {
		t.Errorf("budget = %d, ожидалось 0", r.budget)
	}
	if len(pauses) != 0 {
		t.Errorf("пауз = %d, ожидалось 0 (кэш-хиты бесплатны)", len(pauses))
	}
}

// TestRunSiteChecksBudget — MaxPerRun=1, кэша нет: первый лид проверяется
// сетью (budget=1, пауза DelayMS), второй → Skipped без кэша и сети.
func TestRunSiteChecksBudget(t *testing.T) {
	s := openTestStore(t)
	leads := siteLeads()

	stub := &ddgStub{respond: func(string) (int, string) {
		return http.StatusOK, liteResultsPage
	}}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	r := newTestRunner(t, s, srv.URL, 5000, 250, 1, 30, true)
	var pauses []time.Duration
	r.Sleep = func(d time.Duration) { pauses = append(pauses, d) }

	st, err := r.RunSiteChecks(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSiteChecks: %v", err)
	}
	if st.Found != 1 || st.Skipped != 1 {
		t.Errorf("(Found, Skipped) = (%d, %d), ожидалось (1, 1)", st.Found, st.Skipped)
	}
	if st.Cached+st.NotFound+st.Inconclusive != 0 {
		t.Errorf("прочие счётчики = %+v, ожидались нули", st)
	}
	if len(stub.queries) != 1 {
		t.Fatalf("сетевых запросов = %d, ожидалось 1", len(stub.queries))
	}
	// Порядок входа: проверен query лида 1.
	if want := Query(leads[0].Name, leads[0].Phones); stub.queries[0] != want {
		t.Errorf("сервер видел q = %q, ожидалось %q", stub.queries[0], want)
	}
	if r.budget != 1 {
		t.Errorf("budget = %d, ожидалось 1", r.budget)
	}
	if len(pauses) != 1 || pauses[0] != 250*time.Millisecond {
		t.Errorf("паузы = %v, ожидалось [250ms] (одна на сетевую проверку)", pauses)
	}
	// Результат первого лида записан в кэш, второго — нет.
	q1 := Query(leads[0].Name, leads[0].Phones)
	c1, found, err := s.SiteCheck(Key(q1))
	if err != nil || !found {
		t.Fatalf("кэш лида 1: (%v, %v, %v), хочу запись", c1, found, err)
	}
	if c1.Status != StatusFound || c1.URL != "https://shokolad-kzn.ru/contact" {
		t.Errorf("кэш лида 1 = (%q, %q), ожидалось (found, https://shokolad-kzn.ru/contact)", c1.Status, c1.URL)
	}
	if !c1.CheckedAt.Equal(runNow) {
		t.Errorf("CheckedAt = %v, ожидалось %v (инъекция Now)", c1.CheckedAt, runNow)
	}
	q2 := Query(leads[1].Name, leads[1].Phones)
	if _, found, err := s.SiteCheck(Key(q2)); err != nil || found {
		t.Errorf("кэш лида 2: (%v, %v, %v), хочу отсутствующий", nil, found, err)
	}
}

// TestRunSiteChecksInconclusiveCached — сетевой сбой (500) → inconclusive,
// он же записан в кэш и при повторном прогоне читается как Cached (тот же
// TTL), без новых запросов.
func TestRunSiteChecksInconclusiveCached(t *testing.T) {
	s := openTestStore(t)
	leads := []LeadRef{{ID: 1, Name: "Шоколад", Phones: []string{"78432911016"}}}

	stub := &ddgStub{respond: func(string) (int, string) {
		return http.StatusInternalServerError, "oops"
	}}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	r := newTestRunner(t, s, srv.URL, 5000, 50, 1, 30, true)
	r.Sleep = func(time.Duration) {}

	st, err := r.RunSiteChecks(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSiteChecks: %v", err)
	}
	if st.Inconclusive != 1 {
		t.Errorf("Inconclusive = %d, ожидалось 1", st.Inconclusive)
	}

	// inconclusive кэшируется: запись читается обратно.
	query := Query(leads[0].Name, leads[0].Phones)
	c, found, err := s.SiteCheck(Key(query))
	if err != nil || !found {
		t.Fatalf("кэш inconclusive: (%v, %v, %v), хочу запись", c, found, err)
	}
	if c.Status != StatusInconclusive || c.URL != "" {
		t.Errorf("кэш = (%q, %q), ожидалось (inconclusive, \"\")", c.Status, c.URL)
	}
	if !c.CheckedAt.Equal(runNow) {
		t.Errorf("CheckedAt = %v, ожидалось %v", c.CheckedAt, runNow)
	}

	// Повторный прогон: кэш-хит, сети нет.
	before := len(stub.queries)
	r2 := newTestRunner(t, s, srv.URL, 5000, 50, 10, 30, true)
	r2.Sleep = func(time.Duration) {}
	st2, err := r2.RunSiteChecks(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSiteChecks 2: %v", err)
	}
	if st2.Cached != 1 {
		t.Errorf("повтор: Cached = %d, ожидалось 1", st2.Cached)
	}
	if len(stub.queries) != before {
		t.Errorf("повтор: запросов стало %d, ожидалось %d", len(stub.queries), before)
	}
}

// TestRunSiteChecksDisabled — Enabled=false: ВСЕ лиды Skipped, сети нет,
// кэш не читается и не пишется.
func TestRunSiteChecksDisabled(t *testing.T) {
	s := openTestStore(t)
	leads := siteLeads()
	// Свежий кэш у лида 1 — всё равно не читается при Enabled=false.
	seedCache(t, s, leads[0], StatusFound, "https://shokolad-kzn.ru")

	stub := &ddgStub{respond: func(string) (int, string) {
		t.Error("сетевой запрос при Enabled=false")
		return http.StatusOK, liteResultsPage
	}}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	r := newTestRunner(t, s, srv.URL, 5000, 100, 10, 30, false)
	r.Sleep = func(time.Duration) {}

	st, err := r.RunSiteChecks(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSiteChecks: %v", err)
	}
	if st.Skipped != 2 {
		t.Errorf("Skipped = %d, ожидалось 2", st.Skipped)
	}
	if st.Found+st.NotFound+st.Inconclusive+st.Cached != 0 {
		t.Errorf("прочие счётчики = %+v, ожидались нули", st)
	}
	if len(stub.queries) != 0 {
		t.Errorf("сетевых запросов = %d, ожидалось 0", len(stub.queries))
	}
	if r.budget != 0 {
		t.Errorf("budget = %d, ожидалось 0", r.budget)
	}
	// Кэш лида 2 не записан.
	q2 := Query(leads[1].Name, leads[1].Phones)
	if _, found, err := s.SiteCheck(Key(q2)); err != nil || found {
		t.Errorf("кэш лида 2 при Enabled=false: found=%v err=%v, хочу отсутствующий", found, err)
	}
}

// TestRunSiteChecksOrderAndPauses — оба лида без кэша при MaxPerRun=2:
// query лида 1 проверен раньше лида 2, пауза DelayMS на КАЖДУЮ сетевую
// проверку (не на кэш-хиты).
func TestRunSiteChecksOrderAndPauses(t *testing.T) {
	s := openTestStore(t)
	leads := siteLeads()

	var stub *ddgStub
	stub = &ddgStub{respond: func(q string) (int, string) {
		// Фиксированные ответы по порядку: первому запросу — not_found
		// (пустая выдача), второму — found.
		if len(stub.queries) == 1 {
			return http.StatusOK, liteNoResultsPage
		}
		return http.StatusOK, liteResultsPage
	}}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	r := newTestRunner(t, s, srv.URL, 5000, 300, 2, 30, true)
	var pauses []time.Duration
	r.Sleep = func(d time.Duration) { pauses = append(pauses, d) }

	st, err := r.RunSiteChecks(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSiteChecks: %v", err)
	}
	if st.Found != 1 || st.NotFound != 1 {
		t.Errorf("(Found, NotFound) = (%d, %d), ожидалось (1, 1)", st.Found, st.NotFound)
	}
	wantOrder := []string{
		Query(leads[0].Name, leads[0].Phones),
		Query(leads[1].Name, leads[1].Phones),
	}
	if len(stub.queries) != 2 || stub.queries[0] != wantOrder[0] || stub.queries[1] != wantOrder[1] {
		t.Errorf("порядок запросов = %v, ожидалось %v", stub.queries, wantOrder)
	}
	if r.budget != 2 {
		t.Errorf("budget = %d, ожидалось 2", r.budget)
	}
	if len(pauses) != 2 || pauses[0] != 300*time.Millisecond || pauses[1] != 300*time.Millisecond {
		t.Errorf("паузы = %v, ожидалось [300ms 300ms]", pauses)
	}
	// Статусы привязаны к лидам: query лида 1 → not_found, лида 2 → found.
	for i, want := range []string{StatusNotFound, StatusFound} {
		q := Query(leads[i].Name, leads[i].Phones)
		c, found, err := s.SiteCheck(Key(q))
		if err != nil || !found {
			t.Fatalf("кэш лида %d: found=%v err=%v, хочу запись", leads[i].ID, found, err)
		}
		if c.Status != want {
			t.Errorf("кэш лида %d (query %q) = %q, ожидалось %q", leads[i].ID, q, c.Status, want)
		}
	}
}

// TestRunSiteChecksCtxCancelDuringLastCheck — pin-тест I1: отмена ctx ВО
// ВРЕМЯ последней сетевой проверки → RunSiteChecks возвращает ошибку
// context.Canceled, вердикт отменённой проверки НЕ пишется в кэш (ложный
// inconclusive не должен подавлять перепроверку на cache_days). Проверка
// лида 1 завершилась до отмены — её запись в кэше есть.
func TestRunSiteChecksCtxCancelDuringLastCheck(t *testing.T) {
	s := openTestStore(t)
	leads := siteLeads()

	ctx, cancel := context.WithCancel(context.Background())
	var stub *ddgStub
	stub = &ddgStub{respond: func(string) (int, string) {
		// Отмена ctx при второй (последней) сетевой проверке.
		if len(stub.queries) == 2 {
			cancel()
		}
		return http.StatusOK, liteResultsPage
	}}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	r := newTestRunner(t, s, srv.URL, 5000, 0, 10, 30, true)
	r.Sleep = func(time.Duration) {}

	st, err := r.RunSiteChecks(ctx, leads)
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("RunSiteChecks err = %v, ожидалась context.Canceled (stats %+v)", err, st)
	}
	// Отменённая проверка (лид 2) НЕ кэшируется.
	q2 := Query(leads[1].Name, leads[1].Phones)
	if _, found, err := s.SiteCheck(Key(q2)); err != nil || found {
		t.Errorf("кэш отменённой проверки (лид 2): found=%v err=%v, хочу отсутствующий", found, err)
	}
	// Завершённая до отмены проверка (лид 1) записана штатно.
	q1 := Query(leads[0].Name, leads[0].Phones)
	c1, found, err := s.SiteCheck(Key(q1))
	if err != nil || !found {
		t.Fatalf("кэш лида 1: found=%v err=%v, хочу запись", found, err)
	}
	if c1.Status != StatusFound {
		t.Errorf("кэш лида 1 = %q, ожидалось %q", c1.Status, StatusFound)
	}
}

// TestRunSocialsCtxCancelDuringLastCheck — pin-тест I1: отмена ctx ВО
// ВРЕМЯ последней сетевой проверки socials → RunSocials возвращает ошибку
// context.Canceled, вердикт отменённой ссылки НЕ пишется в кэш (ложный
// unchecked не должен подавлять перепроверку на cache_days). Проверки
// первых трёх ссылок завершились до отмены — их записи в кэше есть.
func TestRunSocialsCtxCancelDuringLastCheck(t *testing.T) {
	s := openTestStore(t)

	ctx, cancel := context.WithCancel(context.Background())
	stub := &socialServer{status: func(n int) int {
		// Отмена ctx при четвёртой (последней) сетевой проверке.
		if n == 4 {
			cancel()
		}
		return http.StatusOK
	}}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	leads := socialsTwoLeads(srv.URL)
	r := newSocialsRunner(t, s, 5000, 0, 10, 30, true)
	r.Sleep = func(time.Duration) {}

	_, st, err := r.RunSocials(ctx, leads)
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("RunSocials err = %v, ожидалась context.Canceled (stats %+v)", err, st)
	}
	// Отменённая проверка (/site) НЕ кэшируется.
	if _, found, err := s.SocialCheck(Key(srv.URL + "/site")); err != nil || found {
		t.Errorf("кэш отменённой проверки /site: found=%v err=%v, хочу отсутствующий", found, err)
	}
	// Проверки, завершённые до отмены, записаны штатно.
	for _, p := range []string{"/vk", "/inst", "/tg"} {
		c, found, err := s.SocialCheck(Key(srv.URL + p))
		if err != nil || !found {
			t.Fatalf("кэш %q: found=%v err=%v, хочу запись", p, found, err)
		}
		if c.Status != StatusAlive {
			t.Errorf("кэш %q = %q, ожидалось %q", p, c.Status, StatusAlive)
		}
	}
}

// socialServer — тестовый сервер социальных ссылок: считает запросы
// (метод+путь, в порядке прихода) и отдаёт статус по счётчику запросов.
// Без мьютексов: Runner проверяет ссылки последовательно.
type socialServer struct {
	reqs   []string
	status func(n int) int
}

func (s *socialServer) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.reqs = append(s.reqs, r.Method+" "+r.URL.Path)
		w.WriteHeader(s.status(len(s.reqs)))
	})
}

// socialsTwoLeads — 2 лида × 2 ссылки на тест-сервер (порядок массивов
// Socials наблюдаем по путям).
func socialsTwoLeads(srvURL string) []LeadRef {
	return []LeadRef{
		{ID: 1, Socials: []string{srvURL + "/vk", srvURL + "/inst"}},
		{ID: 2, Socials: []string{srvURL + "/tg", srvURL + "/site"}},
	}
}

// newSocialsRunner — Runner для socials-тестов: фиксированное Now,
// дефолтный клиент NewRunner (URL тест-сервера = rawURL напрямую,
// транспорта-инъекции НЕ нужно). Паузы тест подставляет сам.
func newSocialsRunner(t *testing.T, s *store.Store, timeoutMS, delayMS, maxPerRun, cacheDays int, enabled bool) *Runner {
	t.Helper()
	r := NewRunner(s, "parser-v2-test", timeoutMS, delayMS, maxPerRun, cacheDays, enabled,
		[]string{"yclients.com"}, []string{"vk.com"}, []string{"2gis.ru"})
	r.Now = func() time.Time { return runNow }
	return r
}

// seedSocialCache — свежая запись social_checks (вчера) по URL.
func seedSocialCache(t *testing.T, s *store.Store, rawURL, status string) {
	t.Helper()
	err := s.PutSocialCheck(store.SocialCheck{
		Key: Key(rawURL), Status: status,
		CheckedAt: runNow.Add(-24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("seedSocialCache(%q): %v", rawURL, err)
	}
}

// TestRunSocialsResultsOrderPauses — 2 лида × 2 ссылки при большом бюджете:
// сервер отвечает по ПОРЯДКУ прихода (1-й, 2-й, 4-й — 200, 3-й — 404):
// по-лидовые [2,2]/[1,2], агрегаты Alive=3, Dead=1; порядок запросов —
// ссылки лидов по порядку входа и массива; budget=4; пауза DelayMS на
// каждую сетевую проверку; кэш: 4 записи с CheckedAt = инъекция Now.
func TestRunSocialsResultsOrderPauses(t *testing.T) {
	s := openTestStore(t)

	stub := &socialServer{status: func(n int) int {
		if n == 3 {
			return http.StatusNotFound
		}
		return http.StatusOK
	}}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	leads := socialsTwoLeads(srv.URL)
	r := newSocialsRunner(t, s, 5000, 250, 10, 30, true)
	var pauses []time.Duration
	r.Sleep = func(d time.Duration) { pauses = append(pauses, d) }

	got, st, err := r.RunSocials(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSocials: %v", err)
	}
	wantResults := []SocialLeadResult{{Live: 2, Checked: 2}, {Live: 1, Checked: 2}}
	if len(got) != 2 || got[0] != wantResults[0] || got[1] != wantResults[1] {
		t.Errorf("результаты по лидам = %+v, ожидалось %+v", got, wantResults)
	}
	wantSt := SocialStats{Alive: 3, Dead: 1}
	if st != wantSt {
		t.Errorf("агрегаты = %+v, ожидалось %+v", st, wantSt)
	}
	wantOrder := []string{
		"HEAD /vk", "HEAD /inst", "HEAD /tg", "HEAD /site",
	}
	if len(stub.reqs) != 4 || stub.reqs[0] != wantOrder[0] || stub.reqs[1] != wantOrder[1] ||
		stub.reqs[2] != wantOrder[2] || stub.reqs[3] != wantOrder[3] {
		t.Errorf("порядок запросов = %v, ожидалось %v", stub.reqs, wantOrder)
	}
	if r.budget != 4 {
		t.Errorf("budget = %d, ожидалось 4", r.budget)
	}
	if len(pauses) != 4 || pauses[0] != 250*time.Millisecond || pauses[3] != 250*time.Millisecond {
		t.Errorf("паузы = %v, ожидалось 4 × 250ms (по сетевой проверке)", pauses)
	}
	// Кэш: 4 записи, статусы alive/alive/dead/alive, CheckedAt = runNow.
	wantStatuses := []string{StatusAlive, StatusAlive, StatusDead, StatusAlive}
	paths := []string{"/vk", "/inst", "/tg", "/site"}
	for i, p := range paths {
		c, found, err := s.SocialCheck(Key(srv.URL + p))
		if err != nil || !found {
			t.Fatalf("кэш %q: found=%v err=%v, хочу запись", p, found, err)
		}
		if c.Status != wantStatuses[i] || !c.CheckedAt.Equal(runNow) {
			t.Errorf("кэш %q = (%q, %v), ожидалось (%q, %v)", p, c.Status, c.CheckedAt, wantStatuses[i], runNow)
		}
	}
}

// TestRunSocialsBudgetSharedWithSitePhase — один Runner: site-фаза
// израсходовала весь MaxPerRun=2 → RunSocials по ОСТАТКУ: все 4 ссылки
// Unchecked, сетевых 0, кэш не писан, пауз нет.
func TestRunSocialsBudgetSharedWithSitePhase(t *testing.T) {
	s := openTestStore(t)

	siteStub := &ddgStub{respond: func(string) (int, string) {
		return http.StatusOK, liteResultsPage
	}}
	siteSrv := httptest.NewServer(siteStub.handler())
	defer siteSrv.Close()

	stub := &socialServer{status: func(int) int {
		t.Error("сетевой запрос socials при исчерпанном бюджете")
		return http.StatusOK
	}}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	r := newTestRunner(t, s, siteSrv.URL, 5000, 0, 2, 30, true)
	r.Sleep = func(time.Duration) {}
	if _, err := r.RunSiteChecks(context.Background(), siteLeads()); err != nil {
		t.Fatalf("RunSiteChecks: %v", err)
	}
	if r.budget != 2 {
		t.Fatalf("budget после site-фазы = %d, ожидалось 2", r.budget)
	}
	// Socials идут напрямую на тест-сервер: клиент без rewrite-транспорта.
	r.HTTP = &http.Client{Timeout: 5 * time.Second}
	var pauses []time.Duration
	r.Sleep = func(d time.Duration) { pauses = append(pauses, d) }

	leads := socialsTwoLeads(srv.URL)
	got, st, err := r.RunSocials(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSocials: %v", err)
	}
	for i, g := range got {
		if g != (SocialLeadResult{}) {
			t.Errorf("результат лида %d = %+v, ожидался нулевой", leads[i].ID, g)
		}
	}
	wantSt := SocialStats{Unchecked: 4}
	if st != wantSt {
		t.Errorf("агрегаты = %+v, ожидалось %+v", st, wantSt)
	}
	if len(stub.reqs) != 0 {
		t.Errorf("сетевых запросов socials = %d, ожидалось 0", len(stub.reqs))
	}
	if r.budget != 2 {
		t.Errorf("budget = %d, ожидалось 2 (не вырос)", r.budget)
	}
	if len(pauses) != 0 {
		t.Errorf("пауз = %d, ожидалось 0", len(pauses))
	}
	for _, p := range []string{"/vk", "/inst", "/tg", "/site"} {
		if _, found, err := s.SocialCheck(Key(srv.URL + p)); err != nil || found {
			t.Errorf("кэш %q: found=%v err=%v, хочу отсутствующий", p, found, err)
		}
	}
}

// TestRunSocialsBudgetExhaustedMidway — site-фазы не было, MaxPerRun=3:
// 3 ссылки проверены сетью, 4-я → Unchecked БЕЗ записи кэша.
func TestRunSocialsBudgetExhaustedMidway(t *testing.T) {
	s := openTestStore(t)

	stub := &socialServer{status: func(int) int { return http.StatusOK }}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	leads := socialsTwoLeads(srv.URL)
	r := newSocialsRunner(t, s, 5000, 0, 3, 30, true)
	r.Sleep = func(time.Duration) {}

	got, st, err := r.RunSocials(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSocials: %v", err)
	}
	wantResults := []SocialLeadResult{{Live: 2, Checked: 2}, {Live: 1, Checked: 1}}
	if len(got) != 2 || got[0] != wantResults[0] || got[1] != wantResults[1] {
		t.Errorf("результаты по лидам = %+v, ожидалось %+v", got, wantResults)
	}
	wantSt := SocialStats{Alive: 3, Unchecked: 1}
	if st != wantSt {
		t.Errorf("агрегаты = %+v, ожидалось %+v", st, wantSt)
	}
	if len(stub.reqs) != 3 {
		t.Errorf("сетевых запросов = %d, ожидалось 3", len(stub.reqs))
	}
	if r.budget != 3 {
		t.Errorf("budget = %d, ожидалось 3", r.budget)
	}
	// 4-я ссылка (/site) — кэша нет.
	if _, found, err := s.SocialCheck(Key(srv.URL + "/site")); err != nil || found {
		t.Errorf("кэш /site: found=%v err=%v, хочу отсутствующий", found, err)
	}
}

// TestRunSocialsCacheHitFree — свежая alive-запись по 1-й ссылке → Cached
// (сети нет по ней, бюджета и паузы нет), остальные 3 проверяются сетью.
func TestRunSocialsCacheHitFree(t *testing.T) {
	s := openTestStore(t)

	stub := &socialServer{status: func(int) int { return http.StatusOK }}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	seedSocialCache(t, s, srv.URL+"/vk", StatusAlive)

	leads := socialsTwoLeads(srv.URL)
	r := newSocialsRunner(t, s, 5000, 250, 10, 30, true)
	var pauses []time.Duration
	r.Sleep = func(d time.Duration) { pauses = append(pauses, d) }

	got, st, err := r.RunSocials(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSocials: %v", err)
	}
	wantResults := []SocialLeadResult{{Live: 2, Checked: 2}, {Live: 2, Checked: 2}}
	if len(got) != 2 || got[0] != wantResults[0] || got[1] != wantResults[1] {
		t.Errorf("результаты по лидам = %+v, ожидалось %+v", got, wantResults)
	}
	wantSt := SocialStats{Alive: 3, Cached: 1}
	if st != wantSt {
		t.Errorf("агрегаты = %+v, ожидалось %+v", st, wantSt)
	}
	// Сеть: только 3 запроса — /vk из кэша.
	for _, req := range stub.reqs {
		if req == "HEAD /vk" {
			t.Errorf("сетевой запрос по закэшированной /vk: %v", stub.reqs)
		}
	}
	if len(stub.reqs) != 3 {
		t.Errorf("запросов = %v (%d), ожидалось 3 (без /vk)", stub.reqs, len(stub.reqs))
	}
	if r.budget != 3 {
		t.Errorf("budget = %d, ожидалось 3 (кэш-хит бесплатен)", r.budget)
	}
	if len(pauses) != 3 {
		t.Errorf("пауз = %d, ожидалось 3 (нет паузы на кэш-хите)", len(pauses))
	}
}

// TestRunSocialsDisabled — Enabled=false: все 4 ссылки Unchecked, сетей
// нет, кэш НЕ читается (свежая запись /vk не даёт Cached) и не пишется,
// пауз нет, по-лидовые результаты нулевые.
func TestRunSocialsDisabled(t *testing.T) {
	s := openTestStore(t)

	stub := &socialServer{status: func(int) int {
		t.Error("сетевой запрос socials при Enabled=false")
		return http.StatusOK
	}}
	srv := httptest.NewServer(stub.handler())
	defer srv.Close()

	seedSocialCache(t, s, srv.URL+"/vk", StatusAlive)

	leads := socialsTwoLeads(srv.URL)
	r := newSocialsRunner(t, s, 5000, 250, 10, 30, false)
	r.Sleep = func(time.Duration) {}

	got, st, err := r.RunSocials(context.Background(), leads)
	if err != nil {
		t.Fatalf("RunSocials: %v", err)
	}
	for i, g := range got {
		if g != (SocialLeadResult{}) {
			t.Errorf("результат лида %d = %+v, ожидался нулевой", leads[i].ID, g)
		}
	}
	wantSt := SocialStats{Unchecked: 4}
	if st != wantSt {
		t.Errorf("агрегаты = %+v, ожидалось %+v", st, wantSt)
	}
	if len(stub.reqs) != 0 {
		t.Errorf("сетевых запросов = %d, ожидалось 0", len(stub.reqs))
	}
	if r.budget != 0 {
		t.Errorf("budget = %d, ожидалось 0", r.budget)
	}
	// Кэш /inst не записан; запись /vk осталась нетронутой (не читалась,
	// но и не переписывалась — она и была единственной).
	if _, found, err := s.SocialCheck(Key(srv.URL + "/inst")); err != nil || found {
		t.Errorf("кэш /inst при Enabled=false: found=%v err=%v, хочу отсутствующий", found, err)
	}
}
