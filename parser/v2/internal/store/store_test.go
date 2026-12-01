// Тесты пакета store: схема §8 создаётся, upsert-ы идемпотентны,
// кэши проверок читаются/пишутся. Только временные БД (t.TempDir()),
// эталонный scraper.db тестами не затрагивается.
package store

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// openTemp открывает БД во временном каталоге и закрывает её по завершении теста.
func openTemp(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// tableColumns возвращает набор колонок таблицы через pragma table_info.
func tableColumns(t *testing.T, db *sql.DB, table string) map[string]bool {
	t.Helper()
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		t.Fatalf("PRAGMA table_info(%s): %v", table, err)
	}
	defer rows.Close()
	cols := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, typ string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			t.Fatalf("scan table_info(%s): %v", table, err)
		}
		cols[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("table_info(%s): %v", table, err)
	}
	return cols
}

func TestOpenCreatesSchema(t *testing.T) {
	s := openTemp(t)

	// Все 9 таблиц §8 должны существовать.
	for _, table := range []string{
		"runs", "jobs", "orgs", "matches", "leads",
		"leads_quarantine", "errors", "site_checks", "social_checks",
	} {
		var name string
		err := s.db.QueryRow(
			`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table,
		).Scan(&name)
		if err != nil {
			t.Fatalf("таблица %s не создана: %v", table, err)
		}
	}

	// Новые колонки v2 в orgs.
	orgsCols := tableColumns(t, s.db, "orgs")
	for _, c := range []string{"last_review_at", "branch_count", "source", "source_id", "phones", "socials", "bookings"} {
		if !orgsCols[c] {
			t.Errorf("orgs: нет колонки %s", c)
		}
	}

	// Новые колонки v2 в leads (+ поля v1).
	leadsCols := tableColumns(t, s.db, "leads")
	for _, c := range []string{
		"solvency", "solvency_why", "last_review_at", "branch_count",
		"socials_live", "socials_checked", "fingerprint", "sent_to_tg", "sent_at",
	} {
		if !leadsCols[c] {
			t.Errorf("leads: нет колонки %s", c)
		}
	}

	// leads_quarantine: схема = leads (§8).
	qCols := tableColumns(t, s.db, "leads_quarantine")
	for c := range leadsCols {
		if !qCols[c] {
			t.Errorf("leads_quarantine: нет колонки %s из leads", c)
		}
	}
	for c := range qCols {
		if !leadsCols[c] {
			t.Errorf("leads_quarantine: лишняя колонка %s", c)
		}
	}

	// Индекс claim-очереди jobs (RECON §1).
	var idx string
	if err := s.db.QueryRow(
		`SELECT name FROM sqlite_master WHERE type='index' AND name='idx_jobs_claim'`,
	).Scan(&idx); err != nil {
		t.Errorf("индекс idx_jobs_claim не создан: %v", err)
	}
}

func TestUpsertOrgIdempotent(t *testing.T) {
	s := openTemp(t)

	first := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	second := first.Add(time.Hour)
	org := Org{
		RunID: 1, Source: "yandex", SourceID: "123", Name: "Шоколад",
		NameNorm: "шоколад", Address: "ул. Баумана, 1", AddressNorm: "ул баумана 1",
		District: "", Lat: 55.79, Lon: 49.11,
		Phones: []string{"78432911016"}, Rubrics: []string{"кафе"}, Socials: []string{},
		Bookings: nil, Rating: 4.9, Reviews: 59,
		HasSite: false, SiteURL: "", CardURL: "https://yandex.ru/maps/org/123",
		DetailsFetched: true, FetchedAt: first,
		LastReviewAt: nil, BranchCount: nil,
	}
	if err := s.UpsertOrg(org); err != nil {
		t.Fatalf("UpsertOrg 1: %v", err)
	}

	// Повтор того же (source, source_id) с более свежим fetched_at — обновление, не дубль.
	org.FetchedAt = second
	org.Rating = 4.8
	org.LastReviewAt = &second
	branches := 2
	org.BranchCount = &branches
	if err := s.UpsertOrg(org); err != nil {
		t.Fatalf("UpsertOrg 2: %v", err)
	}

	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM orgs`).Scan(&count); err != nil {
		t.Fatalf("COUNT: %v", err)
	}
	if count != 1 {
		t.Fatalf("orgs строк = %d, хочу 1", count)
	}

	var fetchedAt string
	var rating float64
	var lastReviewAt sql.NullString
	var branchCount sql.NullInt64
	var phones string
	err := s.db.QueryRow(
		`SELECT fetched_at, rating, last_review_at, branch_count, phones FROM orgs WHERE source='yandex' AND source_id='123'`,
	).Scan(&fetchedAt, &rating, &lastReviewAt, &branchCount, &phones)
	if err != nil {
		t.Fatalf("select orgs: %v", err)
	}
	if fetchedAt != formatTime(second) {
		t.Errorf("fetched_at = %q, хочу время второго апсерта %q", fetchedAt, formatTime(second))
	}
	if rating != 4.8 {
		t.Errorf("rating = %v, хочу обновлённое 4.8", rating)
	}
	if !lastReviewAt.Valid || lastReviewAt.String != formatTime(second) {
		t.Errorf("last_review_at = %v, хочу %q", lastReviewAt, formatTime(second))
	}
	if !branchCount.Valid || branchCount.Int64 != 2 {
		t.Errorf("branch_count = %v, хочу 2", branchCount)
	}
	if phones != `["78432911016"]` {
		t.Errorf("phones = %q, хочу JSON-массив", phones)
	}
}

func TestUpsertLeadIdempotent(t *testing.T) {
	s := openTemp(t)

	created := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	lead := Lead{
		RunID: 1, Kind: "single", Name: "Шоколад", Niche: "кофейни",
		Categories: []string{"кофе"}, Socials: []string{"https://t.me/x"},
		Bookings: []string{},
		Address:  "ул. Баумана, 1", District: "", Phone: "78432911016",
		Rating: 4.9, Reviews: 59,
		SiteYandex: false, Site2gis: false,
		YandexURL: "https://yandex.ru/maps/org/1", TwogisURL: "",
		Confidence: 0, Score: 61.8, Value: 61.8,
		Tier: "A", Why: "solvency 61.8/115",
		HasPhone: true, SentToTg: false,
		Fingerprint: "abcdef0123456789", CreatedAt: created,
		Solvency: 61.8, SolvencyWhy: "итог",
		SocialsLive: 1, SocialsChecked: 1,
		LastReviewAt: nil, BranchCount: nil,
	}
	if err := s.UpsertLead(lead); err != nil {
		t.Fatalf("UpsertLead 1: %v", err)
	}

	// Повтор того же fingerprint — обновление данных + run_id последнего прогона.
	lead.RunID = 7
	lead.Solvency = 70.5
	lead.Tier = "A"
	if err := s.UpsertLead(lead); err != nil {
		t.Fatalf("UpsertLead 2: %v", err)
	}

	var count int
	var runID int64
	var solvency float64
	var createdAt string
	err := s.db.QueryRow(
		`SELECT COUNT(*), run_id, solvency, created_at FROM leads WHERE fingerprint='abcdef0123456789'`,
	).Scan(&count, &runID, &solvency, &createdAt)
	if err != nil {
		t.Fatalf("select leads: %v", err)
	}
	if count != 1 {
		t.Fatalf("leads строк = %d, хочу 1", count)
	}
	if runID != 7 {
		t.Errorf("run_id = %d, хочу 7 (последний прогон)", runID)
	}
	if solvency != 70.5 {
		t.Errorf("solvency = %v, хочу обновлённое 70.5", solvency)
	}
	if createdAt != formatTime(created) {
		t.Errorf("created_at = %q, хочу %q (время первой вставки)", createdAt, formatTime(created))
	}

	// Вставка без значения: solvency NOT NULL DEFAULT 0 → в БД ровно 0, не NULL.
	noSolvency := lead
	noSolvency.Fingerprint = "fedcba9876543210"
	noSolvency.Solvency = 0
	if err := s.UpsertLead(noSolvency); err != nil {
		t.Fatalf("UpsertLead без solvency: %v", err)
	}
	var zero sql.NullFloat64
	if err := s.db.QueryRow(
		`SELECT solvency FROM leads WHERE fingerprint='fedcba9876543210'`,
	).Scan(&zero); err != nil {
		t.Fatalf("select solvency: %v", err)
	}
	if !zero.Valid || zero.Float64 != 0 {
		t.Errorf("solvency = %v, хочу 0 (NOT NULL DEFAULT 0)", zero)
	}
}

// Схемный тест: пинит САМУ ДДЛ leads.solvency — NOT NULL DEFAULT 0 (§8).
// API-тесты выше пишут solvency явным параметром и не задействуют DEFAULT,
// поэтому требование брифа проверяется напрямую по pragma table_info
// плюс сырой INSERT без колонки.
func TestLeadsSolvencySchemaDefault(t *testing.T) {
	s := openTemp(t)

	// 1) PRAGMA table_info(leads): notnull=1, dflt_value='0'.
	rows, err := s.db.Query(`PRAGMA table_info(leads)`)
	if err != nil {
		t.Fatalf("PRAGMA table_info(leads): %v", err)
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		var cid int
		var name, typ string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			t.Fatalf("scan table_info(leads): %v", err)
		}
		if name != "solvency" {
			continue
		}
		found = true
		if notNull != 1 {
			t.Errorf("leads.solvency: notnull = %d, хочу 1 (NOT NULL)", notNull)
		}
		if !dflt.Valid || dflt.String != "0" {
			t.Errorf("leads.solvency: dflt_value = %v, хочу '0'", dflt)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("table_info(leads): %v", err)
	}
	if !found {
		t.Fatalf("leads: колонка solvency не найдена")
	}

	// 2) Сырой INSERT без колонки solvency: значение из DEFAULT — ровно 0.
	if _, err := s.db.Exec(
		`INSERT INTO leads (fingerprint, run_id, kind, name) VALUES ('0000000000000001', 1, 'single', 'X')`,
	); err != nil {
		t.Fatalf("raw insert: %v", err)
	}
	var solvency sql.NullFloat64
	if err := s.db.QueryRow(
		`SELECT solvency FROM leads WHERE fingerprint='0000000000000001'`,
	).Scan(&solvency); err != nil {
		t.Fatalf("select solvency: %v", err)
	}
	if !solvency.Valid || solvency.Float64 != 0 {
		t.Errorf("solvency по DEFAULT = %v, хочу 0 NOT NULL", solvency)
	}
}

func TestUpsertMatchIdempotent(t *testing.T) {
	s := openTemp(t)

	m := Match{YandexOrgID: 10, TwogisOrgID: 20, Confidence: 0.98, Method: "phone", Status: "matched"}
	if err := s.UpsertMatch(m); err != nil {
		t.Fatalf("UpsertMatch 1: %v", err)
	}
	m.Confidence = 0.93
	m.Method = "coords+name"
	if err := s.UpsertMatch(m); err != nil {
		t.Fatalf("UpsertMatch 2: %v", err)
	}

	var count int
	var confidence float64
	var method string
	if err := s.db.QueryRow(
		`SELECT COUNT(*), confidence, method FROM matches WHERE yandex_org_id=10 AND twogis_org_id=20`,
	).Scan(&count, &confidence, &method); err != nil {
		t.Fatalf("select matches: %v", err)
	}
	if count != 1 {
		t.Fatalf("matches строк = %d, хочу 1", count)
	}
	if confidence != 0.93 || method != "coords+name" {
		t.Errorf("confidence/method = %v/%q, хочу обновлённые 0.93/coords+name", confidence, method)
	}
}

func TestSiteCheckRoundtrip(t *testing.T) {
	s := openTemp(t)

	if c, found, err := s.SiteCheck("missing"); err != nil || found || c != nil {
		t.Fatalf("отсутствующий ключ: got (%v, %v, %v), хочу (nil, false, nil)", c, found, err)
	}

	checked := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	want := SiteCheck{Key: "0123456789abcdef0123456789abcdef", Query: "\"Шоколад +7 843 291-10-16\"", Status: "found", URL: "https://chocolad.ru", CheckedAt: checked}
	if err := s.PutSiteCheck(want); err != nil {
		t.Fatalf("PutSiteCheck: %v", err)
	}

	// Повтор с тем же key — обновление (UNIQUE(key)).
	want.Status = "not_found"
	if err := s.PutSiteCheck(want); err != nil {
		t.Fatalf("PutSiteCheck повтор: %v", err)
	}

	got, found, err := s.SiteCheck(want.Key)
	if err != nil || !found {
		t.Fatalf("SiteCheck: got (%v, %v, %v), хочу запись без ошибки", got, found, err)
	}
	if got.Key != want.Key || got.Query != want.Query || got.Status != "not_found" || got.URL != want.URL {
		t.Errorf("SiteCheck = %+v, хочу %+v", got, want)
	}
	if !got.CheckedAt.Equal(checked) {
		t.Errorf("CheckedAt = %v, хочу %v", got.CheckedAt, checked)
	}
}

func TestSocialCheckRoundtrip(t *testing.T) {
	s := openTemp(t)

	if c, found, err := s.SocialCheck("missing"); err != nil || found || c != nil {
		t.Fatalf("отсутствующий ключ: got (%v, %v, %v), хочу (nil, false, nil)", c, found, err)
	}

	checked := time.Date(2026, 12, 1, 9, 40, 0, 0, time.UTC)
	want := SocialCheck{Key: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Status: "dead", CheckedAt: checked}
	if err := s.PutSocialCheck(want); err != nil {
		t.Fatalf("PutSocialCheck: %v", err)
	}
	// Повтор — обновление (UNIQUE(key)).
	want.Status = "alive"
	if err := s.PutSocialCheck(want); err != nil {
		t.Fatalf("PutSocialCheck повтор: %v", err)
	}

	got, found, err := s.SocialCheck(want.Key)
	if err != nil || !found {
		t.Fatalf("SocialCheck: got (%v, %v, %v), хочу запись без ошибки", got, found, err)
	}
	if got.Key != want.Key || got.Status != "alive" || !got.CheckedAt.Equal(checked) {
		t.Errorf("SocialCheck = %+v, хочу %+v", got, want)
	}
}

func TestAddError(t *testing.T) {
	s := openTemp(t)

	if err := s.AddError("list", "yandex", "кафе@район#3", "fetch after retries: http 502"); err != nil {
		t.Fatalf("AddError: %v", err)
	}

	var stage, source, ref, msg, createdAt string
	if err := s.db.QueryRow(
		`SELECT stage, source, ref, message, created_at FROM errors LIMIT 1`,
	).Scan(&stage, &source, &ref, &msg, &createdAt); err != nil {
		t.Fatalf("select errors: %v", err)
	}
	if stage != "list" || source != "yandex" || ref != "кафе@район#3" || msg != "fetch after retries: http 502" {
		t.Errorf("errors строка = (%q,%q,%q,%q), неожиданно", stage, source, ref, msg)
	}
	if createdAt == "" {
		t.Errorf("created_at пуст")
	}
}

// TestOpenBusyTimeoutPerConnection проверяет, что busy_timeout приходит из
// DSN и виден на каждом соединении пула: разовая `PRAGMA busy_timeout`
// действовала бы только на одно соединение, а пайплайн Ф3–Ф6 пишет
// параллельно. Conn держит соединение до Close, поэтому второй Conn даёт
// заведомо другое соединение.
func TestOpenBusyTimeoutPerConnection(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()

	c1, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatalf("первое соединение пула: %v", err)
	}
	defer c1.Close()
	c2, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatalf("второе соединение пула: %v", err)
	}
	defer c2.Close()

	for i, c := range []*sql.Conn{c1, c2} {
		var timeout int
		if err := c.QueryRowContext(ctx, `PRAGMA busy_timeout`).Scan(&timeout); err != nil {
			t.Fatalf("PRAGMA busy_timeout (соединение %d): %v", i+1, err)
		}
		if timeout != 5000 {
			t.Errorf("соединение %d: busy_timeout = %d, ожидалось 5000 (из DSN)", i+1, timeout)
		}
	}
}

