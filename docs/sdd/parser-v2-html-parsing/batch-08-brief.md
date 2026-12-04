# Бриф: Ф3, Task 8 (store — runs/jobs API)

Ты имплементируешь задачу 8 фазы 3 парсера v2: очередь прогонов/джобов в SQLite-слое. Контракт спроектирован в плане ДО кода — сигнатуры ниже дословно, это то, что потребит пайплайн фазы 6.

## Global Constraints (обязательны)

- Новый код — только `parser/v2/internal/store/**`. Эталоны не трогать.
- Схему БД (schema.go) НЕ менять: таблицы runs/jobs уже существуют (schema.go: runs — id/city/status DEFAULT 'running'/details_prepared/started_at/finished_at/error; jobs — id/run_id/kind/source/ref/payload DEFAULT '{}'/state DEFAULT 'pending'/attempts/error/updated_at, UNIQUE(run_id,kind,source,ref), idx_jobs_claim(run_id,state,id)).
- Драйвер modernc.org/sqlite (CGO-free); время в БД — RFC3339 UTC («Z», конвенция store).
- Тесты на `t.TempDir()`-БД; без сети; эталонная БД не используется.
- Комментарии — русский; идентификаторы — английские.
- Go звать ТОЛЬКО по полному пути: `& "$env:LOCALAPPDATA\Programs\go\bin\go.exe"`.
- TDD (тест → RED → реализация → GREEN), `gofmt -l .` пусто (именно `-l`), `go vet ./...` чисто, полный `go test -count=1 ./...` зелёный перед коммитом (именно -count=1 — урок леджера), commit в локальный main (push запрещён).

## Task 8

Files:
- Create: `parser/v2/internal/store/jobs.go`, `jobs_test.go`

Interfaces (контракт из плана Ф3 — дословно):
```go
// Константы состояний/видов (значения — ФАКТ v1, RECON §1)
const (
    KindList = "list"; KindDetail = "detail"
    StatePending = "pending"; StateRunning = "running"; StateDone = "done"; StateFailed = "failed"
)
type Run struct { ID int64; City, Status string; DetailsPrepared bool; StartedAt time.Time; FinishedAt *time.Time; Error string }
type Job struct { ID, RunID int64; Kind, Source, Ref, Payload, State string; Attempts int; Error string; UpdatedAt time.Time }

func (s *Store) CreateRun(city string) (int64, error)        // INSERT runs(city, status='running', started_at=now)
func (s *Store) FinishRun(runID int64, errMsg string) error  // status='finished', finished_at=now, error=errMsg (пусто при успехе)
func (s *Store) Run(runID int64) (*Run, bool, error)
func (s *Store) LastRun() (*Run, bool, error)                 // максимальный id (CLI status без -run, R8)
func (s *Store) MarkDetailsPrepared(runID int64) error       // runs.details_prepared=1 (RECON §1)
func (s *Store) EnqueueJobs(runID int64, js []Job) (inserted int, err error)
    // INSERT OR IGNORE по UNIQUE(run_id,kind,source,ref); Payload пустой → '{}';
    // идемпотентность: повторный вызов → inserted 0
func (s *Store) ClaimNextJob(runID int64) (*Job, bool, error)
    // первый pending по idx_jobs_claim (ORDER BY id) →
    // UPDATE state='running', attempts=attempts+1, updated_at=now (SQL v1, RECON §1);
    // однопроцессный воркер, SELECT-then-UPDATE без гонок — задокументировать в комментарии
func (s *Store) FinishJob(jobID int64) error                  // state='done', error=NULL (SQL v1)
func (s *Store) FailJob(jobID int64, msg string) error        // state='failed', error=msg
func (s *Store) ResetRunningJobs(runID int64) error          // state='running' → 'pending' (сброс зависших, SQL v1)
func (s *Store) CountJobs(runID int64, state string) (int, error) // pending/failed для summary/status (R8)
```
Семантика: caller задаёт в Job только Kind/Source/Ref/Payload; RunID проставляется от аргумента, State='pending', Attempts=0. Пустой Payload → '{}' в записи.

Тесты (t.TempDir()-БД):
1. CreateRun("Казань") → Run: Status "running", DetailsPrepared false, StartedAt не нулевой; второй CreateRun → LastRun().ID новее первого.
2. EnqueueJobs 2 джобов → inserted 2; повторный вызов тех же → 0; COUNT(jobs)==2.
3. ClaimNextJob → State "running", Attempts 1, Payload как записан; FinishJob → CountJobs(runID, StatePending)==0, CountJobs(runID, StateDone)==1; нет pending → ClaimNextJob ok==false.
4. ClaimNextJob второго джоба → FailJob(id, "fetch ...") → CountJobs(runID, StateFailed)==1, Job.Error записан.
5. ResetRunningJobs: незавершённый running → pending (Attempts сохраняется).
6. MarkDetailsPrepared + FinishRun(runID, "") → Run(runID).Status "finished", FinishedAt != nil, DetailsPrepared true, Error ""; Run несуществующего id → ok==false.
7. EnqueueJobs с пустым Payload → в записи '{}'.

Commit: `feat(v2): store — runs/jobs API (контракт плана Ф3, SQL v1)`.
