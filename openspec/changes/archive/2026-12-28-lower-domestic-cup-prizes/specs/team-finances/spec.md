# Spec Delta

## MODIFIED Requirements

### Requirement: Prize money
At season rollover each league SHALL split its tier's pool (500,000 / 200,000 / 50,000 for tiers 1 / 2 / 3, deeper tiers as tier 3) by final position, linearly from 2× the per-team average for 1st down to 0 for last. A cup tie MUST pay its winner a prize × the round number, and the champion a bonus: 2,000 and 40,000 in a national cup, 100 and 1,000 in a division cup, 5,000 and 100,000 in a regional cup. A promotion playoff tie pays none.

#### Scenario: Ten-team tier-1 league
- **WHEN** a ten-team tier-1 league ends
- **THEN** the champion receives 100,000 and the last team 0

#### Scenario: National cup round 3 win
- **WHEN** a team wins a round-3 national cup tie
- **THEN** it receives 6,000 as "Cup round 3 prize money"

#### Scenario: Division cup
- **WHEN** a team wins round 2 of its division cup and then the cup
- **THEN** it receives 200 as "Division cup round 2 prize money" and 1,000 as "Division cup champion bonus"

#### Scenario: Regional cup round 3 win
- **WHEN** a team wins a round-3 European Cup tie
- **THEN** it receives 15,000 as "Cup round 3 prize money"

#### Scenario: Promotion playoff win
- **WHEN** a team wins its promotion playoff tie
- **THEN** it receives that match's gate and sponsorship and no cup round prize

#### Scenario: Tier-5 league
- **WHEN** a ten-team tier-5 league ends
- **THEN** it splits the 50,000 tier-3 pool
