# squad-list Specification

## Purpose
How a club's squad view lays out, sorts and flags its players, and which contracts need a renewal decision.

## Requirements

### Requirement: Contract sort
The squad view of the manager's own club SHALL offer a Contract sort. Picking it MUST sort by seasons left on the contract, most first, show the seasons left on every row and list the whole squad without position groups. The direction arrow MUST flip the order. A rival club's squad MUST NOT offer it, since its contract terms are redacted.

#### Scenario: Longest contracts first
- **WHEN** a manager whose squad has contracts of 3, 2, 2 and 1 seasons picks the Contract sort
- **THEN** the rows read 3, 2, 2, 1 seasons left in one list, the two 2-season players in name order

#### Scenario: Flip the order
- **WHEN** the manager then flips the direction arrow
- **THEN** the 1-season player comes first and the 3-season player last

#### Scenario: Rival squad
- **WHEN** a manager opens another club's squad
- **THEN** the Sort by menu (on desktop, the list header) has no Contract option

### Requirement: Sort tie-break
Players equal on the chosen sort field SHALL be listed by name, A-Z, whichever direction the arrow points.

#### Scenario: Equal contracts
- **WHEN** two players both have 2 seasons left and the squad is sorted by contract, descending or ascending
- **THEN** the one whose name comes first alphabetically is listed first

### Requirement: Last-season warning
On the manager's own squad, every player with at most `CONTRACT_EXPIRY_WARNING_YEARS` (1) season left SHALL show a "Last season" chip in the row, whatever the sort. A player on loan to the club MUST NOT show it, since renewing is the parent club's call.

#### Scenario: Last season
- **WHEN** a player of the own squad has 1 season left
- **THEN** the row shows "Last season" under any sort

#### Scenario: Loaned-in player
- **WHEN** a player loaned in from another club has 1 season left
- **THEN** the row shows no "Last season" chip

### Requirement: Desktop layout
From a 900 px window the squad SHALL be one outlined list of rows instead of a card per player, under a header whose labels (Player, Age, Wage, Contract, Skill) sort it: clicking a label sorts by it, clicking the current one flips the direction, and Contract starts from the longest contracts as in the menu. On the manager's own squad the position groups SHALL be heading rows with their counters, and every row SHALL show the player's skills, wage per match and seasons left; a rival's rows show only who he is and his rating, with no Wage or Contract column. Clicking a row SHALL open the player's sheet as a side sheet (see ui-theme "Side sheet"). Below 900 px the cards, the Sort by menu and the bottom sheet stay as they are.

#### Scenario: Own squad on desktop
- **WHEN** a manager opens their squad in a 1440 px window
- **THEN** the goalkeepers, defenders, midfielders and strikers each head their rows, and every row shows the skill strip, the wage and the seasons left

#### Scenario: Sorting from the header
- **WHEN** the manager clicks the Contract header and then clicks it again
- **THEN** the squad is one list from the longest contract down, then from the shortest up

#### Scenario: Rival squad on desktop
- **WHEN** a manager opens another club's squad in a 1440 px window
- **THEN** the rows show each player's age, badges and rating, and the header has no Wage or Contract label

#### Scenario: Phone
- **WHEN** a manager opens their squad on a 390 px phone
- **THEN** the cards, the Sort by menu and the bottom sheet show as before

## Code map

- `frontend/src/features/team/SquadList.tsx`: `compareSquadPlayers`, `contractExpiring`, the
  `sorted` memo (tie-break), `changeSortField`, `SquadPlayerCard` (`showContract`, chip),
  `PlayerBadges` (shared by card and row), the desktop `SquadPlayerRow` and header `sort`, and
  `PlayerSheet` (bottom sheet, or side sheet on desktop).
- Desktop lists: `frontend/src/components/RowList.tsx` (`RowList`, `ListRow`, `ListGroupRow`,
  `HeaderSortLabels`, `useIsDesktop`), shared with the transfer market; the loaned-out players'
  rows in `frontend/src/features/team/LoanedOutSection.tsx`.
- Threshold: `CONTRACT_EXPIRY_WARNING_YEARS` in `frontend/src/features/dashboard/pendingItems.ts`.
- Strings: `team.contract`, `team.contractSeasons`, `team.contractExpiringChip`,
  `team.contractExpiringTooltip` in `frontend/src/i18n/locales/{en,es}.json`.
- Tests: `frontend/src/features/team/SquadList.test.tsx` ("SquadList contract sort", "SquadList on
  desktop"), `frontend/src/features/team/LoanedOutSection.test.tsx`.
- A player's specialty chip (`SpecialtyChip`) sits in each `SquadPlayerCard` and in its bottom sheet, for every club's players: see player-specialties.
