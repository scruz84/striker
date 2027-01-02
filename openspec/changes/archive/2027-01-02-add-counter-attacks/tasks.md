# Tasks

## 1. Backend

- [x] 1.1 New constants and `processOpenPlayChance` in `engine/scorer_simulation.go`. Verify `engine/counter_attack_test.go`, `engine/scorer_simulation_test.go` and `engine/mentality_test.go`
- [x] 1.2 Counter-attacks in `engine/expectedgoals.go`. Verify `TestExpectedGoalsFromZones_CountsCounterAttacks`
- [x] 1.3 Migration `init133_event_counter_attack.sql` and `Event.CounterAttack`, stored and read for the three competitions. Verify `common/match_event_set_piece_integration_test.go` and `TestStatsMigrations_RestartTakesNoBlockingLocks`
- [x] 1.4 Calibrations: `TACTICS_SIM=rr,xg,goals,fit,fitmc,real`, `MENTALITY_SIM=1`, `HOME_ADV_SIM=1`, `AI_LEVEL_SIM=1`, `SPECIALTY_SIM=1`

## 2. Frontend

- [x] 2.1 Counter-attack lines in both languages, picked in `matchCommentary.tsx`. Verify `matchCommentary.test.ts` and `matchCommentaryLocales.test.ts`
- [x] 2.2 Help page: counter-attack question with its worked example, new chance figures, and "escapada" for the Speedster in Spanish. Verify `HelpPage.test.tsx`

## 3. Specs

- [x] 3.1 Code maps of match-simulation and match-commentary
