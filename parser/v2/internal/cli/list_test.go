// Тесты фазы list (Task 3): prepareListJobs (R6-форматы джобов, флаги) и
// runListPhase на стабе pageFetcher (сеть не используется): orgs со
// сниппет-полями, detail-джобы ТОЛЬКО выше порога (а), ошибка стаба →
// errors+failed с продолжением, сигнал «0 организаций» только у 2ГИС
// (Review Focus №4). Temp-БД + конфиг-фикстура writeFixtures.
package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"evanora/parser/v2/internal/sources/twogis"
	"evanora/parser/v2/internal/sources/yandex"
	"evanora/parser/v2/internal/store"
)

// newTestPipeline — app на конфиг-фикстуре (writeFixtures: ниша
// «Кофейни» → [кофе], район «Район», max_pages=2, min_reviews=1,
// min_rating=1.0, оба источника) + pipeline с порогами из конфига.
func newTestPipeline(t *testing.T) (*app, *pipeline) {
	t.Helper()
	configPath, _, _ := writeFixtures(t)
	a, err := openApp(configPath)
	if err != nil {
		t.Fatalf("openApp: %v", err)
	}
	t.Cleanup(func() { a.st.Close() })
	return a, newPipeline(a, &options{})
}

// stubFetcher — стаб pageFetcher: страницы по точному URL.
func stubFetcher(pages map[string]string) pageFetcher {
	return func(ctx context.Context, url string, handle func(body string) error) error {
		body, ok := pages[url]
		if !ok {
			return fmt.Errorf("стаб: неожиданный url %s", url)
		}
		return handle(body)
	}
}

// yandexListPage — 2 сниппета: yndx-1 выше порога (59 отзывов, 4.8,
// координаты, адрес, рубрика, карточный href), yndx-2 ниже (0/0).
// Структура — живая (Ф7, 2026-12-04, PARITY §6): data-object/data-id/
// data-coordinates и ВСЕ поля сниппета — на div.search-snippet-view__body
// внутри li.search-snippet-view (не на самом li); data-coordinates —
// «lon,lat» (первый компонент — долгота).
const yandexListPage = `<html><body><ul>
<li class="search-snippet-view"><div role="presentation" class="search-snippet-view__body _type_business" data-object="search-list-item" data-id="yndx-1" data-coordinates="49.10,55.87">
  <div class="search-business-snippet-view__title">Барбершоп Шоколад</div>
  <div class="search-business-snippet-view__address">ул. Салиха Батыева, 17</div>
  <div class="business-rating-badge-view__rating-text">4,8</div>
  <div class="business-rating-with-text-view__count">59 отзывов</div>
  <div class="search-business-snippet-view__category">Барбершоп</div>
  <a class="link-overlay" href="/maps/org/barbershop_shokolad/123/">Барбершоп Шоколад</a>
</div></li>
<li class="search-snippet-view"><div role="presentation" class="search-snippet-view__body _type_business" data-object="search-list-item" data-id="yndx-2">
  <div class="search-business-snippet-view__title">Маникюрная студия Аймеди</div>
</div></li>
</ul></body></html>`

// twogisListPage — 2 firm-ссылки: 88000000000001 выше порога
// (4,8 / 59 отзывов), 88000000000002 ниже (только имя и «2 филиала»).
// Текст отзывов — «отзыв…», как в фикстуре Ф3 (testdata/list.html):
// стем регэкспа v1 «оценк» — это «оценки/оценку», форма «оценок»
// (о-ц-е-н-о-к) регэкспом v1 не матчится.
const twogisListPage = `<html><body>
<a href="/test/firm/88000000000001"><span>Шоколад</span><span>4,8</span><span>59 отзывов</span></a>
<a href="/test/firm/88000000000002"><span>Аймеди</span><span>2 филиала</span></a>
</body></html>`

// emptyListPage — страница без организаций (0 items, nil error).
const emptyListPage = "<html><body>нет организаций</body></html>"

