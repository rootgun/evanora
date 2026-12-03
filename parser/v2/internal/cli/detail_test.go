// Тесты фазы detail (Task 3): URL = orgs.card_url (единое правило для
// обоих источников), Review Focus №3 (site_url = normalize.ClassifyURLs
// по карточке; yandex.Detail.SiteURL не используется), merge-правило
// (детали перезаписывают ненулевое; Яндекс координат не несёт; 2ГИС —
// при (lat,lon)≠(0,0)), phones нормализованы+unique, details_fetched=1,
// ошибка стаба → errors+failed. Сеть не используется.
package cli

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"evanora/parser/v2/internal/store"
)

// detailFetcher — стаб pageFetcher с подсчётом URL (проверка, что фаза
// ходит именно в card_url).
func detailFetcher(pages map[string]string) pageFetcher {
	return func(ctx context.Context, url string, handle func(body string) error) error {
		body, ok := pages[url]
		if !ok {
			return fmt.Errorf("стаб: неожиданный url %s", url)
		}
		return handle(body)
	}
}

// TestRunDetailPhaseYandex — Review Focus №3: поле "url" — агрегатор из
// ignore_site, живой сайт — другой URL из urls → site_url = живой сайт
// (НЕ yandex.Detail.SiteURL; ruling плана Task 3). Плюс merge:
// адрес/рейтинг/отзывы перезаписаны, координаты Яндекс-деталей не несут
// (сниппетные сохранены), phones нормализованы+unique, fetched_at/name/
// card_url — от list, details_fetched=1.
func TestRunDetailPhaseYandex(t *testing.T) {
	a, p := newTestPipeline(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	// Сниппет-org с lat/lon/адресом/рейтингом из списка.
	if err := a.st.UpsertOrg(store.Org{
		RunID: runID, Source: sourceYandex, SourceID: "y-1",
		Name: "Барбершоп Шоколад", NameNorm: "барбершоп шоколад",
		Address: "ул. Салиха Батыева, 17", AddressNorm: "салиха батыева 17",
		Lat: 55.87, Lon: 49.10,
		Rating: 4.8, Reviews: 59,
		Rubrics: []string{"Барбершоп"},
		CardURL: "https://yandex.ru/maps/org/x/1/",
	}); err != nil {
		t.Fatalf("UpsertOrg: %v", err)
	}
	org, ok, err := a.st.OrgBySourceID(sourceYandex, "y-1")
	if err != nil || !ok {
		t.Fatalf("OrgBySourceID: ok=%v err=%v", ok, err)
	}
	fetchedAt := org.FetchedAt // от list, не меняется detail'ом

	if _, err := a.st.EnqueueJobs(runID, []store.Job{
		{Kind: store.KindDetail, Source: sourceYandex, Ref: "y-1", Payload: "{}"},
	}); err != nil {
		t.Fatalf("EnqueueJobs: %v", err)
	}

	// Карточка: "url" — агрегатор (ignore_site), живой сайт и соцсеть —
	// в urls; адрес/рейтинг/отзывы перезаписывают; два телефона.
	// Домены — из конфиг-фикстуры: social.example (socials),
	// agg.example (ignore_site); shokolad-kzn.ru не в списках → свой сайт.
	const page = `{"reviews":{"general_rating":4.9,"general_review_count":61},
	 "address":"ул. Новая, 1",
	 "phones":[{"value":"+7 (917) 234-93-13"},{"value":"+78432911016"}],
	 "urls":["https://social.example/shokolad","https://shokolad-kzn.ru","https://agg.example/x"],
	 "url":"https://agg.example/x"}`

	pages := map[string]string{
		"https://yandex.ru/maps/org/x/1/": page,
	}
	if err := p.runDetailPhase(context.Background(), detailFetcher(pages), runID); err != nil {
		t.Fatalf("runDetailPhase: %v", err)
	}

	got, ok, err := a.st.OrgBySourceID(sourceYandex, "y-1")
	if err != nil || !ok {
		t.Fatalf("OrgBySourceID после detail: ok=%v err=%v", ok, err)
	}

	// Review Focus №3: site_url = живой сайт (ClassifyURLs по urls),
	// НЕ yandex.Detail.SiteURL («agg.example» — ignore).
	if got.SiteURL != "https://shokolad-kzn.ru" || !got.HasSite {
		t.Errorf("site_url/has_site = %q/%v, хочу https://shokolad-kzn.ru/true", got.SiteURL, got.HasSite)
	}
	// Merge: address≠"" → перезапись; rating/reviews≠0 → перезапись.
	if got.Address != "ул. Новая, 1" || got.Rating != 4.9 || got.Reviews != 61 {
		t.Errorf("address/rating/reviews = %q/%v/%d, хочу перезапись",
			got.Address, got.Rating, got.Reviews)
	}
	// Яндекс-детали координат не несут — сниппетные сохранены.
	if got.Lat != 55.87 || got.Lon != 49.10 {
		t.Errorf("lat/lon = %v/%v, хочу 55.87/49.10 (Яндекс: никогда)", got.Lat, got.Lon)
	}
	// Телефоны нормализованы и unique.
	if want := []string{"79172349313", "78432911016"}; !reflect.DeepEqual(got.Phones, want) {
		t.Errorf("phones = %q, хочу %q", got.Phones, want)
	}
	// Соцссылки классифицированы; bookings пусты (ignore_booking_sites=false
	// в конфиг-фикстуре, booking-список не передаётся).
	if want := []string{"https://social.example/shokolad"}; !reflect.DeepEqual(got.Socials, want) {
		t.Errorf("socials = %q, хочу %q", got.Socials, want)
	}
	if len(got.Bookings) != 0 {
		t.Errorf("bookings = %q, хочу пусто", got.Bookings)
	}
	// name/name_norm/card_url/fetched_at — от list.
	if got.Name != "Барбершоп Шоколад" || got.NameNorm != "барбершоп шоколад" ||
		got.CardURL != "https://yandex.ru/maps/org/x/1/" {
		t.Errorf("name/name_norm/card_url изменены: %q/%q/%q",
			got.Name, got.NameNorm, got.CardURL)
	}
	if !got.FetchedAt.Equal(fetchedAt) {
		t.Errorf("fetched_at = %v, хочу значение от list %v", got.FetchedAt, fetchedAt)
	}
	if !got.DetailsFetched {
		t.Error("details_fetched = false, хочу true")
	}
	if done, err := a.st.CountJobs(runID, store.StateDone); err != nil || done != 1 {
		t.Errorf("done = %d err=%v, хочу 1", done, err)
	}
	errs, err := a.st.ErrorsByRun(runID)
	if err != nil {
		t.Fatalf("ErrorsByRun: %v", err)
	}
	if len(errs) != 0 {
		t.Errorf("errors = %d записей, хочу 0", len(errs))
	}
}

// TestRunDetailPhaseYandexEmpty — пустая карточка (JSON-блоков нет):
// Address≠"" не выполняется — list-значения сохраняются (адрес,
// рейтинг, отзывы), details_fetched всё равно 1.
func TestRunDetailPhaseYandexEmpty(t *testing.T) {
	a, p := newTestPipeline(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if err := a.st.UpsertOrg(store.Org{
		RunID: runID, Source: sourceYandex, SourceID: "y-2",
		Name: "Салон Пример", NameNorm: "салон пример",
		Address: "ул. Старая, 3", AddressNorm: "старая 3",
		Lat: 55.5, Lon: 49.5,
		Rating: 4.1, Reviews: 7,
		CardURL: "https://yandex.ru/maps/org/x/2/",
	}); err != nil {
		t.Fatalf("UpsertOrg: %v", err)
	}
	if _, err := a.st.EnqueueJobs(runID, []store.Job{
		{Kind: store.KindDetail, Source: sourceYandex, Ref: "y-2", Payload: "{}"},
	}); err != nil {
		t.Fatalf("EnqueueJobs: %v", err)
	}

	pages := map[string]string{
		"https://yandex.ru/maps/org/x/2/": "<html><body><h1>Карточка</h1></body></html>",
	}
	if err := p.runDetailPhase(context.Background(), detailFetcher(pages), runID); err != nil {
		t.Fatalf("runDetailPhase: %v", err)
	}

	got, ok, err := a.st.OrgBySourceID(sourceYandex, "y-2")
	if err != nil || !ok {
		t.Fatalf("OrgBySourceID: ok=%v err=%v", ok, err)
	}
	if got.Address != "ул. Старая, 3" || got.AddressNorm != "старая 3" {
		t.Errorf("address = %q/%q, хочу сниппетный (Address≠\"\" не выполнено)",
			got.Address, got.AddressNorm)
	}
	if got.Rating != 4.1 || got.Reviews != 7 {
		t.Errorf("rating/reviews = %v/%d, хочу 4.1/7 (сохранены)", got.Rating, got.Reviews)
	}
	if got.Lat != 55.5 || got.Lon != 49.5 {
		t.Errorf("lat/lon = %v/%v, хочу 55.5/49.5", got.Lat, got.Lon)
	}
	if got.HasSite {
		t.Error("has_site = true, хочу false (site из списка нет)")
	}
	if !got.DetailsFetched {
		t.Error("details_fetched = false, хочу true")
	}
}

// TestRunDetailPhase2gis — 2ГИС-merge: (lat,lon)≠(0,0) перезаписывает,
// непустой адрес перезаписывает, BranchCount nil сохраняет сниппетный,
// fax-объект в phones игнорируется; пустая карточка сохраняет адрес и
// координаты сниппета.
func TestRunDetailPhase2gis(t *testing.T) {
	a, p := newTestPipeline(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	branch := 2
	if err := a.st.UpsertOrg(store.Org{
		RunID: runID, Source: source2gis, SourceID: "t-1",
		Name: "Шоколад", NameNorm: "шоколад",
		Address: "ул. Старая, 2", AddressNorm: "старая 2",
		BranchCount: &branch,
		CardURL:     "https://2gis.ru/test/firm/t-1",
	}); err != nil {
		t.Fatalf("UpsertOrg: %v", err)
	}
	// Второй орг: координаты и адрес сниппета — карточка их не тронет.
	if err := a.st.UpsertOrg(store.Org{
		RunID: runID, Source: source2gis, SourceID: "t-2",
		Name: "Аймеди", NameNorm: "аймеди",
		Address: "ул. Сниппет, 9", AddressNorm: "сниппет 9",
		Lat: 55.5, Lon: 49.5,
		CardURL: "https://2gis.ru/test/firm/t-2",
	}); err != nil {
		t.Fatalf("UpsertOrg t-2: %v", err)
	}
	if _, err := a.st.EnqueueJobs(runID, []store.Job{
		{Kind: store.KindDetail, Source: source2gis, Ref: "t-1", Payload: "{}"},
		{Kind: store.KindDetail, Source: source2gis, Ref: "t-2", Payload: "{}"},
	}); err != nil {
		t.Fatalf("EnqueueJobs: %v", err)
	}

	// Карточка t-1: point (55.1, 49.2) ≠ (0,0) → перезапись; address
	// непустой → перезапись; phone + fax (fax игнорируется); urls →
	// соцсеть (social.example из конфиг-фикстуры — не свой сайт).
	const page = `{"point":{"lat":55.1,"lon":49.2},
	 "reviews":{"general_rating":4.5,"general_review_count":30},
	 "address":"ул. Новая, 5",
	 "phones":[{"type":"phone","text":"+7 (843) 200-00-01"},{"type":"fax","text":"+7 (843) 200-00-02"}],
	 "urls":["https://social.example/club"]}`
	pages := map[string]string{
		"https://2gis.ru/test/firm/t-1": page,
		// t-2: без JSON-блоков → нулевой Detail.
		"https://2gis.ru/test/firm/t-2": "<html><body>нет данных</body></html>",
	}
	if err := p.runDetailPhase(context.Background(), detailFetcher(pages), runID); err != nil {
		t.Fatalf("runDetailPhase: %v", err)
	}

	got, ok, err := a.st.OrgBySourceID(source2gis, "t-1")
	if err != nil || !ok {
		t.Fatalf("OrgBySourceID t-1: ok=%v err=%v", ok, err)
	}
	if got.Lat != 55.1 || got.Lon != 49.2 {
		t.Errorf("lat/lon = %v/%v, хочу 55.1/49.2 (≠(0,0) перезаписывает)", got.Lat, got.Lon)
	}
	if got.Address != "ул. Новая, 5" || got.AddressNorm != "новая 5" {
		t.Errorf("address = %q/%q, хочу перезапись", got.Address, got.AddressNorm)
	}
	if got.Rating != 4.5 || got.Reviews != 30 {
		t.Errorf("rating/reviews = %v/%d, хочу 4.5/30", got.Rating, got.Reviews)
	}
	if want := []string{"78432000001"}; !reflect.DeepEqual(got.Phones, want) {
		t.Errorf("phones = %q, хочу %q (fax игнорируется)", got.Phones, want)
	}
	if want := []string{"https://social.example/club"}; !reflect.DeepEqual(got.Socials, want) {
		t.Errorf("socials = %q, хочу %q", got.Socials, want)
	}
	if got.HasSite || got.SiteURL != "" {
		t.Errorf("site_url/has_site = %q/%v, хочу пусто (vk — соцсеть)", got.SiteURL, got.HasSite)
	}
	if got.BranchCount == nil || *got.BranchCount != 2 {
		t.Errorf("branch_count = %v, хочу 2 (nil сохраняет сниппетный)", got.BranchCount)
	}
	if !got.DetailsFetched {
		t.Error("details_fetched = false, хочу true")
	}

	got2, ok, err := a.st.OrgBySourceID(source2gis, "t-2")
	if err != nil || !ok {
		t.Fatalf("OrgBySourceID t-2: ok=%v err=%v", ok, err)
	}
	if got2.Address != "ул. Сниппет, 9" {
		t.Errorf("t-2 address = %q, хочу сниппетный (detail пуст)", got2.Address)
	}
	if got2.Lat != 55.5 || got2.Lon != 49.5 {
		t.Errorf("t-2 lat/lon = %v/%v, хочу 55.5/49.5 ((0,0) не перезаписывает)",
			got2.Lat, got2.Lon)
	}
	if !got2.DetailsFetched {
		t.Error("t-2 details_fetched = false, хочу true")
	}
}

// TestRunDetailPhaseFetchError — ошибка стаба на card_url → errors
// (stage=detail, message=err.Error()) + джоб failed; прогон
// продолжается (второй джоб done).
func TestRunDetailPhaseFetchError(t *testing.T) {
	a, p := newTestPipeline(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	for _, o := range []store.Org{
		{RunID: runID, Source: sourceYandex, SourceID: "y-1",
			Name: "Первый", CardURL: "https://yandex.ru/maps/org/x/1/"},
		{RunID: runID, Source: sourceYandex, SourceID: "y-2",
			Name: "Второй", CardURL: "https://yandex.ru/maps/org/x/2/"},
	} {
		if err := a.st.UpsertOrg(o); err != nil {
			t.Fatalf("UpsertOrg %s: %v", o.SourceID, err)
		}
	}
	if _, err := a.st.EnqueueJobs(runID, []store.Job{
		{Kind: store.KindDetail, Source: sourceYandex, Ref: "y-1", Payload: "{}"},
		{Kind: store.KindDetail, Source: sourceYandex, Ref: "y-2", Payload: "{}"},
	}); err != nil {
		t.Fatalf("EnqueueJobs: %v", err)
	}

	pages := map[string]string{
		"https://yandex.ru/maps/org/x/2/": "<html><body>ok</body></html>",
	}
	fetchPage := func(ctx context.Context, url string, handle func(body string) error) error {
		if url == "https://yandex.ru/maps/org/x/1/" {
			return fmt.Errorf("fetch %s after retries: http 502", url)
		}
		return handle(pages[url])
	}
	if err := p.runDetailPhase(context.Background(), fetchPage, runID); err != nil {
		t.Fatalf("runDetailPhase: %v (ошибка джоба не должна остановить фазу)", err)
	}

	errs, err := a.st.ErrorsByRun(runID)
	if err != nil {
		t.Fatalf("ErrorsByRun: %v", err)
	}
	if len(errs) != 1 {
		t.Fatalf("errors = %d записей, хочу 1", len(errs))
	}
	e := errs[0]
	if e.Stage != "detail" || e.Source != "yandex" || e.Ref != "y-1" {
		t.Errorf("errors[0] = %s/%s/%s, хочу detail/yandex/y-1", e.Stage, e.Source, e.Ref)
	}
	if !strings.Contains(e.Message, "after retries") {
		t.Errorf("message = %q, хочу err.Error() стаба (формат Ф4)", e.Message)
	}
	if failed, err := a.st.CountJobs(runID, store.StateFailed); err != nil || failed != 1 {
		t.Errorf("failed = %d err=%v, хочу 1", failed, err)
	}
	if done, err := a.st.CountJobs(runID, store.StateDone); err != nil || done != 1 {
		t.Errorf("done = %d err=%v, хочу 1 (прогон продолжается)", done, err)
	}
}

// TestClassifyDetail — единый источник site_url (Review Focus №3):
// ignore_booking_sites=false (конфиг-фикстура) → booking-список не
// передаётся, домен записи = свой сайт; ignore_site игнорируется
// всегда; true → booking-список передаётся, домен записи — booking.
// Домены — из конфиг-фикстуры: book.example (booking), social.example
// (socials), agg.example (ignore_site).
func TestClassifyDetail(t *testing.T) {
	a, p := newTestPipeline(t)
	urls := []string{
		"https://book.example/x",
		"https://social.example/x",
		"https://agg.example/x",
		"https://own.example",
	}

	// false (конфиг-фикстура): booking = свой сайт — первый KindOwn.
	site, socials, bookings := p.classifyDetail(urls)
	if site != "https://book.example/x" {
		t.Errorf("site = %q, хочу https://book.example/x (booking-список не передан)", site)
	}
	if want := []string{"https://social.example/x"}; !reflect.DeepEqual(socials, want) {
		t.Errorf("socials = %q, хочу %q", socials, want)
	}
	if len(bookings) != 0 {
		t.Errorf("bookings = %q, хочу пусто", bookings)
	}

	// true: booking-список передаётся → book.example — booking, свой
	// сайт — own.example.
	a.cfg.Filters.IgnoreBookingSites = true
	site, socials, bookings = p.classifyDetail(urls)
	if site != "https://own.example" {
		t.Errorf("site = %q, хочу https://own.example", site)
	}
	if want := []string{"https://book.example/x"}; !reflect.DeepEqual(bookings, want) {
		t.Errorf("bookings = %q, хочу %q", bookings, want)
	}
	if want := []string{"https://social.example/x"}; !reflect.DeepEqual(socials, want) {
		t.Errorf("socials = %q, хочу %q", socials, want)
	}
}