// TestUpsertWritesDistrictAndSentToTgLiterals проверяет R10/R11: при записи
// пишутся литералы — district всегда ” и sent_to_tg всегда 0, значения
// полей District/SentToTg структур продюсером игнорируются.
func TestUpsertWritesDistrictAndSentToTgLiterals(t *testing.T) {
	s := openTemp(t)

	org := Org{
		RunID: 1, Source: "yandex", SourceID: "42", Name: "Шоколад",
		NameNorm: "шоколад", Address: "ул. Баумана, 1",
		District:  "Вахитовский", // продюсер передал район — должен быть проигнорирован
		Phones:    []string{"78432911016"},
		FetchedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
	}
	if err := s.UpsertOrg(org); err != nil {
		t.Fatalf("UpsertOrg: %v", err)
	}
	var orgDistrict string
	if err := s.db.QueryRow(
		`SELECT district FROM orgs WHERE source='yandex' AND source_id='42'`,
	).Scan(&orgDistrict); err != nil {
		t.Fatalf("select orgs: %v", err)
	}
	if orgDistrict != "" {
		t.Errorf("orgs.district = %q, ожидалось '' (R10)", orgDistrict)
	}

	lead := Lead{
		RunID: 1, Kind: "single", Name: "Шоколад", Niche: "кофейни",
		Address:  "ул. Баумана, 1",
		District: "Вахитовский", // R10: должен быть проигнорирован
		Phone:    "78432911016", HasPhone: true,
		SentToTg:    true, // R11: должен быть проигнорирован
		Fingerprint: "abcdef0123456789",
	}
	if err := s.UpsertLead(lead); err != nil {
		t.Fatalf("UpsertLead: %v", err)
	}
	var leadDistrict string
	var sentToTg int
	if err := s.db.QueryRow(
		`SELECT district, sent_to_tg FROM leads WHERE fingerprint='abcdef0123456789'`,
	).Scan(&leadDistrict, &sentToTg); err != nil {
		t.Fatalf("select leads: %v", err)
	}
	if leadDistrict != "" {
		t.Errorf("leads.district = %q, ожидалось '' (R10)", leadDistrict)
	}
	if sentToTg != 0 {
		t.Errorf("leads.sent_to_tg = %d, ожидалось 0 (R11)", sentToTg)
	}
}
