package common

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	log "github.com/sirupsen/logrus"
)

// Maintenance mode (openspec/specs/maintenance-mode): an admin keeps the players out for a set time
// while the engine is paused and runs cleanups and compactions. This file holds the window itself -
// its state, start and end - and how the engine pauses; the tasks are in maintenancetasks.go.

// MaintenanceMinMinutes and MaintenanceMaxMinutes bound how long a maintenance is set to last. The
// maximum also bounds the matches waiting to be played when it ends.
const (
	MaintenanceMinMinutes = 5
	MaintenanceMaxMinutes = 180
)

var (
	ErrInvalidMaintenanceMinutes = errors.New("minutes must be between 5 and 180")
	ErrMaintenanceActive         = errors.New("maintenance is already active")
	ErrMaintenanceNotActive      = errors.New("maintenance is not active")
)

// MaintenanceState is whether players are kept out right now. Overdue means the set time has passed
// and only the task still running keeps the maintenance open.
type MaintenanceState struct {
	Active  bool       `json:"active"`
	EndsAt  *time.Time `json:"endsAt"`
	Overdue bool       `json:"overdue"`
	// SecondsLeft until EndsAt by the database's clock, so a viewer whose clock is off counts down
	// right; 0 once overdue.
	SecondsLeft int `json:"secondsLeft"`
}

// maintenanceLockKey is the advisory lock that keeps maintenance tasks and engine jobs apart.
var maintenanceLockKey = NamespacedLockKey(LockNamespaceMaintenance, 0)

// maintenanceTaskLockSql matches, in pg_locks k, the maintenance lock held exclusively.
var maintenanceTaskLockSql = fmt.Sprintf("k.locktype = 'advisory' AND k.mode = 'ExclusiveLock' AND k.granted AND k.objsubid = 1 "+
	"AND k.database = (SELECT oid FROM pg_database WHERE datname = current_database()) "+
	"AND ((k.classid::bigint << 32) | k.objid::bigint) = %d", maintenanceLockKey)

// maintenanceTaskRunningSql is true while some session holds the maintenance lock exclusively, i.e.
// while a task runs. It is read from the lock and not from maintenance_tasks because the lock lasts
// exactly as long as tables can be blocked: if the engine dies in the middle of a compaction,
// Postgres finishes it, holding the lock meanwhile, and then releases it.
var maintenanceTaskRunningSql = "EXISTS (SELECT 1 FROM pg_locks k WHERE " + maintenanceTaskLockSql + ")"

// GetMaintenanceStateStmtSql returns the active window, if any.
var GetMaintenanceStateStmtSql = "SELECT w.ends_at, now() >= w.ends_at, GREATEST(0, ceil(EXTRACT(EPOCH FROM w.ends_at - now())))::int " +
	"FROM maintenance_windows w WHERE w.ended_at IS NULL AND (now() < w.ends_at OR " + maintenanceTaskRunningSql + ")"

func GetMaintenanceState(ctx context.Context, dbCtx *DatabaseContext) (MaintenanceState, error) {
	state := MaintenanceState{Active: true}
	err := dbCtx.Db.QueryRowContext(ctx, GetMaintenanceStateStmtSql).Scan(&state.EndsAt, &state.Overdue, &state.SecondsLeft)
	if errors.Is(err, sql.ErrNoRows) {
		return MaintenanceState{}, nil
	}
	if err != nil {
		return MaintenanceState{}, err
	}
	return state, nil
}

// closeExpiredMaintenanceStmtSql stamps the end of a window whose time is up and that no task keeps
// open: when its last task finished, if that was later than the set end.
var closeExpiredMaintenanceStmtSql = "UPDATE maintenance_windows w SET end_reason = 'expired', ended_at = GREATEST(w.ends_at, " +
	"(SELECT max(t.finished_at) FROM maintenance_tasks t WHERE t.window_id = w.window_id)) " +
	"WHERE w.ended_at IS NULL AND now() >= w.ends_at AND NOT " + maintenanceTaskRunningSql

