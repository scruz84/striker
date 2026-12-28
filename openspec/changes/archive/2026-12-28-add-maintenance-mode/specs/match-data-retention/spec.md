# Spec Delta

## ADDED Requirements

### Requirement: Cleanup on demand
During maintenance an admin SHALL be able to delete at once: the instants of league matches and cups older than 0-10 finished seasons kept, the instants of every finished match, read notifications older than 30 days, and expired web sessions. It works whether the season archive is on or off and does not change its settings. The match record rules of "Archiving keeps the match record" MUST apply.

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
