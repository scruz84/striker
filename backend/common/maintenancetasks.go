package common

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	log "github.com/sirupsen/logrus"
)

// Maintenance tasks (openspec/specs/maintenance-mode "Maintenance tasks run in the background"): the
// API queues them, engine.MaintenanceJob runs them one at a time with RunMaintenanceTasks.

const (
	MaintenanceTaskCleanup = "cleanup"
	MaintenanceTaskCompact = "compact"
)

const (
	MaintenanceTaskQueued    = "queued"
	MaintenanceTaskRunning   = "running"
	MaintenanceTaskDone      = "done"
	MaintenanceTaskFailed    = "failed"
	MaintenanceTaskCancelled = "cancelled"
)

// What a cleanup does with the per-minute instants.
const (
	CleanupInstantsNone    = ""
	CleanupInstantsSeasons = "seasons"
	CleanupInstantsAll     = "all"
)

// Why a task failed. The admin panel translates these; the full error is in the engine's log.
const (
	MaintenanceErrorDiskFull = "disk_full"
	MaintenanceErrorOther    = "error"
)

var (
	ErrInvalidMaintenanceTask  = errors.New("invalid maintenance task")
	ErrMaintenanceTaskNotFound = errors.New("the task does not exist or has already finished")
)

// MaintenanceTaskParams is what a task does. Instants, KeepSeasons, Matches (the kinds of match that
// lose their instants, empty for all), Notifications and Sessions are a cleanup's; Categories a
// compaction's, empty for every table worth compacting.
type MaintenanceTaskParams struct {
	Instants      string   `json:"instants,omitempty"`
	KeepSeasons   int      `json:"keepSeasons,omitempty"`
	Matches       []string `json:"matches,omitempty"`
	Notifications bool     `json:"notifications,omitempty"`
	Sessions      bool     `json:"sessions,omitempty"`
	Categories    []string `json:"categories,omitempty"`
}

func validMaintenanceTask(kind string, p MaintenanceTaskParams) bool {
	for _, m := range p.Matches {
		if p.Instants == CleanupInstantsNone || !slices.Contains(CleanupMatches, m) {
			return false
		}
	}
	switch kind {
	case MaintenanceTaskCleanup:
		return len(p.Categories) == 0 &&
			slices.Contains([]string{CleanupInstantsNone, CleanupInstantsSeasons, CleanupInstantsAll}, p.Instants) &&
			p.KeepSeasons >= 0 && p.KeepSeasons <= InstantArchiveMaxKeepSeasons &&
			(p.Instants != CleanupInstantsNone || p.Notifications || p.Sessions)
	case MaintenanceTaskCompact:
		for _, c := range p.Categories {
			if !slices.Contains(StorageCategories, c) || c == StorageSessions {
				return false
			}
		}
		return p.Instants == CleanupInstantsNone && !p.Notifications && !p.Sessions
	}
	return false
}

// MaintenanceProgress is how far a task is and, once finished, its result.
type MaintenanceProgress struct {
	// Of a cleanup.
	Archived      *InstantArchiveResult `json:"archived,omitempty"`
	Notifications int64                 `json:"notifications,omitempty"`
	Sessions      int64                 `json:"sessions,omitempty"`
	// Of a compaction: how much of it is done, by the tables' size, tables done out of the total, those
	// left out, and the database's size.
	Percent       int   `json:"percent,omitempty"`
	TablesDone    int   `json:"tablesDone,omitempty"`
	TablesTotal   int   `json:"tablesTotal,omitempty"`
	TablesSkipped int   `json:"tablesSkipped,omitempty"`
	BytesBefore   int64 `json:"bytesBefore,omitempty"`
	BytesAfter    int64 `json:"bytesAfter,omitempty"`
}

// MaintenanceTask is one task as the admin panel shows it.
type MaintenanceTask struct {
	Id              int64                 `json:"id"`
	WindowId        int64                 `json:"windowId"`
	Kind            string                `json:"kind"`
	Params          MaintenanceTaskParams `json:"params"`
	Status          string                `json:"status"`
	Progress        MaintenanceProgress   `json:"progress"`
	Error           *string               `json:"error"`
	CancelRequested bool                  `json:"cancelRequested"`
	CreatedAt       time.Time             `json:"createdAt"`
	StartedAt       *time.Time            `json:"startedAt"`
	FinishedAt      *time.Time            `json:"finishedAt"`
}

const queueMaintenanceTaskStmtSql = "INSERT INTO maintenance_tasks (window_id, kind, params) " +
	"SELECT window_id, $1, $2::jsonb FROM maintenance_windows WHERE ended_at IS NULL AND now() < ends_at FOR UPDATE RETURNING task_id"

