package common

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// maintenanceWorld is an archiveWorld with no maintenance open, before and after the test.
func maintenanceWorld(t *testing.T) *archiveWorld {
	t.Helper()
	w := newArchiveWorld(t)
	reset := func() {
		w.exec(`UPDATE maintenance_windows SET ended_at = now(), end_reason = 'admin' WHERE ended_at IS NULL`)
		w.exec(`UPDATE maintenance_tasks SET status = 'cancelled' WHERE status IN ('queued', 'running')`)
		w.exec(`DELETE FROM maintenance_skipped_jobs`)
	}
	reset()
	t.Cleanup(reset)
	return w
}

func (w *archiveWorld) maintenance() MaintenanceState {
	w.t.Helper()
	state, err := GetMaintenanceState(context.Background(), w.dbCtx)
	if err != nil {
		w.t.Fatal(err)
	}
	return state
}

func (w *archiveWorld) start(minutes int) {
	w.t.Helper()
	if err := StartMaintenance(w.dbCtx, minutes, nil); err != nil {
		w.t.Fatalf("StartMaintenance: %s", err)
	}
}

// timeUp moves the open window's end to the past.
func (w *archiveWorld) timeUp() {
	w.t.Helper()
	w.exec(`UPDATE maintenance_windows SET started_at = now() - interval '1 hour', ends_at = now() - interval '1 second' WHERE ended_at IS NULL`)
}

func (w *archiveWorld) queue(kind string, params MaintenanceTaskParams) int64 {
	w.t.Helper()
	id, err := QueueMaintenanceTask(w.dbCtx, kind, params)
	if err != nil {
		w.t.Fatalf("QueueMaintenanceTask: %s", err)
	}
	return id
}

func (w *archiveWorld) task(id int64) MaintenanceTask {
	w.t.Helper()
	tasks, err := GetMaintenanceTasks(w.dbCtx, 50)
	if err != nil {
		w.t.Fatal(err)
	}
	for _, task := range tasks {
		if task.Id == id {
			return task
		}
	}
	w.t.Fatalf("task %d not found", id)
	return MaintenanceTask{}
}

func (w *archiveWorld) expectStatus(id int64, want string) MaintenanceTask {
	w.t.Helper()
	task := w.task(id)
	if task.Status != want {
		w.t.Fatalf("task %d is %s (%+v), want %s", id, task.Status, task, want)
	}
	return task
}

// holdMaintenanceLock takes the lock as a worker running a task does.
func (w *archiveWorld) holdMaintenanceLock() (release func()) {
	w.t.Helper()
	conn, err := w.db.Conn(context.Background())
	if err != nil {
		w.t.Fatal(err)
	}
	if _, err := conn.ExecContext(context.Background(), `SELECT pg_advisory_lock($1)`, maintenanceLockKey); err != nil {
		w.t.Fatal(err)
	}
	return func() { releaseMaintenanceLock(conn) }
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("timed out waiting: %s", what)
}

// maintenance-mode "Starting maintenance".
func TestMaintenance_StartIsBoundedAndSingle(t *testing.T) {
	w := maintenanceWorld(t)
	for _, minutes := range []int{4, 181, -30} {
		if err := StartMaintenance(w.dbCtx, minutes, nil); !errors.Is(err, ErrInvalidMaintenanceMinutes) {
			t.Errorf("%d minutes: %v, want ErrInvalidMaintenanceMinutes", minutes, err)
		}
	}
	if w.maintenance().Active {
		t.Fatal("a rejected start opened a maintenance")
	}

	var started, conflicts atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			switch err := StartMaintenance(w.dbCtx, 30, nil); {
			case err == nil:
				started.Add(1)
			case errors.Is(err, ErrMaintenanceActive):
				conflicts.Add(1)
			default:
				t.Errorf("StartMaintenance: %s", err)
			}
		})
	}
	wg.Wait()
	if started.Load() != 1 || conflicts.Load() != 7 {
		t.Errorf("%d started and %d conflicts, want 1 and 7", started.Load(), conflicts.Load())
	}
	if s := w.maintenance(); !s.Active || s.Overdue || s.SecondsLeft < 1790 || s.SecondsLeft > 1800 {
		t.Errorf("state %+v, want active with about 1800 seconds left", s)
	}
	if err := SetMaintenanceEnd(w.dbCtx, 60); err != nil {
		t.Fatal(err)
	}
	if s := w.maintenance(); s.SecondsLeft < 3590 {
		t.Errorf("%d seconds left after setting the end 60 minutes from now", s.SecondsLeft)
	}
	if err := EndMaintenance(w.dbCtx); err != nil {
		t.Fatal(err)
	}
	if w.maintenance().Active {
		t.Error("still active after an admin ended it")
	}
	for name, err := range map[string]error{"end": EndMaintenance(w.dbCtx), "new end": SetMaintenanceEnd(w.dbCtx, 30)} {
		if !errors.Is(err, ErrMaintenanceNotActive) {
			t.Errorf("%s with none active: %v, want ErrMaintenanceNotActive", name, err)
		}
	}
}

