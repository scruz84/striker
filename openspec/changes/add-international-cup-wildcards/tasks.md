# Tasks

## 1. Backend

- [x] 1.1 `common/regionalcups.go`: `GetRegionalCupWildcardCandidatesStmtSql` and `GetRegionalCupWildcardCandidates`.
- [x] 1.2 `engine/cups.go`: pure `regionalCupWildcards`; `startRegionalCupIfDue` reads the candidates only when the field is not a power of two and adds the wildcards before the draw.
- [x] 1.3 `engine/regionalcupdraw.go`: bye order by final position; `pairRegionalCupTeams` pairs strongest against weakest of another country.
- [x] 1.4 Unit tests (`regionalcupwildcards_test.go`) and integration tests in `cups_integration_test.go`.

- [x] 1.5 `notifyRegionalCupEntrants` / `regionalCupEntryMessage` (`engine/cups.go`), Spanish templates in `common/notificationtranslations.go`, unit and integration tests.

## 2. Frontend

- [x] 2.1 `cup.noInternationalCup`, `cup.entryCriteria`, the international cup FAQ answer and the four `notifications.messages.regionalCup*` keys in `en.json` and `es.json`.

## 3. Specs and checks

- [x] 3.1 Update `openspec/specs/international-cup/spec.md` (wildcards requirement, draw, code map).
- [ ] 3.2 Run backend `go build ./... && go vet ./... && go test ./...` against Postgres (`STRIKER_TEST_DB_DSN`) and frontend `npx tsc --noEmit && npx oxlint && npx vitest run`.