// QueueMaintenanceTask adds a task to the active maintenance and returns its id. Past the
// maintenance's set end nothing more can be queued: ErrMaintenanceNotActive.
func QueueMaintenanceTask(dbCtx *DatabaseContext, kind string, params MaintenanceTaskParams) (int64, error) {
	if !validMaintenanceTask(kind, params) {
		return 0, ErrInvalidMaintenanceTask
	}
	encoded, err := json.Marshal(params)
	if err != nil {
		return 0, err
	}
	var id int64
	err = dbCtx.Db.QueryRow(queueMaintenanceTaskStmtSql, kind, string(encoded)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrMaintenanceNotActive
	}
	return id, err
}

const getMaintenanceTasksStmtSql = "SELECT task_id, window_id, kind, params, status, progress, error, cancel_requested, created_at, started_at, finished_at " +
	"FROM maintenance_tasks ORDER BY task_id DESC LIMIT $1"

// GetMaintenanceTasks returns the latest tasks of any maintenance, newest first.
func GetMaintenanceTasks(dbCtx *DatabaseContext, limit int) ([]MaintenanceTask, error) {
	rows, err := dbCtx.Db.Query(getMaintenanceTasksStmtSql, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := make([]MaintenanceTask, 0, limit)
	for rows.Next() {
		var t MaintenanceTask
		var params, progress []byte
		if err := rows.Scan(&t.Id, &t.WindowId, &t.Kind, &params, &t.Status, &progress, &t.Error, &t.CancelRequested,
			&t.CreatedAt, &t.StartedAt, &t.FinishedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(params, &t.Params); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(progress, &t.Progress); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// cancelMaintenanceTaskStmtSql cancels a queued task at once and asks a running one to stop.
const cancelMaintenanceTaskStmtSql = "UPDATE maintenance_tasks SET cancel_requested = true, " +
	"finished_at = CASE WHEN status = 'queued' THEN now() END, " +
	"status = CASE WHEN status = 'queued' THEN 'cancelled' ELSE status END " +
	"WHERE task_id = $1 AND status IN ('queued', 'running') RETURNING status"

// CancelMaintenanceTask cancels a task. A table being compacted at that moment keeps its data and
// size.
func CancelMaintenanceTask(dbCtx *DatabaseContext, taskId int64) error {
	var status string
	err := dbCtx.Db.QueryRow(cancelMaintenanceTaskStmtSql, taskId).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrMaintenanceTaskNotFound
	}
	if err != nil || status == MaintenanceTaskCancelled {
		return err
	}
	return cancelMaintenanceStatement(dbCtx)
}

const hasPendingMaintenanceTaskStmtSql = "SELECT EXISTS (SELECT 1 FROM maintenance_tasks t JOIN maintenance_windows w USING (window_id) " +
	"WHERE w.ended_at IS NULL AND now() < w.ends_at AND t.status IN ('queued', 'running'))"

// maintenanceTaskMaxAttempts bounds how many times a task is started again after the engine running
// it stopped, in case the task itself is what stops it.
const maintenanceTaskMaxAttempts = 3

// requeueInterruptedTasksStmtSql runs with the maintenance lock held, so a task marked running has
// no engine behind it any more.
const requeueInterruptedTasksStmtSql = "UPDATE maintenance_tasks t SET " +
	"status = CASE WHEN t.cancel_requested THEN 'cancelled' WHEN t.attempts >= $1 THEN 'failed' ELSE 'queued' END, " +
	"error = CASE WHEN NOT t.cancel_requested AND t.attempts >= $1 THEN 'interrupted' END, " +
	"finished_at = CASE WHEN t.cancel_requested OR t.attempts >= $1 THEN now() END " +
	"FROM maintenance_windows w WHERE w.window_id = t.window_id AND w.ended_at IS NULL AND now() < w.ends_at AND t.status = 'running'"

const startNextMaintenanceTaskStmtSql = "UPDATE maintenance_tasks SET status = 'running', started_at = now(), attempts = attempts + 1, progress = '{}' " +
	"WHERE task_id = (SELECT t.task_id FROM maintenance_tasks t JOIN maintenance_windows w USING (window_id) " +
	"WHERE w.ended_at IS NULL AND now() < w.ends_at AND t.status = 'queued' ORDER BY t.task_id LIMIT 1 FOR UPDATE OF t) " +
	"AND status = 'queued' RETURNING task_id, kind, params"

const finishMaintenanceTaskStmtSql = "UPDATE maintenance_tasks SET status = $2, error = $3, progress = $4::jsonb, finished_at = now() WHERE task_id = $1"
const saveMaintenanceProgressStmtSql = "UPDATE maintenance_tasks SET progress = $2::jsonb WHERE task_id = $1 RETURNING cancel_requested"
const maintenanceCancelRequestedStmtSql = "SELECT cancel_requested FROM maintenance_tasks WHERE task_id = $1"

// errMaintenanceCancelled stops a task an admin cancelled.
var errMaintenanceCancelled = errors.New("cancelled by an admin")

// RunMaintenanceTasks runs the active maintenance's queued tasks in order, if no other replica is at
// it and every engine job has finished, and reports whether it ran any. A task that is running when
// the maintenance's time is up goes on; no other starts.
func RunMaintenanceTasks(dbCtx *DatabaseContext) (bool, error) {
	var pending bool
	if err := dbCtx.Db.QueryRow(hasPendingMaintenanceTaskStmtSql).Scan(&pending); err != nil || !pending {
		return false, err
	}
	ctx := context.Background()
	conn, err := dbCtx.Db.Conn(ctx)
	if err != nil {
		return false, err
	}
	var acquired bool
	if err := conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock($1)", maintenanceLockKey).Scan(&acquired); err != nil || !acquired {
		conn.Close()
		return false, err
	}
	defer releaseMaintenanceLock(conn)

	if _, err := dbCtx.Db.Exec(requeueInterruptedTasksStmtSql, maintenanceTaskMaxAttempts); err != nil {
		return false, err
	}
	ran := false
	for {
		run := maintenanceRun{dbCtx: dbCtx, conn: conn}
		var kind string
		var encoded []byte
		err := dbCtx.Db.QueryRow(startNextMaintenanceTaskStmtSql).Scan(&run.taskId, &kind, &encoded)
		if errors.Is(err, sql.ErrNoRows) {
			return ran, nil
		}
		if err != nil {
			return ran, err
		}
		ran = true
		if err := json.Unmarshal(encoded, &run.params); err != nil {
			return ran, err
		}
		if err := run.execute(kind); err != nil {
			return ran, err
		}
		// Without the connection there is no lock either: the next tick takes both again.
		if err := conn.PingContext(ctx); err != nil {
			return ran, err
		}
	}
}

// releaseMaintenanceLock closes the worker's connection instead of returning it to the pool: it must
// not come back with the lock or the worker's settings.
func releaseMaintenanceLock(conn *sql.Conn) {
	if _, err := conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock($1)", maintenanceLockKey); err != nil {
		log.Errorf("error releasing the maintenance lock: %s", err)
	}
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	_ = conn.Close()
}

// maintenanceRun is one task being run on the connection that holds the maintenance lock.
type maintenanceRun struct {
	dbCtx    *DatabaseContext
	conn     *sql.Conn
	taskId   int64
	params   MaintenanceTaskParams
	progress MaintenanceProgress
}

func (r *maintenanceRun) execute(kind string) error {
	started := time.Now()
	log.Infof("maintenance task %d (%s) started", r.taskId, kind)
	stopWatching := r.watchCancellation()
	var err error
	if kind == MaintenanceTaskCompact {
		err = r.compact()
	} else {
		err = r.cleanUp()
	}
	stopWatching()

	status, code := MaintenanceTaskDone, (*string)(nil)
	switch {
	case errors.Is(err, errMaintenanceCancelled):
		status = MaintenanceTaskCancelled
	case err != nil:
		reason := MaintenanceErrorOther
		if isPgError(err, "53100") {
			reason = MaintenanceErrorDiskFull
		}
		status, code = MaintenanceTaskFailed, &reason
		log.Errorf("maintenance task %d (%s) failed: %s", r.taskId, kind, err)
	}
	log.Infof("maintenance task %d (%s) %s in %s", r.taskId, kind, status, time.Since(started).Round(time.Second))
	encoded, err := json.Marshal(r.progress)
	if err != nil {
		return err
	}
	_, err = r.dbCtx.Db.Exec(finishMaintenanceTaskStmtSql, r.taskId, status, code, string(encoded))
	return err
}

// watchCancellation repeats a requested cancellation until the task stops: the first one is lost if
// it reaches the worker between two statements.
func (r *maintenanceRun) watchCancellation() (stop func()) {
	done, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
			}
			if r.cancelRequested() {
				if err := cancelMaintenanceStatement(r.dbCtx); err != nil {
					log.Errorf("error cancelling maintenance task %d: %s", r.taskId, err)
				}
			}
		}
	}()
	return func() {
		close(done)
		<-stopped
	}
}