// maintenance-mode "Maintenance ends by itself": with nothing running it is over at its set time,
// with no engine alive; a running task keeps it open, and the tasks behind it are cancelled.
func TestMaintenance_EndsByItself(t *testing.T) {
	w := maintenanceWorld(t)
	w.start(5)
	queued := w.queue(MaintenanceTaskCompact, MaintenanceTaskParams{})
	release := w.holdMaintenanceLock()
	w.timeUp()
	if s := w.maintenance(); !s.Active || !s.Overdue || s.SecondsLeft != 0 {
		t.Errorf("with a task running past the end: %+v, want active and overdue", s)
	}
	if err := CloseExpiredMaintenance(w.dbCtx); err != nil {
		t.Fatal(err)
	}
	if !w.maintenance().Active {
		t.Error("closed while a task was running")
	}
	if _, err := QueueMaintenanceTask(w.dbCtx, MaintenanceTaskCompact, MaintenanceTaskParams{}); !errors.Is(err, ErrMaintenanceNotActive) {
		t.Errorf("queueing past the end: %v, want ErrMaintenanceNotActive", err)
	}
	release()
	eventually(t, "maintenance to end with the task", func() bool { return !w.maintenance().Active })
	if err := CloseExpiredMaintenance(w.dbCtx); err != nil {
		t.Fatal(err)
	}
	w.expectStatus(queued, MaintenanceTaskCancelled)
	windows, err := GetMaintenanceWindows(w.dbCtx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if windows[0].EndedAt == nil || windows[0].EndReason == nil || *windows[0].EndReason != "expired" {
		t.Errorf("last window %+v, want ended as expired", windows[0])
	}
	// An expired window that nobody closed does not stop a new one.
	w.start(5)
	w.timeUp()
	w.start(5)
}

// engine-replicas "Engine pause during maintenance": no job starts during maintenance, no task
// starts until the running jobs of every replica have finished, and a skipped job goes to one.
func TestEngineRunLock_JobsAndTasksExcludeEachOther(t *testing.T) {
	w := maintenanceWorld(t)
	replicas := []*EngineRunLock{{}, {}}
	begin := func(l *EngineRunLock) bool {
		t.Helper()
		ok, err := l.Begin(w.dbCtx)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	for _, r := range replicas {
		if !begin(r) || !begin(r) {
			t.Fatal("two jobs of one replica cannot run together")
		}
	}
	w.start(30)
	id := w.queue(MaintenanceTaskCleanup, MaintenanceTaskParams{Notifications: true})
	run := func() bool {
		t.Helper()
		ran, err := RunMaintenanceTasks(w.dbCtx)
		if err != nil {
			t.Fatal(err)
		}
		return ran
	}
	for i, r := range replicas {
		if begin(r) {
			t.Errorf("replica %d started a job during maintenance", i)
		}
		r.End()
		if run() {
			t.Fatal("a task ran before every job had finished")
		}
		r.End()
	}
	if !run() {
		t.Fatal("the task did not run once the jobs had finished")
	}
	w.expectStatus(id, MaintenanceTaskDone)
	if err := EndMaintenance(w.dbCtx); err != nil {
		t.Fatal(err)
	}
	if !begin(replicas[0]) {
		t.Fatal("jobs still stopped after maintenance")
	}
	replicas[0].End()

	for range 2 {
		if err := RecordSkippedJob(w.dbCtx, "birthdays"); err != nil {
			t.Fatal(err)
		}
	}
	var taken atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			names, err := TakeSkippedJobs(w.dbCtx)
			if err != nil {
				t.Errorf("TakeSkippedJobs: %s", err)
			}
			taken.Add(int32(len(names)))
		})
	}
	wg.Wait()
	if taken.Load() != 1 {
		t.Errorf("the skipped job was taken %d times, want 1", taken.Load())
	}
}

