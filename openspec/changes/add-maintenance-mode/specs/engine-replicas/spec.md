# Spec Delta

## ADDED Requirements

### Requirement: Engine pause during maintenance
While maintenance is active no engine replica SHALL start a scheduled job, except the one that runs maintenance tasks, and no task SHALL start until every running job has finished. When it ends, due matches are played on the next tick. A once-per-day, per-12-hours or per-week job skipped by the pause MUST run once afterwards.

#### Scenario: Match due during maintenance
- **WHEN** a match kicks off at 16:00 and maintenance lasts from 15:40 to 16:20
- **THEN** it is played within a minute of 16:20 and its live view joins at the minute of a 16:00 kickoff

#### Scenario: Job running at the start
- **WHEN** maintenance starts while a replica is rolling a season over
- **THEN** the rollover finishes before any maintenance task starts

#### Scenario: Weekly job skipped
- **WHEN** maintenance is active on Sunday at 00:00 UTC, when free agents are injected
- **THEN** one batch is injected after maintenance ends, not the following Sunday

#### Scenario: Two replicas catch up
- **WHEN** two replicas resume at the same instant with a skipped daily job
- **THEN** it runs once
