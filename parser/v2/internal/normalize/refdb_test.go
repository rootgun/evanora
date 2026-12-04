package normalize

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// TestReferenceDBFingerprintParity сверяет формулы отпечатков с эталонной
// БД лидов (§12a/§12b/R4):
//
//   - v1-формула (FingerprintV1) должна совпадать с эталоном на всех строках,
//     первый телефон берётся «как есть» — до первой запятой phone (§12a);
//   - v2-канонизация R4 (Fingerprint) расходится с эталоном ровно на
//     49 строках — это многотелефонные записи (§12b);
//   - для многотелефонных записей ключ инвариантен к порядку телефонов
//     (R4: минимум по нормализованным номерам).
//
// БД задаётся переменной окружения PARSER_REF_DB, открывается read-only.
// Без переменной тест пропускается (эталон не часть репозитория).
func TestReferenceDBFingerprintParity(t *testing.T) {
	dbPath := os.Getenv("PARSER_REF_DB")
	if dbPath == "" {
		t.Skip("PARSER_REF_DB не задан")
	}

	dsn := "file:" + filepath.ToSlash(dbPath) + "?mode=ro"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("sql.Open(%q): %v", dsn, err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT name, address, phone, fingerprint FROM leads")
	if err != nil {
		t.Fatalf("запрос к эталонной БД: %v", err)
	}
	defer rows.Close()

	var (
		total, mismatchesV1, divergedV2, multi int
		firstMismatchesV1                      []string // диагностика: не больше 5
		firstDivergedV2                        []string
	)
	for rows.Next() {
		var name, address, phone, want string
		if err := rows.Scan(&name, &address, &phone, &want); err != nil {
			t.Fatalf("Scan: %v", err)
		}
		total++

		parts := strings.Split(phone, ",")
		first := parts[0] // v1: строка до первой запятой, как есть, без Trim (§12a)

		if got := FingerprintV1(name, address, first); got != want {
			mismatchesV1++
			if len(firstMismatchesV1) < 5 {
				firstMismatchesV1 = append(firstMismatchesV1,
					name+" | phone="+phone+" | эталон="+want+" | v1="+got)
			}
		}

		got2 := Fingerprint(name, address, parts)
		if got2 != want {
			divergedV2++
			if len(firstDivergedV2) < 5 {
				firstDivergedV2 = append(firstDivergedV2,
					name+" | phone="+phone+" | эталон="+want+" | v2="+got2)
			}
		}

		// Инвариант R4: перестановка телефонов не меняет ключ.
		if len(parts) >= 2 {
			multi++
			rev := make([]string, len(parts))
			for i, p := range parts {
				rev[len(parts)-1-i] = p
			}
			if got := Fingerprint(name, address, rev); got != got2 {
				t.Errorf("R4 нарушен на %q (phone=%q): reverse даёт %q, прямой порядок %q",
					name, phone, got, got2)
			}
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("итерация по эталонной БД: %v", err)
	}

	for _, m := range firstMismatchesV1 {
		t.Errorf("v1-расхождение: %s", m)
	}
	for _, m := range firstDivergedV2 {
		// 49 расхождений v2 — ожидаемое отклонение §12b/R4, не дефект:
		// диагностика в лог, падение — только по счётчику ниже.
		t.Logf("v2-расхождение: %s", m)
	}

	t.Logf("проверено %d, расхождений v1 %d, расхождений v2 %d, многотелефонных %d",
		total, mismatchesV1, divergedV2, multi)

	if total != 11528 {
		t.Fatalf("проверено %d строк, ожидалось 11528 — эталонная БД не та?", total)
	}
	if mismatchesV1 != 0 {
		t.Errorf("расхождений v1 %d, ожидалось 0 (§12a)", mismatchesV1)
	}
	if divergedV2 != 49 {
		t.Errorf("расхождений v2 %d, ожидалось 49 (§12b: многотелефонные записи)", divergedV2)
	}
}
