// Очередь прогонов/джобов (Ф3, Task 8): runs/jobs API по контракту плана.
// Схема таблиц — schema.go (не меняется); семантика состояний и SQL —
// SQL v1 по docs/RECON §1. Однопроцессный воркер пайплайна Ф6: гонок
// на claim нет (см. ClaimNextJob).
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Константы состояний/видов (значения — ФАКТ v1, RECON §1).
const (
	KindList   = "list"
	KindDetail = "detail"

	StatePending = "pending"
	StateRunning = "running"
	StateDone    = "done"
	StateFailed  = "failed"
)

// Run — строка runs (§8): прогон парсинга по городу.
type Run struct {
	ID              int64
	City            string
	Status          string // running | finished
	DetailsPrepared bool
	StartedAt       time.Time
	FinishedAt      *time.Time // nil, пока прогон не закрыт
	Error           string     // пусто при успехе
}

// Job — строка jobs (§8): единица работы очереди (list- или detail-джоб).
type Job struct {
	ID        int64
	RunID     int64
	Kind      string // KindList | KindDetail
	Source    string
	Ref       string
	Payload   string // JSON-строка; пустой при вставке → '{}'
	State     string // StatePending | StateRunning | StateDone | StateFailed
	Attempts  int
	Error     string // пусто, если ошибки нет (в БД NULL)
	UpdatedAt time.Time
}

// runScan сканирует строку runs (без WHERE): колонки в порядке запроса.
func runScan(row *sql.Row) (*Run, bool, error) {
	var r Run
	var detailsPrepared int
	var startedAt string
	var finishedAt, errMsg sql.NullString
	err := row.Scan(&r.ID, &r.City, &r.Status, &detailsPrepared, &startedAt, &finishedAt, &errMsg)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("scan runs: %w", err)
	}
	r.DetailsPrepared = detailsPrepared != 0
	if r.StartedAt, err = parseTime(startedAt); err != nil {
		return nil, false, fmt.Errorf("runs.started_at: %w", err)
	}
	if finishedAt.Valid {
		t, err := parseTime(finishedAt.String)
		if err != nil {
			return nil, false, fmt.Errorf("runs.finished_at: %w", err)
		}
		r.FinishedAt = &t
	}
	r.Error = errMsg.String
	return &r, true, nil
}

const runColumns = `id, city, status, details_prepared, started_at, finished_at, error`

