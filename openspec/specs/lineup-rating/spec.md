# lineup-rating Specification

## Purpose
Gives an owner one number, and a breakdown by line and by zone, for how strong the XI he is
building is, computed from the same zone ratings the match engine produces and updated live as he
edits his lineup, so every change of player, formation or mentality gets immediate feedback before
he saves it.

## Requirements

### Requirement: Same inputs as the match's zone ratings
The rating SHALL be built from the nine zone ratings exactly as the match computes them, with the same inputs: each player's skills at his slot and the formation, specialties, experience, the lineup's mentality, each player's stamina (fatigue) and, for a fixture, its home advantage. Fatigue is taken at 45 minutes played for every starter, which equals its average over 90 minutes.

#### Scenario: Mentality counts
- **WHEN** the owner switches the draft from Balanced to Attacking
- **THEN** its attack zones rate 8% higher and its defense zones 8% lower, as in the match

#### Scenario: Stamina counts
- **WHEN** a starter with stamina 99 is swapped for one with the same skills and stamina 40
- **THEN** the rating drops, because the match tires the second one

#### Scenario: Home fixture
- **WHEN** the owner edits the lineup of a home league match whose expected home advantage is 1.075
- **THEN** every zone rating is multiplied by 1.075 before the overall and line ratings are taken

#### Scenario: Standing default lineup
- **WHEN** the owner edits his League/Cup or Friendly default lineup, which is tied to no fixture
- **THEN** no home advantage is applied (neutral ground)

### Requirement: Overall rating
A lineup's overall rating SHALL be the level s, 0 to 99, of a reference XI (4-4-2, every player with all seven skills and stamina equal to s, no specialty, balanced, no home advantage) that the lineup would draw with: equal projected expected goals for both sides from their zone ratings (mentality's chance shift included). Shown with one decimal, rounded half away from zero, capped to 0 and 99.

#### Scenario: Reference XI
- **WHEN** the rated lineup is a balanced 4-4-2 on neutral ground whose eleven players have every skill and stamina at 70 and no specialty
- **THEN** its overall rating is 70.0

#### Scenario: Stronger XI
- **WHEN** one of those players is replaced by a player with every skill and stamina at 90
- **THEN** the overall rating is above 70.0

#### Scenario: Out of range
- **WHEN** the lineup would still beat a reference XI of 99s
- **THEN** its overall rating is 99.0

### Requirement: Zone and line ratings
Each of the nine zones SHALL be rated 0-99 (one decimal, capped) as 99 x its zone rating / the same zone of the lineup's formation filled with 99s (skills and stamina 99, no specialty, balanced, no home advantage); "-" when that reference zone is 0. Defense, Midfield and Attack use the sum of their three zones the same way. Goalkeeper is the keeper's effective goalkeeping skill (0 with no keeper).

#### Scenario: Uniform XI
- **WHEN** a balanced 4-3-3 on neutral ground of eleven players with every skill at 60, stamina 99 and no specialty is rated
- **THEN** all nine zones, Goalkeeper, Defense, Midfield and Attack are 60.0

#### Scenario: Attacking
- **WHEN** the same XI is set to Attacking
- **THEN** the three attack zones and Attack are 64.8, the three defense zones and Defense 55.2, and the midfield unchanged

#### Scenario: Weak flank
- **WHEN** in the balanced XI the left-back is replaced by a player with every skill at 30
- **THEN** the left defense and left midfield zones (both his in a 4-3-3) drop the most, Defense and Midfield drop below 60.0 and Attack stays 60.0

#### Scenario: Specialty effect
- **WHEN** the central midfielders are Enforcers (+6% effective Defense and Midfield)
- **THEN** the central midfield zone rates higher than for the same players without a specialty

