## ADDED Requirements

### Requirement: Match summary figures
The match summary SHALL compare both sides' midfield dominance, chances, shots on target, yellow cards, red cards and injuries, live and finished, in every competition. Shots on target MUST be goals plus saved misses. Midfield dominance MUST be each side's share of the central midfield strength averaged over the simulated minutes, as whole percentages adding up to 100. A figure whose data was not stored MUST be left out.

#### Scenario: Woodwork is not on target
- **WHEN** a side scores once, has one shot saved and hits the post once
- **THEN** it shows 3 chances and 2 shots on target

#### Scenario: Even midfield
- **WHEN** one side holds 60% of the midfield in one half of the minutes and 50% in the other
- **THEN** the summary shows 55% against 45%

#### Scenario: Match without outcomes
- **WHEN** a finished match has misses with no recorded outcome
- **THEN** the summary shows no shots on target

#### Scenario: Match without minutes
- **WHEN** a match no longer keeps its simulated minutes, or none has been played yet
- **THEN** the summary shows no midfield dominance
