# Spec Delta

## Purpose
Gives an owner one number, and a breakdown by line, for how strong the XI he is building is,
computed with the match engine's own formulas and updated live as he edits his lineup, so every
change of player or formation gets immediate feedback before he saves it.

## ADDED Requirements

### Requirement: Overall rating
A lineup's overall rating SHALL be the skill level s, from 0 to 99, of a reference XI (4-4-2, every player with all seven skills equal to s, no specialty) that the lineup would draw with: equal projected expected goals for both sides on neutral ground at minute 1, balanced mentality. It is shown with one decimal, rounded half away from zero, and capped to 0 and 99.

#### Scenario: Reference XI
- **WHEN** the rated lineup is a 4-4-2 whose eleven players have every skill at 70 and no specialty
- **THEN** its overall rating is 70.0

#### Scenario: Stronger XI
- **WHEN** one of those players is replaced by a player with every skill at 90
- **THEN** the overall rating is above 70.0

#### Scenario: Out of range
- **WHEN** the lineup would still beat a reference XI of 99s
- **THEN** its overall rating is 99.0

### Requirement: Line ratings
A lineup SHALL also be rated per line, each from 0 to 99 with one decimal and capped: Goalkeeper is its keeper's goalkeeping skill (0 with no keeper); Defense, Midfield and Attack are 99 x the sum of that line's three zone ratings (left, centre, right) / the same sum for an XI of the lineup's own formation whose every player has every skill at 99.

#### Scenario: Uniform XI
- **WHEN** a 4-3-3 of eleven players with every skill at 60 and no specialty is rated
- **THEN** Goalkeeper, Defense, Midfield and Attack are each 60.0

#### Scenario: Weak flank
- **WHEN** in that XI the left-back is replaced by a player with every skill at 30
- **THEN** Defense and Midfield drop below 60.0 and Attack stays 60.0

#### Scenario: Specialty effect
- **WHEN** the central midfielders are Enforcers (+6% effective Defense and Midfield)
- **THEN** Midfield rates higher than for the same players without a specialty

### Requirement: The XI that would kick off
The rated XI SHALL be the lineup after the pre-kickoff refill would replace its unavailable starters (same rules and slot order as the editor's projected replacements): injured or suspended players for a league or cup lineup, injured players only for a friendly one. The rating MUST state how many starters were replaced. Empty slots are not filled and count as missing players.

#### Scenario: Injured starter
- **WHEN** the drafted league lineup fields an injured left-back
- **THEN** it is rated with the player the refill would put in his slot and reports 1 replacement

#### Scenario: Suspended player in a friendly
- **WHEN** the drafted friendly lineup fields a suspended, uninjured striker
- **THEN** he is rated as he is and no replacement is reported

#### Scenario: Incomplete XI
- **WHEN** a drafted 4-4-2 has only 10 players and an empty striker slot
- **THEN** it is rated with 10 players, below the same lineup with any striker in that slot

### Requirement: Rating a draft lineup
An authenticated owner SHALL be able to rate any draft lineup of his own squad (formation, up to 11 positioned players, and whether friendly availability applies) without saving it. The request stores and changes nothing. It MUST be rejected with 400 for an invalid formation, more players than the formation's slots at any position, a player listed twice, or a player not in the owner's squad; with 403 for a caller without a club.

#### Scenario: Draft not saved
- **WHEN** an owner rates a draft with a new striker and then reloads his lineup
- **THEN** the saved lineup is unchanged

#### Scenario: Another club's player
- **WHEN** the draft includes a player of another club
- **THEN** the request is rejected with 400

#### Scenario: Duplicate player
- **WHEN** the same player is placed in two slots
- **THEN** the request is rejected with 400

### Requirement: Live rating in the lineup editors
The lineup editor (League/Cup and Friendly tabs) and the per-match lineup editors of an upcoming league match, cup tie or friendly SHALL show the rating of the lineup on screen, saved or not: the overall rating, the four line ratings and, when non-zero, the replacement count. It MUST refresh within 300 ms after the last change of formation or player stops, and keep showing the previous value while refreshing.

#### Scenario: Swap a player
- **WHEN** an owner moves a bench winger into the XI and makes no further change
- **THEN** about 300 ms later the overall and line ratings show the new lineup's values, without saving

#### Scenario: Rapid edits
- **WHEN** an owner makes five swaps within one second
- **THEN** the rating is requested for the final lineup and the card does not go blank in between

#### Scenario: Empty pitch
- **WHEN** the XI on screen has no players
- **THEN** the card shows no rating ("-") and no request is made

### Requirement: Change against the saved lineup
While the lineup on screen differs from the saved one, the rating card SHALL show the overall difference from the saved lineup's rating, signed with one decimal (for example "+1.2" or "-0.4"), and nothing when the difference rounds to 0.0. A failed rating request MUST NOT block editing or saving.

#### Scenario: Better draft
- **WHEN** the saved lineup rates 68.3 and the draft rates 69.5
- **THEN** the card shows 69.5 and "+1.2"

#### Scenario: After saving
- **WHEN** the owner saves that draft
- **THEN** the card shows 69.5 and no difference

#### Scenario: Server error
- **WHEN** the rating request fails
- **THEN** the card shows the last rating it had (or "-") and the save button works as before