func (r *maintenanceRun) cancelRequested() bool {
	var requested bool
	if err := r.dbCtx.Db.QueryRow(maintenanceCancelRequestedStmtSql, r.taskId).Scan(&requested); err != nil {
		log.Errorf("error reading maintenance task %d: %s", r.taskId, err)
	}
	return requested
}

// save stores the progress and stops the task if it was cancelled.
func (r *maintenanceRun) save() error {
	encoded, err := json.Marshal(r.progress)
	if err != nil {
		return err
	}
	var cancelled bool
	if err := r.dbCtx.Db.QueryRow(saveMaintenanceProgressStmtSql, r.taskId, string(encoded)).Scan(&cancelled); err != nil {
		return err
	}
	if cancelled {
		return errMaintenanceCancelled
	}
	return nil
}

func (r *maintenanceRun) cleanUp() error {
	if err := r.save(); err != nil {
		return err
	}
	var cleaned []string
	if r.params.Instants != CleanupInstantsNone {
		cleaned = append(cleaned, "match_instants", "cup_tie_instants", "friendly_instants")
		onBatch := func(res InstantArchiveResult) error {
			r.progress.Archived = &res
			return r.save()
		}
		var res InstantArchiveResult
		var err error
		if r.params.Instants == CleanupInstantsAll {
			res, err = ArchiveFinishedInstants(context.Background(), r.dbCtx, r.conn, r.params.Matches, onBatch)
		} else {
			res, err = ArchiveOldInstantsOf(r.dbCtx, r.params.KeepSeasons, r.params.Matches, onBatch)
		}
		r.progress.Archived = &res
		if err != nil {
			if r.cancelRequested() {
				return errMaintenanceCancelled
			}
			return err
		}
	}
	if r.params.Notifications {
		cleaned = append(cleaned, "notifications")
		if _, err := pruneInBatches(r.dbCtx, PruneReadNotificationsStmtSql, time.Now().Add(-ReadNotificationRetention), func(n int64) error {
			r.progress.Notifications = n
			return r.save()
		}); err != nil {
			return err
		}
	}
	if r.params.Sessions {
		cleaned = append(cleaned, "http_sessions")
		if _, err := pruneInBatches(r.dbCtx, PruneExpiredSessionsStmtSql, time.Now(), func(n int64) error {
			r.progress.Sessions = n
			return r.save()
		}); err != nil {
			return err
		}
	}
	// So the space these tables can give back is known right away.
	return r.vacuumTables(cleaned)
}

