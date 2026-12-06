# Design

## Context

The engine already rates XIs without simulating a match, purely and without the database:

- `engine.ProjectZoneDuel` (`engine/zoneduel.go`) builds a `MatchSimulation` at minute 1, runs
  `StaminaSimulation` (no minutes played, so fatigue multiplier 1; specialties such as Enforcer and
  Playmaker reshape skills there) and `InitialSimulation` (`calculateQua`: the nine zone ratings).
- `engine.ProjectExpectedGoals` (`engine/expectedgoals.go`) turns two zone duels into both sides'
  expected open-play goals with the engine's own chance and conversion formulas. CPU teams already
  pick formations with it (`aiformation.go`: expected goal difference against the squad's own best
  4-4-2).
- The opponent preview (`handlers/previewHandlers.go`) rates the *saved* lineup after
  `common.ProjectKickoffReplacements` + `common.ApplyProjectedReplacements`, reading availability
  with `common.GetUnavailablePlayerIds` (league/cup) or `GetUnavailablePlayerIdsForFriendly`.

The editors keep the draft in `features/lineup/useLineupSelections.ts` (`formation` plus
`visibleSelections`: `{position, playerId}` per slot), used by `LineupEditorPage.tsx` (League/Cup
and Friendly tabs) and `MatchLineupForm.tsx` (league match, cup tie, friendly).
`utils/useDebouncedValue.ts` already exists.

## Goals / Non-Goals

**Goals:**
- One rating formula that cannot drift from the engine: it calls the same projection code.
- Feedback within a few hundred milliseconds of an edit, with no flicker.

**Non-Goals:**
- A client-side port of the zone model (see Decisions).
- Caching ratings server-side, or storing them.

## Decisions

### 1. Overall rating = equivalent uniform skill, found by bisection

`RateLineup` finds s in [0, 99] where `ProjectExpectedGoals(lineup, reference(s), 1, true)` gives
`Own - Opponent = 0`, `reference(s)` being a 4-4-2 (`common.FormationBalanced`) of eleven synthetic
players with all seven skills = s and no specialty. Player skills are integers, so: bisect over
integer s in [0, 99] to find the bracket k, k+1 where the goal difference changes sign (7
iterations), then interpolate linearly between the two differences for the decimal. The goal
difference falls monotonically as s rises, so the bracket is unique. Each step is one
`ProjectExpectedGoals` call on 22 players: the whole rating is well under a millisecond. If the
lineup still wins at s = 99, answer 99; if it loses at s = 0, answer 0.

Alternatives considered:
- *Sum of zone ratings scaled to 0-99.* Simple, but it ignores how zones combine into chances
  (midfield dominance drives chance volume; centre vs flanks; the goalkeeper on every chance) and
  rates formations by how many zone weight they carry rather than how well they play.
- *Expected goal difference against a fixed reference, shown raw (e.g. "+0.43").* Exact but
  meaningless to a player; the equivalent-skill form keeps the engine's judgement and reads on the
  familiar 0-99 skill scale.
- *Average `PositionValue` of the XI* (`common.LineupStrength`). Already exists, but it is a sum of
  per-player slot values: it misses line cover, wing-back tuck-in, crowded back lines and
  specialties, exactly what makes one shape beat another.

### 2. Line ratings = zone sums normalised by the same formation filled with 99s

Every zone formula in `calculateQua` is linear in the players' skills, so a formation filled with
uniform-s players rates each line at exactly s/99 of the same formation filled with 99s. Line
rating = 99 x (left + centre + right of that line) / (same for the 99s XI of the lineup's
formation), capped to [0, 99]. This makes the four numbers comparable across formations and equal
to s for a uniform XI. Goalkeeper is the keeper's effective `GoalKeeper` (as `goalkeeperSkill`).

### 3. Server-side rating behind a stateless endpoint

`POST /v1/user/team/lineup/rating` in `v1UserGroup` (owner's own club from the session, like
`/team/lineup`). Body:

