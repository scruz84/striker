# Spec Delta

## MODIFIED Requirements

### Requirement: Captain's calming effect
When a card is drawn for an outfield player whose side has its captain on the pitch, and that player is not the captain, the card SHALL be cancelled with probability 2% + 16% × the captain's leadership ÷ 99 and nothing is recorded. A side without a captain on the pitch MUST be booked exactly as today.

#### Scenario: Captain on the pitch
- **WHEN** a card is drawn for a midfielder whose captain, of leadership 50, is playing
- **THEN** with probability about 10% no card is shown, and otherwise the card is shown as usual

#### Scenario: Born leader and weak leader
- **WHEN** the captain's leadership is 99 and then 1
- **THEN** the chance of cancelling the card is 18% and about 2%

#### Scenario: Captain booked
- **WHEN** the card is drawn for the captain himself
- **THEN** it is never cancelled

#### Scenario: Captain sent off
- **WHEN** the captain was sent off earlier in the match
- **THEN** his team-mates' cards are no longer cancelled
