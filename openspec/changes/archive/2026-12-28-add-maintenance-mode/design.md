# Design

## Decision 1: a window is active by its dates, not by a flag

`maintenance_windows (window_id, started_at, ends_at, ended_at, end_reason, started_by)` (`started_by` is
set to NULL if that user is deleted). A window is
active while `ended_at IS NULL` and either `now() < ends_at` or a task is still running. Leaving
therefore needs no process to be alive: if the engine dies mid-window, players still get back in.

"A task is still running" is read from the database, not from the task's row, which would stay
`running` for ever after a crash: it means that the worker's exclusive advisory lock (Decision 3) is held
in `pg_locks`. The worker runs its statements on the connection that holds the lock. Tested by killing
the client in the middle of a compaction: Postgres finished it, kept the lock meanwhile, and released it
when done. So the lock lasts exactly as long as tables can be blocked.

From `ends_at` on, the window is *overdue*: the status says so, the panel warns the admin, the
players' page says it is taking longer than planned, and no other task or skipped job starts. The engine later stamps `ended_at`
and `end_reason` (`expired` or `admin`) for the history. Starting first closes any expired window, in
the same transaction; a partial unique index on open windows stops two admins opening two.

Each `--svc` process reads the state every 2 s and keeps it in memory, so an ordinary request costs
nothing. The query returns the seconds left by the database clock. If a read fails, the last known
state stays, and expires locally unless a task was running.

## Decision 2: who gets in

A gate runs in every authenticated group right after the JWT check and before `ActivityMiddleware`.
While active, a non-admin gets `503`, `Retry-After` and `{"code":"maintenance","endsAt":...}`. It is a
503 and not a 401/403 because the frontend reads those as "signed out".

- `POST /v1/login`: the identity is verified first; a non-admin is refused before any account is
  created. An admin can sign in, otherwise an expired session would lock them out of the panel.
- Live-match WebSockets of non-admins close when a window starts.
- `GET /v1/maintenance` is public and answers from memory.
- `/healthz` keeps answering 200; a 503 would make Docker or a load balancer drop the service, admins
  included.
- Admin actions that run engine work (`simulate`, `finish-stuck-matches`, `pay-wages`,
  `advance-season`, `inject-free-agents`, `recreate-leagues`, `initialize`, ...) answer 409.

## Decision 3: pausing the engine

Every scheduled job already goes through `instrumentedJob` (`engine/scheduler.go`), so that is the only
place to touch. Each run takes a shared session advisory lock (`LockNamespaceMaintenance` = 10)
without waiting, after checking that no window is active; if either says no, the run is skipped. The
runs of one process share one connection for it. The task
worker takes the same lock exclusively, so it starts only once the running jobs of every replica have
finished, and no job can slip in between. The worker's own job is not gated.

Matches need no special handling: the simulable queries have no lower bound on the kickoff, so the
first tick after the window plays what is due, and the replay catches up to the current minute. Replays
in progress keep publishing to Redis; their database writes wait for the table being compacted.

Jobs that fire once a day or week would lose their turn (`free_agent_injection` for a whole week).
A skipped run is recorded in `maintenance_skipped_jobs (job_name, skipped_at)`; after the window each
replica fires the recorded jobs once, and `claimRun` leaves one winner as usual. It applies to
`free_agent_progression`, `free_agent_injection`, `birthdays`, `account_lifecycle`, `offer_response`,
`international_cup` and `instant_archive`.

The 180-minute cap also limits the backlog. In the measurement run, where many rounds of the same clubs
were played at once, 72 post-match updates (experience, stamina) failed with a deadlock and were lost.
With 3 hours a club has at most a league match plus a cup tie or friendly waiting. Retrying those
updates on a deadlock is worth a separate fix.

## Decision 4: tasks

`maintenance_tasks (task_id, window_id, kind, params jsonb, status, progress jsonb, error, attempts,
cancel_requested, created_at, started_at, finished_at)`. `kind` is `cleanup` or `compact`; `status` is `queued`, `running`, `done`,
`failed` or `cancelled`. The API inserts a row and answers 202. An engine job fires every 5 s; the
replica that gets the exclusive lock runs the queue in order. The panel polls every 3 s.

If the replica dies, its lock is released; the next one finds the `running` row and queues it again
before the window's set end (up to 3 attempts), or marks it `failed` (interrupted) otherwise. Both kinds can be repeated
safely. Queued tasks left when the window ends become `cancelled`.

