// Тесты экспортируемого API (веха M2 плана «Доставка лидов в Telegram»):
// писатели для нотификатора принимают io.Writer и пишут ровно те же байты,
// что файловые писатели экспорта (golden-тесты при этом не меняются).
package export

import (
	"bytes"
	"io"
	"path/filepath"
	"testing"

	"evanora/parser/v2/internal/store"
)

// TestExportWritersMatchFiles — байты WriteLeadsCSV/WriteLeadsJSONL/
// WriteBriefsJSONL в буфере равны байтам файловых обёрток writeLeadsCSV/
// writeLeadsJSONL/writeBriefs. Фикстуры лидов — fullLead и minimalLead из
// json_test.go (тот же пакет).
func TestExportWritersMatchFiles(t *testing.T) {
	const city = "Казань"
	leads := []store.Lead{fullLead, minimalLead}

	cases := []struct {
		name      string
		file      string
		writeBuf  func(io.Writer) error
		writeFile func(string) error
	}{
		{
			name:      "leads.csv",
			file:      "leads.csv",
			writeBuf:  func(w io.Writer) error { return WriteLeadsCSV(w, leads) },
			writeFile: func(path string) error { return writeLeadsCSV(path, leads) },
		},
		{
			name:      "leads.jsonl",
			file:      "leads.jsonl",
			writeBuf:  func(w io.Writer) error { return WriteLeadsJSONL(w, leads) },
			writeFile: func(path string) error { return writeLeadsJSONL(path, leads) },
		},
		{
			name:      "site_briefs.jsonl",
			file:      "site_briefs.jsonl",
			writeBuf:  func(w io.Writer) error { return WriteBriefsJSONL(w, leads, city) },
			writeFile: func(path string) error { return writeBriefs(path, leads, city) },
		},
	}

	dir := t.TempDir()
	for _, c := range cases {
		var buf bytes.Buffer
		if err := c.writeBuf(&buf); err != nil {
			t.Fatalf("%s: запись в буфер: %v", c.name, err)
		}
		path := filepath.Join(dir, c.file)
		if err := c.writeFile(path); err != nil {
			t.Fatalf("%s: запись в файл: %v", c.name, err)
		}
		want := readRaw(t, path)
		if !bytes.Equal(buf.Bytes(), want) {
			t.Errorf("%s: буфер (%d байт) и файл (%d байт) различаются",
				c.name, buf.Len(), len(want))
		}
	}
}