### Requirement: The XI that would kick off
The rated XI SHALL be the lineup after the pre-kickoff refill would replace its unavailable starters (same rules and slot order as the editor's projected replacements): injured or suspended players for a league or cup lineup, injured players only for a friendly one. The rating MUST state how many starters were replaced. Empty slots are not filled and count as missing players.

#### Scenario: Injured starter
- **WHEN** the drafted league lineup fields an injured left-back
- **THEN** it is rated with the player the refill would put in his slot and reports 1 replacement

#### Scenario: Suspended player in a friendly
- **WHEN** the drafted friendly lineup fields a suspended, uninjured striker
- **THEN** he is rated as he is and no replacement is reported

#### Scenario: Incomplete XI
- **WHEN** a drafted 4-4-2 has only 10 players and an empty striker slot
- **THEN** it is rated with 10 players, below the same lineup with any striker in that slot

### Requirement: Rating a draft lineup
An authenticated owner SHALL be able to rate a draft lineup of his own squad without saving it: formation, up to 11 positioned players, mentality, and either an upcoming fixture of his club (league match, cup tie or friendly) or a default lineup (League/Cup or Friendly). Nothing is stored. Rejected with 400 for an invalid formation or mentality, too many players at a position, a duplicate player or one not in his squad; 403 for a fixture his club does not play; 404 without a club.

#### Scenario: Draft not saved
- **WHEN** an owner rates a draft with a new striker and then reloads his lineup
- **THEN** the saved lineup is unchanged

#### Scenario: Another club's player
- **WHEN** the draft includes a player of another club
- **THEN** the request is rejected with 400

#### Scenario: Another club's fixture
- **WHEN** the draft names a fixture the owner's club does not play
- **THEN** the request is rejected with 403

### Requirement: Live rating in the lineup editors
The lineup editor (League/Cup and Friendly tabs) and the per-match lineup editors of an upcoming league match, cup tie or friendly SHALL show the rating of the lineup on screen, saved or not: overall, the four line ratings, the nine zones on demand, and the replacement count when non-zero. It MUST refresh within 300 ms after the last change of formation, player or mentality stops, keeping the previous value while refreshing.

#### Scenario: Swap a player
- **WHEN** an owner moves a bench winger into the XI and makes no further change
- **THEN** about 300 ms later the ratings show the new lineup's values, without saving

#### Scenario: Change mentality
- **WHEN** an owner switches the mentality to Defensive
- **THEN** about 300 ms later Defense rises and Attack falls on the card

#### Scenario: Rapid edits
- **WHEN** an owner makes five swaps within one second
- **THEN** the rating is requested for the final lineup and the card does not go blank in between

#### Scenario: Empty pitch
- **WHEN** the XI on screen has no players
- **THEN** the card shows no rating ("-") and no request is made

### Requirement: Change against the saved lineup
While the lineup on screen differs from the saved one, the rating card SHALL show the overall difference from the saved lineup's rating (same fixture or default), signed with one decimal (for example "+1.2" or "-0.4"), and nothing when it rounds to 0.0. A failed rating request MUST NOT block editing or saving.

#### Scenario: Better draft
- **WHEN** the saved lineup rates 68.3 and the draft rates 69.5
- **THEN** the card shows 69.5 and "+1.2"

#### Scenario: After saving
- **WHEN** the owner saves that draft
- **THEN** the card shows 69.5 and no difference

#### Scenario: Server error
- **WHEN** the rating request fails
- **THEN** the card shows the last rating it had (or "-") and the save button works as before

## Code map

- Rating: `backend/engine/lineuprating.go` (`RateLineup`, `LineupRatingMinutes`, `equivalentLevel`,
  `referenceSide`), built on the projection core shared with the opponent preview and the CPU
  formation choice: `engine/zoneduel.go` (`projectZones`, `projectionOptions`, `starterMinutes`) and
  `engine/expectedgoals.go` (`expectedGoalsFromZones`, `zoneSide`), which run the match's own
  `StaminaSimulation` and `InitialSimulation`.
- Endpoint: `backend/handlers/lineupRatingHandler.go` (`RateLineupHandler`, `validateDraftLineup`,
  contexts `default` / `friendlyDefault`; a fixture is resolved with `loadPreviewFixture` from
  `previewHandlers.go`), routed as `POST /v1/user/team/lineup/rating` in `backend/service/fmservice.go`;
  the kickoff refill is `common.ProjectKickoffReplacements` + `common.ApplyProjectedReplacements`.
- Client: `useLineupRating` / `queryKeys.lineupRatings` in `frontend/src/api/hooks.ts`;
  `features/lineup/useLiveLineupRating.ts` (debounce, saved baseline), `LineupRatingCard.tsx`
  (`LineupRatingCard`, `LineupRatingSummary`), `lineupRatingFormat.ts`; placed by `MatchLineupForm.tsx`
  (`ratingContext`, set by `LineupEditorPage.tsx`, `MatchDetailsPage.tsx`, `CupTieDetailsPage.tsx`,
  `FriendlyMatchPage.tsx`) and `LineupSaveBar.tsx` (`summary`); strings under `lineup.rating.*` in
  `frontend/src/i18n/locales/{en,es}.json`.
- Tests: `backend/engine/lineuprating_test.go`, `backend/handlers/lineupRating_test.go`,
  `frontend/src/features/lineup/LineupRatingCard.test.tsx`, the "live rating" block of
  `MatchLineupForm.test.tsx`.
