// Тесты команды run (Task 5): полный пайплайн §3 на стабе p.fetchPage —
// 13 файлов экспорта, summary согласован, прогон finished; ошибка джоба →
// errors+failed при штатном завершении фаз (exit 1, runs.error непустой);
// отмена ctx → errors с текстом отмены, FinishRun с error, exit 1, кэш
// verify пуст; повторный run — новый прогон без дублей (идемпотентность).
// Сеть не используется: прод-fetchPage подменяется полем pipeline.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"evanora/parser/v2/internal/export"
	"evanora/parser/v2/internal/match"
	"evanora/parser/v2/internal/sources/twogis"
	"evanora/parser/v2/internal/sources/yandex"
	"evanora/parser/v2/internal/store"
)

// runStableURLs — URL стаба полного прогона: list-страницы (константы
// list_test.go) и detail-карточки (телефоны совпадают → метод phone).
func runStableURLs() (pages map[string]string) {
	// Карточка Яндекса — урл из живой карточки list-фикстуры (CardURL
	// собирается с базой yandex.com — Ф7).
	uYCard := "https://yandex.com/maps/org/barbershop_shokolad/123/"
	uTCard := twogis.DetailURL("test", "88000000000001")
	// Яндекс-карточка: телефон в формате Ф3 (value).
	yCard := `{"phones":[{"value":"+7 (843) 291-10-16"}]}`
	// 2ГИС-карточка: телефон в script-JSON (type/text) — фикстура detail.html.
	tCard := `<html><body><script type="application/json">
{"phones":[{"type":"phone","text":"+7 (843) 291-10-16"}]}
</script></body></html>`
	return map[string]string{
		yandex.ListURL("43", "test", "кофе", 1):       yandexListPage,
		yandex.ListURL("43", "test", "кофе Район", 1): yandexListPage,
		twogis.ListURL("test", "кофе", 1):             twogisListPage,
		uYCard:                                        yCard,
		uTCard:                                        tCard,
	}
}

// stubRunFetcher — стаб pageFetcher по карте страниц (ошибка на
// незнакомом URL — неожиданный ход фазы).
func stubRunFetcher(pages map[string]string) pageFetcher {
	return func(ctx context.Context, url string, handle func(body string) error) error {
		body, ok := pages[url]
		if !ok {
			return fmt.Errorf("стаб: неожиданный url %s", url)
		}
		return handle(body)
	}
}

// runSummary — разобранный summary.json: status/finished_at (проверка
// решения диспетчера: эталон §7 — status finished, finished_at не null)
// и блок stats.
type runSummary struct {
	Status     string         `json:"status"`
	FinishedAt *string        `json:"finished_at"`
	Stats      map[string]int `json:"stats"`
}

// readRunSummary разбирает summary.json.
func readRunSummary(t *testing.T, exportDir string) runSummary {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(exportDir, "summary.json"))
	if err != nil {
		t.Fatalf("read summary.json: %v", err)
	}
	var sum runSummary
	if err := json.Unmarshal(raw, &sum); err != nil {
		t.Fatalf("разбор summary.json: %v (%s)", err, raw)
	}
	return sum
}

// checkExportFiles — все 13 файлов §7 существуют в exportDir.
func checkExportFiles(t *testing.T, exportDir string) {
	t.Helper()
	for _, name := range export.FileNames {
		if _, err := os.Stat(filepath.Join(exportDir, name)); err != nil {
			t.Errorf("файл %s: %v", name, err)
		}
	}
}

