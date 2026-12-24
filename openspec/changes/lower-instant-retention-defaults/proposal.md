# Proposal

## Why

The production server is short on disk, and per-minute instants are the part of the database that
refills fastest. Every fixture stores about 96 instant rows, roughly 130 KB with their index. The
world plays about 2,900 league matches and 3,050 club friendlies a day. Measured on production on
2026-12-24, when the database was 16 GB, the current defaults let the instants settle at about
2.7 GB for friendlies (kept 7 days) and 7-14 GB for league matches (the previous finished season
plus the current one, with seasons of about 17 days and 54,810 league matches each).

## What Changes

- Club friendlies keep their instants for 1 day by default instead of 7
  (`season.friendly_instants_keep_days`).
- The season archive keeps 0 finished seasons by default instead of 1
  (`season.archive_keep_seasons`). With the archive on, only each country's current season keeps
  its per-minute detail. The archive itself stays off by default.
- An existing world that still holds the old defaults (7 days, 1 season) gets the new ones once,
  the first time the new version starts. Each value is checked on its own, so a value an admin set
  to something else stays. Admin changes made later are never overwritten.
- No range changes: 0-365 days, where 0 still keeps friendlies' instants for good, and 0-10
  seasons. Admins can still change both values in the Rules tab.

Expected effect on production, with the 2026-12-24 figures: `friendly_instants` at about 0.4 GB
instead of 2.7 GB, and `match_instants` at about 3.5 GB on average (at most about 7 GB) instead of
7-14 GB. Viewers lose the minute-by-minute detail (the zone duel and the rating scrubber) of last
season's matches and of friendlies older than a day. Results, chronicle, ratings and lineups stay.

An admin can set both values in the Rules tab today, without waiting for this change. The change
makes them the defaults, applies them on deploy and records them in the spec.

## Out of scope

Other levers from the same space review, each its own decision:
- days-based retention for league and cup instants;
- a shorter ledger retention than 180 days;
- dropping the unused `match_events_scorer_idx`;
- any retention for ratings, player match stats, events or lineups;
- fewer CPU friendlies (`max_friendlies_per_week`, 7 on production);
- shrinking the files on disk (`VACUUM FULL`).

## Open questions for the owner

- Should the season archive be on by default for a fresh world? This change keeps it off, so the
  0-season default only matters once an admin turns the archive on. Production already has it on.
- The one-off update cannot tell an admin who deliberately chose 7 days or 1 season from one who
  never touched the setting. Both get the new values. Assumed acceptable, since an admin can set
  them back in the Rules tab.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `match-data-retention`: the defaults of the instant archive setting (1 to 0 finished seasons
  kept) and of the friendly retention (7 days to 1), and their one-off application to existing
  worlds.

## Impact

- Backend:
  - new migration `resources/sql/init131_lower_instant_retention_defaults.sql`;
  - doc comment in `common/instantarchive.go`;
  - tests in `common/instantarchive_integration_test.go` and `common/schema_integration_test.go`.
- No API, frontend or locale change. The Rules tab shows the stored values, and its texts name no
  defaults.
- Docs: `backend/README.md` (Admin tooling) and the `match-data-retention` spec's Code map.
- Data: once deployed on a world holding the old values, the next daily pass (04:41 UTC) deletes
  last season's league and cup instants and the instants of friendlies older than 1 day. Deleted
  instants are never restored.
