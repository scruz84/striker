# Tasks

## 1. Schema and model

- [x] 1.1 Add `backend/resources/sql/init126_player_experience_leadership.sql` (`leadership smallint NOT NULL DEFAULT -1` and `experience_xp real NOT NULL DEFAULT -1`, each added only while `pg_attribute` does not list it). Verify: apply it twice to a test database, no error; add it to the migration lock test in `common/schema_integration_test.go`, which must show no blocking lock on the second run.
- [x] 1.2 Create `backend/common/experience.go` (weights by competition, `ExperienceLevel`, `ExperiencePointsFor(competition, minutes)`, `StartingExperiencePoints(age, rng)`, `ExperienceMaxBonus`) and `backend/common/leadership.go` (`RollLeadership`, `CaptainCardCancelChance(leadership)`). Verify: unit tests for the spec's numbers: levels 0, 11, 45, 63 and 86 at 0, 18, 90, 150 and 300 points; 1, 0.125 and 2 points for the three match scenarios; a starting range of 78 to 234 points at 30 and 0 at 17; leadership mean 50 ± 1 and 5% ± 1 at 77 or more over 200k rolls, never outside 1-99; 10.1%, 18% and 2.2% cancel chance at leadership 50, 99 and 1.
- [x] 1.3 Add `Leadership int` and `Experience int` (and the points as `ExperienceXP float64`, `json:"-"`) to `Player`, read them in `playerColumnsSql` and the scans in `database.go`, `academy.go`, `contracts.go`, `nationalteam.go` and `transfers.go`, normalising -1 to 0, and have `RedactSkills` zero `Leadership` but not `Experience`. Verify: `go build ./... && go vet ./...`, the scan tests, and a JSON test that `experience` and `leadership` are sent and the points are not, and that a redacted rival's player keeps his experience and loses his leadership.

## 2. Creation and backfill

- [x] 2.1 Roll leadership and the starting points in `doCreatePlayers` and `InjectFreeAgents` (new columns in `InsertNewPlayerStmtSql` and `InsertFreeAgentStmtSql`). Verify: an integration test that senior, academy and free-agent players are created with leadership 1-99 and points per the spec, and that a promoted prospect keeps both.
- [x] 2.2 Add `common.BackfillPlayerExperienceLeadershipBatch` and `engine.BackfillPlayerExperienceLeadership`, called from `StartEngine` next to the specialties backfill. Verify: a four-replica integration test (every -1 player rolled exactly once, leadership distribution sane, starting points from age) and a second start that changes nothing.

## 3. Experience in play

- [x] 3.1 Add `common.GetFixtureCompetition(dbCtx, kind, id)` and `engine.applyExperienceAfterMatch`, called from `applyPostMatchEffects` inside the `!SkipSkillGrowth` branch after the skill growth, adding the points of every player with minutes in one `UPDATE ... FROM (VALUES ...)` guarded by `experience_xp >= 0`. Verify: integration tests for a league match (90 minutes = 1 point), a club friendly substitute (0.125), a national-team friendly, a regional cup tie and a World Cup match; none before the replay ends; none for a default result or a player who did not play; four replicas applying the same match add the points once.
- [x] 3.2 Apply the experience bonus in `applyFatigue` (one `scaleSkill` with the fatigue multiplier, before `applySpecialtySkills`). Verify: unit tests that experience 90 gives Shot 63 from 60 and experience 10 gives 60, that a Stamina-0 veteran is fatigued first and boosted by the same factor, and that experience 0 changes nothing.
- [x] 3.3 Calibration test `engine/experience_calibration_test.go` like the specialties one: goals per match with random experience vs none differ by <= 0.05 (`EXPERIENCE_SIM=1` for the full run, a short run in the normal suite). Verify: `EXPERIENCE_SIM=1 go test ./engine -run TestExperienceCalibration -v`; retune `ExperienceMaxBonus` until it passes.

## 4. Leadership in the match

- [x] 4.1 Make the captain's calming effect depend on his leadership: `captainCancelsCard` reads the captain's `Player` from the side's players and uses `CaptainCardCancelChance`, keeping the single random draw and the existing guards. Update `common/lineuproles.go`'s constant to the function. Verify: the existing captain tests pass with a captain of leadership 50; new tests for 99, 1 and an unrolled -1, and a seeded 100k-draw check of 18% and 2.2%.

## 5. Client

- [x] 5.1 Add `leadership` and `experience` to `api/types.ts`; add EXP and LID chips to `SkillChipsRow` (LID only above 0) and two bars to the player page's attribute panel; leadership then shows beside the captain button through `SelectedPlayerPanel`. Verify: component tests (chips present, LID absent for a hidden rival's player, experience shown for everyone) and a visual check on desktop and mobile widths.
- [x] 5.2 Add the strings (`playerCard.skills.experience/leadership`, short labels) to `frontend/src/i18n/locales/en.json` and `es.json`. Verify: the locale parity test passes.

## 6. Market search (phase 2)

- [x] 6.1 Add a minimum experience and a minimum leadership filter to `TransfersTab`, `LoansTab` and `FreeAgentsTab` beside `SkillFilter`, with URL keys `tMinExp`, `tMinLead`, `lMinExp`, `lMinLead`, `faMinExp`, `faMinLead`, removable chips and `hasActiveFilters`. Verify: page tests like the specialty filter's, on each tab, including that a hidden leadership (0) never passes a minimum above 0.
- [x] 6.2 Add `transfers.filters.minExperience/minLeadership` and their chip texts to the locale files. Verify: the locale parity test passes.

## 7. In-app help and docs

- [x] 7.1 Add the Help entries to `help.sections.squadDevelopment` in en and es ("How does experience work?", "What is leadership?") and mention both in "How do players improve or decline?". Verify: the parity test and a `HelpPage` test for the new questions.
- [x] 7.2 Sync the two new specs and the modified `match-simulation` requirement into `openspec/specs/` with a Code map each, update the Code map of `team-lineups`/`match-simulation` where the captain is described, and document the migration, the backfill and `EXPERIENCE_SIM` in `backend/README.md`. Verify: `openspec validate --specs` and a grep for `init126` and `EXPERIENCE_SIM` in the README.

## 8. Final verification

- [ ] 8.1 Backend: `go build ./... && go vet ./... && go test ./...` all pass.
- [ ] 8.2 Frontend: `npx tsc --noEmit && npx oxlint && npx vitest run` all pass.