// Several replicas looking for tasks at once run each one once, and a task whose engine stopped is
// run again, up to maintenanceTaskMaxAttempts times.
func TestRunMaintenanceTasks_Replicas(t *testing.T) {
	w := maintenanceWorld(t)
	if _, err := QueueMaintenanceTask(w.dbCtx, MaintenanceTaskCompact, MaintenanceTaskParams{}); !errors.Is(err, ErrMaintenanceNotActive) {
		t.Errorf("queueing with no maintenance: %v, want ErrMaintenanceNotActive", err)
	}
	w.start(30)
	for _, bad := range []struct {
		kind   string
		params MaintenanceTaskParams
	}{
		{"drop", MaintenanceTaskParams{}},
		{MaintenanceTaskCleanup, MaintenanceTaskParams{}},
		{MaintenanceTaskCleanup, MaintenanceTaskParams{Instants: CleanupInstantsSeasons, KeepSeasons: 11}},
		{MaintenanceTaskCleanup, MaintenanceTaskParams{Instants: "some"}},
		{MaintenanceTaskCompact, MaintenanceTaskParams{Categories: []string{"users"}}},
		{MaintenanceTaskCompact, MaintenanceTaskParams{Notifications: true}},
	} {
		if _, err := QueueMaintenanceTask(w.dbCtx, bad.kind, bad.params); !errors.Is(err, ErrInvalidMaintenanceTask) {
			t.Errorf("%+v: %v, want ErrInvalidMaintenanceTask", bad, err)
		}
	}
	var ids []int64
	for range 3 {
		ids = append(ids, w.queue(MaintenanceTaskCleanup, MaintenanceTaskParams{Notifications: true}))
	}
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			if _, err := RunMaintenanceTasks(w.dbCtx); err != nil {
				t.Errorf("RunMaintenanceTasks: %s", err)
			}
		})
	}
	wg.Wait()
	for _, id := range ids {
		w.expectStatus(id, MaintenanceTaskDone)
		if attempts := w.scan(`SELECT attempts FROM maintenance_tasks WHERE task_id = $1`, id); attempts != 1 {
			t.Errorf("task %d was started %d times, want 1", id, attempts)
		}
	}

	retaken, exhausted := w.queue(MaintenanceTaskCleanup, MaintenanceTaskParams{Notifications: true}), w.queue(MaintenanceTaskCompact, MaintenanceTaskParams{})
	w.exec(`UPDATE maintenance_tasks SET status = 'running', attempts = 1 WHERE task_id = $1`, retaken)
	w.exec(`UPDATE maintenance_tasks SET status = 'running', attempts = $2 WHERE task_id = $1`, exhausted, maintenanceTaskMaxAttempts)
	if _, err := RunMaintenanceTasks(w.dbCtx); err != nil {
		t.Fatal(err)
	}
	w.expectStatus(retaken, MaintenanceTaskDone)
	if task := w.expectStatus(exhausted, MaintenanceTaskFailed); task.Error == nil || *task.Error != "interrupted" {
		t.Errorf("error %v, want interrupted", task.Error)
	}

	waiting := w.queue(MaintenanceTaskCompact, MaintenanceTaskParams{})
	if err := CancelMaintenanceTask(w.dbCtx, waiting); err != nil {
		t.Fatal(err)
	}
	w.expectStatus(waiting, MaintenanceTaskCancelled)
	if err := CancelMaintenanceTask(w.dbCtx, waiting); !errors.Is(err, ErrMaintenanceTaskNotFound) {
		t.Errorf("cancelling it again: %v, want ErrMaintenanceTaskNotFound", err)
	}
}

