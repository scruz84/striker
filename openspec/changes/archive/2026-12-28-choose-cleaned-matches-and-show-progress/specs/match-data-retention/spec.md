# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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