**Cleanup** reuses the archive's batches of 200 fixtures. Options:
- instants of league matches and cups, keeping 0-10 finished seasons (`ArchiveOldInstants`);
- instants of every finished match: played, kickoff before `LiveBroadcastCutoff()` and no row in
  `pending_post_match_effects`, so no replay or pending effect loses its source;
- read notifications older than 30 days, which nothing prunes today;
- expired rows of `http_sessions`, which nothing prunes either.

**Compact** runs `VACUUM (FULL, ANALYZE)` table by table, most recoverable space first, on a dedicated
connection outside any transaction.
- Only tables with at least 8 MB recoverable, or every table of the kinds of data the admin picks
  (instants, matches, players, notifications, the rest). Large tables are measured again first.
- Never `users`, `season`, `http_sessions`, `maintenance_*`, `storage_samples` or `engine_job_runs`: the gate and the panel
  read them, and a lock there would freeze the panel. They are small.
- `lock_timeout` 30 s, up to 3 tries: a waiting exclusive lock blocks every later reader.
- No time limit: a compaction that passes the set end goes on through its remaining tables.
- Only an admin cancels, with "Cancel task" or "End now", after a confirmation. The API asks
  the database to cancel what the connection holding the lock is executing (`pg_cancel_backend`), so it
  also stops a compaction whose engine died; the worker repeats it every second until the task stops.

Compacting a table needs free disk for its compacted copy. The application cannot see the free disk
(Postgres may be on another machine), so the panel states the space needed and asks to check it.

## Decision 5: storage information without extensions

`pg_database_size`, `pg_total_relation_size`, `pg_class` and `pg_stats`. Recoverable space is the table
size minus rows × average row width. Checked against `pgstattuple` after deleting 72% of
`match_instants`: 258 MB estimated, 256 MB real. On small tables the error is relatively larger
(1.4 MB estimated against 0.1 real), hence the 8 MB threshold and the word "estimated". The dead-row
counter is not used: it drops to 0 after a routine cleanup although the file is still as large.

The answer is cached for 60 s. A daily job stores `storage_samples (day, database_bytes,
instants_bytes)`, which gives the growth per day: the figure that says when maintenance is due. A day
the database shrank counts as no growth, or a cleanup would hide how fast it fills up.

## Decision 6: frontend

`api/client.ts` recognises the 503 with code `maintenance` and stores it in the query cache; `Layout`
then shows `MaintenancePage` (countdown, legal links, admin sign-in). It asks `GET /v1/maintenance`
every 20 s and, once over, reloads the data after a random 0-10 s, so all players do not return in the
same second. Admins see a banner with the time left on every page.

Tab "Maintenance", top to bottom: storage, mode (duration, start, extend, end now), tasks. Starting asks
for confirmation and names the matches that kick off within the chosen time. Cleanup confirms with what
will be lost.

## API

| Method and path | Use |
| --- | --- |
| `GET /v1/maintenance` | Public: active, end time, overdue |
| `GET /v1/admin/storage` | Sizes, estimates, growth |
| `GET /v1/admin/maintenance` | Window, tasks, last windows |
| `GET /v1/admin/maintenance/fixtures?minutes=` | Matches due in that time. Apart, because it reads tables that a compaction blocks |
| `POST /v1/admin/maintenance` | Start: `{"minutes": 5-180}` |
| `PUT /v1/admin/maintenance` | New end: `{"minutes": 5-180}` from now |
| `DELETE /v1/admin/maintenance` | End now, cancelling tasks (confirmed in the panel) |
| `POST /v1/admin/maintenance/tasks` | Queue a cleanup or a compaction (202) |
| `DELETE /v1/admin/maintenance/tasks/:id` | Cancel a task |

## Names

- Migration `resources/sql/init131_maintenance_mode.sql`: `maintenance_windows`, `maintenance_tasks`,
  `maintenance_skipped_jobs`, `storage_samples`. Re-runnable (`IF NOT EXISTS`, indexes guarded with
  `to_regclass`).
- `TRANSACTION_*` reasons: none. Notification keys: none.
- Metric: gauge `striker.maintenance.active` (0/1), so alerts on overdue matches can ignore a window.

## Rejected

- **Compacting without blocking (`pg_repack`)**: an extension plus an external program on the database
  server; the bundled image has neither.
- **State in Redis**: losing Redis would end maintenance in the middle of a compaction.
- **Running tasks in `--svc`**: an API restart would kill them, and the engine already has the locks.
