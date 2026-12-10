# Spec Delta

## MODIFIED Requirements

### Requirement: Cup kickoff times
A national or division cup tie SHALL kick off at 17:00 in its country's local time on the cup day planned for its round (see domestic-cups "Cup round calendar"), or, with no plan or less than 12 hours left, at the first 17:00 local at least 12 hours after its round is created. A regional (international) cup tie kicks off at the first 20:45 in the home side's country at least 12 hours after its round is created. A World Cup knockout tie kicks off 24 hours after its round is created.

#### Scenario: Domestic cup round
- **WHEN** a Spanish national cup round planned for Wednesday 18 Nov 2026 is created on Sunday 15 Nov
- **THEN** its ties kick off on Wednesday 18 Nov at 17:00 Madrid time (16:00 UTC)

#### Scenario: Round without a plan
- **WHEN** a Spanish cup round with no planned day is created on Friday 13 Nov 2026 at 10:00 UTC
- **THEN** its ties kick off on Saturday 14 Nov at 17:00 Madrid time (16:00 UTC)

#### Scenario: Regional cup across timezones
- **WHEN** a Copa America round is created at 10:00 UTC with an Argentine and a Mexican home side
- **THEN** each tie kicks off at 20:45 local time in Buenos Aires and in Mexico City respectively

#### Scenario: Daylight saving
- **WHEN** a domestic cup round is dated across a daylight-saving change
- **THEN** it still kicks off at 17:00 on the local clock
