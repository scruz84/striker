# player-experience Specification

## Purpose
Gives every player an experience level that grows with the matches he plays, more for official and
international ones, and makes a veteran play slightly stronger than a rookie of equal skill.

## Requirements

### Requirement: Experience level
A player SHALL have an experience level from 0 to 99, worked out from his experience points as round(99 × (1 − e^(−points ÷ 150))). Points only ever rise, so the level never falls, and ageing, transfers, loans and injuries leave it alone.

#### Scenario: Levels at some point totals
- **WHEN** a player has 0, 18, 90, 150 and 300 points
- **THEN** his level is 0, 11, 45, 63 and 86

#### Scenario: A veteran changes club
- **WHEN** a player with 300 points is sold, loaned or released
- **THEN** his level is still 86

### Requirement: Points from matches played
After a fixture's live replay ends, each player who featured SHALL earn min(minutes, 90) ÷ 90 × the weight of its competition: club friendly 0.25, league, domestic cup and promotion playoff 1, national-team friendly 1.25, club international cup 1.5, World Cup 2. A fixture settled by default earns nothing.

#### Scenario: A full league match
- **WHEN** a player plays 90 minutes of a league match
- **THEN** he earns 1 point

#### Scenario: A substitute in a friendly
- **WHEN** a player comes on for the last 45 minutes of a club friendly
- **THEN** he earns 0.5 × 0.25 = 0.125 points

#### Scenario: A World Cup match
- **WHEN** a player plays 90 minutes of a World Cup match
- **THEN** he earns 2 points

#### Scenario: Not before the replay ends
- **WHEN** a league match has been simulated but its live replay is still running
- **THEN** nobody's experience has changed yet

#### Scenario: Default result
- **WHEN** a fixture is settled 0-0 by default
- **THEN** no player earns points

### Requirement: Points are earned once
A fixture's points MUST be added exactly once however many engine replicas finish its replay at the same time, and a player who did not feature MUST earn none.

#### Scenario: Four replicas
- **WHEN** four replicas apply the post-match effects of the same match at once
- **THEN** each player who played has earned the match's points once

### Requirement: Starting experience
A new player SHALL start with 12 × (age − 17) × f points, f drawn uniformly from 0.5 to 1.5 (never below 0), and a player that exists when this ships MUST be given the same once, whatever his history. Matches played before this change are not counted separately.

#### Scenario: A senior and a prospect
- **WHEN** a 30-year-old and a 17-year-old are created
- **THEN** the senior starts with 78 to 234 points and the prospect with 0

#### Scenario: Existing players
- **WHEN** the engine starts after this ships
- **THEN** every existing player gets his starting points once, and a second start changes nothing

### Requirement: Experience in the match
Each of a player's seven effective skills SHALL be multiplied by 1 + 0.05 × experience ÷ 99, after fatigue and before specialty effects. The bonus MUST NOT depend on the competition or the opponent.

#### Scenario: A veteran against a rookie
- **WHEN** a player of experience 90 and one of experience 10 both have Shot 60 and no fatigue
- **THEN** their effective Shot is 63 and 60

#### Scenario: Stable goals
- **WHEN** a large sample of even matches is simulated with players of random experience and again without the bonus
- **THEN** the averages differ by no more than 0.05 goals per match

### Requirement: Experience is public
A player's experience level SHALL be returned and shown for every player, including other clubs' and free agents, and MUST NOT be hidden by the skill redaction. His points are never returned.

#### Scenario: Rival's player
- **WHEN** a manager opens another club's player
- **THEN** his experience level is shown while his skills stay hidden

### Requirement: Experience display
Wherever the skills of a player are listed in full (his page, the squad and lineup chips, market cards) his experience level MUST appear beside Stamina and Form, labelled in the viewer's language.

#### Scenario: Player page
- **WHEN** a manager opens a player with experience 63 in Spanish
- **THEN** the page shows "Experiencia 63"

### Requirement: Market search by experience
The transfers, loans and free-agents tabs SHALL offer a minimum experience filter next to the skill filter, kept in the page URL, shown as a removable chip and combined with every other filter.

#### Scenario: Minimum 50
- **WHEN** a manager sets a minimum experience of 50 on the free-agents tab
- **THEN** only free agents of experience 50 or more are listed

### Requirement: Experience in the Help
The Help page SHALL explain, in English and Spanish, what experience is, how it grows and which matches count more.

#### Scenario: Reading the answer
- **WHEN** a manager opens "How does experience work?"
- **THEN** it says that official and international matches teach more than friendlies and that it never goes down

## Code map

- Weights, level curve, bonus factor, starting points and the backfill: `backend/common/experience.go`
  (`ExperienceWeight`, `ExperiencePointsFor`, `ExperienceLevel`, `ExperienceBonusFactor`,
  `StartingExperiencePoints`, `BackfillPlayerExperienceLeadershipBatch`, `AddExperiencePoints`); the
  `experience_xp` column and its -1 "not rolled yet" marker: `backend/resources/sql/init126_player_experience_leadership.sql`.
- Creation: `common.doCreatePlayers` and `common.InjectFreeAgents`; backfill:
  `engine.BackfillPlayerExperienceLeadership` (`engine/experiencebackfill.go`), run by `StartEngine`.
- Points after a match: `engine/experience.go` (`experiencePointsOfMatch`, `applyExperienceAfterMatch`),
  called from `engine/postmatch.go` once the post-match effects are claimed (not for default results).
- Effect in the match: `engine/stamina_simulation.go` (`applyFatigue`). Calibration:
  `engine/experience_calibration_test.go` (`EXPERIENCE_SIM=1` for the full 40,000-match run).
- Client: `SkillChipsRow`, `PlayerConditionPanel`, `ExperienceLeadershipFilter` in
  `frontend/src/features/transfers/marketUi.tsx` (URL keys `tMinExp`, `lMinExp`, `faMinExp`),
  `frontend/src/utils/experienceFilter.ts`; strings under `playerCard.*`, `transfers.filters.*` and the
  Help entries in `help.sections.squadDevelopment` of `frontend/src/i18n/locales/{en,es}.json`.
