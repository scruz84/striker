# Spec Delta

## ADDED Requirements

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
