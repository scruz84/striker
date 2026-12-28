# Proposal

## Why

A cleanup deletes the minute-by-minute detail of every competition or of none, and an admin may want
to keep some, for example the cups and the national teams. Deleting it row by row also leaves the space
taken until a compaction, which on a table of several GB keeps players out for longer. And a compaction only
says how many tables are done, so it looks stuck while it works on the largest one.

## What Changes

- A cleanup of match detail asks which of 7 kinds of match lose it, all of them at first.
- Deleting it for every finished match empties the table and puts back what stays (matches still shown live,
  kinds not chosen), so the space goes back to the disk at once.
- A running compaction shows the percentage done, by the size of the tables.

## Out of scope

- The daily archive pass and its settings: they still cover every kind of match.
- Deleting old seasons still goes in batches, because most rows of a table may have to stay; a compaction gives
  that space back.

## Capabilities

### Modified Capabilities
- `match-data-retention`: kinds of match of a cleanup, and its space.
- `maintenance-mode`: progress of a compaction.

## Impact

- Backend: `common/instantarchive.go`, `common/maintenancetasks.go`. No migration.
- Frontend: `features/admin/MaintenanceTab.tsx`, `admin.cleanup.*` and `admin.compact.*` strings.
