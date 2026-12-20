# domestic-cups Specification

## Purpose
Defines each country's domestic cups: the national cup, which whole divisions enter from the top
while they fit in the rounds that can be played before the last league matchday, and the division
cups the league groups of every division left out play instead.

## Requirements

### Requirement: Cup round calendar
When a country's cups for a season start, its rounds SHALL be planned on the tier-1 league's matchdays. A cup day is a matchday date whose 17:00 local kickoff is at least 12 hours ahead and whose date is strictly before the earliest last matchday of any of the country's leagues. Round 1 is the first cup day and each next round 3 cup days later (`NationalCupMatchdaysPerRound`).

#### Scenario: Daily league of 10 teams
- **WHEN** a season of 18 daily matchdays starts and matchday 1's 17:00 is 22 hours away
- **THEN** cup days are matchdays 1-17 and rounds are planned on matchdays 1, 4, 7, 10, 13 and 16 (6 rounds)

#### Scenario: First matchday too close
- **WHEN** matchday 1's 17:00 is 7 hours away
- **THEN** cup days are matchdays 2-17 and the 6 rounds fall on matchdays 2, 5, 8, 11, 14 and 17

#### Scenario: Round created late
- **WHEN** a round is created with less than 12 hours left before its planned kickoff
- **THEN** its ties kick off at the next 17:00 local at least 12 hours ahead instead

### Requirement: National cup entrants
The national cup SHALL take whole tiers from tier 1 down while their teams fit in 2^R places, R being the planned rounds. Tier 1 always enters, even when it does not fit; its rounds beyond the plan are dated as a round created late. A tier that does not fit entirely does not enter, nor does any tier below it.

#### Scenario: Default pyramid
- **WHEN** a 1/2/4/8/16 × 10 pyramid has 6 planned rounds (64 places)
- **THEN** tiers I and II (30 teams) enter, since adding tier III would make 70

#### Scenario: Everyone fits
- **WHEN** the same pyramid has 9 planned rounds (512 places)
- **THEN** all 310 teams enter and round 1 has 54 ties and 202 byes

### Requirement: National cup draw
The national cup's round-1 byes SHALL go to the best entrants ranked by tier (tier 1 first), then by league points. In every tie between two tiers, in any round, the lower-division side SHALL play at home; a tie within one tier keeps the draw's order.

#### Scenario: Byes
- **WHEN** 30 teams of tiers I and II enter
- **THEN** the 2 tier-I teams with most points get a bye, and the other 28 play 14 ties

#### Scenario: Home side
- **WHEN** a tier-I team is drawn against a tier-II team
- **THEN** the tier-II team plays at home

### Requirement: Division cups
Every league group of a tier that does not enter the national cup SHALL play its own division cup for the season, named "Division Cup", with the format of the old domestic cup: its own teams, byes to the most points, round 1 on the first planned cup day. A group whose cup needs more rounds than are planned gets none. A league never has two division cups in one season.

#### Scenario: Tier V with 6 planned rounds
- **WHEN** tier V (16 groups of 10) does not fit in the national cup
- **THEN** 16 division cups start, each with 2 ties and 6 byes in round 1, and each final is planned on the 4th cup round day

#### Scenario: Not enough rounds
- **WHEN** only 3 rounds are planned and a group has 10 teams (4 rounds)
- **THEN** that group gets no division cup

### Requirement: Starting the cups once
Starting a country's cups SHALL hold a per-country advisory lock and skip any national or division cup that already exists for that season, so two engine replicas, an admin and a rollover resumed after a stop create each cup once.

#### Scenario: Two replicas
- **WHEN** two callers start the same country's season-2 cups at the same instant
- **THEN** there is one national cup and one division cup per left-out group

### Requirement: Cup page
The cup page SHALL show the country's latest national cup and, when the user's league has a division cup of the same or a later season, a second tab with it, opened by default. A bracket whose round 1 has more than 16 ties SHALL be shown round by round on every screen, and a round with more than 4 byes sums them up in one line.

