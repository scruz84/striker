## ADDED Requirements

### Requirement: Crest in club resets and exports
Resetting a club SHALL replace its crest with a new random one, together with the rest of its owner-controlled settings. The data export MUST include the crest of the user's club, or none when it uses the basic one.

#### Scenario: Reset club
- **WHEN** a released club with a designed crest is reset
- **THEN** the new CPU club shows a random crest, not the former owner's

#### Scenario: Export
- **WHEN** an owner with a designed crest downloads their data
- **THEN** the club section lists its shape, pattern and colours
