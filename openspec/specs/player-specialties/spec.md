# player-specialties Specification

## Purpose

Gives some players one permanent specialty that nudges how they act in a match, so players with
equal skills are no longer interchangeable. Defines who gets one, what each of the eight does,
and where it is shown.

## Requirements

### Requirement: At most one permanent specialty
A player SHALL have no specialty or exactly one of eight: Aerial (1), Dribbler (2), Speedster (3), Enforcer (4), Maverick (5), Playmaker (6), Ironman (7), Set-piece specialist (8). It MUST NOT change after it is rolled, whatever the player's age, club, loan, skills or form.

#### Scenario: Transfer and ageing
- **WHEN** a Speedster is sold, loaned, ages a year and his skills drift
- **THEN** he is still a Speedster

#### Scenario: Most players have none
- **WHEN** a squad of 18 is generated
- **THEN** each player without a goalkeeper profile has a specialty with probability 30% and goalkeepers never do, so a squad of 18 averages about 5

### Requirement: Rolling a specialty
A new player (senior squad, academy prospect or free-agent injection) SHALL roll once: 30% of players who do not have a goalkeeper profile get a specialty, chosen with the weights below by the outfield slot they are best at (ties going to the earlier of central defender, full-back, central midfielder, wide midfielder, striker, wide striker). A goalkeeper profile is a GoalKeeper value at least 10 above the player's best outfield slot value.

#### Scenario: Weights by best slot
- **WHEN** the specialty is chosen for a central defender, full-back, central midfielder, wide midfielder, striker or wide striker
- **THEN** the weights are, in that order: Aerial 3/1/1/0/3/1, Dribbler 0/1/3/2/2/3, Speedster 1/3/0/3/2/3, Enforcer 3/3/3/1/1/0, Maverick 0/0/2/2/3/3, Playmaker 0/0/4/1/0/0, Ironman 1/1/1/1/1/1, Set-piece 0/1/2/2/2/1

#### Scenario: Goalkeeper
- **WHEN** a new player's GoalKeeper value is 10 or more above his best outfield slot value
- **THEN** he gets no specialty

#### Scenario: Goalkeeper just under the margin
- **WHEN** it is 9 above
- **THEN** he rolls like any outfield player

#### Scenario: Academy promotion
- **WHEN** an academy prospect with a specialty is promoted
- **THEN** he keeps it

### Requirement: Backfill of existing players
A one-time job SHALL give every player created before this change the same roll, once, however many engine replicas start at the same time. Players already holding a specialty and players it has run for MUST NOT be re-rolled.

#### Scenario: Two replicas start together
- **WHEN** two engine replicas run the backfill at the same instant
- **THEN** each player is rolled exactly once and the share with a specialty stays near 30%

#### Scenario: Second start
- **WHEN** the engine restarts after the backfill ran
- **THEN** no player's specialty changes

### Requirement: Public visibility
A player's specialty SHALL be returned and shown for every player in every view that shows the player, including another club's players and free agents, and MUST NOT be hidden by the skill redaction. Transfer comparables stay free of it.

#### Scenario: Rival's player
- **WHEN** a manager opens another club's non-listed player who has a specialty
- **THEN** the specialty is shown while his skills stay hidden

#### Scenario: Comparable sale
- **WHEN** a manager reads the comparables of a transfer
- **THEN** no specialty appears in them

### Requirement: Aerial
On an open-play chance, an Aerial shooter SHALL have his attack value multiplied by 1.08 on a left or right chance and by 0.95 on a central one. When the defending side has an Aerial central defender on the pitch, the 1.08 becomes 1.04.

#### Scenario: Aerial on the flank
- **WHEN** an Aerial striker shoots a left-flank chance with attack value 100
- **THEN** the value used is 108

#### Scenario: Header against header
- **WHEN** an Aerial striker shoots a flank chance with attack value 100 and the opponent has an Aerial central defender on the pitch
- **THEN** the value used is 104

### Requirement: Dribbler
A Dribbler shooter SHALL add 10 points to the clear-cut probability of an open-play chance before its 5% to 50% bounds. When the defending side has a Speedster central defender on the pitch, the 10 points are 5.

