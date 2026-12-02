// Тесты очереди прогонов/джобов (Ф3, Task 8): runs/jobs API по контракту
// плана. Только временные БД (t.TempDir()), без сети; схема уже задана
// schema.go и здесь не проверяется повторно.
package store

import (
	"testing"
	"time"
)

// testJob — джоб для вставки; caller задаёт только Kind/Source/Ref/Payload.
func testJob(kind, source, ref, payload string) Job {
	return Job{Kind: kind, Source: source, Ref: ref, Payload: payload}
}

// setUpdatedAt записывает в jobs.updated_at фиксированное старое время —
// чтобы тест мог детерминированно проверить, что смена состояния
// (done/failed/reset) переписывает таймстемп.
func setUpdatedAt(t *testing.T, s *Store, jobID int64, ts string) {
	t.Helper()
	if _, err := s.db.Exec(`UPDATE jobs SET updated_at = ? WHERE id = ?`, ts, jobID); err != nil {
		t.Fatalf("UPDATE updated_at: %v", err)
	}
}

// updatedAt читает jobs.updated_at строки как RFC3339-время.
func updatedAt(t *testing.T, s *Store, jobID int64) time.Time {
	t.Helper()
	var raw string
	if err := s.db.QueryRow(`SELECT updated_at FROM jobs WHERE id = ?`, jobID).Scan(&raw); err != nil {
		t.Fatalf("SELECT updated_at: %v", err)
	}
	ts, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t.Fatalf("updated_at %q не RFC3339: %v", raw, err)
	}
	return ts
}

// TestCreateRunAndLastRun — кейс 1: CreateRun пишет running-прогон,
// LastRun возвращает самый новый (по id).
func TestCreateRunAndLastRun(t *testing.T) {
	s := openTemp(t)

	id1, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun(Казань): %v", err)
	}
	run, ok, err := s.Run(id1)
	if err != nil {
		t.Fatalf("Run(%d): %v", id1, err)
	}
	if !ok {
		t.Fatal("Run: прогон не найден")
	}
	if run.ID != id1 {
		t.Errorf("Run.ID = %d, want %d", run.ID, id1)
	}
	if run.City != "Казань" {
		t.Errorf("Run.City = %q, want Казань", run.City)
	}
	if run.Status != "running" {
		t.Errorf("Run.Status = %q, want running", run.Status)
	}
	if run.DetailsPrepared {
		t.Error("Run.DetailsPrepared = true, want false")
	}
	if run.StartedAt.IsZero() {
		t.Error("Run.StartedAt нулевое, want ненулевое")
	}
	if _, err := time.Parse(time.RFC3339, run.StartedAt.Format(time.RFC3339)); err != nil {
		t.Errorf("StartedAt не RFC3339: %v", err)
	}

	id2, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun №2: %v", err)
	}
	if id2 <= id1 {
		t.Fatalf("новый id = %d, want больше %d", id2, id1)
	}
	last, ok, err := s.LastRun()
	if err != nil {
		t.Fatalf("LastRun: %v", err)
	}
	if !ok {
		t.Fatal("LastRun: прогон не найден")
	}
	if last.ID != id2 {
		t.Errorf("LastRun().ID = %d, want %d", last.ID, id2)
	}
}

