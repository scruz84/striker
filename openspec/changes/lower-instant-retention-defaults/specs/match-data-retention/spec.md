# Spec Delta

## MODIFIED Requirements

### Requirement: Instant archive setting
The game SHALL have one global instant archive setting: whether it is enabled (default off) and how many finished seasons keep their per-minute instants (default 0, an integer from 0 to 10). While it is off, no league match or cup tie loses its instants, and friendlies lose them only through the friendly retention.

#### Scenario: Fresh world
- **WHEN** a world is created
- **THEN** the archive is off and keeps 0 finished seasons

#### Scenario: Off keeps every season
- **WHEN** the archive is off and the daily archive pass fires
- **THEN** no instant of any league match, cup tie or national-team friendly is deleted

### Requirement: Friendly instants are kept for a number of days
The game SHALL have a global friendly retention: how many days a played friendly keeps its per-minute instants (default 1, an integer from 0 to 365, 0 meaning for good). Every day, whether the season archive is on or off, a played club friendly that kicked off more than that many days ago SHALL lose its instants. National-team friendlies, World Cup group matches included, are few and are left to the season archive.

#### Scenario: Fresh world
- **WHEN** a world is created
- **THEN** friendlies keep their instants for 1 day

#### Scenario: Default of one day
- **WHEN** friendlies keep 1 day and the daily pass fires
- **THEN** a club friendly that kicked off 30 hours earlier loses its instants, and one that kicked off 20 hours earlier keeps them until the next pass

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

## ADDED Requirements

### Requirement: New retention defaults reach existing worlds once
A world created before the defaults of 1 friendly day and 0 kept seasons SHALL get them once, the first time a version that has them starts. Friendlies kept 7 days become 1 day, and 1 finished season kept becomes 0, each value checked on its own. The archive's on/off state, any other value, and any value an admin saves afterwards MUST stay as they are across restarts.

#### Scenario: World on the old defaults
- **WHEN** a world with the archive on, 1 season kept and friendlies kept 7 days starts the new version
- **THEN** it has the archive on, keeps 0 seasons and keeps friendlies' instants for 1 day

#### Scenario: Values an admin chose
- **WHEN** a world keeping 3 seasons and 14 friendly days starts the new version
- **THEN** it still keeps 3 seasons and 14 days

#### Scenario: Only one value on its old default
- **WHEN** a world keeping 2 seasons and 7 friendly days starts the new version
- **THEN** it keeps 2 seasons and 1 friendly day

#### Scenario: Archive off stays off
- **WHEN** a world with the archive off and 1 season kept starts the new version
- **THEN** the archive stays off with 0 seasons kept, so no league match or cup tie loses its instants

#### Scenario: Later changes survive restarts
- **WHEN** after the upgrade an admin saves 1 season and 7 friendly days, and the services restart
- **THEN** the world still keeps 1 season and 7 days
