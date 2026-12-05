# Proposal

## Why

Two players with the same seven skills are interchangeable today. Hattrick-style specialties give
some players a recognisable identity (a header finisher, a breakaway winger, a dead-ball taker)
that changes how a match plays out and gives scouting, transfers and lineups a second axis beyond
the skill numbers. The `players` table already carries four legacy booleans (`header`, `quick`,
`creative`, `technical`) that the client draws as chips but that nothing ever sets, so the UI slot
exists and is empty.

## What Changes

- **A specialty per player, or none.** A new `players.specialty` column (0 = none, 1-8 = one of
  eight specialties). One specialty at most, permanent for the player's life, never trained or
  lost. Only about 1 outfield player in 5 has one; goalkeepers never do.
- **Eight specialties**, inspired by Hattrick but with different effects and names. Each has a
  good side and a cost or counter, and acts only in a narrow moment of the match so the average
  goals per match stay put:
  - **Aerial**: finishes crosses (+8% attack on flank chances he shoots, -5% on central ones); an
    Aerial central defender halves a Dribbler's bonus.
  - **Dribbler**: +10 points of clear-cut chance probability when he shoots; halved against an
    Aerial central defender on the pitch.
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
  new `SpecialtyChip`, locales en/es.
- Specs: new `player-specialties`; Code map of `match-simulation` gets a pointer.
- Calibration: a new engine test keeps average goals per match within 0.05 of a no-specialty
  league; wages and the economy are not touched.

## Out of scope

- Training, acquiring or losing a specialty; a second specialty per player.
- Specialties for goalkeepers.
- Wage, market-value or release-clause premiums for specialists.
- Match-commentary lines and event markers ("header from the cross", "breakaway"); a market or
  squad filter by specialty; AI lineup logic that prefers specialists beyond the automatic
  set-piece taker rule.
- Exposing the specialty in transfer comparables, which stay free of traits.

## Owner decisions

- **Share of specialists**: 20% proposed (about 3-4 per 18-player squad). Hattrick is closer to
  one in four or five.
- **Public visibility** proposed, as in Hattrick. The alternative is to hide it on other clubs'
  players unless transfer-listed, like skills.
- **No wage premium** in v1. A free perk makes specialists cheap for their value; revisit with
  `ECON_SIM` once usage data exists.
- **Names and effects** are this proposal's own and differ from Hattrick's (Technical becomes
  Dribbler, Powerful becomes Enforcer, Support becomes Playmaker, Unpredictable becomes Maverick,
  Head becomes Aerial, Resilient becomes Ironman). Hattrick's own effects were not re-checked
  against its manual because the page was unreachable from this environment.
