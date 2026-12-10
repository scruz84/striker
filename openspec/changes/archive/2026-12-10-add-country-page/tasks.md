# Tasks

## 1. Backend

- [x] 1.1 Add `common/countrypage.go` with the overview, leaders, nationals and transfers queries and their cache; verify "World Cup semi-final" and "Champion beats a final" with `TestWorldCupFinishStage`, and the rankings, cutoff and national-team figures with `TestCountryPage_FromTheStoredData`.
- [x] 1.2 Add `country` to `DivisionDetails`.
- [x] 1.3 Add `GET /v1/countries/:code`, `/leaders`, `/nationals` and `/transfers` with 400/404 handling tested by `TestCountryHandlers_Validation`.

## 2. Frontend

- [x] 2.1 Types, hooks and en/es strings.
- [x] 2.2 `CountryIndexPage` at `/leagues` replacing the tabs.
- [x] 2.3 `CountryPage` at `/country/:code` with its sections and phone tabs.
- [x] 2.4 `CountryFlag` `link`; linked flags on the team header, player profile, division header.
- [x] 2.5 Vitest tests for the index, the page and the linked flag; a 360 px check.

## 3. Specs and checks

- [x] 3.1 Update the Code map of `country-page`, `country-flags` and `country-catalog` after archiving.
- [x] 3.2 Run backend `go build ./... && go vet ./... && go test ./...` and frontend `npx tsc --noEmit && npx oxlint && npx vitest run`.
