// Тесты match/лидов (Task 4): runMatchPhase (префильтр-кандидат ДО
// Score + запись matches) и buildLeads — кейсы а–д плана, дедуп
// «первая пара по id matches ASC», niche «Прочее», fingerprint от
// собранных полей (перестановка-инвариант R4), идемпотентность
// (повторный вызов — 0 новых лидов). Temp-БД, сеть не используется.
package cli

import (
	"reflect"
	"testing"

	"evanora/parser/v2/internal/match"
	"evanora/parser/v2/internal/normalize"
	"evanora/parser/v2/internal/store"
)

// seedLeadsFixture — детализированные orgs (4 яндекс + 5 2ГИС),
// rubricRuns вручную, matches вручную под кейсы а–д и дедуп:
//
//	(а) y1-t1: matched-пара, phones разные → union «y, затем t», поля от
//	    Яндекса, reviews/rating = max(y,t);
//	(б) y2-t2: y ниже порога, t выше, max проходит → лид, поля от y;
//	(в) y3-t3: оба ниже порога, max не проходит → лида нет;
//	(г) y4: passing без пары → single;
//	(д) t4: passing без телефона → single без телефона;
//	дедуп: y1 в двух matched-парах (t1, t5) → один both-лид.
func seedLeadsFixture(t *testing.T, a *app, p *pipeline) (int64, map[string]store.Org) {
	t.Helper()
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	orgs := []store.Org{
		{RunID: runID, Source: sourceYandex, SourceID: "y1", Name: "Шоколад",
			NameNorm: "шоколад", Address: "ул. Батыева, 17", AddressNorm: "батыева 17",
			Lat: 55.87, Lon: 49.10,
			Phones: []string{"79012345601"}, Rubrics: []string{"Кофе"},
			Socials: []string{"https://vk.com/shokolad"},
			Rating:  4.5, Reviews: 10, HasSite: true, SiteURL: "https://shokolad.ru",
			CardURL: "https://yandex.ru/maps/org/shokolad/1/", DetailsFetched: true},
		{RunID: runID, Source: source2gis, SourceID: "t1", Name: "Шоколад 2ГИС",
			NameNorm: "шоколад 2гис", Address: "ул. Другая, 9", AddressNorm: "другая 9",
			Phones:   []string{"79022345602"},
			Socials:  []string{"https://vk.com/t1", "https://vk.com/shokolad"},
			Bookings: []string{"https://book.example/t1"},
			Rating:   4.8, Reviews: 20, HasSite: false,
			CardURL: "https://2gis.ru/test/firm/t1", DetailsFetched: true},
		{RunID: runID, Source: sourceYandex, SourceID: "y2", Name: "Аймеди",
			NameNorm: "аймеди", Phones: []string{"79033334455"},
			Rating: 0, Reviews: 0, HasSite: false,
			CardURL: "https://yandex.ru/maps/org/aimedi/2/", DetailsFetched: true},
		{RunID: runID, Source: source2gis, SourceID: "t2", Name: "Аймеди 2",
			NameNorm: "аймеди 2", Phones: []string{"79033334455"},
			Rating: 4.0, Reviews: 5, HasSite: false,
			CardURL: "https://2gis.ru/test/firm/t2", DetailsFetched: true},
		{RunID: runID, Source: sourceYandex, SourceID: "y3", Name: "Пустышка",
			NameNorm: "пустышка", Phones: []string{"79055556666"},
			Rating: 0, Reviews: 0, HasSite: false,
			CardURL: "https://yandex.ru/maps/org/pust/3/", DetailsFetched: true},
		{RunID: runID, Source: source2gis, SourceID: "t3", Name: "Пустышка 2",
			NameNorm: "пустышка 2", Phones: []string{"79055556666"},
			Rating: 0, Reviews: 0, HasSite: false,
			CardURL: "https://2gis.ru/test/firm/t3", DetailsFetched: true},
		{RunID: runID, Source: sourceYandex, SourceID: "y4", Name: "Спа Люкс",
			NameNorm: "спа люкс", Address: "ул. Спа, 4", AddressNorm: "спа 4",
			Phones: []string{"79077778899"},
			Rating: 4.2, Reviews: 8, HasSite: true, SiteURL: "https://spalux.ru",
			CardURL: "https://yandex.ru/maps/org/spalux/4/", DetailsFetched: true},
		{RunID: runID, Source: source2gis, SourceID: "t4", Name: "Соль",
			NameNorm: "соль", Address: "ул. Соль, 5", AddressNorm: "соль 5",
			Rating: 3.0, Reviews: 3, HasSite: true, SiteURL: "https://sol.ru",
			CardURL: "https://2gis.ru/test/firm/t4", DetailsFetched: true},
		{RunID: runID, Source: source2gis, SourceID: "t5", Name: "Шоколад Пятый",
			NameNorm: "шоколад пятый", Phones: []string{"79012345601"},
			Rating: 4.9, Reviews: 30, HasSite: false,
			CardURL: "https://2gis.ru/test/firm/t5", DetailsFetched: true},
	}
	byRef := map[string]store.Org{}
	for _, o := range orgs {
		if err := a.st.UpsertOrg(o); err != nil {
			t.Fatalf("UpsertOrg %s/%s: %v", o.Source, o.SourceID, err)
		}
		full, ok, err := a.st.OrgBySourceID(o.Source, o.SourceID)
		if err != nil || !ok {
			t.Fatalf("OrgBySourceID %s/%s: ok=%v err=%v", o.Source, o.SourceID, ok, err)
		}
		byRef[o.SourceID] = *full
	}

	// rubricRuns вручную (порядок джобов): y1/t1 — известная ниша
	// «Кофейни» (кофе) и посторонняя рубрика; y4 — только посторонняя.
	p.rubricRuns["yandex/y1"] = []string{"кофе", "маникюр"}
	p.rubricRuns["2gis/t1"] = []string{"кофе"}
	p.rubricRuns["yandex/y4"] = []string{"маникюр"}

	// matches вручную, id ASC: m1 (y1,t1), m2 (y2,t2), m3 (y3,t3),
	// m4 (y1,t5) — дедуп.
	matches := []store.Match{
		{YandexOrgID: byRef["y1"].ID, TwogisOrgID: byRef["t1"].ID,
			Confidence: 0.93, Method: "coords+name", Status: "matched"},
		{YandexOrgID: byRef["y2"].ID, TwogisOrgID: byRef["t2"].ID,
			Confidence: 0.98, Method: "phone", Status: "matched"},
		{YandexOrgID: byRef["y3"].ID, TwogisOrgID: byRef["t3"].ID,
			Confidence: 0.98, Method: "phone", Status: "matched"},
		{YandexOrgID: byRef["y1"].ID, TwogisOrgID: byRef["t5"].ID,
			Confidence: 0.98, Method: "phone", Status: "matched"},
	}
	for i, m := range matches {
		if err := a.st.UpsertMatch(m); err != nil {
			t.Fatalf("UpsertMatch %d: %v", i, err)
		}
	}
	return runID, byRef
}

