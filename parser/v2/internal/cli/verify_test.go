// Тесты verify/solvency-фаз прогона (Task 5): solvencyInput (мессенджер-
// подмножество R13), runVerifyPhase на Runner с инъекциями (порядок
// site→social по общему счётчику вызовов, UpdateLeadSocials, disabled),
// runSolvencyPhase (реальный score.yaml, R13 «solvency X/{max}», R14).
// Сеть не используется: DDG и соц-сервер — httptest, транспорт-инъекция
// как в verify/runner_test.go.
package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"evanora/parser/v2/internal/score"
	"evanora/parser/v2/internal/store"
	"evanora/parser/v2/internal/verify"
)

// verifyNow — фиксированное «сейчас» Runner'а (стиль runner_test.go Ф4).
var verifyNow = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

// ddgTransport — транспорт-инъекция cli-тестов (аналог verify.rewriteTransport):
// переписывает схему/хост запроса на тест-сервер, path/query сохраняются.
// DDG Lite — фиксированный хост, соц-ссылки ходят на URL тест-сервера
// напрямую (как newSocialsRunner — им транспорт не нужен).
type ddgTransport struct{ target *url.URL }

func (tr ddgTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	r.URL.Scheme = tr.target.Scheme
	r.URL.Host = tr.target.Host
	return http.DefaultTransport.RoundTrip(r)
}

// realScorePath — путь реального score.yaml в корне репозитория
// (fixture-тесты на живом файле; parser/data не трогаем).
func realScorePath(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "score.yaml"))
	if err != nil {
		t.Fatalf("abs score path: %v", err)
	}
	return p
}

// openFixturesApp — app на общей конфиг-фикстуре writeFixtures
// (verify.enabled: false).
func openFixturesApp(t *testing.T) *app {
	t.Helper()
	configPath, _, _ := writeFixtures(t)
	a, err := openApp(configPath)
	if err != nil {
		t.Fatalf("openApp: %v", err)
	}
	t.Cleanup(func() { a.st.Close() })
	return a
}

// writeVerifyFixtures — конфиг-фикстура с verify.enabled: true (общая
// writeFixtures выключена — для run-тестов); остальное — как writeFixtures.
// Sprintf ПОСЛЕ replace: testConfigBody содержит сырые %s (db/export_dir) —
// без подстановки yaml ломается («db: %s»).
func writeVerifyFixtures(t *testing.T) *app {
	t.Helper()
	configPath, dbPath, exportDir := writeFixtures(t)
	body := strings.Replace(testConfigBody, "enabled: false", "enabled: true", 1)
	body = fmt.Sprintf(body, dbPath, exportDir)
	if err := os.WriteFile(configPath, []byte(body), 0o600); err != nil {
		t.Fatalf("конфиг verify-фикстуры: %v", err)
	}
	a, err := openApp(configPath)
	if err != nil {
		t.Fatalf("openApp: %v", err)
	}
	t.Cleanup(func() { a.st.Close() })
	return a
}

// openRealScoreApp — app на конфиге, чей score_path указывает на
// реальный score.yaml (TestRunSolvencyPhase: решают живые веса).
func openRealScoreApp(t *testing.T) *app {
	t.Helper()
	configPath, dbPath, exportDir := writeFixtures(t)
	body := strings.Replace(testConfigBody, "score_path: score.yaml",
		"score_path: "+filepath.ToSlash(realScorePath(t)), 1)
	body = fmt.Sprintf(body, dbPath, exportDir)
	if err := os.WriteFile(configPath, []byte(body), 0o600); err != nil {
		t.Fatalf("конфиг с реальным score: %v", err)
	}
	a, err := openApp(configPath)
	if err != nil {
		t.Fatalf("openApp: %v", err)
	}
	t.Cleanup(func() { a.st.Close() })
	return a
}

