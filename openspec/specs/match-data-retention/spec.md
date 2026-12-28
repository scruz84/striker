# match-data-retention Specification

## Purpose
States which stored match data the game keeps and for how long, so an admin can bound database
growth by archiving the per-minute detail of old seasons while every match keeps its record. It also
bounds the append-only logs that are only ever read over a short recent window.

## Requirements

### Requirement: Instant archive setting
The game SHALL have one global instant archive setting: whether it is enabled (default off) and how many finished seasons keep their per-minute instants (default 1, an integer from 0 to 10). While it is off, no league match or cup tie loses its instants, and friendlies lose them only through the friendly retention.

#### Scenario: Fresh world
- **WHEN** a world is created or an existing database is upgraded
- **THEN** the archive is off and keeps 1 finished season

#### Scenario: Off keeps every season
- **WHEN** the archive is off and the daily archive pass fires
- **THEN** no instant of any league match, cup tie or national-team friendly is deleted

### Requirement: Admin configures the archive
An admin SHALL see and change both values in the admin web's Rules tab. A save with a count outside 0-10 MUST be rejected with no change. Only admins can read or change the setting.

#### Scenario: Turning it on
- **WHEN** an admin enables the archive with 2 seasons kept and saves
- **THEN** the admin overview reports it enabled with 2 seasons kept

#### Scenario: Count out of range
- **WHEN** an admin saves 11 seasons kept
- **THEN** the save is rejected and the setting is unchanged

#### Scenario: Not an admin
- **WHEN** a non-admin user calls the archive setting endpoint
- **THEN** the request is refused and the setting is unchanged

### Requirement: Friendly instants are kept for a number of days
The game SHALL have a global friendly retention: how many days a played friendly keeps its per-minute instants (default 7, an integer from 0 to 365, 0 meaning for good). Every day, whether the season archive is on or off, a played club friendly that kicked off more than that many days ago SHALL lose its instants. National-team friendlies, World Cup group matches included, are few and are left to the season archive.

#### Scenario: Old friendly
- **WHEN** friendlies keep 7 days and a club's friendly kicked off 8 days ago
- **THEN** the next daily pass deletes its instants and keeps its result, chronicle, ratings and lineups

#### Scenario: Recent friendly within the days kept
- **WHEN** friendlies keep 7 days and a friendly kicked off 2 days ago
- **THEN** it keeps its instants

#### Scenario: Friendlies expire with the archive off
- **WHEN** the season archive is off and friendlies keep 7 days
- **THEN** the daily pass still deletes the instants of friendlies older than 7 days, and no league match or cup tie loses its instants

#### Scenario: National-team friendly
- **WHEN** a national-team friendly or World Cup group match kicked off more than the days kept ago
- **THEN** it keeps its instants until the season archive archives it

#### Scenario: Zero days keeps friendlies
- **WHEN** an admin saves 0 days
- **THEN** no friendly loses its instants through this rule

### Requirement: Admin configures the friendly retention
An admin SHALL see and change the friendly retention's days in the admin web's Rules tab. A save outside 0-365 MUST be rejected with no change. Only admins can change it.

#### Scenario: Changing the days
- **WHEN** an admin saves 14 days
- **THEN** the admin overview reports 14 days and friendlies keep their instants for 14 days

#### Scenario: Days out of range
- **WHEN** an admin saves 366 days
- **THEN** the save is rejected and the setting is unchanged

### Requirement: Which league matches and domestic cups are archived
With the archive on and K seasons kept, a country whose current season is S SHALL have archived every played league match of its leagues with season ≤ S − 1 − K, and every tie of its domestic cups and playoffs of those seasons once that cup is completed. The current season is never archived.

#### Scenario: Keeping one season
- **WHEN** the archive is on with 1 season kept and Spain is in season 5
- **THEN** Spain's league matches, cup ties and playoff ties of seasons 1-3 lose their instants, and those of seasons 4 and 5 keep them

#### Scenario: Keeping none
- **WHEN** the archive is on with 0 seasons kept and Spain is in season 5
- **THEN** only Spain's season 5 matches keep their instants

#### Scenario: Countries advance on their own
- **WHEN** Spain is in season 5 and France in season 4, with 1 season kept
- **THEN** Spain's season 3 is archived and France's season 3 is not

### Requirement: Which international cups are archived
A cup belonging to a region (regional club cups and international knockout cups) SHALL be archived once completed and its edition E satisfies E ≤ N − 1 − K, where N is the newest edition of that region and K the seasons kept.

#### Scenario: Regional edition
- **WHEN** the archive keeps 1 season and a region has editions 1-4, with edition 2 completed
- **THEN** the ties of editions 1 and 2 lose their instants, and those of editions 3 and 4 keep them

### Requirement: Which friendlies are archived
With the season archive on, a played friendly SHALL also be archived when its kickoff is earlier than the first league kickoff of season S − K in its home team's country (S being that country's current season, K the seasons kept). This covers national-team friendlies and World Cup group matches. If that season has no league match, no friendly of that country is archived.

