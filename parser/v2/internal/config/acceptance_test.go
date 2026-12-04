package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestAcceptanceConfigLoads проверяет конфиг приёмки config.acceptance.yaml:
// урезанный прогон (2 района, 3 страницы, пороги как в основном конфиге,
// оба источника, verify до 100 проверок за прогон). Файл лежит рядом с
// config.yaml, путь строится так же — относительно каталога internal/config.
func TestAcceptanceConfigLoads(t *testing.T) {
	path := filepath.Join("..", "..", "config.acceptance.yaml")
	cfg, _, err := Load(path)
	if err != nil {
		t.Fatalf("Load(%q): %v", path, err)
	}

	// Районы: только два — Вахитовский и Приволжский.
	if len(cfg.Districts) != 2 {
		t.Fatalf("len(Districts) = %d, ожидалось 2", len(cfg.Districts))
	}
	if cfg.Districts[0] != "Вахитовский" || cfg.Districts[1] != "Приволжский" {
		t.Errorf("Districts = %v, ожидалось [Вахитовский Приволжский]", cfg.Districts)
	}

	// Фильтры: 3 страницы, пороги отзывов/рейтинга — как в основном конфиге.
	if cfg.Filters.MaxPages != 3 {
		t.Errorf("Filters.MaxPages = %d, ожидалось 3", cfg.Filters.MaxPages)
	}
	if cfg.Filters.MinReviews != 50 {
		t.Errorf("Filters.MinReviews = %d, ожидалось 50", cfg.Filters.MinReviews)
	}
	if cfg.Filters.MinRating != 4.0 {
		t.Errorf("Filters.MinRating = %v, ожидалось 4.0", cfg.Filters.MinRating)
	}

	// Оба источника включены.
	if !cfg.Sources.Yandex || !cfg.Sources.Twogis {
		t.Errorf("Sources = %+v, ожидались оба источника включёнными", cfg.Sources)
	}

	// Verify включён, до 100 проверок за прогон.
	if !cfg.Verify.Enabled || cfg.Verify.MaxPerRun != 100 {
		t.Errorf("Verify = %+v, ожидалось {Enabled:true MaxPerRun:100}", cfg.Verify)
	}

	// score_path резолвится Load относительно каталога конфига; итоговый
	// файл — репозиторный score.yaml — обязан существовать.
	if _, err := os.Stat(cfg.ScorePath); err != nil {
		t.Errorf("ScorePath %q недоступен: %v", cfg.ScorePath, err)
	}
}