// match-data-retention "Cleanup on demand".
func TestMaintenanceCleanup(t *testing.T) {
	w := maintenanceWorld(t)
	_, league, home, away := w.country(5)
	old := time.Now().Add(-400 * 24 * time.Hour)
	recent := time.Now().Add(-24 * time.Hour)
	bySeason := map[int]int64{}
	for season := 1; season <= 5; season++ {
		bySeason[season] = w.match(league, home, away, season, true, old)
	}
	live := w.match(league, home, away, 5, true, time.Now().Add(-time.Hour))
	pending := w.match(league, home, away, 5, true, recent)
	w.exec(`INSERT INTO pending_post_match_effects (kind, match_id, due_at, payload) VALUES ('league', $1, now(), '{}')`, pending)
	t.Cleanup(func() {
		w.exec(`DELETE FROM pending_post_match_effects WHERE kind = 'league' AND match_id = $1`, pending)
	})
	unplayed := w.match(league, home, away, 5, false, old)
	cup := w.scan(`INSERT INTO cups (name, season, region) VALUES ('c', 1, $1) RETURNING cup_id`, w.region)
	tie := w.cupTie(cup, home, away)
	friendly := w.friendly(home, away, recent)

	user := w.scan(`INSERT INTO users (name, provider, email) VALUES ('n', 'dev', $1) RETURNING user_id`, w.region+"@example.com")
	notification := func(read bool, days int) int64 {
		return w.scan(`INSERT INTO notifications (user_id, notification_type, message, read, created_at)
			VALUES ($1, 1, 'm', $2, now() - make_interval(days => $3::int)) RETURNING notification_id`, user, read, days)
	}
	readOld, unreadOld, readNew := notification(true, 40), notification(false, 40), notification(true, 10)
	w.exec(`CREATE TABLE IF NOT EXISTS http_sessions (id bigserial PRIMARY KEY, key bytea, data bytea, created_on timestamptz DEFAULT now(), modified_on timestamptz, expires_on timestamptz)`)
	expired := w.scan(`INSERT INTO http_sessions (expires_on) VALUES (now() - interval '1 day') RETURNING id`)
	valid := w.scan(`INSERT INTO http_sessions (expires_on) VALUES (now() + interval '1 day') RETURNING id`)

	w.start(30)
	run := func(params MaintenanceTaskParams) MaintenanceProgress {
		t.Helper()
		id := w.queue(MaintenanceTaskCleanup, params)
		if _, err := RunMaintenanceTasks(w.dbCtx); err != nil {
			t.Fatal(err)
		}
		return w.expectStatus(id, MaintenanceTaskDone).Progress
	}
	run(MaintenanceTaskParams{Instants: CleanupInstantsSeasons, KeepSeasons: 1})
	for season, id := range bySeason {
		w.expectMatch(id, season, season <= 3)
	}
	if n := w.scan(`SELECT count(*) FROM notifications WHERE user_id = $1`, user); n != 3 {
		t.Errorf("a cleanup of instants left %d of 3 notifications", n)
	}

	progress := run(MaintenanceTaskParams{Instants: CleanupInstantsAll, Notifications: true, Sessions: true})
	for season, id := range bySeason {
		w.expectMatch(id, season, true)
	}
	for name, id := range map[string]int64{"live": live, "pending effects": pending, "unplayed": unplayed} {
		if n := w.scan(`SELECT count(*) FROM match_instants WHERE match_id = $1`, id); n != 1 {
			t.Errorf("the %s match has %d rows of instants, want 1", name, n)
		}
	}
	if n := w.scan(`SELECT (SELECT count(*) FROM cup_tie_instants WHERE tie_id = $1) + (SELECT count(*) FROM friendly_instants WHERE match_id = $2)`, tie, friendly); n != 0 {
		t.Errorf("%d instants left of the cup tie and the friendly, want 0", n)
	}
	for id, want := range map[int64]int64{readOld: 0, unreadOld: 1, readNew: 1} {
		if n := w.scan(`SELECT count(*) FROM notifications WHERE notification_id = $1`, id); n != want {
			t.Errorf("notification %d: %d rows, want %d", id, n, want)
		}
	}
	if w.scan(`SELECT count(*) FROM http_sessions WHERE id = $1`, expired) != 0 || w.scan(`SELECT count(*) FROM http_sessions WHERE id = $1`, valid) != 1 {
		t.Error("want the expired session deleted and the valid one kept")
	}
	if progress.Archived == nil || progress.Archived.LeagueMatches < 2 || progress.Notifications < 1 || progress.Sessions < 1 {
		t.Errorf("progress %+v does not count what was deleted", progress)
	}
}

