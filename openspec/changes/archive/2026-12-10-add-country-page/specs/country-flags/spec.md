# Spec Delta

## ADDED Requirements

### Requirement: Flags link to the country page
The flag SHALL link to `/country/:code` in the team page header (a club's country, or a national team's own country), next to the birth country on a player's profile and in the division page header. A linked flag MUST NOT sit inside another link, so the flags inside a team link or a national-match row stay plain. Its accessible label names the country page.

#### Scenario: Flag on a club page
- **WHEN** a user taps the Saltire next to a Scottish club's name on its team page
- **THEN** `/country/sco` opens

#### Scenario: Player abroad
- **WHEN** a user taps the flag on the profile of a Spanish-born player at an English club
- **THEN** `/country/es` opens

#### Scenario: Flag inside a team link
- **WHEN** a flag is shown inside a team-name link, such as a recent-transfers row
- **THEN** the flag is not a link and tapping it opens the team, as before
