# Spec Delta

## ADDED Requirements

### Requirement: Maintenance gauge
The engine SHALL export `striker.maintenance.active`: 1 while maintenance is active, 0 otherwise. Only the engine registers it; the dashboard reads it with `max`, never `sum`, next to the match backlog.

#### Scenario: Matches overdue during maintenance
- **WHEN** maintenance is active and 8 matches pass their kickoff by more than 5 minutes
- **THEN** the gauge is 1, so an alert on overdue matches can leave them out