// vacuumTables brings the figures GetTableStorage works from up to date, without blocking the tables.
// Analyzing alone would not count the large values deleted.
func (r *maintenanceRun) vacuumTables(tables []string) error {
	for _, table := range tables {
		if _, err := r.conn.ExecContext(context.Background(), "VACUUM (ANALYZE) "+pgx.Identifier{table}.Sanitize()); err != nil {
			if r.cancelRequested() {
				return errMaintenanceCancelled
			}
			return fmt.Errorf("vacuuming %s: %w", table, err)
		}
	}
	return nil
}

// Compacting or emptying a table needs it to itself, and waiting for that blocks every later reader of
// the table, so it only waits tableLockTimeout, tableLockTries times.
var (
	tableLockTimeout = 30 * time.Second
	tableLockTries   = 3
)

const pgLockNotAvailable = "55P03"

// retryWhileLocked runs try until it gets its table, up to tableLockTries times. Cancelling what it runs
// is another error, which ends it.
func retryWhileLocked(try func() error) error {
	var err error
	for i := 0; i < tableLockTries; i++ {
		if err = try(); !isPgError(err, pgLockNotAvailable) {
			return err
		}
	}
	return err
}

func (r *maintenanceRun) compact() error {
	if err := r.save(); err != nil {
		return err
	}
	ctx := context.Background()
	tables, err := r.tablesToCompact(ctx)
	if err != nil {
		return err
	}
	if r.progress.BytesBefore, err = GetDatabaseBytes(ctx, r.dbCtx); err != nil {
		return err
	}
	r.progress.TablesTotal = len(tables)
	r.progress.BytesAfter = r.progress.BytesBefore
	if _, err := r.conn.ExecContext(ctx, fmt.Sprintf("SET lock_timeout = %d", tableLockTimeout.Milliseconds())); err != nil {
		return err
	}
	if _, err := r.conn.ExecContext(ctx, "SET statement_timeout = 0"); err != nil {
		return err
	}
	var pid int
	if err := r.conn.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&pid); err != nil {
		return err
	}
	var bytesDone, bytesTotal int64
	for _, table := range tables {
		bytesTotal += table.Bytes
	}
	for _, table := range tables {
		if err := r.save(); err != nil {
			return err
		}
		stopWatching := r.watchTable(pid, func(share float64) int {
			return compactPercent(bytesDone, table.Bytes, bytesTotal, share)
		})
		err := r.compactTable(ctx, table.Table)
		stopWatching()
		bytesDone += table.Bytes
		if err != nil {
			// A cancelled statement, a full disk or a lost connection ends the task; anything else
			// only leaves this table out.
			var pgErr *pgconn.PgError
			switch {
			case r.cancelRequested():
				return errMaintenanceCancelled
			case !errors.As(err, &pgErr), pgErr.Code == "53100":
				return err
			}
			log.Errorf("maintenance task %d left %s out: %s", r.taskId, table.Table, err)
			r.progress.TablesSkipped++
		} else {
			r.progress.TablesDone++
		}
		r.progress.Percent = compactPercent(bytesDone, 0, bytesTotal, 0)
		if r.progress.BytesAfter, err = GetDatabaseBytes(ctx, r.dbCtx); err != nil {
			return err
		}
	}
	return nil
}