// match-data-retention "Kinds of match of a cleanup": each kind loses its instants on its own, whether
// it is every finished match or old seasons, and nothing else does.
func TestMaintenanceCleanup_ByKindOfMatch(t *testing.T) {
	w := maintenanceWorld(t)
	code, league, home, away := w.country(5)
	national := w.scan(`INSERT INTO teams (name, country, is_national_team) VALUES ('n', $1, true) RETURNING team_id`, code)
	old := time.Now().Add(-400 * 24 * time.Hour)
	w.match(league, home, away, 4, true, old.Add(24*time.Hour)) // the friendlies' cutoff with one season kept
	cup := func(country, region any, kind string) int64 {
		return w.scan(`INSERT INTO cups (name, season, country, region, kind, completed) VALUES ('c', 1, $1, $2, $3, true) RETURNING cup_id`, country, region, kind)
	}
	// The newest edition of each region, so that the first one is old enough.
	w.exec(`INSERT INTO cups (name, season, region) VALUES ('c', 3, $1), ('c', 3, 'world')`, w.region)
	domestic, playoff, regional, world := cup(code, nil, "cup"), cup(code, nil, "playoff"), cup(nil, w.region, "cup"), cup(nil, "world", "cup")
	worldCup := w.scan(`INSERT INTO world_cups (season, name) VALUES (1, 'w') RETURNING world_cup_id`)
	group := w.scan(`INSERT INTO world_cup_groups (world_cup_id, group_name) VALUES ($1, 'A') RETURNING group_id`, worldCup)

	type stored struct {
		table instantsTable
		id    int64
	}
	seed := func() map[string][]stored {
		groupMatch := w.friendly(national, national, old)
		w.exec(`INSERT INTO world_cup_group_matches (group_id, round, match_id) VALUES ($1, 1, $2)`, group, groupMatch)
		return map[string][]stored{
			CleanupMatchesLeague:             {{leagueInstants, w.match(league, home, away, 1, true, old)}},
			CleanupMatchesPlayoffs:           {{cupTieInstants, w.cupTie(playoff, home, away)}},
			CleanupMatchesDomesticCups:       {{cupTieInstants, w.cupTie(domestic, home, away)}},
			CleanupMatchesInternationalCups:  {{cupTieInstants, w.cupTie(regional, home, away)}},
			CleanupMatchesWorldCup:           {{cupTieInstants, w.cupTie(world, national, national)}, {friendlyInstants, groupMatch}},
			CleanupMatchesNationalFriendlies: {{friendlyInstants, w.friendly(national, national, old)}},
			CleanupMatchesClubFriendlies:     {{friendlyInstants, w.friendly(home, away, old)}},
		}
	}
	w.start(30)
	for _, instants := range []string{CleanupInstantsAll, CleanupInstantsSeasons} {
		matches := seed()
		if len(matches) != len(CleanupMatches) {
			t.Fatalf("%d kinds seeded, want %d", len(matches), len(CleanupMatches))
		}
		gone := map[string]bool{}
		for _, kind := range CleanupMatches {
			id := w.queue(MaintenanceTaskCleanup, MaintenanceTaskParams{Instants: instants, KeepSeasons: 1, Matches: []string{kind}})
			if _, err := RunMaintenanceTasks(w.dbCtx); err != nil {
				t.Fatal(err)
			}
			w.expectStatus(id, MaintenanceTaskDone)
			gone[kind] = true
			for other, rows := range matches {
				for _, m := range rows {
					var left string
					err := w.db.QueryRow("SELECT instants FROM "+m.table.name+" WHERE "+m.table.idColumn+" = $1", m.id).Scan(&left)
					if deleted := errors.Is(err, sql.ErrNoRows); deleted != gone[other] || !deleted && left != testInstants {
						t.Errorf("%q after deleting %s: %s in %s deleted %v (%q)", instants, kind, other, m.table.name, deleted, left)
					}
				}
			}
		}
	}
	for _, bad := range []MaintenanceTaskParams{
		{Instants: CleanupInstantsAll, Matches: []string{"nope"}},
		{Notifications: true, Matches: []string{CleanupMatchesLeague}},
	} {
		if _, err := QueueMaintenanceTask(w.dbCtx, MaintenanceTaskCleanup, bad); !errors.Is(err, ErrInvalidMaintenanceTask) {
			t.Errorf("%+v: %v, want ErrInvalidMaintenanceTask", bad, err)
		}
	}
}

