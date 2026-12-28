# Tasks

## 1. Backend

- [x] 1.1 Migration `init130_team_crest.sql`: nullable `teams.crest`
- [x] 1.2 `common/crest.go`: allowed keys, validation, save, list. Verify `common/crest_test.go` (also checks the keys against `frontend/src/utils/crest.ts`)
- [x] 1.3 `PUT` and `DELETE /v1/user/team/crest`, `GET /v1/teams/crests`. Verify `handlers/crestHandlers_test.go`
- [x] 1.4 Replace the crest on a club reset and add it to the data export. Verify `common/accounts_integration_test.go`
- [x] 1.5 Random crest for a new, taken over or reset club (`RandomCrest`) and for existing CPU clubs at startup (`BackfillCrests`). Verify `common/crest_test.go` and `common/crest_integration_test.go`

## 2. Frontend

- [x] 2.1 `CrestArt`, `ClubCrestsProvider` and `TeamBadge`. Verify `TeamBadge.test.tsx` and `utils/crest.test.ts`
- [x] 2.2 Club colours in comparisons (`useMatchTeamColors`). Verify `utils/teamColors.test.ts` and `HeadToHeadCard.test.tsx`
- [x] 2.3 `CrestDialog` on the dashboard, in both languages. Verify `CrestDialog.test.tsx`
- [x] 2.4 The owner's crest opens the editor on the dashboard and the club strip (`EditableTeamBadge`). Verify `EditableTeamBadge.test.tsx`
- [x] 2.5 Help page question in both languages. Verify `HelpPage.test.tsx`

## Workflow follow-up

- Archive the change (`/opsx:archive`) once it is merged.
