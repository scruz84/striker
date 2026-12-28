# Proposal

## Why

Per-minute match instants are 72% of the database, and maintenance (`add-maintenance-mode`) only
deals with them once they are there. They take so much because of how they are stored: a row per
minute, about 96 per match. Postgres only compresses values over about 2 kB and a minute has 1.3 kB, so
nothing is compressed although consecutive minutes are nearly equal. Every read and write already
handles the whole match.

## What Changes

- A match's instants are one row: the JSON list of its minutes, which Postgres compresses.
- A migration converts the matches already stored, with nothing lost, when the new version starts. It
  gives the space back to the disk by itself.
- The recoverable space shown to admins also counts the large values Postgres stores apart from their
  row, where the instants now are.
- A cleanup's result counts matches only: there are no per-minute records to count any more.

No screen, API answer to players or game rule changes.

## Measurements

One simulated season of a one-country world (2,790 league matches, 266,760 minutes), Postgres 16:

| | before | after |
|---|---|---|
| `match_instants` | 361 MB | 37 MB |
| whole database | 473 MB | 149 MB |
| per match | 132 kB | 13.5 kB |

The migration took 4-6 s on a fast local disk. Every stored value of the 266,760 minutes was compared
before and after: identical.

## Risks

- **Older versions cannot use the converted tables**: rolling back needs a backup from before the
  upgrade. An engine of the old version still running fails to save matches; the new one plays them 10
  minutes later, but after three failures a match is settled 0-0, so no old engine may be left running.
- Matches cannot be saved while the migration runs, and it needs free disk for the smaller copy.

## Capabilities

### Modified Capabilities
- `match-data-retention`: one row per fixture.
- `maintenance-mode`: recoverable space counts large values.

## Impact

- Backend: new `common/matchinstants.go` and `init132_instants_one_row.sql`; `common/matchresult.go`,
  `common/instantarchive.go`, `common/storage.go`, `common/maintenancetasks.go`.
- Frontend: the cleanup result text.