// TestPrepareListJobs — R6-форматы джобов: Яндекс базовые и районные
// (rubric#page / rubric@query#page, query = rubric+" "+district),
// 2ГИС rubric#page; payload каждой джобы {"rubric":"кофе"}; повторный
// вызов — 0 вставок (идемпотентность EnqueueJobs).
func TestPrepareListJobs(t *testing.T) {
	a, p := newTestPipeline(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	n, err := p.prepareListJobs(runID, &options{})
	if err != nil {
		t.Fatalf("prepareListJobs: %v", err)
	}
	// Конфиг: 1 рубрика × max_pages=2: Яндекс 2 базовых + 2 районных,
	// 2ГИС 2 → 6.
	if n != 6 {
		t.Fatalf("вставлено джобов = %d, хочу 6", n)
	}

	var refs []string
	payloads := map[string]string{}
	for {
		j, ok, err := a.st.ClaimNextJob(runID)
		if err != nil {
			t.Fatalf("ClaimNextJob: %v", err)
		}
		if !ok {
			break
		}
		refs = append(refs, j.Source+" "+j.Ref)
		payloads[j.Ref] = j.Payload
	}
	want := []string{
		"yandex кофе#1",
		"yandex кофе@кофе Район#1",
		"2gis кофе#1",
		"yandex кофе#2",
		"yandex кофе@кофе Район#2",
		"2gis кофе#2",
	}
	if !reflect.DeepEqual(refs, want) {
		t.Fatalf("refs = %q, хочу %q", refs, want)
	}
	for _, w := range want {
		ref := w[strings.Index(w, " ")+1:]
		if payloads[ref] != `{"rubric":"кофе"}` {
			t.Errorf("payload %q = %q, хочу {\"rubric\":\"кофе\"}", ref, payloads[ref])
		}
	}

	// Повторный вызов — 0 вставок.
	n2, err := p.prepareListJobs(runID, &options{})
	if err != nil {
		t.Fatalf("prepareListJobs повторно: %v", err)
	}
	if n2 != 0 {
		t.Errorf("повторная вставка = %d, хочу 0 (идемпотентность)", n2)
	}
}

// TestPrepareListJobsFlags — флаги: -max-pages=1 → по одной странице;
// -source=yandex|2gis → фильтр источников; -rubric → только флаги,
// без сплита по запятой (PARITY §7).
func TestPrepareListJobsFlags(t *testing.T) {
	a, p := newTestPipeline(t)
	newRun := func() int64 {
		t.Helper()
		id, err := a.st.CreateRun("Тест")
		if err != nil {
			t.Fatalf("CreateRun: %v", err)
		}
		return id
	}
	collectRefs := func(t *testing.T, runID int64) []string {
		t.Helper()
		var refs []string
		for {
			j, ok, err := a.st.ClaimNextJob(runID)
			if err != nil {
				t.Fatalf("ClaimNextJob: %v", err)
			}
			if !ok {
				return refs
			}
			refs = append(refs, j.Source+" "+j.Ref)
		}
	}

	// -max-pages=1: базовый + районный + 2ГИС.
	r1 := newRun()
	if n, err := p.prepareListJobs(r1, &options{maxPages: 1}); err != nil || n != 3 {
		t.Fatalf("max-pages=1: n=%d err=%v, хочу 3/nil", n, err)
	}
	want := []string{"yandex кофе#1", "yandex кофе@кофе Район#1", "2gis кофе#1"}
	if got := collectRefs(t, r1); !reflect.DeepEqual(got, want) {
		t.Errorf("refs = %q, хочу %q", got, want)
	}

	// -source=yandex: только яндекс-джобы.
	r2 := newRun()
	if n, err := p.prepareListJobs(r2, &options{maxPages: 1, source: sourceYandex}); err != nil || n != 2 {
		t.Fatalf("source=yandex: n=%d err=%v, хочу 2/nil", n, err)
	}
	if got := collectRefs(t, r2); len(got) != 2 ||
		got[0] != "yandex кофе#1" || got[1] != "yandex кофе@кофе Район#1" {
		t.Errorf("refs = %q, хочу только яндекс", got)
	}

	// -source=2gis: только 2ГИС.
	r3 := newRun()
	if n, err := p.prepareListJobs(r3, &options{maxPages: 1, source: source2gis}); err != nil || n != 1 {
		t.Fatalf("source=2gis: n=%d err=%v, хочу 1/nil", n, err)
	}
	if got := collectRefs(t, r3); len(got) != 1 || got[0] != "2gis кофе#1" {
		t.Errorf("refs = %q, хочу только 2gis", got)
	}

	// -rubric: только флаги, запятая НЕ сплит (PARITY §7): рубрика —
	// одна строка «маникюр, SPA».
	r4 := newRun()
	if n, err := p.prepareListJobs(r4, &options{maxPages: 1, rubric: stringList{"маникюр, SPA"}}); err != nil || n != 3 {
		t.Fatalf("rubric-флаг: n=%d err=%v, хочу 3/nil", n, err)
	}
	want = []string{
		"yandex маникюр, SPA#1",
		"yandex маникюр, SPA@маникюр, SPA Район#1",
		"2gis маникюр, SPA#1",
	}
	if got := collectRefs(t, r4); !reflect.DeepEqual(got, want) {
		t.Errorf("refs = %q, хочу %q (без сплита по запятой)", got, want)
	}
}

// TestRunListPhase — фаза на стабе: orgs со сниппет-полями (Яндекс —
// lat/lon/полный CardURL/рубрики; 2ГИС — DetailURL/BranchCount),
// detail-джобы ТОЛЬКО выше порога (а), rubricRuns без дублей, джобы
// done, errors нет.
func TestRunListPhase(t *testing.T) {
	a, p := newTestPipeline(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if _, err := p.prepareListJobs(runID, &options{maxPages: 1}); err != nil {
		t.Fatalf("prepareListJobs: %v", err)
	}

	pages := map[string]string{
		yandex.ListURL("43", "test", "кофе", 1):       yandexListPage,
		yandex.ListURL("43", "test", "кофе Район", 1): yandexListPage,
		twogis.ListURL("test", "кофе", 1):             twogisListPage,
	}
	var stderr strings.Builder
	p.stderr = &stderr

	if err := p.runListPhase(context.Background(), stubFetcher(pages), runID); err != nil {
		t.Fatalf("runListPhase: %v", err)
	}

	// Orgs вставлены (RunID, сниппет-поля, card_url).
	orgs, err := a.st.OrgsByRun(runID)
	if err != nil {
		t.Fatalf("OrgsByRun: %v", err)
	}
	if len(orgs) != 4 {
		t.Fatalf("orgs = %d, хочу 4", len(orgs))
	}
	byRef := map[string]store.Org{}
	for _, o := range orgs {
		byRef[o.Source+"/"+o.SourceID] = o
	}

	y1 := byRef["yandex/yndx-1"]
	if y1.RunID != runID || y1.Name != "Барбершоп Шоколад" || y1.NameNorm != "барбершоп шоколад" {
		t.Errorf("y1 = %+v", y1)
	}
	if y1.Address != "ул. Салиха Батыева, 17" {
		t.Errorf("y1.Address = %q", y1.Address)
	}
	if y1.Lat != 55.87 || y1.Lon != 49.10 {
		t.Errorf("y1.Lat/Lon = %v/%v, хочу 55.87/49.10 (data-coordinates)", y1.Lat, y1.Lon)
	}
	if y1.Rating != 4.8 || y1.Reviews != 59 {
		t.Errorf("y1.Rating/Reviews = %v/%d, хочу 4.8/59", y1.Rating, y1.Reviews)
	}
	if y1.CardURL != "https://yandex.com/maps/org/barbershop_shokolad/123/" {
		t.Errorf("y1.CardURL = %q (полный URL из ListItem, база yandex.com — Ф7)", y1.CardURL)
	}
	if len(y1.Rubrics) != 1 || y1.Rubrics[0] != "Барбершоп" {
		t.Errorf("y1.Rubrics = %q, хочу [Барбершоп]", y1.Rubrics)
	}
	if y1.DetailsFetched {
		t.Error("y1.DetailsFetched = true, хочу false (только сниппет)")
	}

	y2 := byRef["yandex/yndx-2"]
	if y2.Rating != 0 || y2.Reviews != 0 || y2.CardURL != "" || y2.Lat != 0 || y2.Lon != 0 {
		t.Errorf("y2 сниппет без полей: %+v", y2)
	}

	t1 := byRef["2gis/88000000000001"]
	if t1.CardURL != twogis.DetailURL("test", "88000000000001") {
		t.Errorf("t1.CardURL = %q, хочу DetailURL-шаблон", t1.CardURL)
	}
	if t1.Name != "Шоколад" || t1.Rating != 4.8 || t1.Reviews != 59 {
		t.Errorf("t1 = %q/%v/%d", t1.Name, t1.Rating, t1.Reviews)
	}
	if t1.BranchCount != nil {
		t.Errorf("t1.BranchCount = %d, хочу nil (текста «филиал» нет)", *t1.BranchCount)
	}

	t2 := byRef["2gis/88000000000002"]
	if t2.BranchCount == nil || *t2.BranchCount != 2 {
		t.Errorf("t2.BranchCount = %v, хочу 2 («2 филиала»)", t2.BranchCount)
	}

	// Detail-джобы ТОЛЬКО выше порога (а): yndx-1 и 88000000000001
	// (59 отзывов/4.8 ≥ 1/1.0); yndx-2 и 88000000000002 (0/0) — нет.
	pending, err := a.st.CountJobs(runID, store.StatePending)
	if err != nil {
		t.Fatalf("CountJobs: %v", err)
	}
	if pending != 2 {
		t.Fatalf("pending detail-джобов = %d, хочу 2", pending)
	}
	var detailRefs []string
	for {
		j, ok, err := a.st.ClaimNextJob(runID)
		if err != nil {
			t.Fatalf("ClaimNextJob detail: %v", err)
		}
		if !ok {
			break
		}
		if j.Kind != store.KindDetail {
			t.Errorf("чужой джоб в очереди: %s/%s", j.Source, j.Ref)
		}
		detailRefs = append(detailRefs, j.Ref)
		if j.Payload != `{"rubric":"кофе"}` {
			t.Errorf("payload detail-джоба %s = %q", j.Ref, j.Payload)
		}
	}
	if !reflect.DeepEqual(detailRefs, []string{"yndx-1", "88000000000001"}) {
		t.Errorf("detailRefs = %q, хочу [yndx-1 88000000000001]", detailRefs)
	}

	// rubricRuns: payload-рубрика, первое вхождение (орг найден базовым
	// и районным джобом — без дублей).
	if got := p.rubricRuns["yandex/yndx-1"]; !reflect.DeepEqual(got, []string{"кофе"}) {
		t.Errorf("rubricRuns[yandex/yndx-1] = %q, хочу [кофе]", got)
	}
	if got := p.rubricRuns["2gis/88000000000001"]; !reflect.DeepEqual(got, []string{"кофе"}) {
		t.Errorf("rubricRuns[2gis/88000000000001] = %q, хочу [кофе]", got)
	}

	// Джобы завершены, ошибок нет, сигнала «0 организаций» нет.
	if done, err := a.st.CountJobs(runID, store.StateDone); err != nil || done != 3 {
		t.Errorf("done = %d err=%v, хочу 3", done, err)
	}
	errs, err := a.st.ErrorsByRun(runID)
	if err != nil {
		t.Fatalf("ErrorsByRun: %v", err)
	}
	if len(errs) != 0 {
		t.Errorf("errors = %d записей, хочу 0", len(errs))
	}
	if strings.Contains(stderr.String(), "0 организаций") {
		t.Errorf("сигнал «0 организаций» на страницах с организациями: %q", stderr.String())
	}
}

// TestRunListPhaseDistrictFilter — фильтр района по координатам
// (district.go): на РАЙОННОМ запросе (ref с "@") сниппет за радиусом
// district_center/district_radius_km отбраковывается — без UpsertOrg,
// без detail-джоба и без rubricRuns, строка в rejected.csv (причина с
// расстоянием); на базовом запросе тот же сниппет сохранился бы, сниппет
// без координат не отбраковывается, сниппет в радиусе проходит.
func TestRunListPhaseDistrictFilter(t *testing.T) {
	configPath, _, exportDir := writeFixtures(t)
	// Включаем фильтр: центр = координаты yndx-1 (55.87, 49.10), радиус 1 км.
	body, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile config: %v", err)
	}
	body = append(body, []byte(
		"\ndistrict_center:\n  lat: 55.87\n  lon: 49.10\ndistrict_radius_km: 1\n")...)
	if err := os.WriteFile(configPath, body, 0o600); err != nil {
		t.Fatalf("WriteFile config: %v", err)
	}
	a, err := openApp(configPath)
	if err != nil {
		t.Fatalf("openApp: %v", err)
	}
	t.Cleanup(func() { a.st.Close() })
	p := newPipeline(a, &options{})

	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if _, err := p.prepareListJobs(runID, &options{maxPages: 1}); err != nil {
		t.Fatalf("prepareListJobs: %v", err)
	}

	// Районная страница: yndx-1 в радиусе (та же точка, что и в базовой)
	// + yndx-far за радиусом (49.30/55.90 — порядка 13 км от центра).
	const districtPage = `<html><body><ul>
<li class="search-snippet-view"><div role="presentation" class="search-snippet-view__body _type_business" data-object="search-list-item" data-id="yndx-1" data-coordinates="49.10,55.87">
  <div class="search-business-snippet-view__title">Барбершоп Шоколад</div>
  <div class="business-rating-badge-view__rating-text">4,8</div>
  <div class="business-rating-with-text-view__count">59 отзывов</div>
</div></li>
<li class="search-snippet-view"><div role="presentation" class="search-snippet-view__body _type_business" data-object="search-list-item" data-id="yndx-far" data-coordinates="49.30,55.90">
  <div class="search-business-snippet-view__title">Барбершоп Далёкий</div>
  <div class="business-rating-badge-view__rating-text">4,9</div>
  <div class="business-rating-with-text-view__count">99 отзывов</div>
</div></li>
</ul></body></html>`
	pages := map[string]string{
		yandex.ListURL("43", "test", "кофе", 1):       yandexListPage,
		yandex.ListURL("43", "test", "кофе Район", 1): districtPage,
		twogis.ListURL("test", "кофе", 1):             twogisListPage,
	}
	if err := p.runListPhase(context.Background(), stubFetcher(pages), runID); err != nil {
		t.Fatalf("runListPhase: %v", err)
	}

	// yndx-far отбракован: в orgs yndx-1 (базовый+районный), yndx-2
	// (без координат — не отбраковка) и два 2ГИС-сниппета.
	orgs, err := a.st.OrgsByRun(runID)
	if err != nil {
		t.Fatalf("OrgsByRun: %v", err)
	}
	if len(orgs) != 4 {
		t.Fatalf("orgs = %d, хочу 4 (yndx-far отбракован)", len(orgs))
	}
	for _, o := range orgs {
		if o.SourceID == "yndx-far" {
			t.Error("yndx-far в orgs, хочу отбракованным")
		}
	}

	// Detail-джобы: yndx-1 и 88000000000001; yndx-far джоба не получил.
	pending, err := a.st.CountJobs(runID, store.StatePending)
	if err != nil {
		t.Fatalf("CountJobs: %v", err)
	}
	if pending != 2 {
		t.Fatalf("pending detail-джобов = %d, хочу 2 (yndx-far без detail)", pending)
	}
	var detailRefs []string
	for {
		j, ok, err := a.st.ClaimNextJob(runID)
		if err != nil {
			t.Fatalf("ClaimNextJob: %v", err)
		}
		if !ok {
			break
		}
		detailRefs = append(detailRefs, j.Ref)
	}
	if !reflect.DeepEqual(detailRefs, []string{"yndx-1", "88000000000001"}) {
		t.Errorf("detailRefs = %q, хочу [yndx-1 88000000000001]", detailRefs)
	}

	// rubricRuns не заполнен отбракованным оргом.
	if _, ok := p.rubricRuns["yandex/yndx-far"]; ok {
		t.Error("rubricRuns[yandex/yndx-far] заполнен, хочу пусто (отбракован до recordRubric)")
	}

	// rejected.csv: шапка + одна строка yndx-far, причина с расстоянием.
	data, err := os.ReadFile(filepath.Join(exportDir, "rejected.csv"))
	if err != nil {
		t.Fatalf("rejected.csv не записан: %v", err)
	}
	text := strings.TrimPrefix(string(data), "\uFEFF")
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("rejected.csv строк = %d, хочу 2 (шапка + yndx-far): %q", len(lines), text)
	}
	if lines[0] != "source;source_id;name;lat;lon;distance_km;reason" {
		t.Errorf("шапка = %q", lines[0])
	}
	for _, want := range []string{"yandex;yndx-far", "Барбершоп Далёкий", "больше радиуса 1.0 км"} {
		if !strings.Contains(lines[1], want) {
			t.Errorf("строка отбраковки %q не содержит %q", lines[1], want)
		}
	}
	if dist, err := strconv.ParseFloat(strings.Split(lines[1], ";")[5], 64); err != nil || dist <= 1 {
		t.Errorf("distance_km = %v err=%v, хочу > 1", dist, err)
	}
}