```json
{ "formation": 0, "positions": [{ "playerId": 12, "position": 3 }], "friendly": false }
```

Response:

```json
{ "overall": 71.4, "goalkeeper": 74.0, "defense": 69.8, "midfield": 72.1, "attack": 70.5, "replaced": 1 }
```

POST rather than GET because the draft is a structured body; it is side-effect free. It goes
through the existing auth and cross-site request middleware like every other `v1UserGroup` write.
Handler: `handlers/lineupRatingHandler.go` (`RateLineupHandler`): resolve the team, validate
(formation via `common.IsValidFormation`, per-position counts via `common.FormationPositionCounts`,
no duplicate player, every player in `common.GetPlayersFromTeamId`), load availability, apply
`ProjectKickoffReplacements` / `ApplyProjectedReplacements`, call `engine.RateLineup`, round to one
decimal half away from zero.

Alternative considered: compute in the browser. Rejected: it would duplicate `calculateQua`,
`ProjectExpectedGoals` and the specialty effects in TypeScript, and every future retune of the
engine (there have been several: formation balance, crowded back line, specialties) would have to
be mirrored or the number would silently lie. The request is tiny and cheap.

### 4. Frontend: debounced query keyed by the draft

- `api/hooks.ts`: `useLineupRating(draft | null, friendly)` = `useQuery` with key
  `queryKeys.lineupRating(friendly, formation, sortedPositions)`, `placeholderData: keepPreviousData`,
  `staleTime: Infinity` (a draft's rating only changes when the squad does), disabled when the draft
  has no players. Invalidate `['lineupRating']` together with the squad/lineup invalidations that
  already follow a save, transfer or injury update.
- The draft fed to it is `useDebouncedValue({formation, visibleSelections}, 300)`.
- The saved lineup's rating uses the same hook with the saved lineup (same cache), so "rate the
  saved one" is usually a cache hit after the first load; the difference is computed in the client
  from the two rounded numbers.
- `features/lineup/LineupRatingCard.tsx`: overall number large, the four line ratings as compact
  chips (POR/DEF/MED/ATA in es), the signed difference, and "1 replaced" when relevant. Placed
  inside `LineupSaveBar`'s sticky row on phones (so it stays visible while scrolling the bench) and
  above the pitch next to `OpponentPreviewCard` from `md` up. Hidden once the lineup is locked
  (the per-match editor already switches to `LineupLockedNotice`).

### 5. No changes to persistence, engine jobs, money or notifications

No migration file, no `TRANSACTION_*` reason, no notification key, no engine cron job: the rating
is computed on request and never stored, so engine replicas and the replay-visibility rule are
unaffected (it reads only the owner's own squad and availability, which he already sees).

## Risks / Trade-offs

- [Interpolating between integer reference levels is an approximation] → the goal difference is
  near-linear over one skill point, far below the one-decimal display; the "Reference XI" scenario
  (all-70 4-4-2 = 70.0, an exact zero at an integer) pins the anchor.
- [Monotonicity of the goal difference in s is assumed] → a unit test sweeps s = 0..99 for a few
  fixed lineups and asserts the difference never increases.
- [The number moves with formation for the same players, which may surprise] → that is the engine's
  real verdict (formation balance and squad fit); the line chips show where the change came from.
- [One request per pause in editing] → 300 ms debounce, cached per draft, a few hundred bytes each;
  no rate limit is added. If load ever matters, the per-team squad read can be cached in Redis.
- [Balanced mentality and neutral ground ignore real choices] → stated in the card's tooltip; the
  opponent preview keeps covering home advantage against a real rival.

## Migration Plan

Pure addition: deploy backend first (new route), then frontend. Rollback is removing the card; the
endpoint is unused by anything else.

## Open Questions

- Rate with the draft's mentality instead of Balanced? (Proposal, "Open questions".) Answering yes
  only adds `mentality` to the request body and passes it into the projection; the specs' Balanced
  wording would change.
