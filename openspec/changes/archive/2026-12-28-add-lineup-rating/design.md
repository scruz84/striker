# Design

## Context

Where a match's zone ratings come from, every minute (`engine/simulation.go` pipeline):

1. `StaminaSimulation` (`engine/stamina_simulation.go`) builds each side's effective players: the
   seven skills scaled by `common.FatigueMultiplierForPlayer` (stamina, minutes played so far, the
   side's mentality through `FatigueMaxPenaltyFor`, Speedster/Ironman fatigue factors), then
   `applySpecialtySkills` (Enforcer; Playmaker, which also depends on mentality).
2. `InitialSimulation` (`engine/initial_simulation.go`): `calculateQua` (formation, slots, line
   cover, flank blends, crowded back line) gives the nine zone ratings, then `applyHomeAdvantage`
   (home side only, `1 + 0.04 + 0.07 x fill`) and `applyMentality` (attack zones x(1 + 0.08 m),
   defense zones x(1 - 0.08 m), m = -1/0/+1).
3. `ScorerSimulation` turns zones into chances; mentality also shifts the chance rate by
   `MentalityChanceShift` x (home + away mentality).

Pure projections already reuse this without a database: `engine.ProjectZoneDuel` (minute 1,
balanced, home advantage applied after the fact) and `engine.ProjectExpectedGoals` (the engine's
chance/possession/conversion formulas on top of a zone duel, without randomness, mentality's chance
shift left out). The opponent preview (`handlers/previewHandlers.go`, `loadPreviewFixture`) already
resolves an owner's fixture (league match, cup tie, friendly), its expected home advantage
(`engine.ExpectedHomeAdvantage`) and his availability, and applies the kickoff refill
(`common.ProjectKickoffReplacements` + `ApplyProjectedReplacements`).

The editors keep the draft in `features/lineup/useLineupSelections.ts` (`formation`,
`visibleSelections`) plus `mentality` state in `MatchLineupForm.tsx`, which both
`LineupEditorPage.tsx` tabs and the per-match routes render. `utils/useDebouncedValue.ts` exists.

## Goals / Non-Goals

**Goals:**
- The rating sees exactly what the match's zone ratings see (owner's decision): one code path, no
  copy of any formula, so a future engine retune moves the rating with it.
- Feedback within a few hundred milliseconds of an edit, with no flicker.

**Non-Goals:**
- A client-side port of the zone model.
- Simulating substitutions, orders, cards or injuries, or caching/storing ratings.

## Decisions

### 1. One projection core shared with the existing projections

Extract from `ProjectZoneDuel` an internal `projectZones(sides, opts)` where opts carries
`minutesPlayed` (applied to every starter in `HomeMinutesByPosition`/`AwayMinutesByPosition`),
both mentalities (set on `MatchSimulation.HomeMentality`/`AwayMentality`, so `StaminaSimulation`,
`applySpecialtySkills` and `applyMentality` all see them exactly as in a match) and the home
multiplier and side. It runs `StaminaSimulation{}.Apply` and `InitialSimulation{}.Apply` like
today. Likewise split `ProjectExpectedGoals` into `expectedGoalsFromZones(duel, effective players,
lineups, mentalities)`, adding mentality's chance shift (the same expression as
`scorer_simulation.go`). `ProjectZoneDuel` and `ProjectExpectedGoals` keep their signatures and
results (minute 1, balanced), so the opponent preview and the CPU formation choice do not change;
their existing tests pin that.

Alternative considered: a separate rating formula on top of `calculateQua`. Rejected: mentality,
fatigue, specialties and home advantage are applied outside `calculateQua`, and any separate path
would drift.

### 2. Fatigue at 45 minutes played