#### Scenario: User in tier V
- **WHEN** a tier-V owner opens the cup page and tier V plays division cups
- **THEN** the "Division Cup" tab is selected and the "National Cup" tab shows the national bracket

### Requirement: Bracket tree on desktop
From a 900 px window, a bracket shown as a tree (this cup page's and the international cup page's) SHALL spread its round columns over the page's width, none narrower than 220 px (past that it scrolls sideways). Each tie SHALL show both teams on their own line with their goals, or the kickoff before it is played, the side that went through in bold (with "(pens)" after its goals when a shootout decided it), and the user's own ties marked. Below 900 px the round-by-round list is unchanged.

#### Scenario: A decided tie
- **WHEN** a manager opens a cup whose round 1 tie ended 1-1 and the home side won the shootout, in a 1440 px window
- **THEN** that tie shows both full names on two lines, the home side in bold with "1 (pens)", and the away side with "1"

#### Scenario: Own tie
- **WHEN** the manager's club plays in a round shown in the tree
- **THEN** its tie box has the primary-coloured border

## Code map

- Start: `engine.startCupForCountry`/`StartCupForCountry` (`engine/domesticcups.go`: per-country
  lock `common.LockNamespaceDomesticCupStart` + `CountryLockId`, `startCupsForCountryLocked`,
  `startDomesticCup`), called by the season rollover step `rolloverStepCupStarted`
  (`engine/season.go`), `StartCupsForNewSeason` (world init) and `handlers.AdminAddCountryHandler`.
- Calendar: `countryLeagueCalendar` (fixtures via `common.GetLeagueMatchdayDates`, or the dates
  `ComputeFixtureDates` will give them), `planCupRoundKickoffs`, `NationalCupMatchdaysPerRound`;
  stored in `cup_round_kickoffs` (`common.SetCupRoundKickoffs`, `GetCupRoundKickoff`) and used by
  `engine.createRoundTies` (`engine/cups.go`).
- Entrants and draw: `cupRoundsFor`, `nationalCupTierCount`, `nationalCupSeedPoints`,
  `orientCupPairs` (`engine/domesticcups.go`, also in `advanceCup`), `BuildFirstRoundPairings`
  (`engine/bracket.go`).
- Data: `common.Cup` (`LeagueId`, `LeagueName`, `IsDivisionCup`, `IsDomesticCup`),
  `CreateDomesticCup`, `GetDomesticCupId`, `GetLatestCupForCountry` (national only),
  `GetLatestDivisionCup`, `GetTeamTiers` (`common/cups.go`); schema
  `resources/sql/init127_domestic_cups.sql` (`cups.league_id`, `cups_division_once`,
  `cup_round_kickoffs`).
- Prizes and titles: see team-finances and team-history; champion notification key
  `notifications.messages.divisionCupChampion` (`advanceCup`, Spanish template in
  `common/notificationtranslations.go`).
- API: `GET /v1/cups/latest/:country` (national), `GET /v1/cups/latest-division/:leagueId`
  (`handlers.LatestDivisionCupHandler`, `service/fmservice.go`).
- Frontend: `features/cup/CupPage.tsx` (`CupPage` tabs, `DomesticCupView`, `CupBracket`
  `MAX_TREE_FIRST_ROUND_TIES` `BRACKET_MIN_COLUMN_WIDTH`, `BracketTie`, `CupRoundsList`
  `MAX_LISTED_BYES`; tests `CupBracket.test.tsx`), `useLatestDivisionCupId`
  (`api/hooks.ts`), division cup status chip in `features/team/TeamDetailsPage.tsx`,
  `translateCupName` and ledger patterns (`utils/ledgerDescription.ts`); locale keys `cup.tabs.*`,
  `cup.divisionTitle`, `cup.byesSummary`, `cup.*EntryCriteria`, `cup.names.division`,
  `team.cup.division`, the help answer `help.sections.cup.items[0]`.
- Tests: `engine/domesticcups_test.go`, `engine/domesticcups_integration_test.go`,
  `engine/economysim_cups_test.go` (prize sweep),
  `frontend/src/features/cup/CupPage.tabs.test.tsx`.