#### Scenario: Dribbler against a quick centre-back
- **WHEN** a Dribbler shoots and the opponent has a Speedster central defender on the pitch
- **THEN** his clear-cut probability rises by 5 points instead of 10

#### Scenario: Speedster full-back
- **WHEN** the opponent's only Speedster is a full-back
- **THEN** the Dribbler's full 10 points apply

#### Scenario: Speedster centre-back sent off
- **WHEN** the only Speedster central defender has been sent off
- **THEN** the Dribbler's full 10 points apply again

### Requirement: Speedster
When a Speedster takes an open-play shot, the chance SHALL be a breakaway with probability 10% (5% if the defending side has a Speedster central defender or full-back on the pitch), and the defending line's contribution to the defense value is then multiplied by 0.4, the goalkeeper unchanged. His fatigue penalty MUST be multiplied by 1.25.

#### Scenario: Breakaway
- **WHEN** a breakaway happens against a line rated 50 and a goalkeeper rated 50
- **THEN** the defense value is 70 instead of 100

#### Scenario: Tired legs
- **WHEN** a Speedster of Stamina 0 has played 90 minutes in a Balanced side
- **THEN** his skills are reduced by 37.5% instead of 30%

### Requirement: Enforcer and Playmaker
An Enforcer's effective Defense and Midfield SHALL be multiplied by 1.06 and he MUST be 1.6 times as likely as a teammate in his position to be the player carded (the position is drawn first, as before). A Playmaker's effective Pass and Midfield SHALL be multiplied by 1 + 0.08 × m (m is 1.25 for an Attacking side, 1 Balanced, 0.5 Defensive) and his Defense by 0.8.

#### Scenario: Card draw
- **WHEN** a card is rolled and one on-pitch outfield player is an Enforcer
- **THEN** he is picked with weight 1.6 against 1 for each other player of his position group

#### Scenario: Playmaker in an Attacking side
- **WHEN** a Playmaker of an Attacking side has Pass 60
- **THEN** his effective Pass is 66 before fatigue

### Requirement: Maverick
When a Maverick takes an open-play shot, the chance quality SHALL be forced clear-cut with probability 10%, forced half-chance with probability 10%, and rolled as usual otherwise. Penalties and free kicks are unaffected.

#### Scenario: Inspired shot
- **WHEN** the 10% forced clear-cut outcome is drawn for a Maverick
- **THEN** the attack value is multiplied by 1.6 whatever the attack-vs-defense edge

### Requirement: Ironman
An Ironman SHALL be 0.3 times as likely as a teammate in his position to be the injured player, his injury MUST last 1 match less than rolled (never below 1), and his fatigue penalty is multiplied by 0.6.

#### Scenario: Short injury
- **WHEN** an Ironman is injured and 3 matches are rolled
- **THEN** he is out for 2 matches

#### Scenario: Minimum
- **WHEN** an Ironman is injured and 1 match is rolled
- **THEN** he is out for 1 match

### Requirement: Set-piece specialist
A Set-piece specialist SHALL add 5 points to the scoring probability of a penalty and 4 points to a direct free kick he takes, before the existing bounds, and the automatic taker rule MUST score him as 10 above his base value. A named taker still takes it whenever he is on the pitch.

#### Scenario: Automatic penalty taker
- **WHEN** no taker is named and a specialist has Shot 60 while a teammate has Shot 65
- **THEN** the specialist takes it, his score being 70

#### Scenario: Named taker
- **WHEN** a teammate is the named penalty taker and is on the pitch
- **THEN** the teammate takes it and no bonus applies

### Requirement: Specialties keep goals per match stable
Specialties MUST NOT move the average goals per match of a simulated league by more than 0.05 against the same league without them.

#### Scenario: Calibration run
- **WHEN** a large sample of even matches is simulated with 30% of players holding a specialty and again with none
- **THEN** the averages differ by no more than 0.05 goals per match

### Requirement: Market search by specialty
The transfers, loans and free-agents tabs SHALL offer a specialty filter in their filter sheet. Any of the eight can be selected at once and a player matches when his specialty is one of them; with none selected the filter is off. It MUST be kept in the page URL like the other filters, show as a removable chip and count in the active-filter total. It combines with every other filter.

