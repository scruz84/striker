# Design

## Context

See proposal.md (Why) for the measurements behind the change.

- Both settings are columns of the singleton `season` row, and their defaults are column defaults.
  `archive_keep_seasons` defaults to 1 in `init.sql`, and `friendly_instants_keep_days` to 7 in
  `init121_friendly_instant_retention.sql`. Neither file may be edited.
- A fresh world's row comes from `handlers.createSeason` (`INSERT INTO season DEFAULT VALUES`).
  `InitializeGame` deletes and re-creates the row. `RecreateLeaguesKeepingUsers` updates it in
  place, so the settings survive it. No Go or TypeScript code states the defaults: the Rules tab
  shows the stored values, and its texts name no numbers.
- `EnsureSchema` applies every numbered migration on every svc and engine start, each file as one
  transaction, under the session advisory lock `schemaMigrationLockKey`. On a brand-new database
  the numbered files run right after `init.sql`, before `--initialize` inserts the season row.
- One-off data changes record themselves in `schema_backfills`, which `init123` creates (see its
  `player_match_stats` backfill).

## Goals / Non-Goals

**Goals:**
- New column defaults: 1 friendly day and 0 kept seasons.
- A world still on 7 days and 1 season moves to the new values exactly once.
- After that first run, a restart takes no lock on `season`.

**Non-Goals:**
- No change to how the daily pass selects fixtures, to its schedule or batch size, or to the
  setting ranges.

## Decisions

1. **One new migration, `backend/resources/sql/init131_lower_instant_retention_defaults.sql`** (or
   the next free number if another change ships first). The file holds one `DO` block that runs
   only while `schema_backfills` has no `lower_instant_retention_defaults` row. The block:
   - sets the new defaults with `ALTER TABLE season ALTER COLUMN friendly_instants_keep_days SET DEFAULT 1`
     and `ALTER COLUMN archive_keep_seasons SET DEFAULT 0`;
   - updates the values with `UPDATE season SET friendly_instants_keep_days = 1 WHERE friendly_instants_keep_days = 7`
     and `UPDATE season SET archive_keep_seasons = 0 WHERE archive_keep_seasons = 1`;
   - inserts the marker row.

   *Alternatives:*
   - Plain re-runnable statements would reset an admin's later 7 or 1 on every restart. The
     `ALTER TABLE` would also take an ACCESS EXCLUSIVE lock on `season` at every start, the
     init120 lesson.
   - Checking `pg_attrdef` before altering would avoid the lock, but it could not protect the
     values from being reset.
   - Editing `init.sql` or `init121` is not allowed.

2. **Only the old values move, each on its own.** A value other than 7 or 1 is the admin's choice
   and stays. The archive's on/off flag is never touched. *Alternative:* forcing 1 and 0 everywhere
   would override deliberate choices; leaving existing worlds alone would not help production.

3. **Safe with several replicas.** The advisory lock serializes the svc and engine starts. The
   updates and the marker commit in the file's single transaction, so a crash leaves either all of
   it or none, and the next start retries. On a brand-new database the block runs before any
   season row exists: the updates touch nothing, the marker is written, and `--initialize` inserts
   the row with the new defaults.

4. **No Go constants.** The defaults keep living only in the schema. The doc comment in
   `common/instantarchive.go` that says "7 by default" is updated.

The change adds no `TRANSACTION_*` reason, no notification key, no API field and no locale string.
It does not touch the game engine, so the Help page stays as it is.

## Risks / Trade-offs

- [The first daily pass after deploy deletes a lot at once] → It runs in batches of 200 fixtures, as
  today. On 2026-12-24 `match_instants` held only the 7 days since its manual purge (2.6 GB), so
  the first pass deletes at most part of that plus friendly instants older than a day. Postgres
  reuses the freed space; the files only shrink with `VACUUM FULL` (out of scope).
- [Viewers lose last season's minute-by-minute detail and friendlies' after 24-48 hours] → The match
  pages already show an archived match without instants. Results, chronicle, ratings and lineups
  stay.
- [An admin's deliberate 7 or 1 is indistinguishable from the old default] → It is moved once.
  README and spec say so, and the Rules tab can set it back.
- [The archive stays off by default, so the 0-season default does nothing on a fresh world until
  enabled] → This is the proposal's open question.

## Migration Plan

1. Deploy. The first svc or engine start applies `init131` once.
2. The next daily pass at 04:41 UTC applies the new retention.
3. Check on production that `season` reads 0 seasons and 1 day and that the marker exists. The
   engine log should show `instant archive (0 seasons kept)` and `friendly instant expiry (1 days kept)`.

Rollback: set the values back in the Rules tab. Re-running the migration does nothing, and deleted
instants are not restored.