// settleTasksOfEndedWindowsStmtSql leaves no task pending in a window that is over: one never
// started is cancelled, one whose engine stopped halfway failed. A task told to cancel is left to
// its worker, which records how it ended, unless no worker is running it any more.
var settleTasksOfEndedWindowsStmtSql = "UPDATE maintenance_tasks t SET " +
	"status = CASE WHEN t.status = 'queued' OR t.cancel_requested THEN 'cancelled' ELSE 'failed' END, " +
	"error = CASE WHEN t.status = 'queued' OR t.cancel_requested THEN t.error ELSE 'interrupted' END, finished_at = now() " +
	"FROM maintenance_windows w WHERE w.window_id = t.window_id AND w.ended_at IS NOT NULL " +
	"AND (t.status = 'queued' OR (t.status = 'running' AND NOT " + maintenanceTaskRunningSql + "))"

type sqlExecer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func closeExpiredMaintenance(db sqlExecer) error {
	if _, err := db.Exec(closeExpiredMaintenanceStmtSql); err != nil {
		return err
	}
	_, err := db.Exec(settleTasksOfEndedWindowsStmtSql)
	return err
}

// CloseExpiredMaintenance records the end of a maintenance whose time is up. Players are let in by
// GetMaintenanceState whether or not this has run.
func CloseExpiredMaintenance(dbCtx *DatabaseContext) error {
	return closeExpiredMaintenance(dbCtx.Db)
}

func validMaintenanceMinutes(minutes int) bool {
	return minutes >= MaintenanceMinMinutes && minutes <= MaintenanceMaxMinutes
}

const startMaintenanceStmtSql = "INSERT INTO maintenance_windows (ends_at, started_by) VALUES (now() + make_interval(mins => $1::int), $2)"

// StartMaintenance opens a maintenance that ends minutes from now. ErrMaintenanceActive when one is
// already open: the unique index decides between two admins starting it at once.
func StartMaintenance(dbCtx *DatabaseContext, minutes int, userId *int64) error {
	if !validMaintenanceMinutes(minutes) {
		return ErrInvalidMaintenanceMinutes
	}
	tx, err := dbCtx.Db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := closeExpiredMaintenance(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(startMaintenanceStmtSql, minutes, userId); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrMaintenanceActive
		}
		return err
	}
	return tx.Commit()
}

var setMaintenanceEndStmtSql = "UPDATE maintenance_windows w SET ends_at = now() + make_interval(mins => $1::int) " +
	"WHERE w.ended_at IS NULL AND (now() < w.ends_at OR " + maintenanceTaskRunningSql + ")"

// SetMaintenanceEnd moves the active maintenance's end to minutes from now.
func SetMaintenanceEnd(dbCtx *DatabaseContext, minutes int) error {
	if !validMaintenanceMinutes(minutes) {
		return ErrInvalidMaintenanceMinutes
	}
	return oneRowOr(ErrMaintenanceNotActive)(dbCtx.Db.Exec(setMaintenanceEndStmtSql, minutes))
}

// oneRowOr turns an update that matched nothing into missing.
func oneRowOr(missing error) func(sql.Result, error) error {
	return func(res sql.Result, err error) error {
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err == nil && n == 0 {
			return missing
		}
		return err
	}
}

var endMaintenanceStmtSql = "UPDATE maintenance_windows w SET ended_at = now(), end_reason = 'admin' " +
	"WHERE w.ended_at IS NULL AND (now() < w.ends_at OR " + maintenanceTaskRunningSql + ")"

const cancelRunningTasksStmtSql = "UPDATE maintenance_tasks SET cancel_requested = true WHERE status = 'running'"

// EndMaintenance ends the active maintenance now, cancelling its tasks.
func EndMaintenance(dbCtx *DatabaseContext) error {
	tx, err := dbCtx.Db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := oneRowOr(ErrMaintenanceNotActive)(tx.Exec(endMaintenanceStmtSql)); err != nil {
		return err
	}
	if _, err := tx.Exec(cancelRunningTasksStmtSql); err != nil {
		return err
	}
	if _, err := tx.Exec(settleTasksOfEndedWindowsStmtSql); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return cancelMaintenanceStatement(dbCtx)
}

