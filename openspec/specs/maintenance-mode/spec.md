# maintenance-mode Specification

## Purpose
Maintenance mode: an admin closes the game to players for a set time, deletes old data and compacts
the database, after seeing how large it is and what takes the space. What a cleanup deletes is in
`match-data-retention`, and how the engine pauses in `engine-replicas`.

## Requirements

### Requirement: Storage information
The admin web SHALL show the database's total size, the size and estimated recoverable space of each kind of data, the share taken by per-minute instants, and the average daily growth over the last 30 daily samples, where a day it shrank counts as no growth. The figures MUST NOT need any database extension and MAY be up to 60 seconds old. Only admins can read them.

#### Scenario: Deciding when to act
- **WHEN** an admin opens the Maintenance tab on a 557 MB database holding 403 MB of instants
- **THEN** it shows both sizes and that instants take 72%

#### Scenario: Space left by a deletion
- **WHEN** 72% of a 358 MB table was deleted and the table was not compacted
- **THEN** its size is still 358 MB and about 258 MB are shown as recoverable

#### Scenario: Not enough samples
- **WHEN** there are fewer than 2 daily samples
- **THEN** the growth reads as not available yet

### Requirement: Starting maintenance
An admin SHALL start maintenance for a whole number of minutes from 5 to 180 (30 proposed). At most one window is active at a time. Before starting, the admin web MUST ask for confirmation and say how many matches kick off within that time.

#### Scenario: Start
- **WHEN** an admin starts maintenance for 30 minutes at 10:00
- **THEN** it is active until 10:30 and every API process applies it within 3 seconds

#### Scenario: Duration out of range
- **WHEN** an admin asks for 181 minutes
- **THEN** the request is rejected and maintenance does not start

#### Scenario: Two admins at once
- **WHEN** two admins start maintenance at the same instant
- **THEN** one window is created and the other admin gets a conflict

### Requirement: Maintenance ends by itself
Maintenance SHALL end at its set time with no action from anyone, even if the engine is stopped. An admin MAY end it earlier, which cancels its tasks after a confirmation, or set a new end 5 to 180 minutes from now. If a task is running at the set time, it MUST NOT be cancelled: the admin web warns that time is up, and maintenance ends when that task finishes. Tasks not started by then MUST be marked cancelled.

#### Scenario: Time runs out
- **WHEN** maintenance set to end at 10:30 reaches 10:30 with no task running
- **THEN** players can use the game again within 3 seconds

#### Scenario: Engine stopped
- **WHEN** every engine replica is down when the end time arrives
- **THEN** players can still use the game again

#### Scenario: Task still running
- **WHEN** maintenance is set to end at 10:30 and a compaction finishes at 10:37
- **THEN** from 10:30 the admin web warns that time is up and the operation goes on, players stay out, and the game opens within 3 seconds of 10:37

#### Scenario: Another task queued
- **WHEN** time runs out during a cleanup with a compaction queued behind it
- **THEN** the cleanup finishes, the compaction is marked cancelled and maintenance ends

#### Scenario: Admin ends it during a compaction
- **WHEN** an admin confirms ending maintenance while a table is being compacted
- **THEN** the compaction is cancelled, that table keeps its data and size, and the tables already compacted stay compacted

#### Scenario: More time
- **WHEN** an admin sets a new end 60 minutes from now
- **THEN** maintenance lasts until then and the running task goes on

### Requirement: Access during maintenance
While maintenance is active, authenticated API requests and sign-ins of users who are not admins SHALL be refused with status 503, the code `maintenance` and the end time, and their live-match connections closed. Admins MUST be able to sign in and use the API. A refused sign-in MUST NOT create an account. `/healthz` MUST keep answering 200.

#### Scenario: Player
- **WHEN** a signed-in player opens the dashboard during maintenance
- **THEN** the API answers 503 and their session is kept for afterwards

#### Scenario: New player
- **WHEN** someone signs in for the first time during maintenance
- **THEN** they are refused and no account is created

#### Scenario: Admin session expired
- **WHEN** an admin whose session expired signs in during maintenance
- **THEN** they get in and can open the Maintenance tab

#### Scenario: Health check
- **WHEN** Docker checks `/healthz` during maintenance
- **THEN** it answers 200 and the service is not restarted

### Requirement: Maintenance page
During maintenance a non-admin SHALL see a page, in their language, with the time left, or that it is taking longer than planned once the set time has passed; the legal texts and the admin sign-in stay reachable. When maintenance ends the page MUST return to the game without a manual reload, within 40 seconds. Admins SHALL see a banner with the time left on every page.

#### Scenario: Automatic return
- **WHEN** maintenance ends while a player has the page open
- **THEN** the game loads again by itself within 40 seconds