// newVerifyPipeline — pipeline verify-теста с подменённым Runner
// (инъекция — как p.fetchPage): DDG на тест-сервер, соц-ссылки — на
// URL того же сервера напрямую, паузы отключены, Now фиксировано.
func newVerifyPipeline(t *testing.T, a *app, ddgURL string) *pipeline {
	t.Helper()
	p := newPipeline(a, &options{})
	target, err := url.Parse(ddgURL)
	if err != nil {
		t.Fatalf("url.Parse(%q): %v", ddgURL, err)
	}
	r := verify.NewRunner(a.st, "test-ua", 5000, 0, 100, 30, true,
		[]string{"yclients.example"}, []string{"vk.example"}, []string{"2gis.ru"})
	r.Now = func() time.Time { return verifyNow }
	r.Sleep = func(time.Duration) {}
	r.HTTP = &http.Client{Transport: ddgTransport{target: target}}
	p.runner = r
	return p
}

// upsertVerifyLead вставляет лида прогона (verify-фаза читает LeadsByRun).
func upsertVerifyLead(t *testing.T, a *app, runID int64, l store.Lead) {
	t.Helper()
	l.RunID = runID
	if l.CreatedAt.IsZero() {
		l.CreatedAt = verifyNow
	}
	if err := a.st.UpsertLead(l); err != nil {
		t.Fatalf("UpsertLead %s: %v", l.Name, err)
	}
}

// ddgResultsPage — мини-выдача DDG Lite (копия verify/sitecheck_test.go):
// свой сайт (shokolad-kzn.ru, вне списков Runner) + агрегатор 2gis (ignore).
const ddgResultsPage = `<!DOCTYPE html><html><body>
<div class="result"><a rel="nofollow" href="https://shokolad-kzn.ru/contact" class="result__a">Шоколад — контакты</a></div>
<div class="result"><a rel="nofollow" href="https://2gis.ru/foo" class="result__a">2ГИС</a></div>
</body></html>`

// TestSolvencyInputMessengers — HasMessenger по хосту из мессенджер-
// подмножества (ruling брифа: wa.me, whatsapp.com, t.me, telegram.me,
// max.ru — пари, ссылка на PARITY §9); прочие хосты не мессенджеры.
// Остальные поля — прямая проекция лида.
func TestSolvencyInputMessengers(t *testing.T) {
	cases := []struct {
		social string
		want   bool
	}{
		{"https://wa.me/79001234567", true},
		{"https://chat.whatsapp.com/abc", true},
		{"https://t.me/salon", true},
		{"https://telegram.me/salon", true},
		{"https://max.ru/salon", true},
		{"https://vk.com/salon", false},
		{"https://instagram.com/salon", false},
	}
	for _, c := range cases {
		in := solvencyInput(store.Lead{Socials: []string{c.social}})
		if in.HasMessenger != c.want {
			t.Errorf("%s: HasMessenger = %v, хочу %v", c.social, in.HasMessenger, c.want)
		}
	}

	l := store.Lead{
		Reviews: 59, Rating: 4.8, Niche: "barbershop",
		Phone: "79001234567", SiteYandex: true,
		Socials:     []string{"https://vk.com/salon"},
		SocialsLive: 1, SocialsChecked: 2,
	}
	in := solvencyInput(l)
	if in.Reviews != 59 || in.Rating != 4.8 || in.Niche != "barbershop" ||
		in.BranchCount != nil || in.LastReviewAt != nil {
		t.Errorf("Input базовые поля: %+v", in)
	}
	if !in.HasPhone || in.HasMessenger {
		t.Errorf("Input каналы: %v/%v, хочу true/false", in.HasPhone, in.HasMessenger)
	}
	if in.SocialsTotal != 1 || in.SocialsLive != 1 || in.SocialsChecked != 2 {
		t.Errorf("Input соцсети: %d/%d/%d, хочу 1/1/2",
			in.SocialsTotal, in.SocialsLive, in.SocialsChecked)
	}
	if !in.SiteYandex || in.Site2gis {
		t.Errorf("Input сайты: %v/%v, хочу true/false", in.SiteYandex, in.Site2gis)
	}
}