#### Scenario: Friendly from an archived season
- **WHEN** the archive keeps 1 season, Spain is in season 5, and a Spanish club hosted a friendly before Spain's first season-4 league match
- **THEN** that friendly loses its instants

#### Scenario: Recent friendly
- **WHEN** the same club hosted a friendly after Spain's first season-4 league match
- **THEN** that friendly keeps its instants

### Requirement: Archiving keeps the match record
Archiving SHALL delete only per-minute instants. A match's result, events, stored ratings, lineups, substitutions, orders, attendance, weather and referees MUST stay, and an archived match MUST appear in standings, history, statistics and the match viewer as before.

#### Scenario: Viewing an archived match
- **WHEN** a viewer opens an archived league match
- **THEN** it shows its score, chronicle and stored ratings, and its Tácticas tab shows only the lineups pitch

### Requirement: Daily archive pass
The engine SHALL run the archive pass once a day: first the friendly retention, then, while the archive is on, the season archive, in batches of at most 200 fixtures per statement, until no fixture to archive is left. Instants already deleted are never restored, even if the archive is turned off or the count raised.

#### Scenario: First pass after turning it on
- **WHEN** an admin turns the archive on over several old seasons
- **THEN** the next daily pass deletes all their instants batch by batch, and later passes find nothing left from those seasons

#### Scenario: Raising the count later
- **WHEN** seasons 1-3 were archived and the admin then raises the seasons kept from 1 to 3
- **THEN** seasons 1-3 stay without instants and no newer season is archived until it falls outside the new count

### Requirement: Old ledger rows
Every day the engine SHALL delete a team's ledger rows older than 180 days that are not about a player (wages, gate, sponsorship, prize money, maintenance, season income, admin adjustments, club resets). Ledger rows about a player (transfers, release clauses, loan fees, severance) MUST stay. Budgets never change.

#### Scenario: Old wage row
- **WHEN** a club's wage row is 200 days old
- **THEN** the next daily pass deletes it and the club's budget is unchanged

#### Scenario: Old transfer row
- **WHEN** a club's transfer fee row for a player is 200 days old
- **THEN** it stays and still shows in that player's history

#### Scenario: Recent rows
- **WHEN** a club's ledger row is 10 days old
- **THEN** it stays and the finance page shows it as before

### Requirement: Old offer log rows
Every day the engine SHALL delete transfer offer log rows older than 30 days. The market's offer counts only cover the last day, so they never change.

#### Scenario: Old offer log row
- **WHEN** an offer was logged 40 days ago
- **THEN** the next daily pass deletes its log row, and an offer logged an hour ago stays

### Requirement: Cleanup on demand
During maintenance an admin SHALL be able to delete at once: the instants of matches older than 0-10 finished seasons kept or of every finished match, for the kinds of match chosen; read notifications older than 30 days, and expired web sessions. It works whether the season archive is on or off and does not change its settings. The match record rules of "Archiving keeps the match record" MUST apply.

#### Scenario: Archive off
- **WHEN** the season archive is off, Spain is in season 5 and an admin cleans up keeping 1 finished season
- **THEN** the instants of seasons 1-3 are deleted, and the season archive is still off

#### Scenario: Every finished match
- **WHEN** an admin deletes the instants of every finished match
- **THEN** current-season matches lose them too, and keep their result, chronicle, ratings and lineups

#### Scenario: Match still being shown live
- **WHEN** a match kicked off less than 2 hours ago or its post-match effects are pending
- **THEN** no cleanup deletes its instants

#### Scenario: Unread notification
- **WHEN** a notification is 40 days old and unread
- **THEN** it stays

### Requirement: One row per fixture
A played league match, cup tie or friendly SHALL store its per-minute instants together in one row, saved in the same transaction as its result, and every read SHALL return them in match order. A fixture without instants has no row. A league match SHOULD take about 14 kB.

#### Scenario: Season of one country
- **WHEN** 2,790 league matches are played
- **THEN** their instants take about 37 MB, not the 361 MB of one row per minute

#### Scenario: Added time
- **WHEN** a match with 2 added minutes in the first half is read back
- **THEN** its instants go 45, 45+1, 45+2, 46

### Requirement: Existing instants kept
Upgrading a database with one row per minute SHALL convert every fixture when the new version starts, losing no stored value, and give the space back to the disk. It MUST change nothing if it is interrupted, and MUST do nothing on later starts.

#### Scenario: Upgrading with a season stored
- **WHEN** a database with 361 MB of league match instants is upgraded
- **THEN** every match shows the same zone duel and ratings minute by minute, and the table takes about 37 MB

#### Scenario: Interrupted
- **WHEN** the server stops halfway through the conversion
- **THEN** the old tables are intact and the next start converts them