// TestCmdRunFullPipeline — полный прогон: 3 list-джоба (1 рубрика,
// max_pages=1, оба источника), 2 detail-джоба, match по телефону →
// both-лид (confidence 1), verify skipped (disabled в конфиг-фикстуре),
// solvency записан, 13 файлов, summary согласован, прогон finished.
func TestCmdRunFullPipeline(t *testing.T) {
	a := openFixturesApp(t)
	exportDir := a.cfg.Storage.ExportDir

	var stderr strings.Builder
	p := newPipeline(a, &options{maxPages: 1})
	p.stderr = &stderr
	p.fetchPage = stubRunFetcher(runStableURLs())

	code := p.runCommand(context.Background())
	if code != 0 {
		t.Fatalf("код = %d, ожидалось 0; stderr: %s", code, stderr.String())
	}
	checkExportFiles(t, exportDir)

	sum := readRunSummary(t, exportDir)
	// Решение диспетчера: FinishRun ДО WriteAll — summary эталонного
	// вида (§7): status finished, finished_at не null.
	if sum.Status != "finished" || sum.FinishedAt == nil {
		t.Errorf("summary status/finished_at = %q/%v, хочу finished/не null",
			sum.Status, sum.FinishedAt)
	}
	want := map[string]int{
		"orgs": 4, "orgs_yandex": 2, "orgs_2gis": 2, "details": 2,
		"leads": 1, "incomplete": 0, "single": 0,
		"tier_a": 0, "tier_b": 0, "tier_c": 1, "sent_tg": 0,
		"pending_jobs": 0, "failed_jobs": 0,
	}
	for k, v := range want {
		if sum.Stats[k] != v {
			t.Errorf("stats.%s = %d, хочу %d (все stats: %v)", k, sum.Stats[k], v, sum.Stats)
		}
	}

	run, ok, err := a.st.LastRun()
	if err != nil || !ok {
		t.Fatalf("LastRun: ok=%v err=%v", ok, err)
	}
	if run.Status != "finished" || run.FinishedAt == nil || run.Error != "" {
		t.Errorf("run = %+v, хочу finished/finished_at/error пустой", run)
	}

	leads, err := a.st.LeadsByRun(run.ID)
	if err != nil {
		t.Fatalf("LeadsByRun: %v", err)
	}
	if len(leads) != 1 {
		t.Fatalf("лидов = %d, хочу 1 (both по телефону)", len(leads))
	}
	l := leads[0]
	if l.Kind != "both" || l.Confidence != match.ConfPhone || !l.HasPhone ||
		l.Phone != "78432911016" || l.Tier == "" || l.Solvency <= 0 || l.Why == "" {
		t.Errorf("лид = %+v", l)
	}
	if l.Name != "Барбершоп Шоколад" || l.Niche != "Кофейни" {
		t.Errorf("лид name/niche = %q/%q, хочу от Яндекса/«Кофейни»", l.Name, l.Niche)
	}
	// Сводка фаз в stderr (формат свободный — pin наличия).
	if !strings.Contains(stderr.String(), "прогон") {
		t.Errorf("в stderr нет сводки фаз: %q", stderr.String())
	}
}