// TestRunListPhaseZeroOrgs — 2ГИС-страница с 0 организаций → сигнал в
// stderr (Review Focus №4), НЕ errors-запись; Яндекс 0 org — сигнала
// нет. Сигнал не влияет на состояние джобов.
func TestRunListPhaseZeroOrgs(t *testing.T) {
	a, p := newTestPipeline(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if _, err := p.prepareListJobs(runID, &options{maxPages: 1}); err != nil {
		t.Fatalf("prepareListJobs: %v", err)
	}

	uY := yandex.ListURL("43", "test", "кофе", 1)
	uT := twogis.ListURL("test", "кофе", 1)
	pages := map[string]string{
		uY: emptyListPage,
		yandex.ListURL("43", "test", "кофе Район", 1): emptyListPage,
		uT: emptyListPage,
	}
	var stderr strings.Builder
	p.stderr = &stderr

	if err := p.runListPhase(context.Background(), stubFetcher(pages), runID); err != nil {
		t.Fatalf("runListPhase: %v", err)
	}

	if n := strings.Count(stderr.String(), "0 организаций"); n != 1 {
		t.Errorf("сигналов «0 организаций» = %d, хочу 1 (только 2ГИС)", n)
	}
	if !strings.Contains(stderr.String(), uT) {
		t.Errorf("в сигнале нет URL страницы: %q", stderr.String())
	}

	errs, err := a.st.ErrorsByRun(runID)
	if err != nil {
		t.Fatalf("ErrorsByRun: %v", err)
	}
	if len(errs) != 0 {
		t.Errorf("errors = %d записей, хочу 0 (сигнал — не errors)", len(errs))
	}
	if done, err := a.st.CountJobs(runID, store.StateDone); err != nil || done != 3 {
		t.Errorf("done = %d err=%v, хочу 3 (сигнал не влияет на exit)", done, err)
	}
}

// TestRunListPhaseFetchError — ошибка стаба на одной странице →
// errors-запись (stage=list, message=err.Error()) + джоб failed,
// прогон продолжается (остальные джобы done, их orgs вставлены).
func TestRunListPhaseFetchError(t *testing.T) {
	a, p := newTestPipeline(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if _, err := p.prepareListJobs(runID, &options{maxPages: 1}); err != nil {
		t.Fatalf("prepareListJobs: %v", err)
	}

	uY := yandex.ListURL("43", "test", "кофе", 1)
	uYd := yandex.ListURL("43", "test", "кофе Район", 1)
	uT := twogis.ListURL("test", "кофе", 1)
	pages := map[string]string{
		uY: yandexListPage,
		uT: twogisListPage,
	}
	fetchPage := func(ctx context.Context, url string, handle func(body string) error) error {
		if url == uYd {
			return fmt.Errorf("fetch %s after retries: http 502", url)
		}
		return handle(pages[url])
	}
	var stderr strings.Builder
	p.stderr = &stderr

	if err := p.runListPhase(context.Background(), fetchPage, runID); err != nil {
		t.Fatalf("runListPhase: %v (ошибка джоба не должна остановить фазу)", err)
	}

	errs, err := a.st.ErrorsByRun(runID)
	if err != nil {
		t.Fatalf("ErrorsByRun: %v", err)
	}
	if len(errs) != 1 {
		t.Fatalf("errors = %d записей, хочу 1", len(errs))
	}
	e := errs[0]
	if e.Stage != "list" || e.Source != "yandex" || e.Ref != "кофе@кофе Район#1" {
		t.Errorf("errors[0] = %s/%s/%s, хочу list/yandex/кофе@кофе Район#1",
			e.Stage, e.Source, e.Ref)
	}
	if !strings.Contains(e.Message, "after retries") {
		t.Errorf("message = %q, хочу err.Error() стаба (формат Ф4)", e.Message)
	}

	if failed, err := a.st.CountJobs(runID, store.StateFailed); err != nil || failed != 1 {
		t.Errorf("failed = %d err=%v, хочу 1", failed, err)
	}
	if done, err := a.st.CountJobs(runID, store.StateDone); err != nil || done != 2 {
		t.Errorf("done = %d err=%v, хочу 2 (прогон продолжается)", done, err)
	}
	// Оргы обработанных страниц вставлены, detail-джобы выше порога поставлены.
	orgs, err := a.st.OrgsByRun(runID)
	if err != nil {
		t.Fatalf("OrgsByRun: %v", err)
	}
	if len(orgs) != 4 {
		t.Errorf("orgs = %d, хочу 4", len(orgs))
	}
	if pending, err := a.st.CountJobs(runID, store.StatePending); err != nil || pending != 2 {
		t.Errorf("pending = %d err=%v, хочу 2 (detail выше порога)", pending, err)
	}
}
