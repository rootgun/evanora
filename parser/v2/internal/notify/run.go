// Запуск нотификатора (вехи M3–M4 плана «Доставка лидов в Telegram»):
// конфиг → read-only очередь → notifier.db → выборка → zip → Telegram.
// Порядок §7.4: документ, затем сообщение; sent помечается только после
// успеха обоих. При сбое лид не помечается — следующий запуск повторит.
package notify

import (
	"context"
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

// runFinished — статус завершённого прогона в runs (store.Run.Status).
const runFinished = "finished"

// Options — параметры запуска нотификатора. Sender обязателен без DryRun:
// в dry-run отправка не выполняется и Sender равен nil.
type Options struct {
	ConfigPath string
	StatePath  string
	OutDir     string
	Limit      int
	DryRun     bool
	Sender     Sender
	Now        func() time.Time
}

// Run — один запуск нотификатора: собрать zip-партию, отправить документ и
// сообщение в Telegram, отметить лидов sent. При DryRun zip собирается в
// OutDir и печатается путь со slug'ами, а текст алерта (если он был бы
// отправлен) печатается вместо отправки; notifier.db не меняется.
func Run(opts Options) error {
	if opts.ConfigPath == "" {
		return errors.New("notify: не задан путь к конфигу")
	}
	if opts.StatePath == "" {
		return errors.New("notify: не задан путь к notifier.db")
	}
	if !opts.DryRun && opts.Sender == nil {
		return errors.New("notify: не задан отправитель Telegram (без -dry-run нужен Sender)")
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

	run, found, err := db.LastRun()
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
	remaining := len(candidates) - len(picked)

	// Коллизия slug — ошибка сборки до записи файлов и отправок (m3-minor-2).
	if err := ensureUniqueSlugs(picked); err != nil {
		return err
	}

	if opts.DryRun {
		batch, err := BuildBatch(opts.OutDir, picked, remaining, run, cfg.City, now())
		if err != nil {
			return err
		}
		fmt.Printf("dry-run: zip %s\n", batch.ZipPath)
		for _, l := range picked {
			fmt.Printf("  %s\n", batch.Slugs[l.Fingerprint])
		}
		// R25: вместо отправки печатаем ровно тот алерт, который ушёл бы.
		alertText, _, err := queueAlert(db, run, found, picked)
		if err != nil {
			return err
		}
		if alertText != "" {
			fmt.Printf("dry-run: алерт (не отправлен):\n%s\n", Alert(alertText))
		}
		return nil
	}

	// Алерт (R8, §7.6): прогонов нет или очередь пуста — одно сообщение
	// вместо дайджеста.
	alertText, newLeads, err := queueAlert(db, run, found, picked)
	if err != nil {
		return err
	}
	if alertText != "" {
		return sendAlert(opts.Sender, alertText)
	}

	batch, err := BuildBatch(opts.OutDir, picked, remaining, run, cfg.City, now())
	if err != nil {
		return err
	}

	// §7.4: сначала документ, затем сообщение.
	caption := fmt.Sprintf("Лиды: %d", len(picked))
	documentID, err := opts.Sender.SendDocument(context.Background(), batch.ZipPath, caption)
	if err != nil {
		return fmt.Errorf("notify: документ не отправлен: %w", err)
	}
	text := digest(picked, batch.Slugs, remaining, run, digestExtras{
		noNew:   runFinishedClean(run) && newLeads == 0,
		archive: filepath.Base(batch.ZipPath),
	})
	messageID, err := opts.Sender.SendMessage(context.Background(), text)
	if err != nil {
		return fmt.Errorf("notify: сообщение не отправлено: %w", err)
	}

	// Оба шага прошли — только теперь отмечаем отправку.
	at := now()
	entries := make([]Sent, 0, len(picked))
	for _, l := range picked {
		entries = append(entries, Sent{
			Fingerprint: l.Fingerprint,
			LeadID:      l.ID,
			BatchID:     batch.ID,
			SentAt:      at,
			MessageID:   messageID,
			DocumentID:  documentID,
		})
	}
	if err := state.MarkSent(entries); err != nil {
		return err
	}
	return nil
}

// queueAlert — текст алерта, который был бы отправлен при текущем состоянии
// очереди, и число новых лидов после последнего прогона (§7.6, R8). Пустой
// текст — алерта нет. В dry-run текст печатается вместо отправки (R21/R25).
func queueAlert(db *store.Store, run *store.Run, found bool, picked []store.Lead) (text string, newLeads int, err error) {
	// Прогонов ещё не было — алерт (R8): даже если очередь не пуста.
	if !found {
		return "парсер ещё не запускался", 0, nil
	}
	if runFinishedClean(run) {
		newLeads, err = db.CountLeadsCreatedAfter(run.StartedAt)
		if err != nil {
			return "", 0, fmt.Errorf("notify: новые лиды: %w", err)
		}
	}
	// Очередь пуста — одно сообщение-алерт, без пустого дайджеста (§7.6).
	if len(picked) == 0 {
		return emptyQueueText(run, newLeads), newLeads, nil
	}
	return "", newLeads, nil
}

// sendAlert отправляет сообщение-алерт в Telegram.
func sendAlert(s Sender, text string) error {
	if _, err := s.SendMessage(context.Background(), Alert(text)); err != nil {
		return fmt.Errorf("notify: алерт не отправлен: %w", err)
	}
	return nil
}

// emptyQueueText — причина пустой очереди для алерта (§7.6): упавший
// прогон, ноль новых лидов или обычная пустая очередь.
func emptyQueueText(run *store.Run, newLeads int) string {
	switch {
	case runFailed(run):
		return "последний прогон упал: " + run.Error
	case runFinishedClean(run) && newLeads == 0:
		return "прогон не дал новых лидов"
	default:
		return "очередь пуста: неотправленных подходящих лидов нет"
	}
}

// runFinishedClean — последний прогон завершён без ошибки.
func runFinishedClean(run *store.Run) bool {
	return run != nil && run.Status == runFinished && run.Error == ""
}

// ensureUniqueSlugs — страховка от коллизии slug (m3-minor-2): Slug берёт
// первые 8 hex fingerprint, у двух лидов с одинаковым именем и префиксом
// fingerprint совпало бы имя leads/<slug>.json, и zip молча потерял бы
// карточку. Выбрана ошибка сборки: суффикс-2 пришлось бы проводить через
// batch.go (вне вехи M4) и через Batch.Slugs, иначе карточка ссылалась бы
// на несуществующий файл. Повтор на следующем запуске — пока данные не
// исправлены.
func ensureUniqueSlugs(leads []store.Lead) error {
	used := make(map[string]string, len(leads))
	for _, l := range leads {
		slug := Slug(l)
		if fp, ok := used[slug]; ok {
			return fmt.Errorf("notify: коллизия slug %q у лидов %s и %s", slug, fp, l.Fingerprint)
		}
		used[slug] = l.Fingerprint
	}
	return nil
}