// TestRunVerifyPhaseOrderAndSocials — один Runner, RunSiteChecks строго
// до RunSocials (общий счётчик вызовов одного сервера), результаты
// RunSocials → UpdateLeadSocials (checked = alive + dead), SiteStats/
// SocialStats возвращены.
func TestRunVerifyPhaseOrderAndSocials(t *testing.T) {
	a := writeVerifyFixtures(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	var log []string // общий порядок вызовов: "site:<path>" / "social:<path>"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/lite/") {
			log = append(log, "site:"+r.URL.Path)
			_, _ = w.Write([]byte(ddgResultsPage)) // found: shokolad-kzn.ru
			return
		}
		log = append(log, "social:"+r.URL.Path)
		if r.URL.Path == "/dead" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	upsertVerifyLead(t, a, runID, store.Lead{
		Kind: "single", Name: "Шоколад", Niche: "barbershop",
		Phone: "79001234567", HasPhone: true,
		Rating: 4.8, Reviews: 59, Fingerprint: "fp-shokolad",
	})
	upsertVerifyLead(t, a, runID, store.Lead{
		Kind: "single", Name: "Аймеди", Niche: "barbershop",
		Rating: 4.5, Reviews: 20,
		Socials:     []string{srv.URL + "/vk", srv.URL + "/dead"},
		Fingerprint: "fp-aimedi",
	})
	// Лид с сайтом: ни в siteLeads (site_yandex=1), ни в socialLeads.
	upsertVerifyLead(t, a, runID, store.Lead{
		Kind: "single", Name: "Гиза", Niche: "barbershop",
		Phone: "79009876543", HasPhone: true,
		Rating: 4.2, Reviews: 15, SiteYandex: true, Fingerprint: "fp-giza",
	})

	p := newVerifyPipeline(t, a, srv.URL)
	siteStats, socialStats, err := p.runVerifyPhase(context.Background(), runID)
	if err != nil {
		t.Fatalf("runVerifyPhase: %v", err)
	}

	// SiteStats: оба без-сайтовых лида found (выдача с shokolad-kzn.ru).
	if siteStats.Found != 2 || siteStats.Skipped+siteStats.Cached+
		siteStats.NotFound+siteStats.Inconclusive != 0 {
		t.Errorf("SiteStats = %+v, хочу Found=2", siteStats)
	}
	// SocialStats: 1 alive + 1 dead, unchecked нет.
	if socialStats.Alive != 1 || socialStats.Dead != 1 || socialStats.Unchecked != 0 {
		t.Errorf("SocialStats = %+v, хочу alive=1 dead=1", socialStats)
	}

	// Порядок: ВСЕ site-запросы до первого social-запроса.
	firstSocial, lastSite := -1, -1
	sites := 0
	for i, e := range log {
		if strings.HasPrefix(e, "social:") && firstSocial < 0 {
			firstSocial = i
		}
		if strings.HasPrefix(e, "site:") {
			lastSite = i
			sites++
		}
	}
	if firstSocial < 0 || lastSite < 0 || lastSite > firstSocial {
		t.Fatalf("порядок вызовов = %q, хочу site до social", log)
	}
	if sites != 2 {
		t.Errorf("site-запросов = %d, хочу 2 (по одному на лид без сайта)", sites)
	}

	// Результаты соц-проверок записаны в лида (checked = alive + dead).
	leads, err := a.st.LeadsByRun(runID)
	if err != nil {
		t.Fatalf("LeadsByRun: %v", err)
	}
	byName := map[string]store.Lead{}
	for _, l := range leads {
		byName[l.Name] = l
	}
	if l2 := byName["Аймеди"]; l2.SocialsLive != 1 || l2.SocialsChecked != 2 {
		t.Errorf("Аймеди socials live/checked = %d/%d, хочу 1/2",
			l2.SocialsLive, l2.SocialsChecked)
	}
	// У остальных UpdateLeadSocials не вызывался — нули в БД.
	if l1 := byName["Шоколад"]; l1.SocialsLive != 0 || l1.SocialsChecked != 0 {
		t.Errorf("Шоколад socials = %d/%d, хочу 0/0", l1.SocialsLive, l1.SocialsChecked)
	}
	if l3 := byName["Гиза"]; l3.SocialsLive != 0 || l3.SocialsChecked != 0 {
		t.Errorf("Гиза socials = %d/%d, хочу 0/0", l3.SocialsLive, l3.SocialsChecked)
	}
}

