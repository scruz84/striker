# Tasks

## 1. Schema and data

- [x] 1.1 `resources/sql/init127_domestic_cups.sql`: `cups.league_id` (guarded), unique `cups_division_once` (guarded), `cup_round_kickoffs`. Add it to `TestStatsMigrations_RestartTakesNoBlockingLocks`.
- [x] 1.2 `common/cups.go`: `Cup.LeagueId`/`LeagueName`, `IsDivisionCup`, `IsDomesticCup`; `CreateDomesticCup`, `GetDomesticCupId`, `SetCupRoundKickoffs`, `GetCupRoundKickoff(s)`, `GetLatestDivisionCup`, `GetTeamTiers`; `GetLatestCupForCountry` national only; `GetCup`/`GetActiveCups` read `league_id`.
- [x] 1.3 `common/matches_dates.go`: `GetLeagueMatchdayDates`. `common/enginelocks.go`: `LockNamespaceDomesticCupStart`, `CountryLockId`. `common/seasonhistory.go`: `CupResultChampion`, `CupResultDivisionChampion`.

## 2. Engine

- [x] 2.1 `engine/domesticcups.go`: `planCupRoundKickoffs`, `nationalCupTierCount`, `cupRoundsFor`, `nationalCupSeedPoints`, `orientCupPairs`, `countryLeagueCalendar`, `startCupForCountry` (locked) and `startDomesticCup`; remove the tier-1-only `startCupForCountry` from `engine/cups.go`.
- [x] 2.2 `engine/cups.go`: `createRoundTies` uses the planned kickoff; `advanceCup` puts the lower tier at home in the national cup, notifies `divisionCupChampion` and passes the cup to `awardCupChampionBonus`; `recordCupTitle` records `DivisionChampion`.
- [x] 2.3 `engine/prizemoney.go`: `DivisionCupPrizePerRound`, `DivisionCupChampionBonus`, descriptions "Division cup round N prize money" / "Division cup champion bonus".
- [x] 2.4 Unit tests `engine/domesticcups_test.go`; integration tests `engine/domesticcups_integration_test.go` (tier 1 + division cups, two callers at once, lower tier at home, planned round 2, division prizes and title).
- [x] 2.5 `engine/economysim_test.go` plays the national and division cups; run `ECON_SIM=1 go test ./engine -run TestEconomySimulation -v` and record the result in design.md.

## 3. API

- [x] 3.1 `handlers.LatestDivisionCupHandler`, route `GET /v1/cups/latest-division/:leagueId`.
- [x] 3.2 Spanish template `notifications.messages.divisionCupChampion` in `common/notificationtranslations.go`.

## 4. Frontend

- [x] 4.1 `api/types.ts` (`Cup.leagueId`, `leagueName`), `api/hooks.ts` (`useLatestDivisionCupId`).
- [x] 4.2 `features/cup/CupPage.tsx`: National / Division tabs, `DomesticCupView` with entry criteria, round-by-round list past 16 round-1 ties, byes summary past 4; test `CupPage.tabs.test.tsx`.
- [x] 4.3 `features/team/TeamDetailsPage.tsx`: division cup status chip, "Division cup winner" chip, division cups in the honours summary; tests in `TrophyCabinet.test.tsx`.
- [x] 4.4 `utils/ledgerDescription.ts`: division cup prize patterns and the "Division Cup" name.
- [x] 4.5 en/es locales: `cup.names.*` (National Cup / Copa Nacional, Division Cup / Copa de División), `cup.tabs.*`, `cup.divisionTitle`, `cup.byesSummary`, `cup.nationalEntryCriteria`, `cup.divisionEntryCriteria`, `team.cup.*`, `team.divisionCupWinner`, `team.honoursDivisionCup`, `finances.ledger.divisionCup*`, `notifications.messages.divisionCupChampion`, the cup help answer.

## 5. Specs and checks

- [x] 5.1 New `openspec/specs/domestic-cups/spec.md` with its Code map; update `match-scheduling` (Cup kickoff times), `team-finances` (Prize money) and `team-history` (Domestic cup title, Honours summary) and their Code maps.
- [x] 5.2 Backend `go build ./... && go vet ./... && go test ./...` against Postgres (`STRIKER_TEST_DB_DSN`).
- [x] 5.3 Frontend `npx tsc --noEmit && npx oxlint && npx vitest run`.