// Deleting every finished match gives the space back with no compaction; if something is reading the
// table all the time, the instants go all the same.
func TestMaintenanceCleanup_FreesTheSpace(t *testing.T) {
	w := maintenanceWorld(t)
	w.bloatedInstants()
	size := func() int64 { return w.scan(`SELECT pg_total_relation_size('friendly_instants')`) }
	before := size()
	w.start(30)
	clean := func() MaintenanceProgress {
		t.Helper()
		id := w.queue(MaintenanceTaskCleanup, MaintenanceTaskParams{Instants: CleanupInstantsAll})
		if _, err := RunMaintenanceTasks(w.dbCtx); err != nil {
			t.Fatal(err)
		}
		return w.expectStatus(id, MaintenanceTaskDone).Progress
	}
	clean()
	if after := size(); before < 20<<20 || after > before/10 {
		t.Errorf("friendly_instants went from %d to %d bytes, want at least 20 MB and most of it back", before, after)
	}

	_, _, home, away := w.country(5)
	friendly := w.friendly(home, away, time.Now().Add(-24*time.Hour))
	oldTimeout := tableLockTimeout
	tableLockTimeout = 50 * time.Millisecond
	t.Cleanup(func() { tableLockTimeout = oldTimeout })
	reader, err := w.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Rollback()
	if _, err := reader.Exec(`LOCK TABLE friendly_instants IN ACCESS SHARE MODE`); err != nil {
		t.Fatal(err)
	}
	if p := clean(); p.Archived == nil || p.Archived.Friendlies != 1 {
		t.Errorf("progress %+v with the table busy, want 1 friendly", p)
	}
	if n := w.scan(`SELECT count(*) FROM friendly_instants WHERE match_id = $1`, friendly); n != 0 {
		t.Error("the friendly kept its instants because the table was busy")
	}
}

// bloatedInstants stores 25 MB of instants of one friendly and then those of another, and replaces the
// first ones with a few bytes. It returns the length of every friendly's instants.
func (w *archiveWorld) bloatedInstants() (length int64) {
	w.t.Helper()
	_, _, home, away := w.country(5)
	match := w.friendly(home, away, time.Now().Add(-24*time.Hour))
	// Random hexadecimal text, which hardly compresses.
	const fill = `UPDATE friendly_instants SET instants = (SELECT string_agg(md5(random()::text), '') FROM generate_series(1, $2::int)) WHERE match_id = $1`
	w.exec(fill, match, 800_000)
	w.exec(fill, w.friendly(home, away, time.Now().Add(-24*time.Hour)), 1_000)
	w.exec(`UPDATE friendly_instants SET instants = $2 WHERE match_id = $1`, match, testInstants)
	return w.instantsLength()
}

