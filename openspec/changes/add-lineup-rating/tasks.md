# Tasks

## 1. Engine: rate a lineup

- [ ] 1.1 Add `engine/lineuprating.go` with `LineupRating{Overall, Goalkeeper, Defense, Midfield, Attack float64}` and pure `RateLineup(lineup *common.Lineup, squad []*common.Player) LineupRating`: overall by integer bisection of `ProjectExpectedGoals(lineup, uniform 4-4-2 of s, 1, true)` plus linear interpolation, capped to [0, 99]; line ratings as 99 x line zone sum / the same formation filled with 99s (zones from `ProjectZoneDuel`), keeper from `goalkeeperSkill`. Verify with `go test ./engine -run TestRateLineup`
- [ ] 1.2 Add `engine/lineuprating_test.go` covering the spec scenarios: all-70 4-4-2 = 70.0 overall; one 90 in it rates above 70.0; an XI beating all-99s = 99.0; a uniform-60 4-3-3 rates 60.0 on all four lines; a 30-rated left-back lowers Defense and Midfield, not Attack; Enforcer central midfielders raise Midfield; an empty striker slot rates below any striker; no keeper gives Goalkeeper 0. Plus a monotonicity sweep (s = 0..99, goal difference never increases) for three fixed lineups. Verify `go test ./engine -run TestRateLineup` passes

## 2. API: rate a draft lineup

- [ ] 2.1 Add `handlers/lineupRatingHandler.go` with `RateLineupRequest{Formation, Positions, Friendly}`, `LineupRatingResponse{Overall, Goalkeeper, Defense, Midfield, Attack, Replaced}` and `RateLineupHandler`: 403 without a club; 400 for an invalid formation, too many players at a position (`common.FormationPositionCounts`), a duplicate player or a player not in `common.GetPlayersFromTeamId`; availability from `GetUnavailablePlayerIds` / `GetUnavailablePlayerIdsForFriendly`; refill via `ProjectKickoffReplacements` + `ApplyProjectedReplacements`; values rounded to one decimal half away from zero. Verify with `go build ./...`
- [ ] 2.2 Route it as `POST /team/lineup/rating` in `v1UserGroup` of `service/fmservice.go`, and document the endpoint in `backend/README.md` next to `/v1/user/team/lineup`. Verify the route is listed in a `go test ./service/...` run (or the router test, if any)
- [ ] 2.3 Add `handlers/lineupRating_test.go` (integration, same helpers as `friendlyDefaultSubstitutions_test.go`): valid draft returns 200 and leaves the saved lineup unchanged; another club's player, a duplicate and an invalid formation return 400; an injured starter is replaced (`replaced` = 1) for a league draft; a suspended uninjured starter is not replaced when `friendly` is true. Verify `go test ./handlers -run TestRateLineup` passes

## 3. Frontend: live rating card

- [ ] 3.1 Add `LineupRating` and `RateLineupRequest` types to `api/types.ts`, `queryKeys.lineupRatings` and `useLineupRating(draft, friendly)` to `api/hooks.ts` (POST, `placeholderData: keepPreviousData`, `staleTime: Infinity`, disabled for an empty XI), and invalidate `queryKeys.lineupRatings` wherever `queryKeys.opponentPreviews` is invalidated today. Verify `npx tsc --noEmit`
- [ ] 3.2 Add `features/lineup/LineupRatingCard.tsx`: overall (one decimal or "-"), Goalkeeper/Defense/Midfield/Attack chips, the signed difference from the saved lineup's rating (hidden when it rounds to 0.0), the replacement count when non-zero, and a tooltip saying it is rated balanced on neutral ground; failures keep the last value. Add `lineup.rating.*` strings (title, the four line labels, replaced count with plural, tooltip, no-rating) to `i18n/locales/en.json` and `es.json`. Add `LineupRatingCard.test.tsx` for the "-" state, the "+1.2" difference, no difference after save and the error state. Verify `npx vitest run src/features/lineup/LineupRatingCard.test.tsx`
- [ ] 3.3 Wire the card into `LineupEditorPage.tsx` (League/Cup and Friendly tabs; Friendly passes `friendly: true`) and `MatchLineupForm.tsx` (league match, cup tie, friendly; not when locked), feeding it `useDebouncedValue({formation, visibleSelections}, 300)` from `useLineupSelections` and the saved lineup for the difference: in `LineupSaveBar` on phones, beside `OpponentPreviewCard` from `md` up. Extend `LineupEditorPage.test.tsx` and `MatchLineupForm.test.tsx`: a swap triggers one rating request for the final draft after the debounce and does not save. Verify `npx vitest run src/features/lineup`
- [ ] 3.4 Check the layout at 360 px and at desktop width in the running app (the card fits the sticky save bar without wrapping the save button; the chips do not overflow), with es and en. Verify by screenshots

## 4. Specs and docs

- [ ] 4.1 Sync `openspec/specs/lineup-rating/spec.md` from this change's delta and end it with a Code map: `engine/lineuprating.go` (`RateLineup`), `handlers/lineupRatingHandler.go` (`RateLineupHandler`, route in `service/fmservice.go`), `api/hooks.ts` (`useLineupRating`), `features/lineup/LineupRatingCard.tsx`, the editors that place it, locale keys `lineup.rating.*`, and the tests. Add a pointer to it in the `opponent-preview` Code map (the card sits beside the preview). Verify `openspec validate add-lineup-rating --strict` passes
- [ ] 4.2 Add a short entry to `ARCHITECTURE.md` only if it lists per-feature endpoints (otherwise nothing). Verify by reading the file

## 5. Integration checks

- [ ] 5.1 Backend: `cd backend && go build ./... && go vet ./... && go test ./...` passes
- [ ] 5.2 Frontend: `cd frontend && npx tsc --noEmit && npx oxlint && npx vitest run` passes

## Workflow follow-up

- Archive the change (`/opsx:archive`) once it is merged and the main spec carries the Code map.
