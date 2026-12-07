# Spec Delta

## ADDED Requirements

### Requirement: Abilities in CPU decisions
A CPU team SHALL value a player by what he is worth in a match, not by the skills on his card: every skill raised by his experience (up to +5%) and reshaped by his specialty (an Enforcer's Defense and Midfield ×1.06, a Playmaker's Pass and Midfield ×1.08 and Defense ×0.8, at balanced mentality), plus the slot-value points an attacking specialty adds through his shots and the share of his value an Ironman keeps or a Speedster loses to fatigue over 90 minutes. This value MUST drive its best XI and formation ranking, bench and youth picks, friendly rotation, planned substitutions (fresh value, as fatigue is modelled separately), squad strength, the weakest-starter bars, sell-to-buy, surplus, loan and prospect picks and its Director's expected-goals projection. A player with neither experience nor a specialty is worth exactly his raw slot value.

Attacking specialties add, at a striker slot, Aerial 1, Dribbler 7, Speedster 3.5 and Maverick 4.5 points of slot value, 30% of that at a midfield slot, 15% at a defence slot and nothing for a goalkeeper; a Set-piece specialist adds 4 at any outfield slot.

#### Scenario: Veteran over rookie
- **WHEN** a CPU squad holds a rookie and a veteran of experience 80 with the same skills and one place left in its XI
- **THEN** the veteran starts

#### Scenario: Specialist over plain player
- **WHEN** a Dribbler and a plain player have the same skills and compete for a striker place
- **THEN** the Dribbler starts

#### Scenario: Playmaker at the back
- **WHEN** a Playmaker and a plain player of equal Defense compete for a centre-back place
- **THEN** the plain player is worth more there (the Playmaker's Defense is ×0.8)

#### Scenario: Expected goals
- **WHEN** a Director projects its XI against an opponent
- **THEN** each shooter's experience and specialty (with the counters on the opponent's pitch) count in the projection, so a striker's Dribbler bonus can change the formation it picks

#### Scenario: Goalkeepers
- **WHEN** a goalkeeper has a specialty
- **THEN** it adds nothing to his value in goal

## MODIFIED Requirements

### Requirement: CPU captain
At kickoff of every match a CPU team SHALL name as captain the outfield starter with the highest leadership who is not the outgoing player of one of its scheduled substitutions (a leadership not rolled yet counts as 0), ties going to the oldest and then to the lowest player id, and leave both set-piece takers automatic. If every outfield starter is due off, the best leader among them is captain.

#### Scenario: Best leader
- **WHEN** a CPU team's outfield starters have leadership 90 (aged 22), 60 (aged 36) and 60 (aged 36, higher id) and none is scheduled off
- **THEN** the 90 is its captain

#### Scenario: Leader due off
- **WHEN** the best leader is the outgoing player of one of the team's scheduled substitutions
- **THEN** the best of the others is captain; of two equal leaders the older, then the lower id

#### Scenario: Unknown leadership
- **WHEN** no outfield starter has a known leadership
- **THEN** the oldest is captain, as before

#### Scenario: Takers
- **WHEN** a CPU team wins a penalty
- **THEN** its taker is chosen by the automatic rule