// TestBuildLeads — кейсы а–д плана на одном фикс-наборе.
func TestBuildLeads(t *testing.T) {
	a, p := newTestPipeline(t)
	runID, _ := seedLeadsFixture(t, a, p)

	if err := p.buildLeads(runID, p.minReviews, p.minRating); err != nil {
		t.Fatalf("buildLeads: %v", err)
	}

	leads, err := a.st.LeadsByRun(runID)
	if err != nil {
		t.Fatalf("LeadsByRun: %v", err)
	}
	// Ожидается 4 лида в порядке id: both(y1,t1), both(y2,t2),
	// single y4, single t4. y3/t3 — оба ниже порога (в); t5 — дедуп.
	if len(leads) != 4 {
		t.Fatalf("лидов = %d, хочу 4; kinds/names = %+v", len(leads), leads)
	}

	// (а) both-лид пары y1-t1: поля от ЯНДЕКС-стороны, phone — union
	// (порядок y, затем t), reviews/rating = max(y,t).
	l := leads[0]
	if l.Kind != "both" || l.Name != "Шоколад" || l.Address != "ул. Батыева, 17" {
		t.Errorf("(а) kind/name/address = %s/%q/%q, хочу both/Шоколад/y-адрес",
			l.Kind, l.Name, l.Address)
	}
	if l.Niche != "Кофейни" {
		t.Errorf("(а) niche = %q, хочу «Кофейни» (payload-рубрика «кофе»)", l.Niche)
	}
	if l.Phone != "79012345601, 79022345602" {
		t.Errorf("(а) phone = %q, хочу union y→t через \", \"", l.Phone)
	}
	if l.Reviews != 20 || l.Rating != 4.8 {
		t.Errorf("(а) reviews/rating = %d/%v, хочу max(y,t) = 20/4.8", l.Reviews, l.Rating)
	}
	if want := []string{"https://vk.com/shokolad", "https://vk.com/t1"}; !reflect.DeepEqual(l.Socials, want) {
		t.Errorf("(а) socials = %q, хочу union y→t уникализированный", l.Socials)
	}
	if want := []string{"https://book.example/t1"}; !reflect.DeepEqual(l.Bookings, want) {
		t.Errorf("(а) bookings = %q, хочу union t", l.Bookings)
	}
	if want := []string{"кофе", "маникюр", "Кофе"}; !reflect.DeepEqual(l.Categories, want) {
		t.Errorf("(а) categories = %q, хочу rubricRuns(y) ∪ y.Rubrics ∪ rubricRuns(t)", l.Categories)
	}
	if !l.SiteYandex || l.Site2gis {
		t.Errorf("(а) site_yandex/site_2gis = %v/%v, хочу true/false", l.SiteYandex, l.Site2gis)
	}
	if l.YandexURL != "https://yandex.ru/maps/org/shokolad/1/" ||
		l.TwogisURL != "https://2gis.ru/test/firm/t1" {
		t.Errorf("(а) urls = %q/%q, хочу card_url по сторонам", l.YandexURL, l.TwogisURL)
	}
	if l.Confidence != 0.93 {
		t.Errorf("(а) confidence = %v, хочу из match 0.93", l.Confidence)
	}
	// fingerprint от собранных полей; перестановка телефонов не меняет
	// fp (R4: sortedPhones[0] внутри).
	wantFP := normalize.Fingerprint("Шоколад", "ул. Батыева, 17",
		[]string{"79012345601", "79022345602"})
	if l.Fingerprint != wantFP {
		t.Errorf("(а) fingerprint = %q, хочу %q (от собранных полей)", l.Fingerprint, wantFP)
	}
	if perm := normalize.Fingerprint("Шоколад", "ул. Батыева, 17",
		[]string{"79022345602", "79012345601"}); perm != l.Fingerprint {
		t.Errorf("(а) перестановка телефонов меняет fp: %q != %q", perm, l.Fingerprint)
	}
	if l.HasPhone != true || l.CreatedAt.IsZero() {
		t.Errorf("(а) has_phone/created_at = %v/%v", l.HasPhone, l.CreatedAt)
	}
	// R14: solvency/tier/why — позже (Task 5), сейчас нули.
	if l.Score != 0 || l.Value != 0 || l.Tier != "" || l.Why != "" || l.Solvency != 0 || l.SolvencyWhy != "" {
		t.Errorf("(а) solvency-поля не нулевые: %+v", l)
	}

	// (б) y2 ниже порога, t2 выше, max проходит → лид создаётся, поля от y.
	l = leads[1]
	if l.Kind != "both" || l.Name != "Аймеди" {
		t.Errorf("(б) kind/name = %s/%q, хочу both/Аймеди (поля от y)", l.Kind, l.Name)
	}
	if l.Reviews != 5 || l.Rating != 4.0 {
		t.Errorf("(б) reviews/rating = %d/%v, хочу max = 5/4.0", l.Reviews, l.Rating)
	}
	if l.Phone != "79033334455" {
		t.Errorf("(б) phone = %q, хочу 79033334455", l.Phone)
	}
	if l.Confidence != 0.98 {
		t.Errorf("(б) confidence = %v, хочу 0.98", l.Confidence)
	}
	if l.Niche != "Прочее" {
		t.Errorf("(б) niche = %q, хочу «Прочее» (rubricRuns пуст)", l.Niche)
	}

	// (в) y3/t3 оба ниже порога → лида нет.
	for _, l := range leads {
		if l.Name == "Пустышка" || l.Name == "Пустышка 2" {
			t.Errorf("(в) лишний лид %s/%q", l.Kind, l.Name)
		}
	}

	// (г) y4: passing без пары → single, confidence=0.
	l = leads[2]
	if l.Kind != "single" || l.Name != "Спа Люкс" {
		t.Errorf("(г) kind/name = %s/%q, хочу single/Спа Люкс", l.Kind, l.Name)
	}
	if l.Confidence != 0 {
		t.Errorf("(г) confidence = %v, хочу 0", l.Confidence)
	}
	if l.Phone != "79077778899" || !l.HasPhone {
		t.Errorf("(г) phone/has_phone = %q/%v", l.Phone, l.HasPhone)
	}
	if !l.SiteYandex || l.YandexURL != "https://yandex.ru/maps/org/spalux/4/" || l.TwogisURL != "" {
		t.Errorf("(г) site/url = %v/%q/%q, хочу true/y-карточка/пусто",
			l.SiteYandex, l.YandexURL, l.TwogisURL)
	}
	if l.Niche != "Прочее" {
		t.Errorf("(г) niche = %q, хочу «Прочее» («маникюр» вне cfg.Niches)", l.Niche)
	}

	// (д) t4: passing без телефона → single без телефона.
	l = leads[3]
	if l.Kind != "single" || l.Name != "Соль" {
		t.Errorf("(д) kind/name = %s/%q, хочу single/Соль", l.Kind, l.Name)
	}
	if l.Phone != "" || l.HasPhone {
		t.Errorf("(д) phone/has_phone = %q/%v, хочу пусто", l.Phone, l.HasPhone)
	}
	if !l.Site2gis || l.TwogisURL != "https://2gis.ru/test/firm/t4" || l.YandexURL != "" {
		t.Errorf("(д) site/url = %v/%q/%q", l.Site2gis, l.YandexURL, l.TwogisURL)
	}

	// Дедуп: y1 в двух matched-парах → один both-лид (y1-t1); вторая
	// пара остаётся в matches; t5 не создаёт лида.
	both := 0
	for _, l := range leads {
		if l.Kind == "both" {
			both++
		}
		if l.Name == "Шоколад Пятый" {
			t.Errorf("дедуп: t5 создал лида")
		}
	}
	if both != 2 {
		t.Errorf("both-лидов = %d, хочу 2 (y1-t1 и y2-t2)", both)
	}
	rows, err := a.st.MatchesByRun(runID)
	if err != nil {
		t.Fatalf("MatchesByRun: %v", err)
	}
	if len(rows) != 4 {
		t.Errorf("matches = %d строк, хочу 4 (пары остаются в matches)", len(rows))
	}

	// Идемпотентность: повторный вызов — 0 новых лидов.
	if err := p.buildLeads(runID, p.minReviews, p.minRating); err != nil {
		t.Fatalf("buildLeads повторно: %v", err)
	}
	leads2, err := a.st.LeadsByRun(runID)
	if err != nil {
		t.Fatalf("LeadsByRun повторно: %v", err)
	}
	if len(leads2) != 4 {
		t.Errorf("лидов после повтора = %d, хочу 4 (UNIQUE(fingerprint))", len(leads2))
	}
}

