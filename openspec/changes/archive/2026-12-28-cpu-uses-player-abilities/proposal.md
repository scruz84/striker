# Proposal

## Why

Specialties, experience and leadership changed what a player does in a match, but the CPU teams
kept deciding as if they did not exist: its XI, formation, substitutions, signings and sales ranked
players by raw skills; its captain was the oldest outfield starter; its market search ranked by raw
skills in SQL. A veteran of equal skills never beat a rookie in a CPU lineup, an Enforcer was not
sought for the back line, a Playmaker was fielded at centre-back, and the armband went to age and
not to the player who actually calms the team.

## What Changes

- **One CPU valuation.** `common.CpuSlotValue(position, player)` is the player's worth at a slot as a
  match sees him: his skills raised by experience and reshaped by an Enforcer or Playmaker (the same
  rounding the match applies, now shared as `common.ScaleSkill` / `ApplySpecialtySkills`), plus what an
  attacking specialty adds through his shots (Aerial 1, Dribbler 7, Speedster 3.5, Maverick 4.5 slot-value
  points at a striker slot, 30% of that at midfield and 15% at defence, none for a keeper; Set-piece 4 at
  any outfield slot) and what an Ironman or Speedster keeps or loses to fatigue over 90 minutes.
  A planned substitution uses the fresh value (`CpuFreshValue`), as it models fatigue itself.
- **Everywhere the CPU values a player**: best XI and formation ranking, bench and youth picks, friendly
  rotation, planned substitutions, lineup strength for its mentality, squad strength (so key-player,
  signing and sale decisions), weakest-starter bars, sell-to-buy, surplus, loan and prospect picks.
  Human-facing screens, the match-day backfill and `BestCorePosition` keep the raw skills.
- **Expected goals.** The Director's formation projection reads the shooters as the match does (experience
  and specialty applied) and gives each shooter's specialty its effect, with the counters the opponent has
  on the pitch (Aerial, Dribbler, Speedster breakaways, Maverick).
- **Captain.** The CPU names the outfield starter with the highest leadership who is not due off, ties
  (and unknown leadership) going to the oldest, then the lowest id.
- **Market.** The SQL search that feeds a CPU's candidates ranks by the same value (experience and the
  specialty effects in SQL) with a 2-point margin below the bar. A signing who would start and lead better
  than anyone in its XI earns up to +2 score points (`leadershipBonusWeight`).

## Out of scope

- Wages, contract demands and market value by experience or leadership (still skills only), so asking
  prices and bids do not change.
- The Enforcer's extra cards and the Ironman's lower injury odds in a CPU's choice of XI, and a captain
  chosen by anything other than leadership (card count, age).
- Mentality-dependent Playmaker value: the CPU values lineups at balanced mentality, which it decides only
  at kickoff.
- Human lineups, the match-day backfill and `PositionValue` itself.

## Owner decisions

- **Attacking specialty points** are measured, not guessed: `TestSpecialtyPointsMatchProjection` checks
  each one against the expected-goals projection within 25%. A Dribbler is the most valuable striker
  trait the CPU knows (7 points, a bit over a tenth of a 60 striker's slot value).
- **Leadership in signings** is a small tie-breaker (2 points at most) because a captain's calming effect
  is worth about 0.01 goals a card.

## Capabilities

### Modified Capabilities
- `cpu-team-management`: abilities in lineup, substitutions and roster decisions; the captain.
- `cpu-transfer-market`: the candidate score and the market search.

## Impact

- Backend: `common/cpuvalue.go` (new), `common/ailineup.go`, `ailineupfriendly.go`, `assignment.go`,
  `lineup.go`, `mentality.go`, `squadassessment.go`, `transferscoring.go`, `aimarket.go`;
  `engine/expectedgoals.go`, `stamina_simulation.go`, `aitransfers.go`, `aiteams.go`, `aibusiness.go`.
- No schema change and no client change.
