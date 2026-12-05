# Design

## Context

- A `Player` has seven skills, Stamina, Form and four legacy booleans (`header`, `quick`,
  `creative`, `technical`). Nothing writes them (`doCreatePlayers` inserts four `false`), they are
  zeroed by `RedactSkills`, and the client draws them as chips in `PlayerProfileRail` and
  `PlayerStatsPopover`. See proposal.md for why.
- Every simulated minute `StaminaSimulation.applyFatigue` builds fatigue-adjusted copies of all
  players (`EffectiveHomePlayers`/`EffectiveAwayPlayers`) and every later stage reads them. It is
  the one place where a per-player multiplier on skills already lives.
- Open-play chances go through `processChance` (flank or centre, shooter, `chanceQualityMultiplier`,
  `chanceSuccessProbability`), set pieces through `processSetPiece`, cards through
  `pickOutfieldPlayer` and injuries through `InjurySimulation.Apply`.
- A squad is `SquadSize` = 18; free agents come from `InjectFreeAgents`; academy prospects are made
  by `doCreatePlayers` with `inAcademy`. The CPU lineup planner reads fatigue through
  `common.FatigueMultiplier`, shared with the engine.
- Schema rule: a new re-runnable `initN_*.sql`; never edit `init.sql`. Engines run as replicas.

## Goals / Non-Goals

**Goals:**
- One specialty column, rolled at creation by the slot the player is best at, effects confined to
  a few named hooks, goals per match unchanged within 0.05.
- Every effect constant in one Go file so calibration is a one-file change.

**Non-Goals:**
- No new simulation stage, no new match-event type, no change to team-rating formulas.
- No change to wages, contracts, valuation or the economy.

## Decisions

1. **One `smallint` column, not four booleans.** `specialty smallint NOT NULL DEFAULT 0 CHECK
   (specialty BETWEEN 0 AND 8)` in `resources/sql/init125_player_specialties.sql`, added with
   `ADD COLUMN IF NOT EXISTS`. A single value enforces "at most one" and sorts and filters cheaply.
   Alternatives: reuse the booleans (4 slots, 8 specialties, and 4 would need combinations), a join
   table (a second row to fetch on every player read, for no benefit).
2. **Legacy columns stay.** The new binary stops reading and writing them; the old binary of a
   rolling deploy can still insert them. A later change drops them. `Player.Header/Quick/Creative/
   Technical` are removed from the struct, JSON and TypeScript type; `playerColumnsSql` and the five
   scans swap the four booleans for `p.specialty`.
3. **Constants and helpers in `common/specialties.go`.** Type `Specialty int` with `SpecialtyNone..
   SpecialtySetPiece`, the weight table (`SpecialtyWeights[kind][slot family]`), `RollSpecialty(
   rng, p)` and one constant per effect (`AerialFlankMultiplier = 1.08`, `DribblerClearCutBonus =
   0.10`, `SpeedsterBreakawayProb = 0.10`, ...). It lives in `common` because the CPU planner and the
   generation code need it as well as the engine.
4. **Slot families for the weights**, from the best slot (`common.SlotWeights` +
   `PositionValue`): central defender, full-back (left or right), central midfielder, wide midfielder,
   striker, wide striker. Goalkeeper rolls nothing. Weights (columns CB/FB/CM/WM/ST/WST):

   | Specialty | CB | FB | CM | WM | ST | WST | Summary |
   |---|---|---|---|---|---|---|---|
   | Aerial | 3 | 1 | 1 | 0 | 3 | 1 | cross finisher, weaker in the middle; a central Aerial matches him |
   | Dribbler | 0 | 1 | 3 | 2 | 2 | 3 | clear-cut bonus on his shots |
   | Speedster | 1 | 3 | 0 | 3 | 2 | 3 | breakaway skips the line, costs stamina; as a central defender he blunts Dribblers |
   | Enforcer | 3 | 3 | 3 | 1 | 1 | 0 | line strength traded against cards |
   | Maverick | 0 | 0 | 2 | 2 | 3 | 3 | variance only, no random own goals |
   | Playmaker | 0 | 0 | 4 | 1 | 0 | 0 | midfield engine, tied to mentality |
   | Ironman | 1 | 1 | 1 | 1 | 1 | 1 | injuries and fatigue |
   | Set-piece | 0 | 1 | 2 | 2 | 2 | 1 | dead-ball taker |

   Expected mix of a specialist: Aerial 17%, Dribbler 17%, Speedster 18%, Enforcer 16%, Maverick
   13%, Playmaker 5%, Ironman 6%, Set-piece 8% (approximate, from the table and slot frequencies).
   Alternative: random pick regardless of position, rejected because a Playmaker goalkeeper or an
   Aerial winger-only world feels wrong and the bonuses would be wasted.
5. **Effects hook where the data already flows.**
   - `applyFatigue`: Enforcer (Defense/Midfield x1.06), Playmaker (Pass/Midfield x(1+0.08m), Defense
     x0.8; needs the side's mentality, which it already receives), Speedster and Ironman (scale the
     `maxPenalty` passed to `FatigueMultiplierWithPenalty` by 1.25 and 0.6). Applied after fatigue,
     clamped by `scaleSkill`.
   - `processChance`: Aerial, Dribbler, Speedster and Maverick adjustments around `attackValue`/`defenseValue`
     and `chanceQualityMultiplier`, which gains the shooter's specialty and the defending side's
     on-pitch specialties as inputs. The defender lookups scan `*PlayersByPosition` of the defending
     side (central defender and full-back slots) and are computed only when the shooter is an Aerial
     (Aerial central defender), a Dribbler (Speedster central defender) or a Speedster (Speedster
     central defender or full-back).
   - `processSetPiece`: add the probability bonus after `penaltyConversionProbability` /
     `freeKickConversionProbability` clamps, and add 10 to the auto-pick score in
     `bestOnPitchOutfielder` callers.
   - `DisciplineSimulation` and `InjurySimulation`: replace the uniform `pickOutfieldPlayer` with a
     weighted pick (`pickOutfieldPlayerWeighted(r, byPosition, players, weight func)`), same
     position-first draw, weight applied inside the position. Position draw stays uniform so the
     per-position card rate does not change.
   - Injury length: after the 1-5 roll, an Ironman's value is `max(1, rolled-1)`.
