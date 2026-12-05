# Tasks

## 1. Schema and model

- [x] 1.1 Add `backend/resources/sql/init125_player_specialties.sql` (`ADD COLUMN IF NOT EXISTS specialty smallint NOT NULL DEFAULT 0` with the 0-8 check; record the backfill ceiling `max(player_id)` once). Verify: run it twice against a test database, no error and no second ceiling row.
- [x] 1.2 Create `backend/common/specialties.go`: `Specialty` type and constants, weight table, effect constants, `RollSpecialty`, display key helper. Verify: unit tests that the weights give the mix in design.md within 2 points over 100k rolls, that a goalkeeper-best player never rolls, and that the overall share is 30% ± 1.
- [x] 1.3 Replace `Header/Quick/Creative/Technical` with `Specialty` in `Player`, `RedactSkills` (left untouched), `playerColumnsSql` and the scans in `database.go`, `academy.go`, `contracts.go`, `nationalteam.go`, `transfers.go`. Verify: `go build ./... && go vet ./...` and the existing scan tests compile and pass.

## 2. Creation and backfill

- [x] 2.1 Roll in `doCreatePlayers` and `InjectFreeAgents`; add the column to `InsertNewPlayerStmtSql` and `InsertFreeAgentStmtSql`. Verify: integration test that academy, senior and free-agent players are created with the expected share and that a promoted prospect keeps his specialty.
- [x] 2.2 Add `BackfillPlayerSpecialties` (engine job, one-time claim, batches with `FOR UPDATE SKIP LOCKED`, ceiling from 1.1) and call it from engine start. Verify: concurrent integration test with 4 replicas (each player rolled once, share near 30%) and a second start that changes nothing.

## 3. Match effects

- [x] 3.1 `applyFatigue`: Enforcer, Playmaker, Speedster and Ironman multipliers; pass the specialty through `common.FatigueMultiplier` for the CPU planner. Verify: unit tests for each scenario in the spec (Playmaker 66, Speedster 37.5%) and a planner test.
- [x] 3.2 `processChance`: Aerial flank/centre factor, Aerial bonus halved by an Aerial central defender, Dribbler clear-cut bonus halved by a Speedster central defender, Speedster breakaway halved by a Speedster central defender or full-back, Maverick forced qualities. Verify: table-driven unit tests with a seeded `rand`, including the sent-off counter-defender cases and a Speedster full-back that does not counter a Dribbler.
- [x] 3.3 `processSetPiece`: specialist bonuses and the +10 automatic taker score; named taker unchanged. Verify: unit tests for both taker scenarios.
- [x] 3.4 Weighted card pick (Enforcer 1.6) and injury pick/length (Ironman 0.3, one match shorter, minimum 1). Verify: unit tests with a seeded `rand` over 100k draws for the ratios, and the 1 and 3 match scenarios.
- [x] 3.5 Calibration test `engine/specialties_calibration_test.go`: goals per match with 30% specialists vs none differ by <= 0.05, plus a per-specialty sweep printed with `-v`. Verify: `SPECIALTY_SIM=1 go test ./engine -run TestSpecialtyCalibration -v` (a shorter run without the variable is part of the normal suite); retune constants in `specialties.go` until it passes.

## 4. API and client

- [x] 4.1 Confirm the specialty is returned for rival, free-agent and listed players and absent from transfer comparables; update `frontend/src/api/types.ts`. Verify: handler tests for the three player views and the comparables.
- [x] 4.2 Add `SpecialtyChip` and use it in `PlayerProfileRail`, `PlayerStatsPopover`, `SquadList` cards and the market/free-agent rows; delete the old trait chips. Verify: component tests (chip shown, nothing shown for none, tooltip text) and a visual check on desktop and mobile widths.
- [x] 4.3 Add `specialties.*` strings (name, good side, cost) to `frontend/src/i18n/locales/en.json` and `es.json`, remove `playerCard.traits`. Verify: the locale parity test passes.

## 5. Market search by specialty (phase 2)

- [x] 5.1 Add `SpecialtyFilter` to `frontend/src/features/transfers/marketUi.tsx`: multi-select toggle chips of the eight specialties with the `SpecialtyChip` icons, value kept as a comma-separated list. Verify: component test (select two, deselect one, none selected = off) and a keyboard and screen-reader label check.
- [x] 5.2 Use it in `TransfersTab`, `LoansTab` and `FreeAgentsTab` of `TransferMarketPage.tsx` with URL keys `tSpec`, `lSpec` and `faSpec`; apply it with the other predicates, add a removable chip per selected specialty to `ActiveFilterChips`, and count it in `activeCount` and `hasActiveFilters`. Verify: page tests for the four spec scenarios (two selected, with position, reload from URL, clearing) on each of the three tabs.
- [x] 5.3 Add `transfers.filters.specialty` (the chips reuse the specialty names) to `en.json` and `es.json`. Verify: the locale parity test passes.
- [x] 5.4 Show the specialty chip on the last-season rows, which have no specialty filter, while transfer comparables carry no specialty. Verify: a `LastSeasonRow` test and the comparables JSON test of 4.1.

## 6. In-app help

- [x] 6.1 Add the help entries to `frontend/src/i18n/locales/en.json` and `es.json` under `help.sections`: in `squadDevelopment` "What are specialties?" and "Does every player have one, and can it change?", in `matches` "What does each specialty do?" (the eight, each with good side, cost and counters) and "Which specialties counter each other?", in `transfers` "Can I search the market by specialty?". Verify: the locale parity test passes and a `HelpPage` test finds the new questions in both languages.
- [x] 6.2 Check each figure and each counter in the help against the spec and `specialties.go` after calibration (task 3.5 may retune them). Verify: a review of the two locale files against the spec, noted in the pull request.

## 7. Specs and docs

- [x] 7.1 Sync `openspec/specs/player-specialties/spec.md` from this change's delta with a Code map, add a pointer in `match-simulation`'s Code map, and mention the specialty in `squad-list` and `player-stats` where the chips are shown, the market filter in the transfer pages and the help entries. Verify: `openspec validate add-player-specialties`.
- [x] 7.2 Document the migration, the backfill and the calibration command in `backend/README.md` (the README lists no individual migrations after init119). Verify: grep shows `init125` and `SPECIALTY_SIM` in it.

## 8. Final verification

- [ ] 8.1 Backend: `go build ./... && go vet ./... && go test ./...` all pass.
- [ ] 8.2 Frontend: `npx tsc --noEmit && npx oxlint && npx vitest run` all pass.