// TestCmdRunFetchError — ошибка fetch одного list-джоба: errors-запись
// (stage=list, формат Ф4), джоб failed, остальные джобы done; фазы
// завершаются штатно → экспорт написан, прогон finished, exit 1
// (failed-джобы), runs.error непустой.
func TestCmdRunFetchError(t *testing.T) {
	a := openFixturesApp(t)
	exportDir := a.cfg.Storage.ExportDir

	uYDistrict := yandex.ListURL("43", "test", "кофе Район", 1)
	pages := runStableURLs()
	delete(pages, uYDistrict)

	var stderr strings.Builder
	p := newPipeline(a, &options{maxPages: 1})
	p.stderr = &stderr
	p.fetchPage = func(ctx context.Context, url string, handle func(body string) error) error {
		if url == uYDistrict {
			return fmt.Errorf("fetch %s after retries: http 502", url)
		}
		return stubRunFetcher(pages)(ctx, url, handle)
	}

	code := p.runCommand(context.Background())
	if code != 1 {
		t.Fatalf("код = %d, ожидалось 1 (failed-джобы); stderr: %s", code, stderr.String())
	}

	run, ok, err := a.st.LastRun()
	if err != nil || !ok {
		t.Fatalf("LastRun: ok=%v err=%v", ok, err)
	}
	errList, err := a.st.ErrorsByRun(run.ID)
	if err != nil {
		t.Fatalf("ErrorsByRun: %v", err)
	}
	if len(errList) != 1 {
		t.Fatalf("errors = %d записей, хочу 1", len(errList))
	}
	e := errList[0]
	if e.Stage != "list" || e.Source != "yandex" || e.Ref != "кофе@кофе Район#1" ||
		!strings.Contains(e.Message, "after retries") {
		t.Errorf("errors[0] = %+v, хочу list/yandex/кофе@кофе Район#1/«after retries»", e)
	}
	if failed, err := a.st.CountJobs(run.ID, store.StateFailed); err != nil || failed != 1 {
		t.Errorf("failed = %d err=%v, хочу 1", failed, err)
	}
	if done, err := a.st.CountJobs(run.ID, store.StateDone); err != nil || done != 4 {
		t.Errorf("done = %d err=%v, хочу 4 (остальные джобы done)", done, err)
	}
	if run.Status != "finished" || run.FinishedAt == nil || run.Error == "" {
		t.Errorf("run = %+v, хочу finished с error (failed-джобы)", run)
	}
	checkExportFiles(t, exportDir)
	// Minor-фикс ревью: summary считает failed-джобы (мутация «не считать
	// failed» ловится).
	sum := readRunSummary(t, exportDir)
	if sum.Stats["failed_jobs"] != 1 {
		t.Errorf("stats.failed_jobs = %d, хочу 1", sum.Stats["failed_jobs"])
	}
}