6. **Random draws stay in the existing generators** (`s.r`), so no new rand source. The breakaway
   and the Maverick roll consume extra `r.Float32()` calls only for players with that specialty,
   which keeps simulations of no-specialty squads bit-identical in distribution.
7. **Rolling.** `common.RollSpecialty(rng, player)` takes the generated player (skills) and returns
   a `Specialty`. `doCreatePlayers` and `InjectFreeAgents` compute it before the insert and add a
   `specialty` parameter to `InsertNewPlayerStmtSql` / `InsertFreeAgentStmtSql`. Academy promotion
   needs nothing (same row).
8. **Backfill** is an engine job `BackfillPlayerSpecialties`, run at engine start and claimed once
   with `common.ClaimEngineJobSlot("player-specialties-backfill", ...)` so one replica wins. The
   migration stores a ceiling, `max(player_id)` at migration time, in `engine_job_runs`; the job
   rolls only players with `player_id <=` the ceiling, in batches of 500 inside a transaction
   (`SELECT ... FOR UPDATE SKIP LOCKED`, `UPDATE ... WHERE specialty = 0`). Players created later
   were rolled at creation, so 80% sitting at 0 is never mistaken for "not rolled yet". Alternative:
   a SQL `DO` block in the migration, rejected because the weights would be duplicated in SQL and
   drift from Go.
9. **Visibility.** `RedactSkills` leaves `Specialty` alone (it never zeroed it, since it is a new
   field), so every endpoint returning `Player` already exposes it. Transfer comparables use their own
   narrow struct and stay unchanged. The CSV/JSON account export gets the field for free.
10. **Client.** One `SpecialtyChip` (icon, label, tooltip with the two sides) replaces the four
    trait chips. Strings under `specialties.<key>.{name,good,cost}` in `en.json`/`es.json`; the old
    `playerCard.traits` keys are deleted.
11. **Market filter is client-side (phase 2).** The transfers, loans and free-agents tabs already load
    their whole list and filter it in the browser through `FilterSheet`, `usePersistedFilter` and
    `ActiveFilterChips` (`frontend/src/features/transfers/marketUi.tsx`, `TransferMarketPage.tsx`),
    so a `SpecialtyFilter` (toggle chips of the eight, multi-select, OR semantics) is stored in one
    URL key per tab (`tSpec`, `lSpec`, `faSpec`, comma-separated ids) and applied with the other
    predicates. Server-side search, as `positionSkillSQL` does for the CPU, is not needed because the
    manager's market never pages. Alternatives: a single-select dropdown (cannot compare two
    specialties), a backend query parameter (extra API surface for a list that is already complete).
    The last-season tab is left out because comparables carry no specialty.
12. **Help text is plain language with rounded figures.** Entries are added to `help.sections` in
    `en.json` and `es.json` (`squadDevelopment`: what they are, who has one, can it change;
    `matches`: what each does and who counters whom; `transfers`: the specialty filter), rendered by
    the existing `HelpPage` with no code change. The help states "about 3 players in 10" and "a
    bit more attack", not the exact constants, so retuning in `specialties.go` rarely forces a text
    change; any change to who counters whom or to the 30% share does. Alternative: interpolate the
    numbers from a shared table, rejected because Go constants cannot be imported by the client.

## Risks / Trade-offs

- [Effects shift total goals] → the calibration test (spec "Specialties keep goals per match
  stable"), a per-specialty sweep that prints each one's goal difference over a fixed sample, and
  all constants in one file.
- [Playmaker and Enforcer change team ratings, which the CPU lineup planner and "best position"
  helpers ignore] → accepted in v1; the bonus is small (<=8% on two skills) and equally ignored for
  every club.
- [Speedster and Ironman change fatigue, which `common.FatigueMultiplier` also feeds to the CPU
  planner] → pass the specialty through that helper so the planner's rest decisions stay consistent
  with the engine.
- [Rolling deploy: an old binary keeps inserting players with specialty 0 after the migration] →
  they have `player_id` above the ceiling, so the backfill skips them; they stay without a
  specialty until the old binary is gone, which is acceptable for a short rollout.
- [A market filter on a public trait narrows the market for CPU-listed players too] → intended; the CPU
  lists and signs through the same functions and ignores the filter, which is client-only.
- [Help text drifts from the constants after retuning] → task 3.5 and the final review list the help
  entries; the figures are rounded on purpose.
- [Information leak] → specialty is public by decision; skills remain hidden.
- [A counter between two specialties is invisible on the page] → each tooltip states the counters it has and the ones that apply to it.

## Migration Plan

1. Deploy the binary and `init125_player_specialties.sql` (adds the column, records
   `max(player_id)` in `engine_job_runs` under `player-specialties-backfill-max`).
2. First engine start runs the backfill for players with `player_id <=` that maximum.
3. Rollback: stop reading `specialty` (older binary ignores the column); data is harmless.