var cancelMaintenanceStatementStmtSql = "SELECT count(pg_cancel_backend(k.pid)) FROM pg_locks k WHERE " + maintenanceTaskLockSql

// cancelMaintenanceStatement stops what the maintenance worker's connection is executing, if
// anything. It asks the database and not the worker, so it also stops a compaction whose engine died.
func cancelMaintenanceStatement(dbCtx *DatabaseContext) error {
	_, err := dbCtx.Db.Exec(cancelMaintenanceStatementStmtSql)
	return err
}

// MaintenanceWindow is one maintenance in the admin panel's history.
type MaintenanceWindow struct {
	Id        int64      `json:"id"`
	StartedAt time.Time  `json:"startedAt"`
	EndsAt    time.Time  `json:"endsAt"`
	EndedAt   *time.Time `json:"endedAt"`
	EndReason *string    `json:"endReason"`
}

const getMaintenanceWindowsStmtSql = "SELECT window_id, started_at, ends_at, ended_at, end_reason FROM maintenance_windows ORDER BY window_id DESC LIMIT $1"

// GetMaintenanceWindows returns the latest windows, newest first.
func GetMaintenanceWindows(dbCtx *DatabaseContext, limit int) ([]MaintenanceWindow, error) {
	rows, err := dbCtx.Db.Query(getMaintenanceWindowsStmtSql, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	windows := make([]MaintenanceWindow, 0, limit)
	for rows.Next() {
		var w MaintenanceWindow
		if err := rows.Scan(&w.Id, &w.StartedAt, &w.EndsAt, &w.EndedAt, &w.EndReason); err != nil {
			return nil, err
		}
		windows = append(windows, w)
	}
	return windows, rows.Err()
}

const countFixturesDueStmtSql = "SELECT (SELECT count(*) FROM matches WHERE played = false AND match_date < now() + make_interval(mins => $1::int)) + " +
	"(SELECT count(*) FROM friendly_matches WHERE played = false AND match_date < now() + make_interval(mins => $1::int)) + " +
	"(SELECT count(*) FROM cup_ties WHERE played = false AND away_team_id IS NOT NULL AND match_date < now() + make_interval(mins => $1::int))"

// CountFixturesDue counts the unplayed fixtures that kick off within minutes from now: the ones a
// maintenance that long would delay.
func CountFixturesDue(dbCtx *DatabaseContext, minutes int) (int, error) {
	if !validMaintenanceMinutes(minutes) {
		return 0, ErrInvalidMaintenanceMinutes
	}
	var n int
	err := dbCtx.Db.QueryRow(countFixturesDueStmtSql, minutes).Scan(&n)
	return n, err
}

// MaintenanceWatchInterval is how often an API process reads the maintenance state.
const MaintenanceWatchInterval = 2 * time.Second

// MaintenanceWatcher keeps the maintenance state in memory, so checking it on every request costs
// nothing. A new watcher, or a nil one, reports no maintenance until its first read.
type MaintenanceWatcher struct {
	mu      sync.Mutex
	state   MaintenanceState
	readAt  time.Time
	started chan struct{}
}

func NewMaintenanceWatcher() *MaintenanceWatcher {
	return &MaintenanceWatcher{started: make(chan struct{})}
}

// Refresh reads the state now. A failed read keeps the last one, see State.
func (w *MaintenanceWatcher) Refresh(dbCtx *DatabaseContext) error {
	if w == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), MaintenanceWatchInterval)
	defer cancel()
	state, err := GetMaintenanceState(ctx, dbCtx)
	if err != nil {
		return err
	}
	w.set(state)
	return nil
}

