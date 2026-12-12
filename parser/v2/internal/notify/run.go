// Запуск нотификатора (веха M3 плана «Доставка лидов в Telegram»):
// конфиг → read-only очередь → notifier.db → выборка → zip. Отправки в
// Telegram на этой вехе нет (M4); без -dry-run запуск завершается ошибкой,
// чтобы не создавать впечатление доставки.
package notify

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"evanora/parser/v2/internal/config"
	"evanora/parser/v2/internal/store"
)

// candidateLimit — сколько верхушки очереди читать (план M3, шаг 9:
// NotifyCandidates(500)); remaining считается по этому срезу (R7).
const candidateLimit = 500

// defaultLimit — размер партии по умолчанию (три лида, §7.2).
const defaultLimit = 3

// Options — параметры запуска нотификатора.
type Options struct {
	ConfigPath string
	StatePath  string
	OutDir     string
	Limit      int
	DryRun     bool
	Now        func() time.Time
}

// Run — один запуск нотификатора: собрать zip-партию из неотправленных
// лидов. При DryRun zip собирается в OutDir и печатается путь со slug'ами;
// notifier.db не меняется. Без DryRun на вехе M3 — ошибка (отправка в M4).
func Run(opts Options) error {
	if opts.ConfigPath == "" {
		return errors.New("notify: не задан путь к конфигу")
	}
	if opts.StatePath == "" {
		return errors.New("notify: не задан путь к notifier.db")
	}
	if !opts.DryRun {
		return errors.New("notify: отправка в Telegram появится в вехе M4; используйте -dry-run")
	}
	now := time.Now
	if opts.Now != nil {
		now = opts.Now
	}
	if opts.Limit <= 0 {
		opts.Limit = defaultLimit
	}
	if opts.OutDir == "" {
		opts.OutDir = filepath.Join(filepath.Dir(opts.StatePath), "batches")
	}

	cfg, _, err := config.Load(opts.ConfigPath)
	if err != nil {
		return err
	}

	db, err := store.OpenReadOnly(cfg.Storage.DB)
	if err != nil {
		return fmt.Errorf("notify: БД парсера: %w", err)
	}
	defer db.Close()

	state, err := OpenState(opts.StatePath)
	if err != nil {
		return err
	}
	defer state.Close()

	run, _, err := db.LastRun()
	if err != nil {
		return fmt.Errorf("notify: последний прогон: %w", err)
	}
	candidates, err := db.NotifyCandidates(candidateLimit)
	if err != nil {
		return err
	}
	sent, err := state.SentSet()
	if err != nil {
		return err
	}
	picked := Pick(candidates, sent, opts.Limit)

	batch, err := BuildBatch(opts.OutDir, picked, len(candidates)-len(picked), run, cfg.City, now())
	if err != nil {
		return err
	}

	fmt.Printf("dry-run: zip %s\n", batch.ZipPath)
	for _, l := range picked {
		fmt.Printf("  %s\n", batch.Slugs[l.Fingerprint])
	}
	return nil
}
