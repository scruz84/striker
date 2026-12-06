# Spec Delta

## ADDED Requirements

### Requirement: Regional cup wildcards
When the champions and runners-up are not a power of two, the engine SHALL add wildcards to fill it up towards the next power of two. A wildcard is the team that finished 3rd in a fresh country's latest tier-1 season, one per country at most, taken by current league points (ties at random). With fewer 3rd places than places, it adds all of them and the draw gives the byes left. Each is recorded with its position and its country's champion season, so it never makes a country fresh.

#### Scenario: Three countries
- **WHEN** Spain, France and Italy are fresh with 6 champions and runners-up
- **THEN** the two 3rd places with the most points join, the field is 8 and round 1 has 4 ties and no bye

#### Scenario: Five countries
- **WHEN** five countries are fresh with 10 champions and runners-up
- **THEN** their five 3rd places join, the field is 15 and round 1 has 7 ties and 1 bye

#### Scenario: Nine countries
- **WHEN** nine countries are fresh with 18 champions and runners-up
- **THEN** their nine 3rd places join, the field is 27 and round 1 has 11 ties and 5 byes

#### Scenario: Only 3rd places
- **WHEN** a country's 4th place has more points than another country's 3rd place and places are left
- **THEN** only the 3rd places join

#### Scenario: Field already a power of two
- **WHEN** four countries are fresh with 8 champions and runners-up
- **THEN** no wildcard joins

#### Scenario: Not enough candidates
- **WHEN** a field of 6 has no 3rd place recorded in any country
- **THEN** no wildcard joins and round 1 gives 2 byes

#### Scenario: Wildcards do not make a country fresh
- **WHEN** a country's 3rd place played as a wildcard and it has no newer champion
- **THEN** the country is not fresh for the next edition

### Requirement: Regional cup entry notification
When an edition starts, the owner of every entrant team (champion, runner-up or wildcard) SHALL get one cup notification saying the team is in, who it plays in round 1 or that it has a bye, and linking to `/international-cup?region=<region>&cup=<cup>`. A wildcard's text says so. A team without an owner gets nothing, and a failure to notify MUST NOT undo the edition.

#### Scenario: Qualified team with an owner
- **WHEN** a European Cup edition starts and a Spanish champion has an owner
- **THEN** the owner gets "qualified for the international cup (edition N) and plays X in round 1" with a link to that edition

#### Scenario: Wildcard
- **WHEN** a team enters as a 3rd-place wildcard
- **THEN** its owner's notification says it got a wildcard

#### Scenario: Bye
- **WHEN** an entrant has a bye in round 1
- **THEN** its owner's notification says it has a bye instead of naming an opponent

#### Scenario: CPU team
- **WHEN** an entrant has no owner
- **THEN** no notification is created for it

## MODIFIED Requirements

### Requirement: Regional cup draw
Round 1 SHALL pair each team, best final position first, with the weakest team left of another country; two teams of one country never meet when another pairing exists. If the field is still not a power of two (too few wildcard candidates), with P the largest power of two ≤ N, round 1 gives 2P − N byes to the best positions first, then by current league points (ties at random), unless moving a bye to a team of the same position avoids a same-country tie. Byes alternate with real ties so two byes never meet in round 2.

#### Scenario: Two countries
- **WHEN** Spain (A1, A2) and France (B1, B2) enter
- **THEN** round 1 is A1 vs B2 and B1 vs A2, with no byes

#### Scenario: Four countries
- **WHEN** four countries enter with 8 teams
- **THEN** there are no byes and every round-1 tie is a champion against another country's runner-up

#### Scenario: Champions meet the lowest positions
- **WHEN** a field of 8 is three countries' top two plus two 3rd-place wildcards
- **THEN** each champion plays a runner-up or wildcard of another country and no two champions meet

#### Scenario: Byes when wildcards run out
- **WHEN** Spain, France and Italy enter with 6 teams, no wildcard candidate exists and Spain's and France's champions have the most points among the champions
- **THEN** A1 and B1 get byes, C1 plays A2 or B2, and the other two runners-up play each other

#### Scenario: Bye that avoids a same-country tie
- **WHEN** Spain (A1, A2) and France (B1, no runner-up) enter with no wildcard candidate and B1 has more points than A1
- **THEN** A1 gets the bye and B1 plays A2, instead of A1 playing A2

#### Scenario: Round 2 after byes
- **WHEN** A1 and B1 got byes in a 6-team edition
- **THEN** in round 2 each of them plays a round-1 winner, not each other
