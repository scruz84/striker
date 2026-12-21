## ADDED Requirements

### Requirement: Crest design
A club owner SHALL be able to design the club's crest from fixed lists: 5 shapes, 5 patterns, a main colour and a second colour out of 16. The owner MUST be able to change it any number of times and to go back to the automatic crest. The server MUST refuse unknown values and two equal colours, and MUST only change the caller's own club.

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
Every user SHALL see a club's designed crest wherever that club's badge appears. A club without one, CPU clubs included, MUST show the automatic crest: its initials on a shield whose colour depends only on the club. A client that does not know a stored value MUST show the automatic crest.

#### Scenario: Rival's view
- **WHEN** another manager opens the division table after the crest was saved
- **THEN** the club's row shows the designed crest

#### Scenario: CPU club
- **WHEN** a CPU club appears in a match
- **THEN** it shows its automatic crest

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