### Requirement: Kinds of match of a cleanup
A cleanup of instants SHALL let the admin choose which kinds of match lose them, all chosen at first and at least one required: league, promotion playoffs, national and division cups, international club cups, World Cup (groups and knockout), national-team friendlies and club friendlies. A request naming no kind covers them all. The kinds not chosen MUST keep their instants.

#### Scenario: Only the league
- **WHEN** an admin deletes the instants of every finished match choosing only the league
- **THEN** league matches lose them, and every cup tie, World Cup match and friendly keeps them

#### Scenario: World Cup
- **WHEN** an admin chooses only the World Cup
- **THEN** its group matches and its knockout ties lose their instants, and national-team friendlies and club cups keep them

#### Scenario: None chosen
- **WHEN** an admin unticks every kind
- **THEN** the cleanup cannot be sent

### Requirement: Space of the instants of every finished match
Deleting the instants of every finished match SHALL give their space back to the disk at once, with no compaction, and MUST delete nothing of a table if it is cancelled or fails halfway through it. If the table is in use for 3 tries of 30 seconds, its instants are deleted in batches of 200 matches and a compaction gives the space back.

#### Scenario: League table
- **WHEN** 8,000 finished league matches take 190 MB of instants and an admin deletes them
- **THEN** the table takes less than 1 MB when the cleanup finishes

#### Scenario: Backup running
- **WHEN** a backup is reading the table all the time
- **THEN** the instants are deleted all the same, and their space is given back by the next compaction

## Code map

- Storage of the instants: `backend/common/matchinstants.go` (`instantsTable`, `GetMatchInstants`,
  `GetCupTieInstants`, `GetFriendlyInstants`), written by `replaceMatchEventsTx`
  (`common/matchresult.go`); conversion from a row per minute:
  `resources/sql/init132_instants_one_row.sql`; test `TestInstantsOneRowMigration`.
- Setting and archive: `backend/common/instantarchive.go` (`InstantArchiveSettings`,
  `Get/SetInstantArchiveSettings`, `ArchiveOldInstants`, the `archive*InstantsSql` batches,
  `FriendlyArchiveCutoffsStmtSql`, `InstantArchiveBatch`).
- Schema: `backend/resources/sql/init118_instant_archive.sql` (`season.archive_instants_enabled`,
  `season.archive_keep_seasons`, `instants_archived` on `matches` / `cup_ties` /
  `friendly_matches`, the `*_instants_to_archive` partial indexes);
  `backend/resources/sql/init121_friendly_instant_retention.sql` (`season.friendly_instants_keep_days`).
- Log retention: `common/dataretention.go` (`LedgerRetention`, `OfferLogRetention`,
  `PruneOldLedgerRows`, `PruneOldOfferLog`), `engine/instantarchive.go` (`runLogRetention`); tests
  in `common/dataretention_integration_test.go`.
- Friendly expiry: `common/instantarchive.go` (`Get/SetFriendlyInstantKeepDays`,
  `ArchiveExpiredFriendlyInstants`, `ArchiveExpiredFriendlyInstantsStmtSql`),
  `engine/instantarchive.go` (`runFriendlyInstantExpiry`), `AdminSetFriendlyInstantRetentionHandler`
  (`PUT /v1/admin/friendly-instant-retention`), `AdminOverview.friendlyInstantKeepDays`,
  `FriendlyInstantRetentionForm` / `useAdminSetFriendlyInstantRetention`, strings
  `admin.friendlyInstantRetention.*`.
- Cleanup on demand during maintenance: `common/maintenancetasks.go` (`cleanUp`),
  `common/instantarchive.go` (`ArchiveFinishedInstants` with `emptyInstants`,
  `ArchiveOldInstantsOf`; `CleanupMatches` and `archivedFixtures`, the kinds of match; `notShownLiveSql`
  keeps every pass off matches still shown live or with pending effects), `common/dataretention.go`
  (`PruneReadNotificationsStmtSql`, `PruneExpiredSessionsStmtSql`); tests `TestMaintenanceCleanup*`.
- Engine: `backend/engine/instantarchive.go` (`InstantArchiveJob`, slot `instant_archive`,
  `RunInstantArchive`, daily at 04:41 UTC via `StartInstantArchiveScheduler` in `StartEngine`).
- API: `AdminSetInstantArchiveHandler` (`handlers/adminHandlers.go`, `PUT /v1/admin/instant-archive`),
  `AdminOverview.instantArchiveEnabled` / `instantArchiveKeepSeasons`.
- Frontend: `features/admin/RulesTab.tsx` (`InstantArchiveForm`), `useAdminSetInstantArchive`
  (`api/hooks.ts`), strings `admin.instantArchive.*`. An archived match reads like one without
  instants in `features/match/Lineups.tsx` and `utils/matchMinute.matchTimeline`.
- Tests: `common/instantarchive_integration_test.go`, `engine/instantarchive_integration_test.go`,
  `handlers/instantArchiveHandler_test.go`, `service/security_test.go`
  (`TestInstantArchive_RequiresAdminSession`), `features/admin/RulesTab.test.tsx`.
