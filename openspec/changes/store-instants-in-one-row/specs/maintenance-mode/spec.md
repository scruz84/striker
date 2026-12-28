# Spec Delta

## ADDED Requirements

### Requirement: Recoverable space of match instants
The estimated recoverable space SHALL include the space deleted match instants leave, right after a cleanup too. It MUST NOT report more than compacting gives back by over 10%.

#### Scenario: Old seasons deleted
- **WHEN** an admin deletes the instants of 4 of every 5 matches from a 37 MB table
- **THEN** about 29 MB are shown as recoverable, and compacting gives them back
