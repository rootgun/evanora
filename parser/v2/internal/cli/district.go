// district.go — фильтр района по координатам (решение человека
// 2026-12-04, живой факт Ф7: 3/15 сниппетов Вахитовского — подмес
// соседних районов Яндекса; district=” по R10, текстовой метки нет).
// При районном запросе (яндекс list-джоб с query после "@") сниппеты с
// координатами дальше district_radius_km от district_center
// отбрасываются: без recordRubric/UpsertOrg и без detail-джоба, строка
// — в rejected.csv (причина и расстояние). 2ГИС в списке без координат
// и базовые яндекс-джобы (query="") не фильтруются.
//
// rejected.csv — диагностический файл ВНЕ 13 файлов §7 и summary:
// WriteAll его не пишет и не удаляет; recompute/export не
// перегенерируют (отбраковки в БД не хранятся). Стиль записи — как у
// errors.csv: разделитель «;», LF, BOM при создании файла.
package cli

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"evanora/parser/v2/internal/normalize"
	"evanora/parser/v2/internal/store"
)

// rejectedBOM — U+FEFF в начале созданного rejected.csv (Excel видит
// UTF-8, стиль errors.csv/ambiguous.csv).
var rejectedBOM = []byte{0xEF, 0xBB, 0xBF}

// rejectedRow — строка rejected.csv: отбраковка фильтром района.
type rejectedRow struct {
	Source     string
	SourceID   string
	Name       string
	Lat        float64
	Lon        float64
	DistanceKm float64
	Reason     string
}

// districtReject — решение по сниппету районного запроса: nil — сниппет
// не отбраковывается; иначе готовая строка rejected.csv. Условия:
// фильтр включён (cfg.DistrictFilter), источник — Яндекс, запрос
// районный (query != ""), координаты есть (не (0,0) — семантика M6
// «координат нет»: гео не выдумываем, сниппет без координат проходит)
// и расстояние до центра больше радиуса.
func (p *pipeline) districtReject(job store.Job, query string, sn listSnippet) *rejectedRow {
	lat, lon, radiusKm, ok := p.a.cfg.DistrictFilter()
	if !ok || job.Source != sourceYandex || query == "" {
		return nil
	}
	if sn.org.Lat == 0 && sn.org.Lon == 0 {
		return nil
	}
	distKm := normalize.DistanceMeters(sn.org.Lat, sn.org.Lon, lat, lon) / 1000
	if distKm <= radiusKm {
		return nil
	}
	return &rejectedRow{
		Source:     job.Source,
		SourceID:   sn.sourceID,
		Name:       sn.org.Name,
		Lat:        sn.org.Lat,
		Lon:        sn.org.Lon,
		DistanceKm: distKm,
		Reason: fmt.Sprintf(
			"расстояние %.1f км от центра района больше радиуса %.1f км", distKm, radiusKm),
	}
}

// writeRejectedRow — append строки в rejected.csv каталога экспорта.
// Заголовок и BOM — при создании файла. Ошибка записи — ошибка джоба
// (AddError+FailJob, прогон продолжается) — каталог экспорта, который
// нельзя создать, позже сломал бы и WriteAll.
func (p *pipeline) writeRejectedRow(r rejectedRow) error {
	dir := p.a.cfg.Storage.ExportDir
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}
	path := filepath.Join(dir, "rejected.csv")
	_, statErr := os.Stat(path)
	fresh := errors.Is(statErr, fs.ErrNotExist)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()
	if fresh {
		if _, err := f.Write(rejectedBOM); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}
	w := csv.NewWriter(f)
	w.Comma = ';' // разделитель «;», стиль errors.csv
	if fresh {
		if err := w.Write([]string{"source", "source_id", "name", "lat", "lon", "distance_km", "reason"}); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}
	if err := w.Write([]string{
		r.Source, r.SourceID, r.Name,
		strconv.FormatFloat(r.Lat, 'f', -1, 64),
		strconv.FormatFloat(r.Lon, 'f', -1, 64),
		strconv.FormatFloat(r.DistanceKm, 'f', 2, 64),
		r.Reason,
	}); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