func (w *MaintenanceWatcher) set(state MaintenanceState) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if state.Active && !w.state.Active {
		close(w.started)
	} else if !state.Active && w.state.Active {
		w.started = make(chan struct{})
	}
	w.state, w.readAt = state, time.Now()
}

// State is the last state read, counted down since. Without a newer read (the database does not
// answer), a maintenance that was not overdue is over once its time has passed.
func (w *MaintenanceWatcher) State() MaintenanceState {
	if w == nil {
		return MaintenanceState{}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	state := w.state
	if !state.Active || state.Overdue {
		return state
	}
	elapsed := time.Since(w.readAt)
	if left := time.Duration(state.SecondsLeft)*time.Second - elapsed; left > 0 {
		state.SecondsLeft = int((left + time.Second - 1) / time.Second)
		return state
	}
	// The time is up by this process's count. The next read says whether a task keeps it open; until
	// then it stays closed, unless reads are failing.
	if elapsed < time.Duration(state.SecondsLeft)*time.Second+3*MaintenanceWatchInterval {
		state.SecondsLeft = 0
		return state
	}
	return MaintenanceState{}
}

// Started is closed while a maintenance is active.
func (w *MaintenanceWatcher) Started() <-chan struct{} {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.started
}

// Run refreshes the state every MaintenanceWatchInterval until ctx is done.
func (w *MaintenanceWatcher) Run(ctx context.Context, dbCtx *DatabaseContext) {
	ticker := time.NewTicker(MaintenanceWatchInterval)
	defer ticker.Stop()
	for {
		if err := w.Refresh(dbCtx); err != nil {
			log.Errorf("error reading the maintenance state: %s", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// EngineRunLock is one engine process's side of the maintenance lock: held shared, on a single
// connection, while at least one job of the process runs. One connection for the whole process and
// not one per job: jobs that fire every second can overlap, and a connection each would drain the
// pool they need themselves.
type EngineRunLock struct {
	mu   sync.Mutex
	runs int
	conn *sql.Conn
}

// Begin reports whether a job may run: no maintenance is active and no task is running. The caller
// calls End after a job it let run.
func (l *EngineRunLock) Begin(dbCtx *DatabaseContext) (bool, error) {
	// Before the lock, so that during a maintenance nobody holds it and the worker can take it.
	state, err := GetMaintenanceState(context.Background(), dbCtx)
	if err != nil || state.Active {
		return false, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.runs == 0 {
		conn, err := dbCtx.Db.Conn(context.Background())
		if err != nil {
			return false, err
		}
		var acquired bool
		err = conn.QueryRowContext(context.Background(), "SELECT pg_try_advisory_lock_shared($1)", maintenanceLockKey).Scan(&acquired)
		if err != nil || !acquired {
			conn.Close()
			return false, err
		}
		l.conn = conn
	}
	l.runs++
	return true, nil
}

// End marks one job as finished.
func (l *EngineRunLock) End() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.runs--
	if l.runs > 0 {
		return
	}
	if _, err := l.conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock_shared($1)", maintenanceLockKey); err != nil {
		log.Errorf("error releasing the engine run lock: %s", err)
	}
	l.conn.Close()
	l.conn = nil
}

const recordSkippedJobStmtSql = "INSERT INTO maintenance_skipped_jobs (job_name) VALUES ($1) ON CONFLICT (job_name) DO NOTHING"

// RecordSkippedJob remembers a job that a maintenance kept from running, to run it afterwards.
func RecordSkippedJob(dbCtx *DatabaseContext, jobName string) error {
	_, err := dbCtx.Db.Exec(recordSkippedJobStmtSql, jobName)
	return err
}

const takeSkippedJobsStmtSql = "DELETE FROM maintenance_skipped_jobs RETURNING job_name"

// TakeSkippedJobs returns the jobs to catch up on and forgets them, so of several replicas asking
// at once each job goes to one.
func TakeSkippedJobs(dbCtx *DatabaseContext) ([]string, error) {
	rows, err := dbCtx.Db.Query(takeSkippedJobsStmtSql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}
