# club-identity Specification

## Purpose
Each club's crest and colours: how an owner designs the crest, which one a club without an owner's
design wears, and how its colours tell two sides apart in the match figures.

## Requirements

### Requirement: Crest design
A club owner SHALL be able to design the club's crest from fixed lists: 5 shapes, 5 patterns, a main colour and a second colour out of 16. The owner MUST be able to change it any number of times and to switch to the basic crest. The server MUST refuse unknown values and two equal colours, and MUST only change the caller's own club.

#### Scenario: New crest
- **WHEN** an owner saves a round crest with red and white stripes
- **THEN** the club shows it at once in the owner's session

#### Scenario: Same colour twice
- **WHEN** a request sends red as both colours
- **THEN** it is refused and the stored crest does not change

#### Scenario: Picking the other half's colour
- **WHEN** the crest is red and white and the owner picks white as the main colour in the editor
- **THEN** the crest becomes white and red

### Requirement: Crest shown everywhere
Every user SHALL see a club's crest wherever that club's badge appears, CPU clubs included. A club without one MUST show the basic crest: its initials on a shield whose colour depends only on the club. A client that does not know a stored value MUST show the basic crest.

#### Scenario: Rival's view
- **WHEN** another manager opens the division table after the crest was saved
- **THEN** the club's row shows the designed crest

#### Scenario: CPU club
- **WHEN** a CPU club appears in a match
- **THEN** every user sees the same crest for it

### Requirement: Random starting crest
A club SHALL get a random crest when it is created, when a new owner takes it over and when it is reset. Its two colours MUST come from a list of pairs that stand out from each other. When the service starts, every CPU club still in play that has no crest MUST get one, once. A user's club without a crest, a national team and a dissolved club MUST be left as they are.

#### Scenario: New owner
- **WHEN** a new manager is given a club
- **THEN** it has a random crest, which they can change

#### Scenario: Existing world
- **WHEN** the service starts on a world whose CPU clubs have no crest
- **THEN** each one gets a random crest, and later starts do not change it

#### Scenario: Owner on the basic crest
- **WHEN** the service starts and a user's club uses the basic crest
- **THEN** it keeps it

### Requirement: Club colours in comparisons
The match figures, the zone duel and the head-to-head SHALL draw each side in its crest's colour, preferring a real colour over black, grey or white. When both sides look alike the away side MUST take its other colour or, failing that, another colour that tells them apart.

#### Scenario: White and red club
- **WHEN** a club with a white and red crest plays
- **THEN** its bars are red

#### Scenario: Two red clubs
- **WHEN** a red and white club hosts a red and navy club
- **THEN** the home bars are red and the away bars are blue

### Requirement: Legible crests
The initials on a crest SHALL contrast at least 3:1 with its main colour and MUST never be smaller than 11 px. A crest's colour in a chart MUST be adjusted so it shows on both the light and the dark theme.

#### Scenario: Yellow crest
- **WHEN** the main colour is yellow
- **THEN** the initials are dark

#### Scenario: Navy club in the dark theme
- **WHEN** a navy club's bar is drawn on the dark theme
- **THEN** it uses a lighter navy that stands out from the background

### Requirement: Crest editor within reach
The owner's own crest SHALL open the crest editor when pressed, on the dashboard's club card and in the club strip at the top of the club's pages, on phones as well as on desktop. It MUST carry a visible edit mark and a touch target of at least 44 px. Another club's crest MUST NOT offer the editor.

#### Scenario: Phone
- **WHEN** an owner opens the dashboard on a phone
- **THEN** their crest with its edit mark is at the top without scrolling, and pressing it opens the editor

#### Scenario: Another club
- **WHEN** a user opens another club's page
- **THEN** its crest has no edit mark and cannot be pressed

## Code map

- Crest keys, validation, random crests and storage: `backend/common/crest.go` (`CrestShapes`,
  `CrestPatterns`, `CrestColors`, `crestColorPairs`, `ValidateCrest`, `RandomCrest`, `SetTeamCrest`,
  `BackfillCrests`, `GetTeamCrests`); column `teams.crest` (`resources/sql/init130_team_crest.sql`).
- API: `SetCrestHandler`, `ResetCrestHandler` (`PUT` and `DELETE /v1/user/team/crest`) and
  `GET /v1/teams/crests`, in `handlers/crestHandlers.go`.
- Drawing: `frontend/src/utils/crest.ts`, `components/CrestArt.tsx`, `TeamBadge.tsx`,
  `ClubCrestsProvider.tsx`. Editor: `components/CrestDialog.tsx`, `EditableTeamBadge.tsx`.
- Colours in comparisons: `useMatchTeamColors` (`components/clubCrests.ts`), `utils/teamColors.ts`.
- Tests: `common/crest_test.go`, `common/crest_integration_test.go`, `handlers/crestHandlers_test.go`,
  `utils/crest.test.ts`, `utils/teamColors.test.ts`, `TeamBadge.test.tsx`, `CrestDialog.test.tsx`,
  `EditableTeamBadge.test.tsx`.
