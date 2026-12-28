# Tasks

## 1. Engine: one projection core with the match's inputs

- [x] 1.1 Extract from `engine/zoneduel.go` an internal `projectZones` taking both sides, `minutesPlayed` for every starter, both mentalities and the home multiplier/side, running `StaminaSimulation` and `InitialSimulation` with the mentalities set on the `MatchSimulation`; keep `ProjectZoneDuel` as a wrapper (minute 1, balanced). Verify `go test ./engine -run 'TestProjectZoneDuel|TestZoneDuel'` and the opponent preview integration test pass unchanged
- [x] 1.2 Split `engine/expectedgoals.go` into `expectedGoalsFromZones` (zones, effective players, lineups, mentalities; mentality's chance shift added as in `scorer_simulation.go`) and keep `ProjectExpectedGoals` as a wrapper with today's results. Verify `go test ./engine -run 'Formation|ExpectedGoals'` passes unchanged and a new test shows Attacking + Attacking raises total expected goals by the chance shift

## 2. Engine: rate a lineup

- [x] 2.1 Add `engine/lineuprating.go` with `LineupRating{Overall, Goalkeeper, Defense, Midfield, Attack float64; Zones [9]*float64}` and pure `RateLineup(lineup, squad, mentality, homeAdvantage)`: both sides at 45 minutes played; overall by integer bisection against a balanced 4-4-2 of skills and stamina s plus linear interpolation, capped to [0, 99]; zones and lines as 99 x value / the same formation filled with 99s (null when that is 0); keeper's effective goalkeeping. Verify `go build ./...`
- [x] 2.2 Add `engine/lineuprating_test.go` for the spec scenarios: all-70 (stamina 70) balanced 4-4-2 = 70.0; one 90 raises it; beating the 99s = 99.0; uniform-60 stamina-99 4-3-3 = 60.0 on every zone and line; Attacking gives attack 64.8 / defense 55.2 / midfield 60.0; home multiplier 1.075 scales every zone by 1.075; a stamina-40 starter rates below a stamina-99 one with equal skills; 30-rated left-back drops the left defense and left midfield most and leaves Attack at 60.0; Enforcer central midfielders raise central midfield; empty striker slot rates below any striker; no keeper gives Goalkeeper 0; monotonicity sweep s = 0..99 for Balanced/Attacking and home/neutral. Verify `go test ./engine -run TestRateLineup` passes

## 3. API: rate a draft lineup

- [x] 3.1 Add `handlers/lineupRatingHandler.go` with `RateLineupRequest{Formation, Mentality, Positions, Context{Kind, Id}}`, `LineupRatingResponse` (overall, four lines, nine named zones, replaced, homeAdvantage) and `RateLineupHandler`: 403 for a fixture the club does not play and 404 without a club or for an unknown fixture (reuse `loadPreviewFixture`); 400 for invalid formation, mentality outside -1..1, too many players at a position, duplicates, players outside the squad or an unknown context kind; neutral for `default`/`friendlyDefault`; availability and refill as `projectOpponentDuel`; one-decimal rounding half away from zero. Verify `go build ./...`
- [x] 3.2 Route `POST /team/lineup/rating` in `v1UserGroup` of `service/fmservice.go` and document request and response in `backend/README.md` next to `/v1/user/team/lineup`. Verify with the handler tests below hitting the route
- [x] 3.3 Add `handlers/lineupRating_test.go` (integration, same helpers as `friendlyDefaultSubstitutions_test.go`): 200 and saved lineup unchanged; another club's player, a duplicate, an invalid formation and mentality 2 give 400; another club's fixture gives 403; an injured starter is replaced (`replaced` = 1) in a league context; a suspended uninjured starter is not replaced in a friendly context; a home league fixture reports its expected `homeAdvantage` and `default` reports 1. Verify `go test ./handlers -run TestRateLineup` passes

## 4. Frontend: live rating card

- [x] 4.1 Add `LineupRating` / `RateLineupRequest` types to `api/types.ts`, `queryKeys.lineupRatings` and `useLineupRating(request)` to `api/hooks.ts` (POST, `keepPreviousData`, `staleTime` 60 s, disabled with no players), invalidated wherever `queryKeys.opponentPreviews` is. Verify `npx tsc --noEmit`
- [x] 4.2 Add `features/lineup/LineupRatingCard.tsx`: overall (one decimal or "-"), Goalkeeper/Defense/Midfield/Attack chips, signed difference from the saved lineup (hidden at 0.0), replaced count, expandable 3x3 zone grid laid out like the pitch, tooltip listing what is included (mentality, stamina at mid-match, specialties, this fixture's home advantage or neutral); errors keep the last value. Add `lineup.rating.*` strings (title, four lines, nine zones, replaced with plural, tooltip, neutral/home, no rating) to `i18n/locales/en.json` and `es.json`. Add `LineupRatingCard.test.tsx` for "-", "+1.2", no difference after save, the zone grid and the error state. Verify `npx vitest run src/features/lineup/LineupRatingCard.test.tsx`
- [x] 4.3 Wire it into `MatchLineupForm.tsx` so both `LineupEditorPage` tabs (`default`, `friendlyDefault`) and the per-match routes (`league`, `cup`, `friendly` + id) get it, fed by `useDebouncedValue({formation, visibleSelections, mentality}, 300)` and the saved lineup for the difference; compact overall + difference in `LineupSaveBar` on phones (tap opens the breakdown), full card next to `OpponentPreviewCard` from `md` up; hidden when locked. Extend `LineupEditorPage.test.tsx` and `MatchLineupForm.test.tsx`: a swap and a mentality change each trigger one request for the final draft after the debounce and save nothing. Verify `npx vitest run src/features/lineup`
- [x] 4.4 Check the layout at 360 px and at desktop width in the running app, in es and en (the sticky bar keeps the save button on one row; the zone grid does not overflow). Verify by screenshots

## 5. Specs and docs

- [x] 5.1 Sync `openspec/specs/lineup-rating/spec.md` from this change's delta and end it with a Code map: `engine/zoneduel.go` (`projectZones`), `engine/expectedgoals.go` (`expectedGoalsFromZones`), `engine/lineuprating.go` (`RateLineup`), `handlers/lineupRatingHandler.go` (`RateLineupHandler`, route in `service/fmservice.go`), `api/hooks.ts` (`useLineupRating`), `features/lineup/LineupRatingCard.tsx`, `MatchLineupForm.tsx` / `LineupSaveBar.tsx`, locale keys `lineup.rating.*`, and the tests. Add a pointer to it in the `opponent-preview` and `match-simulation` Code maps (shared projection core). Verify `openspec validate add-lineup-rating --strict` passes

## 6. Integration checks

- [x] 6.1 Backend: `cd backend && go build ./... && go vet ./... && go test ./...` passes
- [x] 6.2 Frontend: `cd frontend && npx tsc --noEmit && npx oxlint && npx vitest run` passes

## Workflow follow-up

- Archive the change (`/opsx:archive`) once it is merged and the main spec carries the Code map.
