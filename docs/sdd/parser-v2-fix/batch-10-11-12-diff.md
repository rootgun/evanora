## Commits
574f842 feat(v2): export ΓÇö ╨║╨╛╨╜╤é╤Ç╨░╨║╤é 24 ╨║╨╛╨╗╨╛╨╜╨╛╨║ ╨╕ status-JSON (R8)
b0b340e feat(v2): verify ΓÇö query/key ╨┐╨╛ R1/┬º11a (╤ü╨╡╤é╤î ΓÇö ╨ñ4)
efc9b75 feat(v2): sources ΓÇö URL-╤ê╨░╨▒╨╗╨╛╨╜╤ï v1 ╨╕ ╤ä╨╛╤Ç╨╝╨░╤é╤ï ╨┤╨╢╨╛╨▒╨╛╨▓ R6

## Stat
 parser/v2/internal/export/export.go              |  58 ++++++++++++
 parser/v2/internal/export/export_test.go         | 113 +++++++++++++++++++++++
 parser/v2/internal/sources/twogis/twogis.go      |  33 +++++++
 parser/v2/internal/sources/twogis/twogis_test.go |  43 +++++++++
 parser/v2/internal/sources/yandex/yandex.go      |  42 +++++++++
 parser/v2/internal/sources/yandex/yandex_test.go |  71 ++++++++++++++
 parser/v2/internal/verify/verify.go              |  57 ++++++++++++
 parser/v2/internal/verify/verify_test.go         | 103 +++++++++++++++++++++
 8 files changed, 520 insertions(+)

