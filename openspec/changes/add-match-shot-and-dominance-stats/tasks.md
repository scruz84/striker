# Tasks

## 1. Backend

- [x] 1.1 Migration `init129_event_shot_outcome.sql`: `shot_outcome` on `match_events`, `cup_tie_events` and `friendly_events`
- [x] 1.2 `Event.ShotOutcome`, stored and read for the three competitions. Verify `common/match_event_set_piece_integration_test.go`
- [x] 1.3 `engine.missOutcome` in `processChance` and `processSetPiece`. Verify `engine/shot_outcome_test.go`

## 2. Frontend

- [x] 2.1 Split the miss pools by outcome in both languages and pick them in `matchCommentary.tsx`. Verify `matchCommentary.test.ts` and `matchCommentaryLocales.test.ts`
- [x] 2.2 Midfield dominance and shots on target in `MatchStatsSummary`, live and finished. Verify `MatchEventsReport.test.tsx`
- [x] 2.3 Help page question in both languages. Verify `HelpPage.test.tsx`

## Workflow follow-up

- Archive the change (`/opsx:archive`) once it is merged.
