## ADDED Requirements

### Requirement: Crest in club resets and exports
Resetting a club SHALL put back its automatic crest, together with the rest of its owner-controlled settings. The data export MUST include the crest the user designed for their club, or none when it uses the automatic one.

#### Scenario: Reset club
- **WHEN** a released club with a designed crest is reset
- **THEN** the new CPU club shows the automatic crest

#### Scenario: Export
- **WHEN** an owner with a designed crest downloads their data
- **THEN** the club section lists its shape, pattern and colours
