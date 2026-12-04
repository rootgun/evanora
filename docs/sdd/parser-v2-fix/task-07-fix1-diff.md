## Commits
9d6b8ea test(v2): pin leads.solvency NOT NULL DEFAULT 0 (╤Ç╨╡╨▓╤î╤Ä Task 7)

## Stat
 parser/v2/internal/store/store_test.go | 57 ++++++++++++++++++++++++++++++++++
 1 file changed, 57 insertions(+)

## Diff
diff --git a/parser/v2/internal/store/store_test.go b/parser/v2/internal/store/store_test.go
index d906a72..08490b6 100644
--- a/parser/v2/internal/store/store_test.go
+++ b/parser/v2/internal/store/store_test.go
@@ -234,20 +234,77 @@ func TestUpsertLeadIdempotent(t *testing.T) {
 	if err := s.db.QueryRow(
 		`SELECT solvency FROM leads WHERE fingerprint='fedcba9876543210'`,
 	).Scan(&zero); err != nil {
 		t.Fatalf("select solvency: %v", err)
 	}
 	if !zero.Valid || zero.Float64 != 0 {
 		t.Errorf("solvency = %v, хочу 0 (NOT NULL DEFAULT 0)", zero)
 	}
 }
 
+// Схемный тест: пинит САМУ ДДЛ leads.solvency — NOT NULL DEFAULT 0 (§8).
+// API-тесты выше пишут solvency явным параметром и не задействуют DEFAULT,
+// поэтому требование брифа проверяется напрямую по pragma table_info
+// плюс сырой INSERT без колонки.
+func TestLeadsSolvencySchemaDefault(t *testing.T) {
+	s := openTemp(t)
+
+	// 1) PRAGMA table_info(leads): notnull=1, dflt_value='0'.
+	rows, err := s.db.Query(`PRAGMA table_info(leads)`)
+	if err != nil {
+		t.Fatalf("PRAGMA table_info(leads): %v", err)
+	}
+	defer rows.Close()
+	found := false
+	for rows.Next() {
+		var cid int
+		var name, typ string
+		var notNull, pk int
+		var dflt sql.NullString
+		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
+			t.Fatalf("scan table_info(leads): %v", err)
+		}
+		if name != "solvency" {
+			continue
+		}
+		found = true
+		if notNull != 1 {
+			t.Errorf("leads.solvency: notnull = %d, хочу 1 (NOT NULL)", notNull)
+		}
+		if !dflt.Valid || dflt.String != "0" {
+			t.Errorf("leads.solvency: dflt_value = %v, хочу '0'", dflt)
+		}
+	}
+	if err := rows.Err(); err != nil {
+		t.Fatalf("table_info(leads): %v", err)
+	}
+	if !found {
+		t.Fatalf("leads: колонка solvency не найдена")
+	}
+
+	// 2) Сырой INSERT без колонки solvency: значение из DEFAULT — ровно 0.
+	if _, err := s.db.Exec(
+		`INSERT INTO leads (fingerprint, run_id, kind, name) VALUES ('0000000000000001', 1, 'single', 'X')`,
+	); err != nil {
+		t.Fatalf("raw insert: %v", err)
+	}
+	var solvency sql.NullFloat64
+	if err := s.db.QueryRow(
+		`SELECT solvency FROM leads WHERE fingerprint='0000000000000001'`,
+	).Scan(&solvency); err != nil {
+		t.Fatalf("select solvency: %v", err)
+	}
+	if !solvency.Valid || solvency.Float64 != 0 {
+		t.Errorf("solvency по DEFAULT = %v, хочу 0 NOT NULL", solvency)
+	}
+}
+
 func TestUpsertMatchIdempotent(t *testing.T) {
 	s := openTemp(t)
 
 	m := Match{YandexOrgID: 10, TwogisOrgID: 20, Confidence: 0.98, Method: "phone", Status: "matched"}
 	if err := s.UpsertMatch(m); err != nil {
 		t.Fatalf("UpsertMatch 1: %v", err)
 	}
 	m.Confidence = 0.93
 	m.Method = "coords+name"
 	if err := s.UpsertMatch(m); err != nil {