// TestCmdRunCancelDuringList — отмена ctx в list-фазе: стаб отменяет ctx
// и возвращает context.Canceled → errors-запись с текстом отмены, джоб
// failed, фаза прерывается; FinishRun с error, exit 1, кэш verify пуст,
// экспорт не пишется (фаза не дошла до WriteAll).
func TestCmdRunCancelDuringList(t *testing.T) {
	a := openFixturesApp(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var stderr strings.Builder
	p := newPipeline(a, &options{maxPages: 1})
	p.stderr = &stderr
	p.fetchPage = func(ctx context.Context, url string, handle func(body string) error) error {
		cancel() // отмена во время сети
		return context.Canceled
	}

	code := p.runCommand(ctx)
	if code != 1 {
		t.Fatalf("код = %d, ожидалось 1 (отмена); stderr: %s", code, stderr.String())
	}

	run, ok, err := a.st.LastRun()
	if err != nil || !ok {
		t.Fatalf("LastRun: ok=%v err=%v", ok, err)
	}
	errList, err := a.st.ErrorsByRun(run.ID)
	if err != nil {
		t.Fatalf("ErrorsByRun: %v", err)
	}
	if len(errList) != 1 || !strings.Contains(errList[0].Message, "context canceled") {
		t.Fatalf("errors = %+v, хочу 1 запись с текстом отмены", errList)
	}
	if failed, err := a.st.CountJobs(run.ID, store.StateFailed); err != nil || failed != 1 {
		t.Errorf("failed = %d err=%v, хочу 1", failed, err)
	}
	if run.Status != "finished" || run.FinishedAt == nil {
		t.Errorf("run = %+v, хочу finished с finished_at", run)
	}
	if run.Error != "context canceled" {
		t.Errorf("run.Error = %q, хочу «context canceled»", run.Error)
	}
	// Кэш verify пуст: вердикт незавершённой проверки НЕ кэшируется.
	if c, err := a.st.SiteCheckCounts(); err != nil || len(c) != 0 {
		t.Errorf("site_checks = %v err=%v, хочу пусто", c, err)
	}
	if c, err := a.st.SocialCheckCounts(); err != nil || len(c) != 0 {
		t.Errorf("social_checks = %v err=%v, хочу пусто", c, err)
	}
	// Экспорт не пишется: WriteAll не достигнут.
	if _, err := os.Stat(filepath.Join(a.cfg.Storage.ExportDir, "summary.json")); !os.IsNotExist(err) {
		t.Errorf("summary.json при отмене = %v, хочу отсутствие файла", err)
	}
}

// TestCmdRunIdempotent — повторный run: новый прогон, orgs/лиды
// обновляются по UNIQUE-ключам, дублей нет; джобы нового прогона done.
func TestCmdRunIdempotent(t *testing.T) {
	a := openFixturesApp(t)

	var stderr strings.Builder
	p := newPipeline(a, &options{maxPages: 1})
	p.stderr = &stderr
	p.fetchPage = stubRunFetcher(runStableURLs())

	if code := p.runCommand(context.Background()); code != 0 {
		t.Fatalf("run 1: код = %d; stderr: %s", code, stderr.String())
	}
	run1, ok, err := a.st.LastRun()
	if err != nil || !ok {
		t.Fatalf("LastRun 1: %v", err)
	}
	if code := p.runCommand(context.Background()); code != 0 {
		t.Fatalf("run 2: код = %d; stderr: %s", code, stderr.String())
	}
	run2, ok, err := a.st.LastRun()
	if err != nil || !ok {
		t.Fatalf("LastRun 2: %v", err)
	}
	if run2.ID == run1.ID {
		t.Fatalf("повторный run не создал новый прогон: id=%d", run2.ID)
	}

	orgs, err := a.st.OrgCounts(run2.ID)
	if err != nil {
		t.Fatalf("OrgCounts: %v", err)
	}
	if orgs.Total != 4 || orgs.Yandex != 2 || orgs.Twogis != 2 {
		t.Errorf("orgs run2 = %+v, хочу 4 (2/2) без дублей", orgs)
	}
	leads, err := a.st.LeadsByRun(run2.ID)
	if err != nil {
		t.Fatalf("LeadsByRun run2: %v", err)
	}
	if len(leads) != 1 {
		t.Errorf("лидов run2 = %d, хочу 1 (fingerprint UNIQUE — без дублей)", len(leads))
	}
	if done, err := a.st.CountJobs(run2.ID, store.StateDone); err != nil || done != 5 {
		t.Errorf("done run2 = %d err=%v, хочу 5 (3 list + 2 detail)", done, err)
	}
	if failed, err := a.st.CountJobs(run2.ID, store.StateFailed); err != nil || failed != 0 {
		t.Errorf("failed run2 = %d err=%v, хочу 0", failed, err)
	}
}

// sliceConfigBody — конфиг-фикстура слайса прогона: две ниши
// (Кофейни → кофе, Медицина → клиника/узи) и два района. Остальное —
// минимум, проходящий config.Load (writeFixtures даёт только одну нишу
// и один район).
const sliceConfigBody = `city: Тест
city_slug: test
yandex_region: "43"
user_agent: TestAgent/1.0
score_path: score.yaml
districts:
  - Район
  - Второй
niches:
  - name: Кофейни
    rubrics:
      - кофе
  - name: Медицина
    rubrics:
      - клиника
      - узи
sources:
  yandex: true
domains:
  booking:
    - book.example
  socials:
    - social.example
  ignore_site:
    - agg.example
filters:
  min_reviews: 1
  min_rating: 1.0
  max_pages: 1
rate:
  timeout_ms: 5000
verify:
  timeout_ms: 12000
matching:
  coord_meters: 40
  name_threshold: 0.8
storage:
  db: %s
  export_dir: %s
`

// openSliceApp — app на конфиг-фикстуре слайса (score.yaml — общая
// фикстура пакета testScoreBody).
func openSliceApp(t *testing.T) *app {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "data", "test.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(dir, "config.yaml")
	body := fmt.Sprintf(sliceConfigBody, dbPath, filepath.Join(dir, "out"))
	if err := os.WriteFile(configPath, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "score.yaml"), []byte(testScoreBody), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := openApp(configPath)
	if err != nil {
		t.Fatalf("openApp: %v", err)
	}
	t.Cleanup(func() { a.st.Close() })
	return a
}

// TestPrepareListJobsNicheAndDistrict — флаги слайса: -niche ограничивает
// рубрики нишей (Медицина: клиника, узи), -district — одним районом
// (Второй); базовые джобы остаются. Конфиг-фикстура: две ниши, два
// района, max_pages=1.
func TestPrepareListJobsNicheAndDistrict(t *testing.T) {
	a := openSliceApp(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	p := newPipeline(a, &options{})

	n, err := p.prepareListJobs(runID, &options{
		niche:    "Медицина",
		district: stringList{"Второй"},
		source:   sourceYandex,
		maxPages: 1,
	})
	if err != nil {
		t.Fatalf("prepareListJobs: %v", err)
	}
	// 2 рубрики × (1 базовая + 1 районная) = 4.
	if n != 4 {
		t.Fatalf("вставлено джобов = %d, хочу 4", n)
	}

	var refs []string
	for {
		j, ok, err := a.st.ClaimNextJob(runID)
		if err != nil {
			t.Fatalf("ClaimNextJob: %v", err)
		}
		if !ok {
			break
		}
		refs = append(refs, j.Ref)
	}
	want := []string{
		"клиника#1",
		"клиника@клиника Второй#1",
		"узи#1",
		"узи@узи Второй#1",
	}
	if !slices.Equal(refs, want) {
		t.Errorf("refs = %q, хочу %q", refs, want)
	}
	for _, ref := range refs {
		if strings.Contains(ref, "Район") {
			t.Errorf("в refs есть район «Район»: %q", refs)
		}
	}
}

// TestRunRejectsNicheWithRubric — -niche вместе с -rubric: конфликт
// флагов, exit 2 и сообщение в stderr (конфиг валиден — openApp прошёл).
func TestRunRejectsNicheWithRubric(t *testing.T) {
	configPath, _, _ := writeFixtures(t)
	code, _, stderr := runCLI("run", "-config", configPath, "-niche", "Кофейни", "-rubric", "кофе")
	if code != exitUsage {
		t.Fatalf("код = %d, ожидалось %d (exitUsage); stderr: %q", code, exitUsage, stderr)
	}
	if !strings.Contains(stderr, "нельзя одновременно -niche и -rubric") {
		t.Errorf("в stderr нет сообщения о конфликте: %q", stderr)
	}
}

// TestRunRejectsUnknownNiche — -niche не из конфига: exit 2 и
// «неизвестная ниша» в stderr (конфиг валиден — openApp прошёл).
func TestRunRejectsUnknownNiche(t *testing.T) {
	configPath, _, _ := writeFixtures(t)
	code, _, stderr := runCLI("run", "-config", configPath, "-niche", "Медицина")
	if code != exitUsage {
		t.Fatalf("код = %d, ожидалось %d (exitUsage); stderr: %q", code, exitUsage, stderr)
	}
	if !strings.Contains(stderr, "неизвестная ниша") {
		t.Errorf("в stderr нет сообщения о неизвестной нише: %q", stderr)
	}
}

// TestRunRejectsUnknownDistrict — -district не из конфига: exit 2 и
// «неизвестный район» в stderr (конфиг валиден — openApp прошёл).
func TestRunRejectsUnknownDistrict(t *testing.T) {
	configPath, _, _ := writeFixtures(t)
	code, _, stderr := runCLI("run", "-config", configPath, "-district", "Второй")
	if code != exitUsage {
		t.Fatalf("код = %d, ожидалось %d (exitUsage); stderr: %q", code, exitUsage, stderr)
	}
	if !strings.Contains(stderr, "неизвестный район") {
		t.Errorf("в stderr нет сообщения о неизвестном районе: %q", stderr)
	}
}