// TestRunVerifyPhaseDisabled — verify.enabled=false (Runner полю инъекция):
// все skipped/unchecked, UpdateLeadSocials нулями, сетевых запросов нет.
func TestRunVerifyPhaseDisabled(t *testing.T) {
	a := openFixturesApp(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = w.Write([]byte(ddgResultsPage))
	}))
	defer srv.Close()

	upsertVerifyLead(t, a, runID, store.Lead{
		Kind: "single", Name: "Шоколад", Niche: "barbershop",
		Phone: "79001234567", HasPhone: true,
		Rating: 4.8, Reviews: 59, Fingerprint: "fp-shokolad",
	})
	upsertVerifyLead(t, a, runID, store.Lead{
		Kind: "single", Name: "Аймеди", Niche: "barbershop",
		Rating: 4.5, Reviews: 20,
		Socials:     []string{srv.URL + "/vk"},
		Fingerprint: "fp-aimedi",
	})

	p := newVerifyPipeline(t, a, srv.URL)
	p.runner.Enabled = false // disabled поверх инъекции

	siteStats, socialStats, err := p.runVerifyPhase(context.Background(), runID)
	if err != nil {
		t.Fatalf("runVerifyPhase: %v", err)
	}
	if siteStats.Skipped != 2 || siteStats.Found+siteStats.NotFound+
		siteStats.Inconclusive+siteStats.Cached != 0 {
		t.Errorf("SiteStats = %+v, хочу Skipped=2 (оба лида без сайта)", siteStats)
	}
	if socialStats.Unchecked != 1 || socialStats.Alive+socialStats.Dead != 0 {
		t.Errorf("SocialStats = %+v, хочу Unchecked=1", socialStats)
	}
	if calls != 0 {
		t.Errorf("сетевых запросов = %d, хочу 0 (disabled)", calls)
	}
	leads, err := a.st.LeadsByRun(runID)
	if err != nil {
		t.Fatalf("LeadsByRun: %v", err)
	}
	for _, l := range leads {
		if l.SocialsLive != 0 || l.SocialsChecked != 0 {
			t.Errorf("%s socials = %d/%d, хочу 0/0 (UpdateLeadSocials нулями)",
				l.Name, l.SocialsLive, l.SocialsChecked)
		}
	}
}

// TestRunSolvencyPhase — R14: один проход после verify; solvency/tier/why
// записаны по реальному score.yaml; why содержит «solvency X/{max}» (R13);
// reachability: wa.me+телефон → «телефон и мессенджер», только телефон →
// «только телефон»; повторный вызов результат не меняет.
func TestRunSolvencyPhase(t *testing.T) {
	a := openRealScoreApp(t)
	if a.sc.Work != loadRealScore(t).Work {
		t.Fatalf("score не реальный: work=%v", a.sc.Work)
	}
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	// R14-начальное: solvency=0, tier/why пустые; verify уже прошёл:
	// соцссылка wa.me проверена живой (socials_live/checked от фазы).
	upsertVerifyLead(t, a, runID, store.Lead{
		Kind: "single", Name: "Аймеди", Niche: "barbershop",
		Phone: "79001234567", HasPhone: true,
		Rating: 4.8, Reviews: 59, Fingerprint: "fp-aimedi",
		Socials:        []string{"https://wa.me/79001234567"},
		SocialsLive:    1,
		SocialsChecked: 1,
	})
	upsertVerifyLead(t, a, runID, store.Lead{
		Kind: "single", Name: "Гиза", Niche: "barbershop",
		Phone: "79009876543", HasPhone: true,
		Rating: 4.2, Reviews: 15, Fingerprint: "fp-giza",
	})
	upsertVerifyLead(t, a, runID, store.Lead{
		Kind: "single", Name: "Шоколад", Niche: "barbershop",
		Phone: "79001112233", HasPhone: true,
		Rating: 4.8, Reviews: 59, Fingerprint: "fp-shokolad",
	})

	p := newPipeline(a, &options{})
	if err := p.runSolvencyPhase(runID); err != nil {
		t.Fatalf("runSolvencyPhase: %v", err)
	}

	leads, err := a.st.LeadsByRun(runID)
	if err != nil {
		t.Fatalf("LeadsByRun: %v", err)
	}
	byName := map[string]store.Lead{}
	for _, l := range leads {
		byName[l.Name] = l
	}

	// Аймеди: wa.me + телефон → reachability 1.0, солвентность записана.
	l := byName["Аймеди"]
	if l.Solvency <= 0 || l.Score != l.Solvency || l.Value != l.Solvency {
		t.Errorf("Аймеди solvency/score/value = %v/%v/%v, хочу равные > 0",
			l.Solvency, l.Score, l.Value)
	}
	if l.Tier == "" || l.Why == "" {
		t.Fatalf("Аймеди tier/why пустые: %q/%q", l.Tier, l.Why)
	}
	if !strings.Contains(l.Why, "телефон и мессенджер") {
		t.Errorf("Аймеди why без «телефон и мессенджер»: %q", l.Why)
	}
	// R13: why содержит «solvency X/{max}» — число и максимум.
	if !strings.Contains(l.Why, "solvency ") || !strings.Contains(l.Why, "/") {
		t.Errorf("Аймеди why без «solvency X/{max}» (R13): %q", l.Why)
	}
	if l.Why != l.SolvencyWhy {
		t.Errorf("why ≠ solvency_why: %q / %q", l.Why, l.SolvencyWhy)
	}

	// Гиза: только телефон → reachability 0.6.
	if !strings.Contains(byName["Гиза"].Why, "только телефон") {
		t.Errorf("Гиза why без «только телефон»: %q", byName["Гиза"].Why)
	}

	// Шоколад: без соцссылок — «нет ссылок».
	if !strings.Contains(byName["Шоколад"].Why, "нет ссылок") {
		t.Errorf("Шоколад why без «нет ссылок»: %q", byName["Шоколад"].Why)
	}
	before := byName["Шоколад"].Solvency
	if err := p.runSolvencyPhase(runID); err != nil {
		t.Fatalf("runSolvencyPhase повторно: %v", err)
	}
	leads2, err := a.st.LeadsByRun(runID)
	if err != nil {
		t.Fatalf("LeadsByRun 2: %v", err)
	}
	for _, l := range leads2 {
		if l.Name == "Шоколад" && l.Solvency != before {
			t.Errorf("повторный проход изменил solvency: %v → %v", before, l.Solvency)
		}
	}
}

