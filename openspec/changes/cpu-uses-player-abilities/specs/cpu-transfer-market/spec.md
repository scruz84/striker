# Spec Delta

## MODIFIED Requirements

### Requirement: Candidate score
A candidate SHALL score the best-XI points he adds as perceived through the level's noise, valued by his worth in a match (experience and specialty, see cpu-team-management "Abilities in CPU decisions"), +4 for filling a thin position, a value-for-money adjustment of up to ±4, up to +2 for a leadership that tops every other outfield starter of the XI he would join, and for a Director a 3-season growth projection for under-24s and a reputation bonus for internationals. The market search that feeds the pass SHALL rank players by the same value, so an experienced player or a specialist is found even when his skills alone would not clear the bar.

#### Scenario: Minimum score
- **WHEN** a candidate is scored
- **THEN** a Manager needs at least 5, a Director at least 3 and a Caretaker (filling a hole) at least 0 to sign him

#### Scenario: Hidden potential
- **WHEN** a Director projects a youngster
- **THEN** it reads his ceiling with ±15% noise (a Manager ±60%), never the exact value

#### Scenario: Projects
- **WHEN** a Director signs a player for his future
- **THEN** it keeps at most 3 such projects and spends at most a quarter of its budget on one

#### Scenario: Veteran in the market
- **WHEN** a veteran of experience 99 has 3% fewer skill points than a plain striker
- **THEN** the search and the score treat him as the better player

#### Scenario: Leader
- **WHEN** a candidate who would start has leadership 90 and the best outfield starter of the XI has 40
- **THEN** he earns 2 × 50 / 99 ≈ 1 extra score point; with leadership 40 or less, or on the bench, nothing
