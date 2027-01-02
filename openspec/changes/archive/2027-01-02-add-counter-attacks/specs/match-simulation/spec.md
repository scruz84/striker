## MODIFIED Requirements

### Requirement: Chance generation
Each minute SHALL produce an attacking chance with probability 13% plus up to 3 points scaled by midfield dominance, plus 1 point for each Attacking side and minus 1 point for each Defensive side. The attacking side MUST be chosen by a midfield-weighted share bounded to 29%–71%: `0.5 + 0.25 × tanh(1.2 × (own − rival) / (own + rival))`. Counter-attacks come on top (see "Counter-attacks").

#### Scenario: Even midfields
- **WHEN** both midfields are equal and both sides are Balanced
- **THEN** a chance occurs with 13% probability and each side gets it half of the time

#### Scenario: Total midfield dominance
- **WHEN** one side holds almost all the midfield strength and both sides are Balanced
- **THEN** the chance probability approaches 16% and that side gets at most 71% of chances

#### Scenario: Clear midfield dominance
- **WHEN** one side holds 73% of the midfield strength and both sides are Balanced
- **THEN** a chance occurs with 14.4% probability and that side gets 63% of them (56% when it holds 60% of the midfield)

#### Scenario: Two Attacking sides
- **WHEN** both midfields are equal and both sides are Attacking
- **THEN** a chance occurs with 15% probability

#### Scenario: Attacking against Defensive
- **WHEN** one side is Attacking and the other Defensive
- **THEN** the mentality adjustments cancel and the probability is the same as for two Balanced sides

### Requirement: Set-piece chances
Each attacking chance SHALL first be classified: a penalty with probability 2.2%, a direct free kick with probability 6.5%, and otherwise an open-play chance. The set piece goes to the side that won the chance, and it MUST NOT add to or remove from the number of chances a match produces.

#### Scenario: Chance classification
- **WHEN** a chance is generated
- **THEN** it is a penalty if a uniform roll r < 0.022, a direct free kick if 0.022 ≤ r < 0.087, and open play otherwise

#### Scenario: Expected volume in an even match
- **WHEN** two teams with equal midfields play (about 11.7 chances per match at 13% per minute, counter-attacks aside)
- **THEN** the match averages about 0.26 penalties and 0.76 direct free-kick attempts
- **AND** these match the real-world 0.24–0.41 penalties and ~0.85 direct free-kick shots per match

#### Scenario: Dominant side wins more penalties
- **WHEN** one side gets 71% of the chances
- **THEN** it also gets on average 71% of the penalties and direct free kicks, because they are a fixed share of its chances

#### Scenario: Total goals unchanged
- **WHEN** a large sample of even matches is simulated before and after this change
- **THEN** the average goals per match differ by no more than 0.05
- **AND** that holds because each set piece replaces an open-play chance worth ~0.24 goals with a penalty worth 0.78 or a free kick worth 0.06

## ADDED Requirements

### Requirement: Counter-attacks
A missed open-play chance SHALL be followed, with probability 8%, by a counter-attack: an open-play chance of the defending side in the same minute, resolved as in "Chance resolution" but with the defending line (not the goalkeeper) at 70%. A goal, a set piece and a counter-attack MUST NOT start one. Its event MUST be marked as a counter-attack in league matches, cup ties and friendlies, and every expected-goals projection MUST count them.

#### Scenario: Defending line caught out
- **WHEN** a counter-attack goes through the middle against a central defense of 110 and a goalkeeper of 72
- **THEN** the defense value is 0.7 × 110 + 72 = 149 instead of 182

#### Scenario: Expected volume
- **WHEN** one side holds 73% of the midfield and both sides have the same attack, defense and goalkeeper
- **THEN** the dominated side gets about 0.5 counter-attacks per match and the dominant one about 0.3

#### Scenario: Losing the midfield is a way to play
- **WHEN** a 5-3-2 with Defense 70, Shot and Dribbling 60 and Midfield and Pass 40 plays a 3-5-2 with Midfield and Pass 65 and the rest at 50, on neutral ground
- **THEN** it holds about 29% of the midfield and still wins about as often as it loses (40% and 38%)

#### Scenario: Speedster on the break
- **WHEN** a Speedster's shot on a counter-attack is also a breakaway (see player-specialties)
- **THEN** both factors apply and the defending line counts for 0.7 × 0.4 = 28%

#### Scenario: Match summary
- **WHEN** a side had 4 chances and one of them was a counter-attack
- **THEN** the match summary shows 4 chances

#### Scenario: Old event
- **WHEN** an event stored before this change is read
- **THEN** it is not a counter-attack