#### Scenario: Two specialties selected
- **WHEN** a manager selects Aerial and Speedster on the transfers tab
- **THEN** only listed players who are Aerial or Speedster remain, and players with another specialty or none are hidden

#### Scenario: Combined with a position
- **WHEN** Playmaker and the central midfielder position are both selected
- **THEN** only Playmakers whose best position is central midfielder remain

#### Scenario: Reload
- **WHEN** the page is reloaded with a specialty selected
- **THEN** the selection is restored from the URL and the chip is shown

#### Scenario: Clearing
- **WHEN** the manager removes the chip or clears all filters
- **THEN** players of every specialty and those without one are listed again

#### Scenario: Last-season tab
- **WHEN** a manager opens the last-season tab
- **THEN** its rows show each player's specialty but the tab has no specialty filter

### Requirement: In-app help
The Help page SHALL explain specialties in English and Spanish: what they are, that only some players have one and it never changes, what each of the eight does with its cost and counters, and how to filter the market by specialty. Its figures MUST agree with this spec's.

#### Scenario: Reading about a specialty
- **WHEN** a manager opens Help and expands "What does each specialty do?" in Spanish
- **THEN** all eight are listed with their good side, their cost and the specialties that counter them

#### Scenario: Most players have none
- **WHEN** a manager reads the question about who has a specialty
- **THEN** the answer says that about 3 players in 10 do, that goalkeepers never do and that it cannot be trained, lost or changed

### Requirement: Specialty display
Every place that shows a player's profile or a squad, lineup, market or free-agent row MUST show a specialty chip with its name and, on hover or tap, its good side and its cost, in the viewer's language. A player without one shows nothing.

#### Scenario: Player page
- **WHEN** a manager opens a Playmaker's page in Spanish
- **THEN** the chip reads "Organizador" and its tooltip lists both sides

#### Scenario: No specialty
- **WHEN** a player has none
- **THEN** no chip and no empty placeholder appear

## Code map

- Specialties, weights, effect constants and the roll: `backend/common/specialties.go`
  (`Specialty`, `RollSpecialty`, `KeeperProfileMargin`, `SpecialtyFatigueFactor`,
  `FatigueMultiplierForPlayer`, `BackfillPlayerSpecialtiesBatch`); the column and its -1 "not rolled
  yet" marker: `backend/resources/sql/init125_player_specialties.sql`.
- Creation: `common.doCreatePlayers` and `common.InjectFreeAgents` (`InsertNewPlayerStmtSql`,
  `InsertFreeAgentStmtSql`); backfill: `engine.BackfillPlayerSpecialties` (`engine/specialtybackfill.go`),
  run by `StartEngine`.
- Effects in the match: `engine/stamina_simulation.go` (`applyFatigue`, `applySpecialtySkills`),
  `engine/specialties.go` and `engine/scorer_simulation.go` (`processChance`, `processSetPiece`,
  `shotQuality`), `engine/discipline_simulation.go` (`pickOutfieldPlayerWeighted`, `cardWeight`),
  `engine/injury_simulation.go` (`injuryWeight`, `injuryMatches`); the CPU lineup planner reads the
  same fatigue through `common.FatigueMultiplierForPlayer` (`common/ailineup.go`).
- Calibration: `engine/specialties_calibration_test.go` (`SPECIALTY_SIM=1` for the full 40,000-match
  run, `SPECIALTY_SIM=sweep` for the per-specialty sweep).
- Client: `frontend/src/components/SpecialtyChip.tsx`, `frontend/src/utils/specialties.ts`,
  `SpecialtyFilter` in `frontend/src/features/transfers/marketUi.tsx` (used by `TransferMarketPage.tsx`
  with the URL keys `tSpec`, `lSpec`, `faSpec`); strings under `specialties.*`, `transfers.filters.specialty`
  and the Help entries in `help.sections.{squadDevelopment,matches,transfers}` of `frontend/src/i18n/locales/{en,es}.json`.
