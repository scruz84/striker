# Proposal

## Why

The database keeps growing, and almost all of the growth is the per-minute detail of matches. The
owner wants to delete that data and give the space back to the disk from the admin panel. Giving
space back locks each table while it is rewritten, so nobody should be playing meanwhile.

### What was measured

A one-country world (Spain, 310 clubs, default pyramid) was seeded on Postgres 16 and one full
season was simulated with the real engine: 2,790 league matches and 280 cup ties.

| | Size | Share |
| --- | --- | --- |
| Database after one season | 557 MB | 100% |
| Instants (`match_instants` 361, `cup_tie_instants` 37, `friendly_instants` 6) | 403 MB | 72% |
| `players` (47 of its 50 MB were dead space left by updates) | 50 MB | 9% |
| `player_match_stats`, `match_events`, `match_player_ratings` together | 38 MB | 7% |
| Everything else | 66 MB | 12% |

- A league match costs about 130 kB of instants. A season lasts 18 days, so by extrapolation the
  default four countries add about 1.6 GB of instants per season.
- **Deleting does not shrink the database.** Deleting every instant left it at 507 MB (from 511);
  compacting afterwards took it to 89 MB.
- Compacting `match_instants` (361 MB) took 2 s and `players` 0.2 s on a fast local disk. Production
  will be slower; the first run there gives the real figure.
- The season archive that already exists (`match-data-retention`) is **off by default**. With it on,
  freed space is reused by new matches, so compaction is an occasional task, not a routine.

## What Changes

- **Storage information** in a new admin tab, "Maintenance": total size, size per kind of data,
  estimated recoverable space, daily growth, and what each cleanup would free.
- **Maintenance mode**: an admin starts it for 5-180 minutes. Players see a maintenance page with a
  countdown and cannot sign in or use the API; admins keep access; the engine pauses. It ends by
  itself at the set time (or when the task running at that moment finishes), or earlier if the admin
  ends it.
- **Asynchronous tasks**, only while in maintenance: *clean up data* and *compact the database*. They
  are queued, run by the engine, and show their state and result in the panel.
- The interface and the API never name a database-specific command: the action is "Compact database"
  / "Compactar base de datos".

## Out of scope

- Deleting matches, results, events, ratings, statistics or lineups: history, records and the match
  page read them.
- A free table picker: deleting from an arbitrary table breaks references and the game.
- Scheduling a maintenance window for later, or warning players in advance.
- **Storing a match's instants in one row instead of about 95.** Measured on the same data: 99 MB
  became 12 MB (8 times less) with nothing lost, because Postgres only compresses rows over about
  2 kB. All reads already load the whole match. It tackles the cause and has its own change:
  `store-instants-in-one-row`.

## Owner decisions

Decided by the owner:

- **When time runs out with a task running, the panel warns and the task goes on.** Maintenance then
  lasts until that task finishes, and ends by itself: letting players in earlier would leave their
  requests hanging on the locked table. Tasks still queued do not start.

Defaults taken, open to change:

- **"All finished matches" is offered as a cleanup**, including the current season, behind an extra
  confirmation. Those matches lose their minute-by-minute view.
- **`pg_stat_statements` is not required.** It measures queries, not sizes; every figure here comes
  from built-in Postgres functions. Requiring it would also break the bundled Postgres of
  `docker-compose.yml`, which does not preload it. It could feed a "slowest queries" panel later.
- Matches that kick off during maintenance are played when it ends. The panel warns how many there are.

## Capabilities

### New Capabilities
- `maintenance-mode`: storage information, maintenance windows, access while active, tasks.

### Modified Capabilities
- `match-data-retention`: cleanup on demand.
- `engine-replicas`: pausing the engine and catching up on skipped jobs.

## Impact

- Backend: new `common/maintenance.go`, `common/maintenancetasks.go`, `common/storage.go`,
  `engine/maintenance.go`, `handlers/maintenanceHandlers.go`, `service/maintenancegate.go`; changes in
  `engine/scheduler.go`, `common/instantarchive.go`, `common/enginelocks.go`,
  `handlers/liveMatchHandlers.go`, `handlers/adminHandlers.go`, `service/fmservice.go`; migration
  `init131_maintenance_mode.sql`.
- Frontend: new `features/admin/MaintenanceTab.tsx` and `features/maintenance/MaintenancePage.tsx`;
  changes in `adminTabs.ts`, `AdminPage.tsx`, `app/Layout.tsx`, `api/client.ts`, `api/hooks.ts`, en/es
  locales.
- No game rule changes, so the Help page's engine figures stay as they are.
