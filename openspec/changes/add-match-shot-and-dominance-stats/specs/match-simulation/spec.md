## ADDED Requirements

### Requirement: Outcome of a missed chance
Every NO_GOAL event SHALL record how the shot ended: saved, off the woodwork or off target. The shares MUST be 45% / 7% / 48% in open play, 75% / 10% / 15% for a penalty and 40% / 8% / 52% for a direct free kick. The outcome MUST be drawn only after the chance has been missed, so it changes no scoring probability. League matches, cup ties and friendlies MUST all store and return it.

#### Scenario: Saved penalty
- **WHEN** a penalty is missed and the draw says saved
- **THEN** the stored event is a missed penalty with the saved outcome

#### Scenario: Goal
- **WHEN** a chance is scored
- **THEN** the event carries no miss outcome

#### Scenario: Old event
- **WHEN** a missed chance stored before this change is read
- **THEN** its outcome is unknown
