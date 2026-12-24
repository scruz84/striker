# Tasks

## 1. New defaults and the one-off update

- [ ] 1.1 Add `backend/resources/sql/init131_lower_instant_retention_defaults.sql` (or the next free number). It holds a header comment with the why and the 2026-12-24 measurements, and one `DO` block guarded by the `schema_backfills` row `lower_instant_retention_defaults`. The block sets the defaults (`friendly_instants_keep_days` 1, `archive_keep_seasons` 0), moves 7 to 1 and 1 to 0 in `season`, and writes the marker. Verify that a fresh `go run ./cmd --initialize` reads 0 seasons and 1 day in `GET /v1/admin/overview`.
- [ ] 1.2 Add an integration test in `common/schema_integration_test.go` that runs inside a rolled-back transaction, deletes the marker and applies the file. Verify the spec's "New retention defaults reach existing worlds once" scenarios:
  - 7 days and 1 season become 1 and 0;
  - 14 days and 3 seasons stay;
  - 7 days and 2 seasons become 1 and 2;
  - the archive flag is untouched;
  - with the marker present, a re-apply keeps a saved 7 and 1.
- [ ] 1.3 Add `init131` to `TestStatsMigrations_RestartTakesNoBlockingLocks`, or give it its own check, and verify that a restart with the marker present takes no lock on `season`.
- [ ] 1.4 In `common/instantarchive_integration_test.go`, `TestInstantArchiveSettings` expects defaults off and 0, and `TestFriendlyInstantKeepDaysSetting` expects 1 day; update both doc comments. Verify both pass against Postgres.
- [ ] 1.5 Update the doc comment in `common/instantarchive.go` ("7 by default" becomes 1 day; the archive keeps 0 seasons by default) and verify that `grep -n "7 by default" backend/common` finds nothing.

## 2. Docs and spec

- [ ] 2.1 In `backend/README.md` "Admin tooling", change the friendly retention to "1 by default", the archive to "keeps 0 seasons by default", and mention the one-off move of 7 and 1. Verify that no other doc states the old defaults (`grep -rn "7 by default\|keeps 1" backend/README.md HOWTO_RUN.md ARCHITECTURE.md`).
- [ ] 2.2 Add `init131_lower_instant_retention_defaults.sql` to the Code map of `openspec/specs/match-data-retention/spec.md` (Schema line). Verify `openspec validate --all --strict` passes. No en/es locale or Help page change: no Rules tab text names a default, and this is not an engine change.

## 3. Checks

- [ ] 3.1 Backend `go build ./... && go vet ./... && go test ./...` (with Postgres and Redis for the integration tests); frontend `npx tsc --noEmit && npx oxlint && npx vitest run`.
- [ ] 3.2 After deploying, verify on production that `SELECT archive_instants_enabled, archive_keep_seasons, friendly_instants_keep_days FROM season` reads `true, 0, 1` and that the marker row exists. After the next 04:41 UTC pass, the engine log should show `instant archive (0 seasons kept)` and `friendly instant expiry (1 days kept)`.

## Workflow follow-up

- Archive the change (`/opsx:archive`) once it is implemented and merged.