func (w *archiveWorld) instantsLength() int64 {
	w.t.Helper()
	return w.scan(`SELECT COALESCE(sum(length(instants)), 0) FROM friendly_instants`)
}

// maintenance-mode "Compact database" and "Storage information": the space a deletion left is
// reported as recoverable, a compaction gives it back without touching a row, a locked table is
// left out, and it goes on past the set end.
func TestMaintenanceCompact(t *testing.T) {
	w := maintenanceWorld(t)
	length := w.bloatedInstants()
	w.exec(`VACUUM (ANALYZE) friendly_instants`)
	storage := func() TableStorage {
		t.Helper()
		tables, err := GetTableStorage(context.Background(), w.dbCtx)
		if err != nil {
			t.Fatal(err)
		}
		for _, table := range tables {
			if table.Table == "friendly_instants" {
				return table
			}
		}
		t.Fatal("friendly_instants not listed")
		return TableStorage{}
	}
	before := storage()
	if before.Category != StorageInstants || before.Recoverable < CompactMinRecoverableBytes {
		t.Fatalf("before: %+v, want instants with at least 8 MB recoverable", before)
	}
	info, err := GetStorageInfo(context.Background(), w.dbCtx)
	if err != nil {
		t.Fatal(err)
	}
	if info.DatabaseBytes < before.Bytes || info.Recommended < before.Recoverable {
		t.Errorf("storage info %+v does not cover %+v", info, before)
	}

	oldTimeout := tableLockTimeout
	tableLockTimeout = 50 * time.Millisecond
	t.Cleanup(func() { tableLockTimeout = oldTimeout })
	w.start(30)
	blocker, err := w.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback()
	if _, err := blocker.Exec(`LOCK TABLE friendly_instants IN ACCESS SHARE MODE`); err != nil {
		t.Fatal(err)
	}
	skipped := w.queue(MaintenanceTaskCompact, MaintenanceTaskParams{})
	if _, err := RunMaintenanceTasks(w.dbCtx); err != nil {
		t.Fatal(err)
	}
	if p := w.expectStatus(skipped, MaintenanceTaskDone).Progress; p.TablesSkipped != 1 {
		t.Errorf("progress with the table locked: %+v, want 1 left out", p)
	}
	blocker.Rollback()

	tableLockTimeout = oldTimeout
	id := w.queue(MaintenanceTaskCompact, MaintenanceTaskParams{Categories: []string{StorageInstants}})
	if _, err := RunMaintenanceTasks(w.dbCtx); err != nil {
		t.Fatal(err)
	}
	p := w.expectStatus(id, MaintenanceTaskDone).Progress
	if p.Percent != 100 {
		t.Errorf("%d%% done when finished, want 100", p.Percent)
	}
	if p.TablesDone != 3 || p.TablesTotal != 3 || p.TablesSkipped != 0 || p.BytesBefore-p.BytesAfter < before.Recoverable/2 {
		t.Errorf("progress %+v, want 3 tables and most of %d bytes back", p, before.Recoverable)
	}
	if after := storage(); after.Bytes > before.Bytes/2 || after.Recoverable >= CompactMinRecoverableBytes {
		t.Errorf("after: %+v, before: %+v", after, before)
	}
	if n := w.instantsLength(); n != length {
		t.Errorf("%d bytes of instants after compacting, want %d", n, length)
	}
}

