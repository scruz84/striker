# Proposal

## Why

Two players with the same seven skills are interchangeable today. Specialties give
some players a recognisable identity (a header finisher, a breakaway winger, a dead-ball taker)
that changes how a match plays out and gives scouting, transfers and lineups a second axis beyond
the skill numbers. The `players` table already carries four legacy booleans (`header`, `quick`,
`creative`, `technical`) that the client draws as chips but that nothing ever sets, so the UI slot
exists and is empty.

## What Changes

- **A specialty per player, or none.** A new `players.specialty` column (0 = none, 1-8 = one of
  eight specialties). One specialty at most, permanent for the player's life, never trained or
  lost. Only about 3 outfield players in 10 have one; goalkeepers never do.
- **Eight specialties**, each with a name and an effect of its own. Each has a
  good side and a cost or counter, and acts only in a narrow moment of the match so the average
  goals per match stay put:
  - **Aerial**: finishes crosses (+8% attack on flank chances he shoots, -5% on central ones); the +8% is halved
    while the rival has an Aerial central defender on the pitch (header against header).
  - **Dribbler**: +10 points of clear-cut chance probability when he shoots; halved while the rival
    has a Speedster central defender on the pitch (he recovers and closes the dribble).
  - **Speedster**: 10% of the open-play chances he shoots are breakaways that skip the defence
    line (5% if the rival has a Speedster defender); tires 25% faster.
  - **Enforcer**: +6% effective Defense and Midfield; 1.6x as likely to be the player carded.
  - **Maverick**: of his open-play shots, 10% are forced clear-cut and 10% forced half-chances.
  - **Playmaker**: midfielders only; +8% effective Pass and Midfield (x1.25 Attacking, x0.5
    Defensive), -20% effective Defense.
  - **Ironman**: 0.3x injury likelihood, injuries 1 match shorter (minimum 1), fatigue x0.6.
  - **Set-piece specialist**: +5 points on penalties and +4 on direct free kicks he takes; the
    automatic taker rule favours him.
- **Generation.** New players (senior squads, academy, free-agent injections) roll the specialty
  once, weighted by the slot they are best at (table in design.md). Existing players get a
  one-time backfill with the same rule.
- **Visibility.** The specialty is public: shown for every player, including other clubs'
  (it is not redacted like skills). It replaces the four legacy chips on the profile rail, the
  stats popover, squad cards and the transfer market.
- **Market search by specialty (phase 2, after the match effects).** The transfers, loans and
  free-agents tabs get a specialty filter in their filter sheet: pick one or several of the eight
  and only players with one of them are listed. It works like the existing filters (kept in the
  page URL, shown as a removable chip) and needs no API change, because those tabs already load
  the whole list and filter it in the client.
- **In-app help.** The Help page (`/help`) gets a question-and-answer set in en and es: what
  specialties are and that not everyone has one (Squad development), what each of the eight does
  and which ones counter each other (Matches), and how to search the market by one (Transfer
  market).
- **Migration** `init125_player_specialties.sql` adds the column; the four legacy columns stay in
  the database, unread, so a rolling deploy with an old binary keeps working.

## Capabilities

### New Capabilities
- `player-specialties`: which players have a specialty, the eight specialties and their match
  effects, how specialties are rolled and backfilled, and where they are shown.

### Modified Capabilities
<!-- None: the match-simulation requirements are untouched; the effects live in the new capability
     and reference match-simulation's pipeline. Its Code map and the squad-list / transfer pages are
     updated in the tasks. -->

## Impact

- Backend: `common/fmstructs.go` (Player, RedactSkills), `common/transfers.go` (`playerColumnsSql`)
  and the scans in `database.go`, `academy.go`, `contracts.go`, `nationalteam.go`; creation in
  `common/database.go` (`doCreatePlayers`, `InsertNewPlayerStmtSql`) and `freeagentmarket.go`; a new
  `common/specialties.go`; engine effects in `engine/stamina_simulation.go` (effective skills),
  `scorer_simulation.go`, `discipline_simulation.go`, `injury_simulation.go`; a one-off backfill job.
- Schema: `resources/sql/init125_player_specialties.sql`.
- Frontend: `api/types.ts`, `PlayerProfileRail`, `PlayerStatsPopover`, squad and market cards, a
  new `SpecialtyChip` and `SpecialtyFilter`, the transfers, loans and free-agents tabs, the Help page entries, locales en/es.
- Specs: new `player-specialties`; Code map of `match-simulation` gets a pointer.
- Calibration: a new engine test keeps average goals per match within 0.05 of a no-specialty
  league; wages and the economy are not touched.

## Out of scope

- Training, acquiring or losing a specialty; a second specialty per player.
- Specialties for goalkeepers.
- Wage, market-value or release-clause premiums for specialists.
- Match-commentary lines and event markers ("header from the cross", "breakaway"); a squad-list
  filter by specialty; a specialty filter on the last-season tab; AI lineup logic that prefers specialists beyond the automatic
  set-piece taker rule.
- Exposing the specialty in transfer comparables, which stay free of traits.

## Owner decisions

- **Share of specialists**: 30% proposed (about 5 per 18-player squad).
- **Public visibility** proposed. The alternative is to hide it on other clubs'
  players unless transfer-listed, like skills.
- **No wage premium** in v1. A free perk makes specialists cheap for their value; revisit with
  `ECON_SIM` once usage data exists.
- **Names and effects** are proposed starting values, to be tuned by the calibration test before
  release.
