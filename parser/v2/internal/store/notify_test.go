// Тесты read-only выборки для нотификатора (веха M2 плана «Доставка лидов
// в Telegram»): OpenReadOnly открывает БД парсера только на чтение и не
// создаёт файл, NotifyCandidates отбирает очередь по признакам плана
// (телефон, tier A/B, сайта нет), CountLeadsCreatedAfter считает новые лиды.
// Только временные БД (t.TempDir()).
package store

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// TestNotifyCandidates — очередь нотификатора: из 5 лидов проходят только A
// и B с телефоном и без сайта (C — tier C, A с сайтом, B без телефона
// отсеиваются), порядок — score DESC.
func TestNotifyCandidates(t *testing.T) {
	// Пробел в пути — проверка DSN mode=ro на путях с пробелами.
	path := filepath.Join(t.TempDir(), "parser db.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	created := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	leads := []Lead{
		{
			RunID: 1, Kind: "single", Name: "A", Tier: "A", HasPhone: true,
			Score: 95, Fingerprint: "aaaaaaaaaaaaaaa1", CreatedAt: created,
		},
		{
			RunID: 1, Kind: "single", Name: "B", Tier: "B", HasPhone: true,
			Score: 90, Fingerprint: "bbbbbbbbbbbbbbb2", CreatedAt: created,
		},
		{
			// tier C — в очередь нотификатора не входит (R3).
			RunID: 1, Kind: "single", Name: "C", Tier: "C", HasPhone: true,
			Score: 99, Fingerprint: "ccccccccccccccc3", CreatedAt: created,
		},
		{
			// Свой сайт — уведомлять не о чем: выпадает по site_yandex=1.
			RunID: 1, Kind: "single", Name: "A с сайтом", Tier: "A", HasPhone: true,
			SiteYandex: true, Score: 98, Fingerprint: "aaaaaaaaaaaaaaa4", CreatedAt: created,
		},
		{
			// Без телефона — выпадает по has_phone=0.
			RunID: 1, Kind: "single", Name: "B без телефона", Tier: "B",
			Score: 97, Fingerprint: "bbbbbbbbbbbbbbb5", CreatedAt: created,
		},
	}
	for i, l := range leads {
		if err := s.UpsertLead(l); err != nil {
			t.Fatalf("UpsertLead %d: %v", i, err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	ro, err := OpenReadOnly(path)
	if err != nil {
		t.Fatalf("OpenReadOnly: %v", err)
	}
	defer ro.Close()

	got, err := ro.NotifyCandidates(10)
	if err != nil {
		t.Fatalf("NotifyCandidates: %v", err)
	}
	names := make([]string, 0, len(got))
	for _, l := range got {
		names = append(names, l.Name)
		if !l.HasPhone {
			t.Errorf("%s: has_phone = false в выборке", l.Name)
		}
		if l.SiteYandex || l.Site2gis {
			t.Errorf("%s: site_yandex/site_2gis в выборке", l.Name)
		}
	}
	if want := []string{"A", "B"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("NotifyCandidates = %v, хочу %v (tier A/B, телефон, без сайта; score DESC)", names, want)
	}
	if got[0].Score <= got[1].Score {
		t.Errorf("порядок не по score DESC: %v", []float64{got[0].Score, got[1].Score})
	}

	// LIMIT: с лимитом 1 — только лучший по score.
	top, err := ro.NotifyCandidates(1)
	if err != nil {
		t.Fatalf("NotifyCandidates(1): %v", err)
	}
	if len(top) != 1 || top[0].Name != "A" {
		t.Fatalf("NotifyCandidates(1) = %v, хочу одного A", top)
	}

	// БД открыта только на чтение: запись через неё обязана падать.
	if err := ro.UpsertLead(leads[0]); err == nil {
		t.Fatal("UpsertLead через OpenReadOnly прошёл — БД не read-only")
	}
}

// TestOpenReadOnlyMissing — несуществующий файл: ошибка, файл не создаётся
// (схема при чтении не пишется).
func TestOpenReadOnlyMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "no-such.db")
	ro, err := OpenReadOnly(path)
	if err == nil {
		ro.Close()
		t.Fatal("OpenReadOnly на несуществующем пути вернул nil-ошибку")
	}
	if ro != nil {
		t.Errorf("OpenReadOnly: store = %v при ошибке, хочу nil", ro)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Errorf("OpenReadOnly создал файл %s (stat: %v)", path, statErr)
	}
}

// TestCountLeadsCreatedAfter — новые лиды считаются по created_at >= t
// (граница включительная), независимо от tier/телефона.
func TestCountLeadsCreatedAfter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "parser.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	leads := []Lead{
		{RunID: 1, Kind: "single", Name: "старый", Tier: "A", Fingerprint: "aaaaaaaaaaaaaaa1", CreatedAt: base.Add(-time.Hour)},
		{RunID: 1, Kind: "single", Name: "на границе", Tier: "B", Fingerprint: "bbbbbbbbbbbbbbb2", CreatedAt: base},
		{RunID: 1, Kind: "single", Name: "новый", Tier: "C", Fingerprint: "ccccccccccccccc3", CreatedAt: base.Add(time.Hour)},
	}
	for i, l := range leads {
		if err := s.UpsertLead(l); err != nil {
			t.Fatalf("UpsertLead %d: %v", i, err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	ro, err := OpenReadOnly(path)
	if err != nil {
		t.Fatalf("OpenReadOnly: %v", err)
	}
	defer ro.Close()

	got, err := ro.CountLeadsCreatedAfter(base)
	if err != nil {
		t.Fatalf("CountLeadsCreatedAfter: %v", err)
	}
	if got != 2 {
		t.Errorf("CountLeadsCreatedAfter = %d, хочу 2 (created_at >= границы)", got)
	}
}
