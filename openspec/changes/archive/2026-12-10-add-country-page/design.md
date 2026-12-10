# Design

## One summary, three lists

`GET /v1/countries/:code` returns everything that changes slowly (counts, leagues, national team,
history, record signing, human clubs) in one response. The three player and transfer lists have
their own endpoints so the page can draw its header before the heavier stats queries finish.
Standings and the team of the week come from the existing division endpoints (`/division/:id/`,
`/best-xi`), which already hide results still on air, so the country page shows exactly what the
division page shows.

A code that is not a known, active country answers 404; a malformed one 400.

## Season

Every league of a country shares the country's `current_season`, so "this season" for the country
lists is `countries.current_season`. For a national player abroad, each league line is read in the
season of the league's own country (`player_match_stats.season` is the league's season), so a
Spaniard in England is measured on England's current season.

## Rankings

- Players of the year (`common.GetCountryLeaders`): league lines (`competition = 1`) of every
  league of the country in its current season, kickoff at or before `LiveBroadcastCutoff()`.
  - goals: `goals > 0`, goals desc, player id.
  - rating: `rated > 0` and minutes >= `RatingLeaderMinutesPerMatch` (36) x the most league matches
    any team of the country has played this season; average rating desc, minutes desc, player id.
  - mvp: score = 3 x goals - yellow - 3 x red (the Player of the Season formula), score > 0; score
    desc, player id.
  - Top `CountryListLimit` = 10. Each row carries the team and league of the latest appearance.
- Best national players (`common.GetCountryNationals`): players born in the country still in the
  game, their league lines of the current season of each line's league country, at or before the
  cutoff. Eligible when rated matches x 2 >= the most league matches any team of the league of his
  latest appearance has played this season. Average rating desc, goals desc, player id; top 10.

## National team

- Next match: the national team's earliest fixture that is unplayed or still on air, through
  `scanNationalMatches`, so its status and score are broadcast-safe.
- Last 5 results: `GetNationalTeamResults` page 0, first 5.
- World Cups: appearances count every World Cup with the team in a group. Titles and the best
  finish count only completed World Cups whose last knockout tie kicked off at or before the
  cutoff. Best finish stages, best first: `champion`, `final`, `semiFinal`, `quarterFinal`,
  `roundOf16`, `knockout`, `groupStage`, from the last knockout round the team played relative to
  the bracket's round count. Ties go to the earliest World Cup.
- Most caps: top 5 by starts in played national friendlies and knockout ties of this national team
  kicked off at or before the cutoff (the same sources as a player's caps), then player id.

## History and market

- Champions: tier-1 `season_history` rows with `final_position = 1` of the country's leagues
  (archived ones included), newest 10 seasons; most titles over all of them through
  `LeagueTitleCounts`, top 5.
- Awards: Golden Boot and Player of the Season of tier-1 leagues, newest 5 seasons.
- Recent transfers: the 10 newest moves with a club of the country on either side, the same kinds
  and filters as `GetRecentLeagueTransfers`.
- Record signing: the biggest fee a club of the country paid (`topTransferFeeKinds`, fee > 0), then
  earliest.

## Human clubs

Clubs of the country with an owner (`owner_id IS NOT NULL`), not national and not dissolved, with
their league, tier and current position (the same ranking as the team page,
`GetTeamClassificationPositionStmtSql`), ordered by tier, group, position. No user field is read.

## Cache

The summary, leaders and nationals are cached in the object cache for `CountryPageCacheTTL` = 5
minutes (`country:<code>`, `country:<code>:leaders:<category>`, `country:<code>:nationals`). Every
query already applies the broadcast cutoff, so a cached figure can only be late, never early.
Transfers are not cached, like the league panel.

No migration, TRANSACTION_* reason or notification key.

## Frontend

- `/leagues` becomes `CountryIndexPage`: active countries from the league directory, grouped by
  `regionForCountry` under the `nationalTeams.regions.*` labels, sorted with `useSortedCountries`,
  filtered by a search field.
- `/country/:code` is `CountryPage`. On phones four tabs (Summary, Table, Players, History); from
  `md` up one page in two columns. `ClassificationTable` is exported from the division page and
  reused.
- `CountryFlag` gains `link`: the flag becomes a link to `/country/:code`, with its own accessible
  label. It is used only where the flag is not already inside another link.

## Code map

- `backend/common/countrypage.go` (`GetCountryOverview`, `GetCountryLeaders`, `GetCountryNationals`,
  `GetRecentCountryTransfers`, `WorldCupFinishStage`)
- `backend/handlers/countryHandlers.go`; routes in `backend/service/fmservice.go`
- `frontend/src/features/country/` (`CountryIndexPage`, `CountryPage` and its sections)
- `frontend/src/components/CountryFlag.tsx` (`link`)
