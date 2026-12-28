# team-lineups

## ADDED Requirements

### Requirement: Ratings by slot
The lineup editors SHALL show each player's slot value (0-99, the figure CPU clubs pick their XI by: cpu-team-management) instead of his average skill. On the pitch it is his value at the slot he occupies; on the bench, at his natural position, or at the slot of the starter who is picked up. The panel of the selected player SHALL list his value at every slot of the formation.

#### Scenario: Goalkeeper in goal
- **WHEN** the starting goalkeeper has Goalkeeper 58, no experience and no specialty
- **THEN** his chip on the pitch shows 58, whatever his other skills are

#### Scenario: Comparing the bench with a starter
- **WHEN** the manager taps his left-back
- **THEN** every bench player shows what he would be worth at left-back, and the bench says so

#### Scenario: Another club's squad
- **WHEN** any other endpoint returns a player
- **THEN** it carries no slot values

### Requirement: Best XI button
The lineup editors SHALL offer a button that places the best XI for the formation on screen: the assignment with the highest total slot value among the players who can play that match (for a friendly, suspended players can). It MUST NOT save, nor change the formation, the mentality or the roles, and it can be undone until the XI is edited. Planned changes and substitution orders that no longer fit the XI are removed, and the manager is told how many.

#### Scenario: Injured star
- **WHEN** the best striker is injured and the manager presses the button for a league match
- **THEN** the XI fields the next best assignment without him, and the lineup shows as unsaved

#### Scenario: Suspension in a friendly
- **WHEN** a player is suspended and the manager presses the button for a friendly
- **THEN** he can be in the XI

#### Scenario: Already the best
- **WHEN** the complete XI on screen is already worth as much as the best one
- **THEN** nothing moves and the editor says so

#### Scenario: Fewer than 11 available
- **WHEN** only 10 players can play
- **THEN** 10 slots are filled and one stays empty