## Diff
diff --git a/parser/v2/internal/export/export.go b/parser/v2/internal/export/export.go
new file mode 100644
index 0000000..ff2c449
--- /dev/null
+++ b/parser/v2/internal/export/export.go
@@ -0,0 +1,58 @@
+// Package export — контракты выгрузок v2 (V2-SPEC §7, R8): единая шапка CSV,
+// состав файлов и структура JSON статуса CLI. Пакет чистый: только данные,
+// записи файлов (Ф2) и выборка строк из store.Lead здесь нет — Lead из
+// internal/store лишь источник значений колонок (22 колонки v1 + 2 новые).
+//
+// Кодировка UTF-8, LF, разделитель «;» (§7); форматы значений — RECON §9.
+package export
+
+// CSVHeader — единая шапка всех 7 CSV выгрузок лидов (§7): 22 колонки v1
+// (RECON §9, дословно) + 2 новые в конец (last_review_at, branch_count).
+var CSVHeader = []string{
+	"name", "niche", "categories", "address", "district", "phone",
+	"socials", "bookings", "rating", "reviews", "tier", "why",
+	"site_yandex", "site_2gis", "yandex_url", "2gis_url",
+	"confidence", "score", "value", "kind", "solvency", "solvency_why",
+	"last_review_at", "branch_count",
+}
+
+// FileNames — состав файлов экспорта (§7), 13 штук; в summary.json попадает
+// как files относительно storage.export_dir (R7).
+var FileNames = []string{
+	"leads.csv", "tier_a.csv", "tier_b.csv", "tier_c.csv",
+	"single_source.csv", "incomplete.csv", "all_leads.csv",
+	"errors.csv", "ambiguous.csv",
+	"leads.json", "leads.jsonl", "site_briefs.jsonl", "summary.json",
+}
+
+// Status — JSON-вывод `scraper2 status` (R8, V2-SPEC §11). Порядок ключей —
+// по образцу summary.json; files в статус НЕ входит (R7/R8). finished_at —
+// null, пока прогон идёт.
+type Status struct {
+	City       string  `json:"city"`
+	Status     string  `json:"status"`
+	StartedAt  string  `json:"started_at"`
+	FinishedAt *string `json:"finished_at"` // null если идёт
+	Stats      Stats   `json:"stats"`
+}
+
+// Stats — сводка прогона: блок summary.json (§7) + счётчики проверок
+// site_checks/social_checks (только в статусе, в summary.json не входят).
+// Порядок полей — как в §11; sent_tg всегда 0 (R11, поле для совместимости).
+type Stats struct {
+	Orgs         int            `json:"orgs"`
+	OrgsYandex   int            `json:"orgs_yandex"`
+	Orgs2gis     int            `json:"orgs_2gis"`
+	Details      int            `json:"details"`
+	Leads        int            `json:"leads"`
+	Incomplete   int            `json:"incomplete"`
+	Single       int            `json:"single"`
+	TierA        int            `json:"tier_a"`
+	TierB        int            `json:"tier_b"`
+	TierC        int            `json:"tier_c"`
+	SentTg       int            `json:"sent_tg"` // всегда 0 (R11)
+	PendingJobs  int            `json:"pending_jobs"`
+	FailedJobs   int            `json:"failed_jobs"`
+	SiteChecks   map[string]int `json:"site_checks"`   // found/not_found/inconclusive/skipped
+	SocialChecks map[string]int `json:"social_checks"` // alive/dead/unchecked
+}
diff --git a/parser/v2/internal/export/export_test.go b/parser/v2/internal/export/export_test.go
new file mode 100644
index 0000000..a94fd57
--- /dev/null
+++ b/parser/v2/internal/export/export_test.go
@@ -0,0 +1,113 @@
+package export
+
+import (
+	"encoding/json"
+	"strings"
+	"testing"
+)
+
+// Эталонная шапка v1 (RECON §9, 22 колонки) вшита в тест независимой
+// строкой; эталонные файлы v1 в тестах НЕ читаются.
+const v1Header = "name;niche;categories;address;district;phone;socials;bookings;" +
+	"rating;reviews;tier;why;site_yandex;site_2gis;yandex_url;2gis_url;" +
+	"confidence;score;value;kind;solvency;solvency_why"
+
+// TestCSVHeader — контракт 24 колонок: 22 колонки v1 дословно (порядок и
+// написание — RECON §9), 2 новые в конец (V2-SPEC §7).
+func TestCSVHeader(t *testing.T) {
+	if len(CSVHeader) != 24 {
+		t.Fatalf("len(CSVHeader) = %d, ожидалось 24", len(CSVHeader))
+	}
+	if got := strings.Join(CSVHeader[0:22], ";"); got != v1Header {
+		t.Errorf("шапка v1 не совпадает с эталоном RECON §9:\n  %s\nожидалось:\n  %s", got, v1Header)
+	}
+	wantTail := []string{"last_review_at", "branch_count"}
+	for i, want := range wantTail {
+		if got := CSVHeader[22+i]; got != want {
+			t.Errorf("CSVHeader[%d] = %q, ожидалось %q", 22+i, got, want)
+		}
+	}
+}
+
+// TestFileNames — контракт состава файлов экспорта: 13 имён (V2-SPEC §7).
+func TestFileNames(t *testing.T) {
+	want := []string{
+		"leads.csv", "tier_a.csv", "tier_b.csv", "tier_c.csv",
+		"single_source.csv", "incomplete.csv", "all_leads.csv",
+		"errors.csv", "ambiguous.csv",
+		"leads.json", "leads.jsonl", "site_briefs.jsonl", "summary.json",
+	}
+	if len(FileNames) != len(want) {
+		t.Fatalf("len(FileNames) = %d, ожидалось %d", len(FileNames), len(want))
+	}
+	for i, name := range want {
+		if FileNames[i] != name {
+			t.Errorf("FileNames[%d] = %q, ожидалось %q", i, FileNames[i], name)
+		}
+	}
+}
+
+// TestStatusJSON — JSON статуса CLI (R8, V2-SPEC §11): ключи в snake_case,
+// порядок ключей — city, status, started_at, finished_at, stats; внутри stats
+// порядок по summary.json; finished_at — null при nil; sent_tg всегда 0.
+func TestStatusJSON(t *testing.T) {
+	finished := "2026-12-01T12:00:00Z"
+	st := Status{
+		City:       "kazan",
+		Status:     "finished",
+		StartedAt:  "2026-12-01T10:00:00Z",
+		FinishedAt: &finished,
+		Stats: Stats{
+			Orgs: 1, OrgsYandex: 2, Orgs2gis: 3, Details: 4, Leads: 5,
+			Incomplete: 6, Single: 7, TierA: 8, TierB: 9, TierC: 10,
+			SentTg: 0, PendingJobs: 11, FailedJobs: 12,
+			SiteChecks:   map[string]int{"found": 1, "not_found": 2, "inconclusive": 3, "skipped": 4},
+			SocialChecks: map[string]int{"alive": 1, "dead": 2, "unchecked": 3},
+		},
+	}
+	// Ключи map-ов json.Marshal сортирует лексикографически (детерминизм Go).
+	statsJSON := `{"orgs":1,"orgs_yandex":2,"orgs_2gis":3,"details":4,"leads":5,"incomplete":6,"single":7,"tier_a":8,"tier_b":9,"tier_c":10,"sent_tg":0,"pending_jobs":11,"failed_jobs":12,"site_checks":{"found":1,"inconclusive":3,"not_found":2,"skipped":4},"social_checks":{"alive":1,"dead":2,"unchecked":3}}`
+	want := `{"city":"kazan","status":"finished","started_at":"2026-12-01T10:00:00Z","finished_at":"2026-12-01T12:00:00Z","stats":` + statsJSON + `}`
+	b, err := json.Marshal(st)
+	if err != nil {
+		t.Fatalf("json.Marshal: %v", err)
+	}
+	if got := string(b); got != want {
+		t.Errorf("JSON статуса не совпадает с эталоном §11:\n  %s\nожидалось:\n  %s", got, want)
+	}
+}
+
+// TestStatusJSONZeroNil — нулевой Status: finished_at — null при nil,
+// присутствуют все обязательные ключи §11 (city, stats, site_checks,
+// social_checks), sent_tg — 0.
+func TestStatusJSONZeroNil(t *testing.T) {
+	b, err := json.Marshal(Status{})
+	if err != nil {
+		t.Fatalf("json.Marshal(Status{}): %v", err)
+	}
+	got := string(b)
+	for _, key := range []string{`"city":`, `"stats":`, `"site_checks":`, `"social_checks":`} {
+		if !strings.Contains(got, key) {
+			t.Errorf("JSON Status{} не содержит ключ %s: %s", key, got)
+		}
+	}
+	if !strings.Contains(got, `"sent_tg":0`) {
+		t.Errorf("JSON Status{} не содержит \"sent_tg\":0: %s", got)
+	}
+	if !strings.Contains(got, `"finished_at":null`) {
+		t.Errorf("JSON Status{} не содержит \"finished_at\":null при nil: %s", got)
+	}
+	// Порядок ключей верхнего уровня: city < status < started_at < finished_at < stats.
+	order := []string{`"city"`, `"status"`, `"started_at"`, `"finished_at"`, `"stats"`}
+	last := -1
+	for _, key := range order {
+		idx := strings.Index(got, key)
+		if idx < 0 {
+			t.Fatalf("JSON Status{} не содержит ключ %s: %s", key, got)
+		}
+		if idx < last {
+			t.Errorf("порядок ключей нарушен: %s после предыдущего: %s", key, got)
+		}
+		last = idx
+	}
+}
diff --git a/parser/v2/internal/sources/twogis/twogis.go b/parser/v2/internal/sources/twogis/twogis.go
new file mode 100644
index 0000000..eb40306
--- /dev/null
+++ b/parser/v2/internal/sources/twogis/twogis.go
@@ -0,0 +1,33 @@
+// Package twogis — источник 2ГИС v2: URL-шаблоны списка и карточки.
+// Пакет чистый: только сборка строк, сети (fetch, Ф4) и парсинг HTML
+// (ParseList/ParseDetail, Ф3) здесь нет.
+//
+// Шаблоны — ФАКТ v1 (V2-SPEC §2, RECON §4):
+//
+//	list   https://2gis.ru/{city_slug}/search/{rubric} (+/page/{n} при n>1)
+//	detail https://2gis.ru/{city_slug}/firm/{source_id}
+//
+// Кодирование rubric — url.QueryEscape (выбор v2; в эталоне v1 запросы уже
+// приходят в URL-encoded виде, escape-набор совместим). Районов у 2ГИС нет —
+// только базовые рубрики (R6).
+package twogis
+
+import (
+	"net/url"
+	"strconv"
+)
+
+// ListURL собирает URL страницы списка: суффикс `/page/{n}` добавляется
+// только при page > 1 (RECON §4).
+func ListURL(citySlug, rubric string, page int) string {
+	u := "https://2gis.ru/" + citySlug + "/search/" + url.QueryEscape(rubric)
+	if page > 1 {
+		u += "/page/" + strconv.Itoa(page)
+	}
+	return u
+}
+
+// DetailURL собирает URL карточки организации по source_id (RECON §4).
+func DetailURL(citySlug, sourceID string) string {
+	return "https://2gis.ru/" + citySlug + "/firm/" + sourceID
+}
diff --git a/parser/v2/internal/sources/twogis/twogis_test.go b/parser/v2/internal/sources/twogis/twogis_test.go
new file mode 100644
index 0000000..47b15d3
--- /dev/null
+++ b/parser/v2/internal/sources/twogis/twogis_test.go
@@ -0,0 +1,43 @@
+package twogis
+
+import "testing"
+
+// Эталонные строки — ФАКТ v1 (V2-SPEC §2, RECON §4), вшиты в тест
+// независимо от реализации; эталонные файлы v1 в тестах не читаются.
+// %D0%B1%D0%B0... — «барбершоп» в url.QueryEscape (выбор v2 кодирования).
+
+// TestListURL — шаблон списка `https://2gis.ru/{city}/search/{rubric}`,
+// суффикс `/page/{n}` только при page > 1.
+func TestListURL(t *testing.T) {
+	cases := []struct {
+		name             string
+		citySlug, rubric string
+		page             int
+		want             string
+	}{
+		{"страница 1 — без суффикса /page", "kazan", "барбершоп", 1,
+			"https://2gis.ru/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF"},
+		{"страница 0 — как первая, без суффикса", "kazan", "барбершоп", 0,
+			"https://2gis.ru/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF"},
+		{"страница 2 — суффикс /page/2", "kazan", "барбершоп", 2,
+			"https://2gis.ru/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF/page/2"},
+		{"страница 80 — капа max_pages эталона", "kazan", "salon", 80,
+			"https://2gis.ru/kazan/search/salon/page/80"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := ListURL(c.citySlug, c.rubric, c.page); got != c.want {
+				t.Errorf("ListURL(%q, %q, %d) =\n  %s\nожидалось:\n  %s",
+					c.citySlug, c.rubric, c.page, got, c.want)
+			}
+		})
+	}
+}
+
+// TestDetailURL — шаблон карточки `https://2gis.ru/{city}/firm/{id}` (RECON §4).
+func TestDetailURL(t *testing.T) {
+	const want = "https://2gis.ru/kazan/firm/1234567890"
+	if got := DetailURL("kazan", "1234567890"); got != want {
+		t.Errorf("DetailURL(%q, %q) = %s, ожидалось %s", "kazan", "1234567890", got, want)
+	}
+}
diff --git a/parser/v2/internal/sources/yandex/yandex.go b/parser/v2/internal/sources/yandex/yandex.go
new file mode 100644
index 0000000..687fe41
--- /dev/null
+++ b/parser/v2/internal/sources/yandex/yandex.go
@@ -0,0 +1,42 @@
+// Package yandex — источник Яндекс.Карты v2: URL-шаблоны и форматы джобов.
+// Пакет чистый: только сборка строк, сети (fetch, Ф4) и парсинг HTML
+// (ParseList/ParseDetail, Ф3) здесь нет.
+//
+// Шаблоны — ФАКТ v1 (V2-SPEC §2, RECON §4):
+//
+//	list   https://yandex.ru/maps/{region}/{city_slug}/search/{query}/?page={n}
+//	detail https://yandex.ru/maps/org/{slug}/{id}/
+//
+// Кодирование query — url.QueryEscape (выбор v2; в эталоне v1 запросы уже
+// приходят в URL-encoded виде, escape-набор совместим). Районные джобы (R6):
+// район входит только в query, в orgs/leads не пишется (R10).
+package yandex
+
+import (
+	"net/url"
+	"strconv"
+)
+
+// ListURL собирает URL страницы списка по шаблону v1: query кодируется
+// url.QueryEscape, параметр page присутствует всегда (включая 1).
+func ListURL(region, citySlug, query string, page int) string {
+	return "https://yandex.ru/maps/" + region + "/" + citySlug +
+		"/search/" + url.QueryEscape(query) + "/?page=" + strconv.Itoa(page)
+}
+
+// ListJobRef возвращает reference джоба списка (R6: базовые и районные джобы):
+// query пуст → "rubric#page", иначе "rubric@query#page". В ref query не
+// кодируется — это внутренняя строка jobs.ref, а не URL.
+func ListJobRef(rubric string, query string, page int) string {
+	ref := rubric
+	if query != "" {
+		ref += "@" + query
+	}
+	return ref + "#" + strconv.Itoa(page)
+}
+
+// DetailURL собирает URL карточки организации (RECON §4: card_url
+// начинается с /maps/org/ — шаблон вшит).
+func DetailURL(slug, id string) string {
+	return "https://yandex.ru/maps/org/" + slug + "/" + id + "/"
+}
diff --git a/parser/v2/internal/sources/yandex/yandex_test.go b/parser/v2/internal/sources/yandex/yandex_test.go
new file mode 100644
index 0000000..633ff35
--- /dev/null
+++ b/parser/v2/internal/sources/yandex/yandex_test.go
@@ -0,0 +1,71 @@
+package yandex
+
+import "testing"
+
+// Эталонные строки — ФАКТ v1 (V2-SPEC §2, RECON §4), вшиты в тест
+// независимо от реализации; эталонные файлы v1 в тестах не читаются.
+// %D0%B1%D0%B0... — «барбершоп» в url.QueryEscape (выбор v2 кодирования).
+
+// TestListURL — шаблон списка `https://yandex.ru/maps/{region}/{city}/
+// search/{query}/?page={n}` (RECON §4): query кодируется QueryEscape,
+// page присутствует всегда.
+func TestListURL(t *testing.T) {
+	cases := []struct {
+		name             string
+		region, citySlug string
+		query            string
+		page             int
+		want             string
+	}{
+		{"страница 2 — эталон брифа", "43", "kazan", "барбершоп", 2,
+			"https://yandex.ru/maps/43/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF/?page=2"},
+		{"страница 1 — page присутствует всегда", "43", "kazan", "барбершоп", 1,
+			"https://yandex.ru/maps/43/kazan/search/%D0%B1%D0%B0%D1%80%D0%B1%D0%B5%D1%80%D1%88%D0%BE%D0%BF/?page=1"},
+		{"другой регион и город", "51", "makhachkala", "salon", 3,
+			"https://yandex.ru/maps/51/makhachkala/search/salon/?page=3"},
+		{"пробел в запросе", "43", "kazan", "парикмахерские Вахитовский", 1,
+			"https://yandex.ru/maps/43/kazan/search/%D0%BF%D0%B0%D1%80%D0%B8%D0%BA%D0%BC%D0%B0%D1%85%D0%B5%D1%80%D1%81%D0%BA%D0%B8%D0%B5+%D0%92%D0%B0%D1%85%D0%B8%D1%82%D0%BE%D0%B2%D1%81%D0%BA%D0%B8%D0%B9/?page=1"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := ListURL(c.region, c.citySlug, c.query, c.page); got != c.want {
+				t.Errorf("ListURL(%q, %q, %q, %d) =\n  %s\nожидалось:\n  %s",
+					c.region, c.citySlug, c.query, c.page, got, c.want)
+			}
+		})
+	}
+}
+
+// TestDetailURL — шаблон карточки `https://yandex.ru/maps/org/{slug}/{id}/`
+// (RECON §4, card_url): ведущий слэш в конце — часть шаблона.
+func TestDetailURL(t *testing.T) {
+	const want = "https://yandex.ru/maps/org/izumrud/941756377/"
+	if got := DetailURL("izumrud", "941756377"); got != want {
+		t.Errorf("DetailURL(%q, %q) = %s, ожидалось %s", "izumrud", "941756377", got, want)
+	}
+}
+
+// TestListJobRef — форматы джобов R6: базовые и районные джобы.
+// query пуст → `rubric#page`, иначе `rubric@query#page` (R6).
+func TestListJobRef(t *testing.T) {
+	cases := []struct {
+		name   string
+		rubric string
+		query  string
+		page   int
+		want   string
+	}{
+		{"базовый джоб — без query", "парикмахерские", "", 3, "парикмахерские#3"},
+		{"районный джоб — query через @", "парикмахерские", "парикмахерские Вахитовский", 3,
+			"парикмахерские@парикмахерские Вахитовский#3"},
+		{"страница 1", "барбершоп", "", 1, "барбершоп#1"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := ListJobRef(c.rubric, c.query, c.page); got != c.want {
+				t.Errorf("ListJobRef(%q, %q, %d) = %q, ожидалось %q",
+					c.rubric, c.query, c.page, got, c.want)
+			}
+		})
+	}
+}
diff --git a/parser/v2/internal/verify/verify.go b/parser/v2/internal/verify/verify.go
new file mode 100644
index 0000000..f33fc08
--- /dev/null
+++ b/parser/v2/internal/verify/verify.go
@@ -0,0 +1,57 @@
+// Package verify — verify-фаза v2 (V2-SPEC §11a): построители query/key для
+// site_checks. Пакет чистый: сети (DDG Lite, живость socials — Ф4) здесь нет,
+// как и записи кэша (это store).
+//
+// Правила §11a/R1:
+//
+//	query = "{name} {+7 XXX XXX-XX-XX}" — телефон sortedPhones[0] лида;
+//	без телефона query = "{name}";
+//	key   = hex(sha256(query)[:16]) — 32 hex-символа.
+package verify
+
+import (
+	"crypto/sha256"
+	"encoding/hex"
+	"sort"
+)
+
+// Query собирает query site_checks по §11a: имя + телефон в формате
+// "+7 XXX XXX-XX-XX". Телефон — лексикографический минимум списка
+// (sortedPhones[0]; R4 — перестановка телефонов не меняет query;
+// normalize не нужен — список уже в "7XXXXXXXXXX"). Без телефонов —
+// только имя.
+func Query(name string, phones []string) string {
+	if len(phones) == 0 {
+		return name
+	}
+	sorted := make([]string, len(phones))
+	copy(sorted, phones)
+	sort.Strings(sorted)
+	if formatted := FormatPhone(sorted[0]); formatted != "" {
+		return name + " " + formatted
+	}
+	// Телефон есть, но не в формате 7XXXXXXXXXX — некуда форматировать;
+	// не оставляем хвостовой пробел, query остаётся по имени.
+	return name
+}
+
+// FormatPhone форматирует "7XXXXXXXXXX" в "+7 XXX XXX-XX-XX" (эталон RECON §1:
+// «+7 843 291-10-16»). Всё, что не 11 цифр с ведущей «7», — пустая строка.
+func FormatPhone(p string) string {
+	if len(p) != 11 || p[0] != '7' {
+		return ""
+	}
+	for i := 0; i < len(p); i++ {
+		if p[i] < '0' || p[i] > '9' {
+			return ""
+		}
+	}
+	return "+7 " + p[1:4] + " " + p[4:7] + "-" + p[7:9] + "-" + p[9:11]
+}
+
+// Key — ключ кэша site_checks (R1): hex(sha256(s)[:16]) — 32 hex-символа
+// в нижнем регистре. Стабилен по построению.
+func Key(s string) string {
+	sum := sha256.Sum256([]byte(s))
+	return hex.EncodeToString(sum[:16])
+}
diff --git a/parser/v2/internal/verify/verify_test.go b/parser/v2/internal/verify/verify_test.go
new file mode 100644
index 0000000..7595232
--- /dev/null
+++ b/parser/v2/internal/verify/verify_test.go
@@ -0,0 +1,103 @@
+package verify
+
+import (
+	"regexp"
+	"strings"
+	"testing"
+)
+
+// Эталонные строки — RECON §1 (site_checks.query) / V2-SPEC §11a, вшиты
+// в тест независимо от реализации; эталонная БД v1 не читается.
+
+// TestQuery — формат query `"{name} {+7 XXX XXX-XX-XX}"`: телефон —
+// лексикографический минимум списка (sortedPhones[0], R4/§11a), формат
+// FormatPhone; без телефона — только имя.
+func TestQuery(t *testing.T) {
+	cases := []struct {
+		name   string
+		title  string
+		phones []string
+		want   string
+	}{
+		{"эталон RECON §1", "Межрегиональный клинико-диагностический центр",
+			[]string{"78432911016", "78432911023", "78432911024"},
+			"Межрегиональный клинико-диагностический центр +7 843 291-10-16"},
+		{"перестановка телефонов не меняет минимум (R4)", "X",
+			[]string{"78432911024", "78432911016", "78432911023"},
+			"X +7 843 291-10-16"},
+		{"один телефон", "Salon", []string{"78432111111"}, "Salon +7 843 211-11-11"},
+		{"без телефона — только имя", "X", nil, "X"},
+		{"пустой список — только имя", "X", []string{}, "X"},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := Query(c.title, c.phones); got != c.want {
+				t.Errorf("Query(%q, %v) = %q, ожидалось %q", c.title, c.phones, got, c.want)
+			}
+		})
+	}
+}
+
+// TestFormatPhone — формат "7XXXXXXXXXX" → "+7 XXX XXX-XX-XX"; всё, что не
+// 11 цифр с ведущей «7», даёт пустую строку.
+func TestFormatPhone(t *testing.T) {
+	cases := []struct {
+		name string
+		in   string
+		want string
+	}{
+		{"эталон брифа", "78432911016", "+7 843 291-10-16"},
+		{"буквы — пусто", "abc", ""},
+		{"10 цифр — пусто", "7843291101", ""},
+		{"12 цифр — пусто", "784329110161", ""},
+		{"восьмёрка — пусто", "88432911016", ""},
+		{"пустая строка — пусто", "", ""},
+	}
+	for _, c := range cases {
+		t.Run(c.name, func(t *testing.T) {
+			if got := FormatPhone(c.in); got != c.want {
+				t.Errorf("FormatPhone(%q) = %q, ожидалось %q", c.in, got, c.want)
+			}
+		})
+	}
+}
+
+// Тестовые векторы SHA-256 (RFC 6234 / FIPS 180): etalon — hex(sha256(s)[:16]),
+// 32 hex-символа (R1). Значения вычислены независимо от реализации.
+var keyVectors = []struct {
+	in   string
+	want string
+}{
+	{"", "e3b0c44298fc1c149afbf4c8996fb924"},
+	{"a", "ca978112ca1bbdcafac231b39a23dc4d"},
+}
+
+// TestKey — длина 32 hex-символа, совпадение с векторами SHA-256,
+// стабильность (повторный вызов — тот же результат).
+func TestKey(t *testing.T) {
+	hexRe := regexp.MustCompile(`^[0-9a-f]{32}$`)
+	for _, v := range keyVectors {
+		got := Key(v.in)
+		if got != v.want {
+			t.Errorf("Key(%q) = %q, ожидалось %q", v.in, got, v.want)
+		}
+		if !hexRe.MatchString(got) {
+			t.Errorf("Key(%q) = %q — не 32 hex-символа", v.in, got)
+		}
+		if again := Key(v.in); again != got {
+			t.Errorf("Key(%q) нестабилен: %q и %q", v.in, got, again)
+		}
+	}
+	// Разные входы дают разные ключи.
+	if Key("") == Key("a") {
+		t.Error("Key(\"\") == Key(\"a\") — коллизия на разных входах")
+	}
+	// Кириллица тоже даёт 32 hex-символа.
+	if got := Key("Межрегиональный клинико-диагностический центр +7 843 291-10-16"); len(got) != 32 || !hexRe.MatchString(got) {
+		t.Errorf("Key(кириллица) = %q — не 32 hex-символа", got)
+	}
+	// Hex в нижнем регистре.
+	if got := Key("x"); got != strings.ToLower(got) {
+		t.Errorf("Key не в нижнем регистре hex: %q", got)
+	}
+}

