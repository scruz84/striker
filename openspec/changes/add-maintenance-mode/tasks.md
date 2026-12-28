# Tasks

Three pull requests, each useful on its own: 1 (storage), 2 (mode), 3 (tasks).

## 1. Storage information

- [ ] 1.1 Migration `init131_maintenance_mode.sql` with `storage_samples`; add it to `TestStatsMigrations_RestartTakesNoBlockingLocks`
- [ ] 1.2 `common/storage.go`: sizes, estimate, growth; daily sample job with a slot claim. Verify with an integration test (delete rows, check the estimate) and a concurrent one for the job
- [ ] 1.3 `GET /v1/admin/storage`, cached 60 s. Verify it is refused without an admin session (`service/security_test.go`)
- [ ] 1.4 "Maintenance" tab with the storage section, en/es. Verify `MaintenanceTab.test.tsx` and `adminTabs.test.ts`

## 2. Maintenance mode

- [ ] 2.1 Tables `maintenance_windows` and `maintenance_skipped_jobs`, in a new migration if `init131` has shipped
- [ ] 2.2 `common/maintenance.go`: start, change end, end, read. Verify two concurrent starts leave one window, that it expires with no engine, and that it stays active past its end while the task lock is held
- [ ] 2.3 `service/maintenancegate.go`: gate, sign-in, public status, WebSocket close, 409 on admin engine actions. Verify with a test over every authenticated route that a non-admin gets 503 and an admin gets in
- [ ] 2.4 Engine pause and catch-up in `instrumentedJob`, `LockNamespaceMaintenance`. Verify with a concurrent integration test and the weekly job skipped
- [ ] 2.5 `MaintenancePage`, admin banner, 503 handling in `api/client.ts`, mode controls in the tab, en/es. Verify tests for the player, the admin and the automatic return
- [ ] 2.6 Gauge `striker.maintenance.active`

## 3. Tasks

- [ ] 3.1 Table `maintenance_tasks`, queue and worker (`engine/maintenance.go`). Verify two replicas run a task once, and that a dead replica's task is retaken
- [ ] 3.2 Cleanup: seasons kept, every finished match, notifications, sessions. Verify a live match and one with pending effects keep their instants
- [ ] 3.3 Compaction: selection, order, lock tries, admin cancellation. Verify size before and after, that it goes on past the set end, and that a cancelled table keeps its rows
- [ ] 3.4 Task section in the tab with confirmations and the overdue warning (also on the players' page), en/es. Verify that no locale string says "vacuum" or "postgres"

## 4. Specs, docs and checks

- [ ] 4.1 Update the specs and their Code maps (`maintenance-mode`, `match-data-retention`, `engine-replicas`, `observability`) and the space paragraph in `backend/README.md`
- [ ] 4.2 Backend `go build ./... && go vet ./... && go test ./...`, with and without `STRIKER_TEST_DB_DSN`
- [ ] 4.3 Frontend `npx tsc --noEmit && npx oxlint && npx vitest run`