// CreateRun создаёт новый прогон: status='running', started_at=now.
// Возвращает id прогона.
func (s *Store) CreateRun(city string) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO runs (city, status, started_at) VALUES (?, 'running', ?)`,
		city, formatTime(time.Now()),
	)
	if err != nil {
		return 0, fmt.Errorf("insert runs: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("runs.LastInsertId: %w", err)
	}
	return id, nil
}

// FinishRun закрывает прогон: status='finished', finished_at=now,
// error=errMsg (пусто при успехе).
func (s *Store) FinishRun(runID int64, errMsg string) error {
	const q = `UPDATE runs SET status = 'finished', finished_at = ?, error = ? WHERE id = ?`
	if _, err := s.db.Exec(q, formatTime(time.Now()), errMsg, runID); err != nil {
		return fmt.Errorf("finish run %d: %w", runID, err)
	}
	return nil
}

// Run возвращает прогон по id; found=false, если такого нет.
func (s *Store) Run(runID int64) (*Run, bool, error) {
	row := s.db.QueryRow(`SELECT `+runColumns+` FROM runs WHERE id = ?`, runID)
	return runScan(row)
}

// LastRun возвращает самый новый прогон (максимальный id);
// found=false, если прогонов ещё нет. Для CLI status без -run (R8).
func (s *Store) LastRun() (*Run, bool, error) {
	row := s.db.QueryRow(`SELECT ` + runColumns + ` FROM runs ORDER BY id DESC LIMIT 1`)
	return runScan(row)
}

// MarkDetailsPrepared отмечает прогон: runs.details_prepared=1 (RECON §1).
func (s *Store) MarkDetailsPrepared(runID int64) error {
	const q = `UPDATE runs SET details_prepared = 1 WHERE id = ?`
	if _, err := s.db.Exec(q, runID); err != nil {
		return fmt.Errorf("mark details_prepared run %d: %w", runID, err)
	}
	return nil
}

// EnqueueJobs ставит джобы в очередь: INSERT OR IGNORE по
// UNIQUE(run_id,kind,source,ref). Caller задаёт в Job только
// Kind/Source/Ref/Payload: RunID берётся от аргумента, State='pending',
// Attempts=0, error не пишется (NULL); пустой Payload → '{}'.
// Возвращает число реально вставленных строк (повторный вызов с теми же
// джобами даёт 0 — идемпотентность).
func (s *Store) EnqueueJobs(runID int64, js []Job) (inserted int, err error) {
	const q = `INSERT OR IGNORE INTO jobs (run_id, kind, source, ref, payload, state, attempts)
		VALUES (?, ?, ?, ?, ?, ?, 0)`
	for _, j := range js {
		payload := j.Payload
		if payload == "" {
			payload = "{}"
		}
		res, err := s.db.Exec(q, runID, j.Kind, j.Source, j.Ref, payload, StatePending)
		if err != nil {
			return inserted, fmt.Errorf("insert job %s/%s/%s: %w", j.Kind, j.Source, j.Ref, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return inserted, fmt.Errorf("job %s/%s/%s RowsAffected: %w", j.Kind, j.Source, j.Ref, err)
		}
		inserted += int(n)
	}
	return inserted, nil
}

// jobScan сканирует строку jobs; error NULL → пустая строка.
func jobScan(scan func(dest ...any) error) (*Job, error) {
	var j Job
	var errMsg, updatedAt sql.NullString
	err := scan(&j.ID, &j.RunID, &j.Kind, &j.Source, &j.Ref, &j.Payload, &j.State, &j.Attempts, &errMsg, &updatedAt)
	if err != nil {
		return nil, err
	}
	j.Error = errMsg.String
	if updatedAt.Valid {
		if j.UpdatedAt, err = parseTime(updatedAt.String); err != nil {
			return nil, fmt.Errorf("jobs.updated_at: %w", err)
		}
	}
	return &j, nil
}

const jobColumns = `id, run_id, kind, source, ref, payload, state, attempts, error, updated_at`

// ClaimNextJob берёт первый pending-джоб прогона по idx_jobs_claim
// (ORDER BY id) и переводит его в 'running': attempts=attempts+1,
// updated_at=now (SQL v1, RECON §1). Возвращает джоб уже в состоянии
// running; found=false, если pending нет.
//
// Однопроцессный воркер: SELECT-then-UPDATE без транзакции/гонок —
// между SELECT и UPDATE тот же процесс не может взять этот джоб второй
// раз (состояние меняет только этот воркер).
func (s *Store) ClaimNextJob(runID int64) (*Job, bool, error) {
	row := s.db.QueryRow(
		`SELECT `+jobColumns+` FROM jobs WHERE run_id = ? AND state = ? ORDER BY id LIMIT 1`,
		runID, StatePending,
	)
	j, err := jobScan(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("select pending job run %d: %w", runID, err)
	}
	const q = `UPDATE jobs SET state = 'running', attempts = attempts + 1, updated_at = ? WHERE id = ?`
	now := time.Now()
	if _, err := s.db.Exec(q, formatTime(now), j.ID); err != nil {
		return nil, false, fmt.Errorf("claim job %d: %w", j.ID, err)
	}
	j.State = StateRunning
	j.Attempts++
	j.UpdatedAt = now
	return j, true, nil
}

// FinishJob завершает джоб успешно: state='done', error=NULL,
// updated_at=now (SQL v1, RECON §1).
func (s *Store) FinishJob(jobID int64) error {
	const q = `UPDATE jobs SET state = 'done', error = NULL, updated_at = ? WHERE id = ?`
	if _, err := s.db.Exec(q, formatTime(time.Now()), jobID); err != nil {
		return fmt.Errorf("finish job %d: %w", jobID, err)
	}
	return nil
}

// FailJob помечает джоб проваленным: state='failed', error=msg,
// updated_at=now (SQL v1: отдельного fail-оператора в RECON §1 нет —
// таймстемп пишется как на claim/done).
func (s *Store) FailJob(jobID int64, msg string) error {
	const q = `UPDATE jobs SET state = 'failed', error = ?, updated_at = ? WHERE id = ?`
	if _, err := s.db.Exec(q, msg, formatTime(time.Now()), jobID); err != nil {
		return fmt.Errorf("fail job %d: %w", jobID, err)
	}
	return nil
}

// ResetRunningJobs возвращает зависшие running-джобы прогона в 'pending'
// для повторного claim (сброс после падения процесса, SQL v1, RECON §1):
// updated_at=now, attempts не сбрасывается.
func (s *Store) ResetRunningJobs(runID int64) error {
	const q = `UPDATE jobs SET state = 'pending', updated_at = ? WHERE run_id = ? AND state = 'running'`
	if _, err := s.db.Exec(q, formatTime(time.Now()), runID); err != nil {
		return fmt.Errorf("reset running jobs run %d: %w", runID, err)
	}
	return nil
}

// CountJobs возвращает число джобов прогона в состоянии state
// (pending/failed — для summary/status, R8).
func (s *Store) CountJobs(runID int64, state string) (int, error) {
	const q = `SELECT COUNT(*) FROM jobs WHERE run_id = ? AND state = ?`
	var n int
	if err := s.db.QueryRow(q, runID, state).Scan(&n); err != nil {
		return 0, fmt.Errorf("count jobs run %d state %s: %w", runID, state, err)
	}
	return n, nil
}
