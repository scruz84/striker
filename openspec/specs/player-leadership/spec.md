# player-leadership Specification

## Purpose
Gives every player a fixed leadership figure that decides how well he calms his team-mates as
captain, and that a later change can use to turn good leaders into good trainers.

## Requirements

### Requirement: Leadership is rolled once and never changes
A player SHALL have a leadership figure from 1 to 99, rolled when he is created as the rounded mean of three uniform draws from 1 to 99. It MUST NOT change with age, matches, form, training, a transfer, a loan or his time as captain.

#### Scenario: Distribution
- **WHEN** a large number of players are created
- **THEN** the mean leadership is about 50 and about 5% have 77 or more

#### Scenario: A veteran
- **WHEN** a player ages twelve years and plays two hundred matches
- **THEN** his leadership is the figure he was created with

### Requirement: Existing players get a leadership once
A one-time job SHALL roll the leadership of every player that exists when this ships, exactly once however many engine replicas start at the same time. A player already rolled MUST NOT be rolled again.

#### Scenario: Two replicas start together
- **WHEN** two replicas run the job at the same instant
- **THEN** each player is rolled once

#### Scenario: Second start
- **WHEN** the engine restarts after the job ran
- **THEN** no player's leadership changes

### Requirement: Leadership visibility
A player's leadership SHALL be shown on his own club's players, on transfer-listed players and on free agents, and MUST be hidden (returned as 0) on another club's players that are not transfer-listed, the same rule as his skills.

#### Scenario: Rival's player
- **WHEN** a manager opens another club's player who is not for sale
- **THEN** no leadership figure is shown

#### Scenario: Free agent
- **WHEN** a manager opens a free agent
- **THEN** his leadership is shown

### Requirement: Leadership display
Wherever the skills of a player are listed in full, his leadership MUST appear beside Stamina and Form when it is visible, labelled in the viewer's language, and the selected-player panel of the lineup editor, where the captain role is set, MUST show it next to the role buttons.

#### Scenario: Choosing a captain
- **WHEN** a manager selects a starter in the lineup editor
- **THEN** his leadership is shown beside the captain button

### Requirement: Market search by leadership
The transfers, loans and free-agents tabs SHALL offer a minimum leadership filter next to the skill filter, kept in the page URL, shown as a removable chip and combined with every other filter.

#### Scenario: Minimum 70
- **WHEN** a manager sets a minimum leadership of 70 on the transfers tab
- **THEN** only listed players of leadership 70 or more are shown

### Requirement: Leadership in the Help
The Help page SHALL explain, in English and Spanish, what leadership is, that it never changes and what it does for a captain.

#### Scenario: Reading the answer
- **WHEN** a manager opens "What is leadership?"
- **THEN** it says that it is fixed for life and makes the captain better at calming the team

## Code map

- Roll and captain formula: `backend/common/leadership.go` (`RollLeadership`, `CaptainCardCancelChance`);
  the `leadership` column and its -1 "not rolled yet" marker:
  `backend/resources/sql/init126_player_experience_leadership.sql`; visibility: `Player.RedactSkills`
  and `normalizeRolled` in `backend/common/fmstructs.go`.
- Creation and backfill: as for experience (`common/experience.go`, `engine/experiencebackfill.go`).
- Effect in the match: `captainCancelsCard` (`engine/discipline_simulation.go`).
- Client: `SkillChipsRow` (LDR chip), `PlayerConditionPanel` (bar), `SelectedPlayerPanel` in the lineup
  editor, `ExperienceLeadershipFilter` (URL keys `tMinLead`, `lMinLead`, `faMinLead`); strings and Help
  entries as for experience.
