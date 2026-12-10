# Design

## Decision 1: plan the rounds when the cups start

The rollover starts the cups (step `rolloverStepCupStarted`) before it generates the new season's
fixtures, and the step order is part of the resumable rollover marker, so it is not moved. Instead
`countryLeagueCalendar` reads each league's fixtures when they exist (a country added mid-season)
and otherwise computes them exactly as `generateMatchesForLeagueIds` will: the effective schedule,
`FixtureStart(now, GetLatestMatchDateBeforeSeason)` and `ComputeFixtureDates` with 2(n−1) rounds.

`planCupRoundKickoffs` (pure) turns the tier-1 league's matchdays into cup days (17:00 local on
the matchday's date, at least `cupMinimumLead` ahead, date strictly before the earliest last
matchday of any league) and takes every `NationalCupMatchdaysPerRound`-th one.

The plan is stored in `cup_round_kickoffs (cup_id, round, kickoff)` rather than an array column, to
avoid scanning Postgres arrays through `database/sql`. `createRoundTies` uses a round's planned
kickoff when it still leaves `cupMinimumLead`, and `cupTieKickoff` otherwise, so cups created before
this change and regional cups keep their behavior.

## Decision 2: entrants

`nationalCupTierCount` (pure) adds whole tiers while the total fits in 2^R; tier 1 always enters
(so a country with no usable calendar still gets the old tier-1 cup). The national cup's seeds are
`(maxTier − tier + 1) × 1,000,000 + points`, so `BuildFirstRoundPairings` gives byes by tier, then
points. At the cup step the classification still holds last season's points.

`orientCupPairs` swaps a tie so the higher tier number is at home; it runs on round 1 and, in
`advanceCup`, on every later round of a national cup (tiers from `common.GetTeamTiers`).

## Decision 3: division cups are `kind = 'cup'` with `league_id`

A new `kind` would have to be added to every `kind = 'cup'` filter (active cups, finals,
retention, stats). Instead a division cup is a country cup with `cups.league_id` set: every
country-cup path (advance, simulation, rivalries, archive, stats) handles it unchanged, and only
the places that must tell them apart check `Cup.IsDivisionCup()`: `GetLatestCupForCountry`
(`league_id IS NULL`), prizes, the title and the champion notification.

## Decision 4: once only

`startCupForCountry` takes a blocking session advisory lock in the new namespace
`LockNamespaceDomesticCupStart` keyed by `CountryLockId(country)` (FNV-64a, 48 bits), and
`startDomesticCup` skips a cup that `GetDomesticCupId` already finds. `cups_division_once`
(unique `(league_id, season) WHERE league_id IS NOT NULL`) backs the division cups; the national
cup has no unique index because production may hold old duplicates (see
`TestAdvanceCountrySeasonIfComplete_ConcurrentCallsDontDuplicateCup`).

## Names

- Migration: `resources/sql/init127_domestic_cups.sql` (guarded column, guarded unique index,
  `CREATE TABLE IF NOT EXISTS`; added to `TestStatsMigrations_RestartTakesNoBlockingLocks`).
- Transactions: no new reason; prizes use `TRANSACTION_PRIZE_MONEY` with the descriptions
  "Division cup round N prize money" and "Division cup champion bonus".
- Notification key: `notifications.messages.divisionCupChampion` (category `NOTIFICATION_CUP`).
- `season_history.cup_result = 'DivisionChampion'` (`common.CupResultDivisionChampion`).
- API: `GET /v1/cups/latest-division/:leagueId`.

## Economy

Division cups add, per default-pyramid country and season, 28 cups × (2 × 2,000 + 4 × 4,000 +
2 × 6,000 + 8,000 + 25,000 = 65,000) ≈ 1.8M of prizes across 280 teams, and the national cup now
plays 30 teams over 5 rounds instead of 10 over 4. Every extra tie also pays the home side's gate
and both sides' sponsorship, and a cup tie pays no wages.

`engine/economysim_test.go` now plays the national cup on the tiers that fit
(`nationalCupTierCount` with `planCupRoundKickoffs` on an 18-matchday daily season: 6 rounds,
tiers I-II) and a division cup for every other league. `ECON_SIM=1 go test ./engine -run
TestEconomySimulation -v`, shipped scenario, seasons 2-40:

| class / tier | income/expense before | after |
|---|---|---|
| AI-caretaker T2 | 1.16 | 1.36 |
| AI-caretaker T3-T5 | 0.97-0.99 | 1.13-1.15 |
| AI-manager T3-T5 | 1.11-1.21 | 1.28-1.36 |
| human-passive T3-T5 | 1.00-1.09 | 1.10-1.28 |

Total money after 36 seasons: 205M → 389M (median budget 512k → 1.09M). Most of it is the gate
and sponsorship of the extra matches, not the prizes. Open question for the owner: accept it, or
lower the division cup prizes (they are about 6,500 a team and season of the ~14,000 added).
