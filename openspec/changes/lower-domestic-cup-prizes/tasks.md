# Tasks

## 1. Prizes

- [x] 1.1 `engine/prizemoney.go`: `NationalCupPrizePerRound` 2,000, `NationalCupChampionBonus` 40,000, `DivisionCupPrizePerRound` 100, `DivisionCupChampionBonus` 1,000; `awardCupRoundPrize` / `awardCupChampionBonus` use them for national and division cups, regional cups keep `CupPrizePerRound` / `CupChampionBonus`.
- [x] 1.2 `engine/cup_round_prize_integration_test.go` expects `NationalCupPrizePerRound`.

## 2. Measurements

- [x] 2.1 `engine/economysim_test.go`: `simScenario.tierOneCupOnly`, `cupPrizes`, and the what-if levers `cupWages`, `divisionCupWages`, `divisionCupNoSponsorship`.
- [x] 2.2 `engine/economysim_cups_test.go`: `TestEconomySimulationCupPrizes`; record its result in proposal.md.

## 3. Specs and checks

- [x] 3.1 Update `openspec/specs/team-finances/spec.md` (Prize money, Code map) and the domestic-cups Code map.
- [x] 3.2 Backend `go build ./... && go vet ./... && go test ./engine -run 'Cup|Prize'` against Postgres; frontend unchanged.