Fatigue is linear in minutes played (`FatigueMultiplierWithPenalty`), and every zone formula is
linear in the effective skills, so the zones at 45 minutes played equal their average over the 90
minutes (up to `scaleSkill`'s integer rounding). One projection instead of 90. Starters only: the
rating does not play scheduled substitutions.

Alternatives: minute 1 (fresh legs; ignores stamina entirely, against the owner's decision), or
averaging 90 runs (same result, 90x the work).

### 3. Overall rating = equivalent reference level, by bisection

`RateLineup(lineup, squad, mentality, homeAdvantage)` finds s where
`expectedGoals(own, reference(s))` gives `Own - Opponent = 0`, both sides projected with
decision 1 at 45 minutes; `reference(s)` is a balanced 4-4-2 (`common.FormationBalanced`) of
eleven synthetic players with all seven skills and stamina = s and no specialty, never getting
home advantage. The own side gets its mentality and the fixture's home multiplier. Player fields
are integers, so bisect over integer s in [0, 99] for the bracket k, k+1 where the difference
changes sign (7 steps), then interpolate linearly for the decimal. The difference falls
monotonically as s rises (tested). Beats the 99s: 99. Loses to the 0s: 0.

Alternatives considered: summing the zone ratings (ignores how zones turn into chances: midfield
drives chance volume, the keeper faces every chance), or showing the raw expected goal difference
against a reference (exact but unreadable). The equivalent level keeps the engine's verdict on the
familiar 0-99 scale.

### 4. Zone and line ratings normalised by the same formation filled with 99s

Zone rating = 99 x zone / the same zone of `reference99(formation)`: the lineup's own formation,
eleven players with skills and stamina 99, no specialty, balanced, no home advantage, same 45
minutes (stamina 99 means no fatigue). Defense/Midfield/Attack: the same with the sum of their
three zones. Capped to [0, 99]; a reference zone of 0 gives "-" (null). So a uniform XI rates its
own level everywhere, and mentality, home advantage, tiredness and specialties show up as the
exact multipliers the match applies (Attacking 60 -> attack 64.8, defense 55.2). Goalkeeper = the
keeper's effective `GoalKeeper` at 45 minutes.

### 5. Server-side rating behind a stateless endpoint

`POST /v1/user/team/lineup/rating` in `v1UserGroup` (club from the session). Body:

```json
{ "formation": 0, "mentality": 0,
  "positions": [{ "playerId": 12, "position": 3 }],
  "context": { "kind": "league", "id": 812 } }
```

`context.kind` is `league`, `cup` or `friendly` with the fixture `id` (per-match editors), or
`default` / `friendlyDefault` with no id (the two tabs). Response:

```json
{ "overall": 71.4, "goalkeeper": 74.0, "defense": 69.8, "midfield": 72.1, "attack": 70.5,
  "zones": { "leftDefense": 66.0, "defense": 71.2, "rightDefense": 70.1,
             "leftMidfield": 70.4, "midfield": 73.0, "rightMidfield": 71.9,
             "leftAttack": 69.5, "attack": 71.8, "rightAttack": 70.0 },
  "replaced": 1, "homeAdvantage": 1.075 }
```

Handler `handlers/lineupRatingHandler.go` (`RateLineupHandler`): validate the formation
(`common.IsValidFormation`), mentality (-1, 0, 1), per-position counts
(`common.FormationPositionCounts`), duplicates and squad membership (`common.GetPlayersFromTeamId`);
for a fixture, reuse `loadPreviewFixture` (participant check, 403) to get the home multiplier and
friendly availability; neutral (1) for the defaults. Availability from `GetUnavailablePlayerIds` or
`GetUnavailablePlayerIdsForFriendly`, refill as the preview does, then `engine.RateLineup`, round to
one decimal half away from zero. POST because the draft is a structured body; it changes nothing
and passes the usual auth and cross-site middleware. A locked or played fixture still rates (409
is not needed: the editor no longer shows the card then).

Alternative considered: compute in the browser. Rejected: it would duplicate the whole zone model,
fatigue, specialties and expected-goals formulas in TypeScript.

### 6. Frontend: debounced query keyed by the draft

- `api/hooks.ts`: `useLineupRating(request | null)` = `useQuery` keyed by
  `queryKeys.lineupRatings` + context + formation + mentality + sorted positions,
  `placeholderData: keepPreviousData`, `staleTime: 60_000` (expected crowd and availability move
  slowly), disabled with no players. Invalidated wherever `queryKeys.opponentPreviews` is today.
- The request is built from `useDebouncedValue({formation, visibleSelections, mentality}, 300)`.
- The saved lineup's rating is the same hook on the saved lineup (cache hit once loaded); the
  difference is taken from the two rounded overalls.
- `features/lineup/LineupRatingCard.tsx`: overall large, Goalkeeper/Defense/Midfield/Attack chips
  (POR/DEF/MED/ATA in es), the signed difference, "N replaced", and an expandable 3x3 grid of the
  nine zones laid out like the pitch (attack on top). A tooltip lists what it includes (mentality,
  stamina at mid-match, specialties, home advantage of this fixture or neutral). On phones the
  overall and difference sit in `LineupSaveBar`'s sticky row and tapping them opens the breakdown;
  from `md` up the full card sits above the pitch next to `OpponentPreviewCard`. Not shown once the
  lineup is locked.

### 7. No persistence, engine jobs, money or notifications

No migration file, no `TRANSACTION_*` reason, no notification key, no engine cron job: the rating
is computed on request and never stored. It reads only the owner's own squad, availability and his
fixture's expected crowd (already behind the preview), so replicas and the replay-visibility rule
are unaffected.

## Risks / Trade-offs

- [Refactoring `ProjectZoneDuel` / `ProjectExpectedGoals` could shift the preview or the CPU
  formation choice] → keep their public signatures and defaults; `zoneduel_test.go`,
  `zoneduel_integration_test.go` and `formation_calibration_test.go` must pass unchanged.
- [Interpolating between integer reference levels] → the difference is near-linear over one skill
  point, far below the one-decimal display; the all-70 reference scenario pins the anchor.
- [Monotonicity assumed] → a test sweeps s = 0..99 for several lineups (Balanced and Attacking,
  home and neutral) and asserts the difference never increases.
- [The number moves with formation and mentality for the same players, which may surprise] → that
  is the engine's real verdict; the line and zone breakdown shows where it came from.
- [One request per pause in editing] → 300 ms debounce, cache per draft, a few hundred bytes; the
  fixture's expected crowd is two small reads. No rate limit is added.

## Migration Plan

Pure addition: deploy backend first (new route), then frontend. Rollback is removing the card; the
endpoint has no other caller.