// TestEnqueueJobsIdempotent — кейс 2: вставка 2 джобов, повтор тех же —
// inserted 0 (UNIQUE(run_id,kind,source,ref)), в таблице по-прежнему 2.
func TestEnqueueJobsIdempotent(t *testing.T) {
	s := openTemp(t)
	runID, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	js := []Job{
		testJob(KindList, "yandex", "https://yandex.ru/maps/list/1", ""),
		testJob(KindDetail, "twogis", "https://2gis.ru/card/2", `{"page":2}`),
	}
	inserted, err := s.EnqueueJobs(runID, js)
	if err != nil {
		t.Fatalf("EnqueueJobs: %v", err)
	}
	if inserted != 2 {
		t.Fatalf("inserted = %d, want 2", inserted)
	}

	inserted, err = s.EnqueueJobs(runID, js)
	if err != nil {
		t.Fatalf("EnqueueJobs (повтор): %v", err)
	}
	if inserted != 0 {
		t.Errorf("повторный inserted = %d, want 0", inserted)
	}

	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM jobs WHERE run_id = ?`, runID).Scan(&n); err != nil {
		t.Fatalf("COUNT(jobs): %v", err)
	}
	if n != 2 {
		t.Errorf("COUNT(jobs) = %d, want 2", n)
	}
}

// TestClaimAndFinishJob — кейс 3: claim переводит в running с Attempts 1,
// FinishJob — в done; без pending ClaimNextJob даёт ok=false.
func TestClaimAndFinishJob(t *testing.T) {
	s := openTemp(t)
	runID, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	payload := `{"page":1}`
	if _, err := s.EnqueueJobs(runID, []Job{testJob(KindList, "yandex", "ref-1", payload)}); err != nil {
		t.Fatalf("EnqueueJobs: %v", err)
	}

	job, ok, err := s.ClaimNextJob(runID)
	if err != nil {
		t.Fatalf("ClaimNextJob: %v", err)
	}
	if !ok {
		t.Fatal("ClaimNextJob: ok = false, want true")
	}
	if job.State != StateRunning {
		t.Errorf("job.State = %q, want %q", job.State, StateRunning)
	}
	if job.Attempts != 1 {
		t.Errorf("job.Attempts = %d, want 1", job.Attempts)
	}
	if job.Payload != payload {
		t.Errorf("job.Payload = %q, want %q", job.Payload, payload)
	}
	if job.RunID != runID {
		t.Errorf("job.RunID = %d, want %d", job.RunID, runID)
	}
	if job.UpdatedAt.IsZero() {
		t.Error("job.UpdatedAt нулевое, want ненулевое")
	}

	// FinishJob переписывает updated_at (SQL v1: updated_at=? на done).
	const fake = "2000-01-01T00:00:00Z"
	setUpdatedAt(t, s, job.ID, fake)
	if err := s.FinishJob(job.ID); err != nil {
		t.Fatalf("FinishJob: %v", err)
	}
	if ts := updatedAt(t, s, job.ID); !ts.After(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("FinishJob не переписал updated_at: %v", ts)
	}

	pending, err := s.CountJobs(runID, StatePending)
	if err != nil {
		t.Fatalf("CountJobs(pending): %v", err)
	}
	if pending != 0 {
		t.Errorf("pending = %d, want 0", pending)
	}
	done, err := s.CountJobs(runID, StateDone)
	if err != nil {
		t.Fatalf("CountJobs(done): %v", err)
	}
	if done != 1 {
		t.Errorf("done = %d, want 1", done)
	}

	if _, ok, err := s.ClaimNextJob(runID); err != nil {
		t.Fatalf("ClaimNextJob (без pending): %v", err)
	} else if ok {
		t.Error("ClaimNextJob без pending: ok = true, want false")
	}
}

// TestFailJob — кейс 4: второй джоб проваливается, failed = 1,
// текст ошибки записан в строку.
func TestFailJob(t *testing.T) {
	s := openTemp(t)
	runID, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	_, err = s.EnqueueJobs(runID, []Job{
		testJob(KindList, "yandex", "ref-1", ""),
		testJob(KindList, "yandex", "ref-2", ""),
	})
	if err != nil {
		t.Fatalf("EnqueueJobs: %v", err)
	}

	if _, ok, err := s.ClaimNextJob(runID); err != nil || !ok {
		t.Fatalf("ClaimNextJob №1: ok=%v err=%v", ok, err)
	}
	job2, ok, err := s.ClaimNextJob(runID)
	if err != nil {
		t.Fatalf("ClaimNextJob №2: %v", err)
	}
	if !ok {
		t.Fatal("ClaimNextJob №2: ok = false, want true")
	}

	// FailJob переписывает updated_at (как claim/done, RECON §1): пин
	// старого таймстемпа до вызова — иначе ассерт After(2000-01-01)
	// истинен и без записи.
	const fake = "2000-01-01T00:00:00Z"
	setUpdatedAt(t, s, job2.ID, fake)
	if err := s.FailJob(job2.ID, "fetch twogis: 503"); err != nil {
		t.Fatalf("FailJob: %v", err)
	}
	// FailJob переписывает updated_at (как claim/done, RECON §1).
	if ts := updatedAt(t, s, job2.ID); !ts.After(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("FailJob не переписал updated_at: %v", ts)
	}
	failed, err := s.CountJobs(runID, StateFailed)
	if err != nil {
		t.Fatalf("CountJobs(failed): %v", err)
	}
	if failed != 1 {
		t.Errorf("failed = %d, want 1", failed)
	}
	var errMsg string
	if err := s.db.QueryRow(`SELECT error FROM jobs WHERE id = ?`, job2.ID).Scan(&errMsg); err != nil {
		t.Fatalf("SELECT error: %v", err)
	}
	if errMsg != "fetch twogis: 503" {
		t.Errorf("job.error = %q, want %q", errMsg, "fetch twogis: 503")
	}
}

// TestResetRunningJobs — кейс 5: зависший running возвращается в pending,
// attempts сохраняется.
func TestResetRunningJobs(t *testing.T) {
	s := openTemp(t)
	runID, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if _, err := s.EnqueueJobs(runID, []Job{testJob(KindDetail, "twogis", "ref-1", "")}); err != nil {
		t.Fatalf("EnqueueJobs: %v", err)
	}
	job, ok, err := s.ClaimNextJob(runID)
	if err != nil || !ok {
		t.Fatalf("ClaimNextJob: ok=%v err=%v", ok, err)
	}

	// ResetRunningJobs переписывает updated_at (SQL v1: updated_at=?) —
	// таймстемп сброса значим для механизма «сброс зависших».
	const fake = "2000-01-01T00:00:00Z"
	setUpdatedAt(t, s, job.ID, fake)
	if err := s.ResetRunningJobs(runID); err != nil {
		t.Fatalf("ResetRunningJobs: %v", err)
	}
	var state string
	var attempts int
	if err := s.db.QueryRow(`SELECT state, attempts FROM jobs WHERE id = ?`, job.ID).Scan(&state, &attempts); err != nil {
		t.Fatalf("SELECT state/attempts: %v", err)
	}
	if state != StatePending {
		t.Errorf("state = %q, want %q", state, StatePending)
	}
	if attempts != 1 {
		t.Errorf("attempts = %d, want 1 (сохраняется)", attempts)
	}
	if ts := updatedAt(t, s, job.ID); !ts.After(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("ResetRunningJobs не переписал updated_at: %v", ts)
	}
}

// TestMarkDetailsPreparedAndFinishRun — кейс 6: details_prepared=1,
// FinishRun закрывает прогон; несуществующий id — ok=false.
func TestMarkDetailsPreparedAndFinishRun(t *testing.T) {
	s := openTemp(t)
	runID, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	if err := s.MarkDetailsPrepared(runID); err != nil {
		t.Fatalf("MarkDetailsPrepared: %v", err)
	}
	if err := s.FinishRun(runID, ""); err != nil {
		t.Fatalf("FinishRun: %v", err)
	}

	run, ok, err := s.Run(runID)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !ok {
		t.Fatal("Run: прогон не найден")
	}
	if run.Status != "finished" {
		t.Errorf("Status = %q, want finished", run.Status)
	}
	if run.FinishedAt == nil {
		t.Fatal("FinishedAt = nil, want ненулевое")
	}
	if run.FinishedAt.IsZero() {
		t.Error("FinishedAt нулевая, want ненулевая")
	}
	if !run.DetailsPrepared {
		t.Error("DetailsPrepared = false, want true")
	}
	if run.Error != "" {
		t.Errorf("Error = %q, want пусто", run.Error)
	}

	if _, ok, err := s.Run(9999); err != nil {
		t.Fatalf("Run(9999): %v", err)
	} else if ok {
		t.Error("Run(9999): ok = true, want false")
	}
}

// TestEnqueueJobsEmptyPayload — кейс 7: пустой Payload пишется как '{}'.
func TestEnqueueJobsEmptyPayload(t *testing.T) {
	s := openTemp(t)
	runID, err := s.CreateRun("Казань")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if _, err := s.EnqueueJobs(runID, []Job{testJob(KindList, "yandex", "ref-1", "")}); err != nil {
		t.Fatalf("EnqueueJobs: %v", err)
	}
	var payload string
	if err := s.db.QueryRow(`SELECT payload FROM jobs WHERE run_id = ? AND ref = 'ref-1'`, runID).Scan(&payload); err != nil {
		t.Fatalf("SELECT payload: %v", err)
	}
	if payload != "{}" {
		t.Errorf("payload = %q, want {}", payload)
	}
}