// TestRunMatchPhaseWideCoords — фикс-раунд ревью Ф6: при coord_meters >
// match.NearMeters (500) coords-ветка префильтра принимает дистанции до
// coord_meters — иначе Score (coords+name) срабатывает на 500..coord_meters,
// а префильтр пару отбрасывает и both-лид теряется. Пара: телефонов нет,
// координаты ~700 м (в окне (500, 1000]), имена равны (Similarity 1 ≥ 0.8).
func TestRunMatchPhaseWideCoords(t *testing.T) {
	a, p := newTestPipeline(t)
	// Конфиг-фикстура T2 имеет coord_meters=40 — переопределяем per-case.
	a.cfg.Matching.CoordMeters = 1000
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	orgs := []store.Org{
		{RunID: runID, Source: sourceYandex, SourceID: "yW", Name: "Кофе Хаус",
			NameNorm: "кофе хаус", Lat: 55.87, Lon: 49.10, DetailsFetched: true},
		{RunID: runID, Source: source2gis, SourceID: "tW", Name: "Кофе Хаус",
			NameNorm: "кофе хаус", Lat: 55.8763, Lon: 49.10, DetailsFetched: true},
	}
	for _, o := range orgs {
		if err := a.st.UpsertOrg(o); err != nil {
			t.Fatalf("UpsertOrg %s: %v", o.SourceID, err)
		}
	}

	// Пин фиксатуры: дистанция строго в окне (500, 1000] — иначе кейс
	// вырождается (≤500 проходил бы и старый префильтр, >1000 не прошёл
	// бы Score).
	dist := normalize.DistanceMeters(55.87, 49.10, 55.8763, 49.10)
	if dist <= match.NearMeters || dist > 1000 {
		t.Fatalf("дистанция фикстуры = %.1f м, хочу (500, 1000]", dist)
	}

	if err := p.runMatchPhase(runID); err != nil {
		t.Fatalf("runMatchPhase: %v", err)
	}
	rows, err := a.st.MatchesByRun(runID)
	if err != nil {
		t.Fatalf("MatchesByRun: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("matches = %d строк, хочу 1 (пара на 700 м при coord_meters=1000); rows=%+v",
			len(rows), rows)
	}
	if rows[0].Method != match.MethodCoordsName || rows[0].Status != match.StatusMatched ||
		rows[0].Confidence != match.ConfCoordsName {
		t.Errorf("метод/статус/уверенность = %s/%s/%v, хочу coords+name/matched/0.93",
			rows[0].Method, rows[0].Status, rows[0].Confidence)
	}
}

