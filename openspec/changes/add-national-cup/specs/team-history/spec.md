# Spec Delta

## MODIFIED Requirements

### Requirement: Domestic cup title
A national cup win SHALL be recorded in the season of that cup, which is the season of the country's league it was played in, with the chip "Cup winner" / "Campeón de copa". A division cup win SHALL be recorded the same way, as `cup_result = 'DivisionChampion'`, with the chip "Division cup winner" / "Campeón de copa de división".

#### Scenario: Cup final mid-season
- **WHEN** a team wins its country's season-4 national cup
- **THEN** its season 4 line shows "Cup winner"

#### Scenario: Division cup final
- **WHEN** a tier-V team wins its group's season-4 division cup
- **THEN** its season 4 line shows "Division cup winner"

### Requirement: Honours summary
Above the season lines the history tab SHALL show the club's honours: league titles (1st place in a tier-1 league), national cups, division cups, and one count per international cup won. A count of 0 is not shown, and the summary is absent when the club has won nothing.

#### Scenario: Summary
- **WHEN** a team won tier 1 twice, its national cup once and the European Cup once, and also won a tier-2 group
- **THEN** the summary reads "League titles 2 · Cups 1 · European Cup 1"

#### Scenario: Division cups
- **WHEN** a team won its national cup once and two division cups
- **THEN** the summary reads "Cups 1 · Division cups 2"

#### Scenario: No honours
- **WHEN** a team has never won a title
- **THEN** no summary is shown
