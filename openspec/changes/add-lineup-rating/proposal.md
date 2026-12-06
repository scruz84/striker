# Proposal

## Why

While building a lineup, an owner has no single number that tells him whether a change made his XI
better or worse: the skill chips show players one by one, and the opponent preview's zone duel only
rates the lineup once it is saved, and only against the next opponent. Swapping a winger, trying a
back five or benching a tired captain is guesswork until the match is played. A live team rating,
computed with the engine's own formulas, turns every edit into immediate feedback.

## What Changes

- **Built from the match's own zone ratings.** The rating uses exactly what the match uses to
  rate its nine zones (defense, midfield and attack; left, centre and right): each player's skills
  at his slot and the formation, specialties, the lineup's mentality, each player's stamina
  (fatigue, taken at mid-match, which is its 90-minute average) and, for a specific fixture, its
  expected home advantage.
- **A lineup rating.** One number for an XI, on the same 0-99 scale as player skills, with one
  decimal: the level of an all-round reference team (every player with every skill and stamina at
  that level, a balanced 4-4-2 on neutral ground) that the XI would draw with, by the expected
  goals the engine projects from both sides' zone ratings. "71.4" reads as "this XI plays like a
  team of 71s".
- **Breakdown by line and zone.** Next to the overall number: Goalkeeper, Defense, Midfield and
  Attack, and on demand the nine zones, each on the same 0-99 scale (a zone's rating as a share of
  what the same formation filled with 99s would rate).
- **Live while editing.** The lineup editor (League/Cup and Friendly tabs) and the per-match lineup
  editor (league match, cup tie, friendly) show the rating of the lineup on screen, saved or not.
  It is recomputed about 300 ms after the last change of formation, player or mentality, and shows
  the difference from the saved lineup (for example "+1.2").
- **The XI that would kick off.** Unavailable starters are rated as the pre-kickoff refill would
  replace them (injured or suspended for a league match or cup tie, injured only for a friendly),
  and the card says how many were replaced. An incomplete XI is rated as it is, so an empty slot
  lowers the rating.
- **A new read-only endpoint** `POST /v1/user/team/lineup/rating` that rates a draft lineup of the
  caller's own squad, for a fixture or a default lineup. Nothing is stored.

### Out of scope

- Any opponent: no expected score, win/draw/loss odds or comparison with the next rival (the
  opponent preview keeps doing that for the saved lineup). A possible follow-up.
- What happens during the match and is conditional or random: scheduled substitutions, match
  orders, cards, injuries, set pieces. Roles (captain, takers) do not change zone ratings.
- Per-player predicted match ratings (1-10), and rating other clubs' lineups.
- CPU teams: they keep choosing lineups with `ProjectExpectedGoals` as today.

### Decisions taken with the owner

- The rating takes into account everything the match uses for its zone ratings (mentality,
  stamina, specialties, home advantage), not only the players and the shape.

### Open questions for the owner

- One decimal or a whole number? One decimal is proposed so that a small swap still moves it.
- Standing default lineups (League/Cup, Friendly) are tied to no fixture, so they are rated on
  neutral ground. Should they instead take the home advantage of the next fixture they would be
  used for?

## Capabilities

### New Capabilities
- `lineup-rating`: what the lineup rating and its line and zone breakdown measure and which match
  inputs they use, which XI is rated, the rating endpoint, and where and when the editors show it.

### Modified Capabilities
<!-- None: the opponent preview, the lineup editors' saving rules and the simulation are unchanged.
     The new card sits in the editors next to the existing preview. -->

## Impact

- Backend: new pure `engine.RateLineup` running the match's own `StaminaSimulation` +
  `InitialSimulation` and the expected-goals formulas of `ProjectExpectedGoals` (refactored to take
  the zone ratings and mentalities as input, unchanged for its current callers), a new handler and
  route under `/v1/user/team/lineup/rating`, reusing `common.ProjectKickoffReplacements`, the
  unavailability readers and `engine.ExpectedHomeAdvantage`. No schema change, no migration, no
  money, no notifications, no engine job.
- Frontend: a `useLineupRating` hook (debounced, keeps the previous value while loading), a
  `LineupRatingCard` component used by `LineupEditorPage` and `MatchLineupForm`, new `lineup.rating.*`
  strings in `en.json` / `es.json`.
- Specs: new `openspec/specs/lineup-rating/spec.md` with its Code map.