// TestRunMatchPhase — префильтр + Score: phone-пара (matched),
// coords+name (matched), address+name (has_site — не matched, но
// Status != "" пишется); пара без пересечений — нет; недетализированный
// орг — не кандидат; повтор — upsert без дублей.
func TestRunMatchPhase(t *testing.T) {
	a, p := newTestPipeline(t)
	runID, err := a.st.CreateRun("Тест")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	orgs := []store.Org{
		// yA/tA: общий телефон → phone (matched 0.98).
		{RunID: runID, Source: sourceYandex, SourceID: "yA", Name: "Кофа",
			NameNorm: "кофа", Phones: []string{"79012340001"}, DetailsFetched: true},
		{RunID: runID, Source: source2gis, SourceID: "tA", Name: "Кофа Т",
			Phones: []string{"79012340001", "79012340002"}, DetailsFetched: true},
		// yB/tB: телефоны/адреса/координаты не пересекаются → пары нет.
		{RunID: runID, Source: sourceYandex, SourceID: "yB", Name: "Соло Б",
			Phones: []string{"79012340003"}, Address: "ул. Одна, 1", DetailsFetched: true},
		{RunID: runID, Source: source2gis, SourceID: "tB", Name: "Соло В",
			Phones: []string{"79012340004"}, Address: "ул. Другая, 2", DetailsFetched: true},
		// yC/tC: близкие координаты + одинаковое имя → coords+name.
		{RunID: runID, Source: sourceYandex, SourceID: "yC", Name: "Кофе Хаус",
			Lat: 55.8721, Lon: 49.1082, DetailsFetched: true},
		{RunID: runID, Source: source2gis, SourceID: "tC", Name: "Кофе Хаус",
			Lat: 55.8722, Lon: 49.1083, DetailsFetched: true},
		// yD/tD: одинаковый адрес + одинаковое имя → address+name (has_site).
		{RunID: runID, Source: sourceYandex, SourceID: "yD", Name: "Салон Пример",
			Address: "ул. Батыева, 17", DetailsFetched: true},
		{RunID: runID, Source: source2gis, SourceID: "tD", Name: "Салон Пример",
			Address: "ул. Батыева, 17", DetailsFetched: true},
	}
	for _, o := range orgs {
		if err := a.st.UpsertOrg(o); err != nil {
			t.Fatalf("UpsertOrg %s: %v", o.SourceID, err)
		}
	}
	// Недетализированный org с общим телефоном — НЕ кандидат.
	if err := a.st.UpsertOrg(store.Org{
		RunID: runID, Source: source2gis, SourceID: "tE", Name: "Кофа Е",
		Phones: []string{"79012340001"}, DetailsFetched: false,
	}); err != nil {
		t.Fatalf("UpsertOrg tE: %v", err)
	}

	if err := p.runMatchPhase(runID); err != nil {
		t.Fatalf("runMatchPhase: %v", err)
	}

	rows, err := a.st.MatchesByRun(runID)
	if err != nil {
		t.Fatalf("MatchesByRun: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("matches = %d строк, хочу 3; rows = %+v", len(rows), rows)
	}
	type pair struct{ y, t int64 }
	got := map[pair]store.Match{}
	for _, m := range rows {
		got[pair{m.YandexOrgID, m.TwogisOrgID}] = m
	}
	idOf := func(sourceID string) int64 {
		o, ok, err := a.st.OrgBySourceID(
			map[bool]string{true: sourceYandex, false: source2gis}[sourceID[0] == 'y'],
			sourceID)
		if err != nil || !ok {
			t.Fatalf("OrgBySourceID %s: ok=%v err=%v", sourceID, ok, err)
		}
		return o.ID
	}
	if m := got[pair{idOf("yA"), idOf("tA")}]; m.Method != "phone" || m.Status != "matched" || m.Confidence != 0.98 {
		t.Errorf("yA-tA = %+v, хочу phone/matched/0.98", m)
	}
	if m := got[pair{idOf("yC"), idOf("tC")}]; m.Method != "coords+name" || m.Status != "matched" || m.Confidence != 0.93 {
		t.Errorf("yC-tC = %+v, хочу coords+name/matched/0.93", m)
	}
	if m := got[pair{idOf("yD"), idOf("tD")}]; m.Method != "address+name" || m.Status != "has_site" || m.Confidence != 0.95 {
		t.Errorf("yD-tD = %+v, хочу address+name/has_site/0.95", m)
	}

	// Повторный вызов — upsert (UNIQUE), без дублей.
	if err := p.runMatchPhase(runID); err != nil {
		t.Fatalf("runMatchPhase повторно: %v", err)
	}
	rows, err = a.st.MatchesByRun(runID)
	if err != nil {
		t.Fatalf("MatchesByRun повторно: %v", err)
	}
	if len(rows) != 3 {
		t.Errorf("matches после повтора = %d строк, хочу 3", len(rows))
	}
}