// startBlockedCompaction runs a compaction that waits for friendly_instants, and returns its task, a
// function that lets it go on and a channel closed when the worker is done.
func (w *archiveWorld) startBlockedCompaction() (id int64, unblock func(), done chan struct{}) {
	w.t.Helper()
	blocker, err := w.db.Begin()
	if err != nil {
		w.t.Fatal(err)
	}
	w.t.Cleanup(func() { blocker.Rollback() })
	if _, err := blocker.Exec(`LOCK TABLE friendly_instants IN ACCESS SHARE MODE`); err != nil {
		w.t.Fatal(err)
	}
	id = w.queue(MaintenanceTaskCompact, MaintenanceTaskParams{Categories: []string{StorageInstants}})
	done = make(chan struct{})
	go func() {
		defer close(done)
		if _, err := RunMaintenanceTasks(w.dbCtx); err != nil {
			w.t.Errorf("RunMaintenanceTasks: %s", err)
		}
	}()
	eventually(w.t, "the compaction to reach the locked table", func() bool {
		var waiting bool
		err := w.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM pg_locks WHERE relation = 'friendly_instants'::regclass AND mode = 'AccessExclusiveLock' AND NOT granted)`).Scan(&waiting)
		return err == nil && waiting
	})
	return id, func() { blocker.Rollback() }, done
}

func waitFor(t *testing.T, done chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("the worker did not stop")
	}
}

// Time running out never cancels the running task; the one behind it does not start.
func TestMaintenanceCompact_GoesOnPastTheEnd(t *testing.T) {
	w := maintenanceWorld(t)
	w.start(30)
	id, unblock, done := w.startBlockedCompaction()
	behind := w.queue(MaintenanceTaskCompact, MaintenanceTaskParams{})
	w.timeUp()
	if err := CloseExpiredMaintenance(w.dbCtx); err != nil {
		t.Fatal(err)
	}
	if s := w.maintenance(); !s.Overdue {
		t.Errorf("state %+v, want overdue", s)
	}
	w.expectStatus(id, MaintenanceTaskRunning)
	unblock()
	waitFor(t, done)
	if p := w.expectStatus(id, MaintenanceTaskDone).Progress; p.TablesDone != 3 {
		t.Errorf("progress %+v, want the 3 tables compacted", p)
	}
	eventually(t, "maintenance to end with the task", func() bool { return !w.maintenance().Active })
	if err := CloseExpiredMaintenance(w.dbCtx); err != nil {
		t.Fatal(err)
	}
	w.expectStatus(behind, MaintenanceTaskCancelled)
}

// An admin's cancellation, of the task or of the whole maintenance, stops the compaction at once and
// leaves the data as it was.
func TestMaintenanceCompact_AdminCancels(t *testing.T) {
	for name, cancel := range map[string]func(*DatabaseContext, int64) error{
		"task": CancelMaintenanceTask,
		"maintenance": func(dbCtx *DatabaseContext, _ int64) error {
			return EndMaintenance(dbCtx)
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := maintenanceWorld(t)
			w.start(30)
			length := w.instantsLength()
			id, _, done := w.startBlockedCompaction()
			if err := cancel(w.dbCtx, id); err != nil {
				t.Fatal(err)
			}
			waitFor(t, done)
			w.expectStatus(id, MaintenanceTaskCancelled)
			if n := w.instantsLength(); n != length {
				t.Errorf("%d bytes of instants after cancelling, want %d", n, length)
			}
			if active := w.maintenance().Active; active != (name == "task") {
				t.Errorf("maintenance active = %v after cancelling the %s", active, name)
			}
		})
	}
}

// The growth ignores the days a cleanup shrank the database, and needs two samples.
func TestStorageGrowth(t *testing.T) {
	w := newArchiveWorld(t)
	tx, err := w.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM storage_samples`); err != nil {
		t.Fatal(err)
	}
	growth := func() sql.NullInt64 {
		t.Helper()
		var g sql.NullInt64
		if err := tx.QueryRow(StorageGrowthStmtSql, storageGrowthSamples).Scan(&g); err != nil {
			t.Fatal(err)
		}
		return g
	}
	add := func(day string, bytes int64) {
		t.Helper()
		if _, err := tx.Exec(`INSERT INTO storage_samples VALUES ($1, $2, 0)`, day, bytes); err != nil {
			t.Fatal(err)
		}
	}
	add("2026-01-01", 1000)
	if g := growth(); g.Valid {
		t.Errorf("growth %d with one sample, want none", g.Int64)
	}
	add("2026-01-02", 1300)
	add("2026-01-03", 200)
	add("2026-01-05", 500)
	if g := growth(); g.Int64 != 150 {
		t.Errorf("growth %d, want 600 added in 4 days", g.Int64)
	}
}