### Requirement: Maintenance tasks run in the background
An admin SHALL queue cleanups and compactions only while maintenance is active; the request answers at once. Tasks run one at a time in the order queued, on one engine replica, after every running engine job has finished. The admin web SHALL show each task's state (queued, running, done, failed or cancelled), its progress and its result, and allow cancelling it.

#### Scenario: Closing the browser
- **WHEN** an admin queues a cleanup and a compaction and closes the browser
- **THEN** both run, and their results show when the admin returns

#### Scenario: Outside maintenance
- **WHEN** an admin queues a compaction with no active maintenance
- **THEN** it is rejected

#### Scenario: Buttons outside maintenance
- **WHEN** an admin looks at the cleanup or the compaction with no active maintenance, or once its time is up
- **THEN** the button is disabled and the reason is shown next to it

#### Scenario: Two replicas
- **WHEN** two engine replicas look for queued tasks at the same instant
- **THEN** each task runs once

#### Scenario: Replica stops halfway
- **WHEN** the replica running a task stops and maintenance is still active
- **THEN** another replica runs the task again

### Requirement: Compact database
Compacting SHALL return deleted data's space to the disk, one table at a time, starting with the most recoverable space. The admin web SHALL offer everything (selected at first) or some kinds of data; a request naming no kind covers tables with at least 8 MB recoverable. It MUST NOT change any data. The result SHALL show the size before and after. The admin web MUST say how much free disk it may need, and its texts MUST NOT name a database product or command.

#### Scenario: After a cleanup
- **WHEN** all instants were deleted from a 557 MB database and an admin compacts it
- **THEN** the database shrinks and the task shows the size before and after

#### Scenario: Everything
- **WHEN** an admin chooses to compact everything
- **THEN** during maintenance the button is available without choosing each kind of data, and every kind is compacted

#### Scenario: Nothing to recover
- **WHEN** a request names no kind and no table has 8 MB recoverable
- **THEN** the task finishes as done with 0 recovered

#### Scenario: One table fails
- **WHEN** a table cannot be locked after 3 tries of 30 seconds
- **THEN** it is reported as skipped and the next table is compacted

### Requirement: Recoverable space of match instants
The estimated recoverable space SHALL include the space deleted match instants leave, right after a cleanup too. It MUST NOT report more than compacting gives back by over 10%.

#### Scenario: Old seasons deleted
- **WHEN** an admin deletes the instants of 4 of every 5 matches from a 37 MB table
- **THEN** about 29 MB are shown as recoverable, and compacting gives them back

### Requirement: Progress of a compaction
While a compaction runs, the admin web SHALL show the percentage done, updated at least every 5 seconds. Each table counts by its size and moves the percentage while it is being compacted, not only when it finishes. The percentage MUST NOT go down. Until the tables to compact are known it says that it is getting ready.

#### Scenario: One large table
- **WHEN** a table holding 80% of the data to compact is half copied and nothing else is done
- **THEN** the percentage shows about 36%, since copying counts as 90% of a table's work

#### Scenario: Finished
- **WHEN** the compaction finishes
- **THEN** it shows the size before and after

## Code map

- Windows, state and the engine's lock: `backend/common/maintenance.go` (`GetMaintenanceState`,
  `StartMaintenance`, `SetMaintenanceEnd`, `EndMaintenance`, `MaintenanceWatcher`, `EngineRunLock`).
- Tasks: `common/maintenancetasks.go` (`RunMaintenanceTasks`, `cleanUp`, `compact`, `tablesToCompact`,
  `vacuumTables`; `watchTable` and `compactPercent` for its percentage), run by `RunMaintenance` (`engine/maintenance.go`).
- Storage: `common/storage.go` (`GetStorageInfo`, `recoverableBytes`, `recoverableLargeBytes`,
  `CompactMinRecoverableBytes`, `neverCompacted`), sampled daily by `StorageSampleJob`
  (`engine/maintenance.go`).
- Access and endpoints: `handlers/maintenanceHandlers.go` (`MaintenanceGate`, `refuseSignIn`,
  `RefuseDuringMaintenance`), routes in `service/fmservice.go`.
- Schema: `resources/sql/init131_maintenance_mode.sql`.
- Frontend: `features/admin/MaintenanceTab.tsx`, `features/maintenance/MaintenancePage.tsx`,
  `app/MaintenanceBanner.tsx`, `app/Layout.tsx`, `useMaintenance` (`api/hooks.ts`), strings
  `maintenance.*` and `admin.{storage,maintenance,maintenanceTasks,cleanup,compact}.*`.
- Tests: `common/maintenance_test.go`, `maintenance_integration_test.go` in `common`, `engine` and
  `service`, `MaintenanceTab.test.tsx`, `Layout.test.tsx`, `api/maintenance.test.tsx`.