// loadRealScore — реальный score.yaml через score.Load (сверка, что
// конфиг-фикстура указывает именно на него).
func loadRealScore(t *testing.T) *score.Spec {
	t.Helper()
	sp, _, err := score.Load(realScorePath(t))
	if err != nil {
		t.Fatalf("score.Load: %v", err)
	}
	return sp
}

// TestRunVerifyPhaseCancel — отмена ctx во время site-проверки: фаза
// возвращает ошибку контекста, вердикт НЕ кэшируется (контракт Ф4,
// не дублируется), UpdateLeadSocials не вызывается.
func TestRunVerifyPhaseCancel(t *testing.T) {
	a := writeVerifyFixtures(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	upsertVerifyLead(t, a, runID, store.Lead{
		Kind: "single", Name: "Шоколад", Niche: "barbershop",
		Phone: "79001234567", HasPhone: true,
		Rating: 4.8, Reviews: 59, Fingerprint: "fp-shokolad",
	})

	ctx, cancel := context.WithCancel(context.Background())
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		cancel() // отмена во время сетевой проверки
		_, _ = w.Write([]byte(ddgResultsPage))
	}))
	defer srv.Close()

	p := newVerifyPipeline(t, a, srv.URL)
	_, _, err = p.runVerifyPhase(ctx, runID)
	if err == nil {
		t.Fatal("runVerifyPhase при отмене ctx должен ошибиться")
	}
	if !strings.Contains(err.Error(), "context canceled") {
		t.Errorf("ошибка = %v, хочу context canceled", err)
	}
	if calls != 1 {
		t.Errorf("запросов = %d, хочу 1", calls)
	}
	counts, err := a.st.SiteCheckCounts()
	if err != nil {
		t.Fatalf("SiteCheckCounts: %v", err)
	}
	if len(counts) != 0 {
		t.Errorf("кэш site_checks не пуст: %v (вердикт отменённой проверки кэширован)", counts)
	}
	leads, err := a.st.LeadsByRun(runID)
	if err != nil {
		t.Fatalf("LeadsByRun: %v", err)
	}
	if leads[0].SocialsLive != 0 || leads[0].SocialsChecked != 0 {
		t.Errorf("socials лида = %d/%d, хочу 0/0", leads[0].SocialsLive, leads[0].SocialsChecked)
	}
}
