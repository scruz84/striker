# Proposal

## Why

While building a lineup, an owner has no single number that tells him whether a change made his XI
better or worse: the skill chips show players one by one, and the opponent preview's zone duel only
rates the lineup once it is saved, and only against the next opponent. Swapping a winger, trying a
back five or benching a tired captain is guesswork until the match is played. A live team rating,
computed with the engine's own formulas, turns every edit into immediate feedback.

## What Changes

- **A lineup rating.** One number for an XI, on the same 0-99 scale as player skills, with one
  decimal: the skill level of an all-round team (every player with every skill at that level, in a
  4-4-2) that the XI would draw with on neutral ground, by the engine's projected expected goals.
  "71.4" reads as "this XI plays like a team of 71s".
- **Breakdown by line.** Next to the overall number: Goalkeeper, Defense, Midfield and Attack, each
  on the same 0-99 scale (the keeper's goalkeeping skill; for each line, its zone ratings as a share
  of what the same formation filled with 99s would rate).
- **Live while editing.** The lineup editor (League/Cup and Friendly tabs) and the per-match lineup
  editor (league match, cup tie, friendly) show the rating of the lineup on screen, saved or not.
  It is recomputed about 300 ms after the last change of formation or player, and shows the
  difference from the saved lineup (for example "+1.2").
- **The XI that would kick off.** Unavailable starters are rated as the pre-kickoff refill would
  replace them (injured or suspended for a league match or cup tie, injured only for a friendly),
  and the card says how many were replaced. An incomplete XI is rated as it is, so an empty slot
  lowers the rating.
- **A new read-only endpoint** `POST /v1/user/team/lineup/rating` that rates a draft lineup of the
  caller's own squad. Nothing is stored.

### Out of scope

- Any opponent: no expected score, win/draw/loss odds or comparison with the next rival (the
  opponent preview keeps doing that for the saved lineup). A possible follow-up.
- Mentality, orders, scheduled substitutions, roles (captain, takers) and home advantage: the
  rating is of the starting XI at kickoff, balanced, on neutral ground.
- Per-player predicted match ratings (1-10), and rating other clubs' lineups.
- CPU teams: they keep choosing lineups with `ProjectExpectedGoals` as today.

### Open questions for the owner

- Should the rating follow the draft's mentality (an Attacking side would show a higher Attack and
  a lower Defense, and Playmakers would rate higher) instead of always rating it Balanced? The
  proposal rates Balanced, so the number measures the players and the shape only.
- One decimal or a whole number? One decimal is proposed so that a small swap still moves it.

## Capabilities

### New Capabilities
- `lineup-rating`: what the lineup rating and its line breakdown measure and how they are computed,
  which XI is rated, the rating endpoint, and where and when the editors show it.

### Modified Capabilities
<!-- None: the opponent preview, the lineup editors' saving rules and the simulation are unchanged.
     The new card sits in the editors next to the existing preview. -->

## Impact

- Backend: new pure `engine.RateLineup` (reusing `ProjectZoneDuel` / `ProjectExpectedGoals`), a new
  handler and route under `/v1/user/team/lineup/rating`, reusing `common.ProjectKickoffReplacements`
  and the unavailability readers. No schema change, no migration, no money, no notifications, no
  engine job.
- Frontend: a `useLineupRating` hook (debounced, keeps the previous value while loading), a
  `LineupRatingCard` component used by `LineupEditorPage` and `MatchLineupForm`, new `lineup.rating.*`
  strings in `en.json` / `es.json`.
- Specs: new `openspec/specs/lineup-rating/spec.md` with its Code map.
