# Spec Delta

## ADDED Requirements

### Requirement: Landscape pitch on wide screens
From 600px up, the head-to-head pitch SHALL lie on its side, home's goal on the left and away's on the right, with the home team's name and mentality above its half and the away team's above its own. Below 600px it SHALL stay portrait, away on top. Both layouts place every player of both formations inside the pitch without overlapping neighbours.

#### Scenario: Tablet
- **WHEN** the viewer is 768px wide and opens the tactics tab
- **THEN** the pitch is wider than tall, the home goalkeeper is on its left edge and the away goalkeeper on its right edge

#### Scenario: Phone
- **WHEN** the viewer is 390px wide
- **THEN** the pitch is the portrait one, with the away team's name above it and the home team's below

### Requirement: Compact desktop cards
From 900px up, the match page SHALL use compact cards: a one-row scoreboard whose venue and competition share one caption line, zone-duel cells with the share and the strength on one line (the explanation behind an info icon), the box-score in two columns, and one-line rating rows. A finished match's chronicle SHALL show the box-score in a column beside the narration. Below 900px the phone layout is unchanged.

#### Scenario: Scoreboard caption
- **WHEN** the viewer is 1200px wide
- **THEN** the venue and the competition share one caption line under the score

#### Scenario: Phone
- **WHEN** the viewer is 390px wide
- **THEN** the scoreboard, the zone duel and the ratings keep their phone layout

### Requirement: Two-column live layout
From 1400px up, a live match SHALL be laid out in two columns - the pitch and the zone duel on the left, kept in view while the page scrolls, and the report on the right - with a single minute slider above the pitch that scrubs the pitch, the zone duel and the ratings together. Below 1400px the cards stack in one column, the zone duel keeping its own slider.

#### Scenario: One slider
- **WHEN** the viewer is 1500px wide and watches a live match
- **THEN** a single minute slider sits above the pitch and the zone duel has none of its own

#### Scenario: Narrower window
- **WHEN** the viewer is 1200px wide and watches a live match
- **THEN** the cards stack in one column and the zone duel keeps its own slider

### Requirement: Ratings on the live pitch
While a match is live, the pitch chip of every player who has a rating SHALL show it at the minute the scrubber is on, as a finished match's tactics tab does, on every screen size. A player without a rating (under the minimum minutes) keeps his shirt number.

#### Scenario: Scrubbing back
- **WHEN** the viewer drags the slider from the current minute back to minute 30
- **THEN** each chip shows the rating its player had at minute 30

#### Scenario: Unrated substitute
- **WHEN** a player has been on the pitch for less than the minimum minutes
- **THEN** his chip shows his shirt number, not a rating
