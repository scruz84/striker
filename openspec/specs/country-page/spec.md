# country-page Specification

## Purpose
A country's own page and the index that leads to it: the country's football in its current season -
top flight, players of the year, best national players, national team, history, market and
human-managed clubs - for any signed-in user, without cup data.

## Requirements

### Requirement: Country index
`/leagues` SHALL list every active country as a link to `/country/:code`, with its flag and localized name, grouped under the four game regions (Europe, Africa, Asia, Americas, in that order) and sorted alphabetically inside each. A search field SHALL keep the countries whose localized name contains the text, accent- and case-insensitive; an empty region is hidden. The former country tabs are removed.

#### Scenario: Search
- **WHEN** the UI is in Spanish and the user types "espa"
- **THEN** only España is listed, under Europa

### Requirement: Country page
`/country/:code` SHALL show, for the country's current season: a header (flag, name, region, season, and the counts of divisions, clubs, human-managed clubs and players), the top-flight standings, players of the year, best national players, the national team, history, market, human-managed clubs and the divisions by tier. An unknown or inactive country SHALL show a not-found state. It SHALL show no cup data.

#### Scenario: Unknown code
- **WHEN** a user opens `/country/zz`
- **THEN** the page says the country was not found and links back to `/leagues`

### Requirement: Country page layout
Below the `md` breakpoint (900 px) the page SHALL show four full-width tabs: "Resumen" (header, national team, human clubs, divisions), "Tabla" (standings and team of the week), "Jugadores" (players of the year and national players) and "Historial" (history and market), kept in `?tab=summary|table|players|history`, "Resumen" by default. From `md` up every section SHALL show on one page in two columns, with no tabs.

#### Scenario: Phone
- **WHEN** a user on a 360 px phone opens `/country/es?tab=players`
- **THEN** the "Jugadores" tab is selected and the four labels fit without clipping, each at least 44 px tall

### Requirement: Top-flight standings
The page SHALL show the standings of the country's tier-1 league, from the division endpoint and with the division page's table (zones, live results reverted), with a link to `/division/:id`, and that league's team of the week and of the season. Several tier-1 groups SHALL each get a tab, ordered by group number.

#### Scenario: Two tier-1 groups
- **WHEN** a country's tier 1 has groups 1 and 2
- **THEN** two tabs show, group 1 selected, each with its own table

### Requirement: Players of the year
`GET /v1/countries/:code/leaders?category=goals|rating|mvp` SHALL rank the league lines of every league of the country in its current season, at or before the broadcast cutoff, top 10, ties to the lower player id. Each row SHALL carry the player's line and the team and league of his latest appearance. Another category SHALL answer 400.

#### Scenario: Goals
- **WHEN** the category is goals
- **THEN** players with at least one goal are listed by goals, most first

#### Scenario: MVP score
- **WHEN** the category is mvp, player A has 5 goals and 2 yellows (3 × 5 − 2 = 13) and player B 4 goals (12)
- **THEN** A ranks above B, and a player whose score (3 × goals − yellows − 3 × reds) is not positive is left out

#### Scenario: Rating minimum
- **WHEN** the category is rating and the busiest team of the country has played 10 league matches
- **THEN** only players with at least 360 league minutes (36 × 10) are listed, by average rating then minutes

#### Scenario: Match on air
- **WHEN** a player scores in a league match that kicked off an hour ago
- **THEN** that goal is not counted yet

### Requirement: Best national players
`GET /v1/countries/:code/nationals` SHALL rank the players born in the country still in the game by their league lines of the current season of each line's league country, at or before the cutoff: rated matches × 2 SHALL be at least the most league matches any team of the league of his latest appearance has played. Order by average rating desc, goals desc, player id; top 10, with his team, its country and its league.

#### Scenario: Player abroad
- **WHEN** a Spanish-born player at an English club has 12 rated league matches and England's busiest team has played 20
- **THEN** he is eligible for Spain's list and shows the English club and its flag

#### Scenario: Too few matches
- **WHEN** a Spanish-born player has 4 rated matches in a league whose busiest team has played 10
- **THEN** he is not listed

### Requirement: National team summary
The country summary SHALL carry the national team's id, its next fixture (unplayed or still on air, broadcast-safe), its last 5 results, its World Cup appearances, titles and best finish (champion, final, semi-final, quarter-final, round of 16, an earlier knockout round, group stage, the earliest World Cup on a tie), and its top 5 players by caps (a lineup slot whose player was deleted counts for nobody). Titles and best finish count only completed World Cups whose last tie kicked off at or before the cutoff.

#### Scenario: World Cup semi-final
- **WHEN** a national team lost a semi-final of a 4-round bracket and never did better
- **THEN** its best finish is the semi-final of that World Cup

#### Scenario: Champion beats a final
- **WHEN** it lost a final in one World Cup and won a later one
- **THEN** its best finish is champion, with the later World Cup

### Requirement: Country history and market
The summary SHALL list the tier-1 champions of the newest 10 seasons (every tier-1 group), the 5 clubs with most tier-1 titles (titles, then latest title, then team id), the Golden Boot and Player of the Season of the tier-1 leagues of the newest 5 seasons, and the country's record signing (biggest fee a club of the country paid). `GET /v1/countries/:code/transfers` SHALL return the 10 newest moves with a club of the country on either side, under the recent-transfers rules.

#### Scenario: Transfer abroad
- **WHEN** an English club buys a player from a Spanish club
- **THEN** the move appears in both countries' transfers

### Requirement: Human-managed clubs
The summary SHALL list the country's clubs that have an owner, with their league, tier and current position, ordered by tier, group and position. It MUST NOT carry the owner's name or any other user field.

#### Scenario: Privacy
- **WHEN** a club of the country is managed by a user
- **THEN** the page shows the club with a "human" mark and no user name

### Requirement: Country endpoints
`GET /v1/countries/:code`, `/leaders`, `/nationals` and `/transfers` SHALL be served to any signed-in user. A code that is not a known country SHALL answer 400 and a known but inactive one 404. The summary, leaders and nationals MAY be served from a cache up to 5 minutes old.

#### Scenario: Inactive country
- **WHEN** a client requests `/v1/countries/jm` and Jamaica is not active
- **THEN** the response is 404

## Code map

- `backend/common/countrypage.go` (`GetCountryOverview`, `GetCountryLeaders`, `GetCountryNationals`,
  `GetRecentCountryTransfers`, `WorldCupFinishStage`, `CheckCountryActive`; cache `CountryPageCacheTTL`)
- `backend/handlers/countryHandlers.go`; routes `/v1/countries/:code...` in `backend/service/fmservice.go`
- `DivisionDetails.Country` (`backend/common/database.go` `GetDivisionDetails`)
- `frontend/src/features/country/` (`CountryIndexPage`, `CountryPage`, `CountrySections`, `countryPage.ts`)
- Reused: `ClassificationTable`/`hideStillLiveResults` (`features/division/DivisionDetailsPage.tsx`),
  `BestXiCard`, `RecentTransfersPanel` (`features/leagues/RecentLeagueTransfers.tsx`), `NationalMatchRow`
- Guards: `common.TestCountryPage_FromTheStoredData`, `common.TestWorldCupFinishStage`,
  `handlers.TestCountryHandlers_Validation`, `features/country/*.test.ts(x)`, `e2e/mobile-smoke.spec.ts`