func (r *maintenanceRun) compactTable(ctx context.Context, table string) error {
	return retryWhileLocked(func() error {
		_, err := r.conn.ExecContext(ctx, "VACUUM (FULL, ANALYZE) "+pgx.Identifier{table}.Sanitize())
		return err
	})
}

// compactPercent is how much of a compaction is done with share (0-1) of the current table copied, each
// table weighing its size.
func compactPercent(done, current, total int64, share float64) int {
	if total <= 0 {
		return 0
	}
	return int(100 * (float64(done) + share*float64(current)) / float64(total))
}

// compactProgressStmtSql is the share of the table being compacted by connection $1 that is already
// copied. Copying is counted as nine tenths of the work: its indexes and statistics come after.
const compactProgressStmtSql = "SELECT CASE phase WHEN 'initializing' THEN 0 " +
	"WHEN 'seq scanning heap' THEN COALESCE(0.9 * heap_blks_scanned / NULLIF(heap_blks_total, 0), 0) ELSE 0.9 END::float8 " +
	"FROM pg_stat_progress_cluster WHERE pid = $1"

var compactProgressInterval = time.Second

// watchTable keeps the stored percentage up to date while connection pid compacts a table. Until stop
// returns, nothing else may touch the progress.
func (r *maintenanceRun) watchTable(pid int, percent func(share float64) int) (stop func()) {
	done, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(compactProgressInterval)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
			}
			var share float64
			err := r.dbCtx.Db.QueryRow(compactProgressStmtSql, pid).Scan(&share)
			if errors.Is(err, sql.ErrNoRows) {
				continue // waiting for the table, or on its statistics
			}
			if err != nil {
				log.Errorf("error reading the progress of maintenance task %d: %s", r.taskId, err)
				continue
			}
			if now := percent(share); now > r.progress.Percent {
				r.progress.Percent = now
				if err := r.save(); err != nil && !errors.Is(err, errMaintenanceCancelled) {
					log.Errorf("error saving the progress of maintenance task %d: %s", r.taskId, err)
				}
			}
		}
	}()
	return func() {
		close(done)
		<-stopped
	}
}

// tablesToCompact returns the tables of the chosen kinds of data or, with none chosen, every table
// worth compacting, the most recoverable space first.
func (r *maintenanceRun) tablesToCompact(ctx context.Context) ([]TableStorage, error) {
	tables, err := GetTableStorage(ctx, r.dbCtx)
	if err != nil {
		return nil, err
	}
	// Fresh figures for the tables that can matter: a routine cleanup may not have come by since the
	// last deletion.
	var large []string
	for _, t := range tables {
		if t.Bytes >= CompactMinRecoverableBytes {
			large = append(large, t.Table)
		}
	}
	if err := r.vacuumTables(large); err != nil {
		return nil, err
	}
	if tables, err = GetTableStorage(ctx, r.dbCtx); err != nil {
		return nil, err
	}
	var chosen []TableStorage
	for _, t := range tables {
		if slices.Contains(neverCompacted, t.Table) {
			continue
		}
		if len(r.params.Categories) == 0 && t.Recoverable >= CompactMinRecoverableBytes || slices.Contains(r.params.Categories, t.Category) {
			chosen = append(chosen, t)
		}
	}
	return chosen, nil
}

func isPgError(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
