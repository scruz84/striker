# Tasks

## 1. Backend

- [x] 1.1 `common/cpuvalue.go`: `ScaleSkill`, `ApplySpecialtySkills` (moved from the engine), `EffectivePlayer`, `SpecialtyAttackPoints`, `CpuFreshValue`, `CpuSlotValue`.
- [x] 1.2 Use `CpuSlotValue` in the best XI (`assignment.go`, `lineup.go`), friendly rotation, youth starts, bench picks, `LineupStrength`, `SquadStrength`, `AssessPositionNeeds`; `CpuFreshValue` in `aiSubstitutionGain` and its thresholds.
- [x] 1.3 `AiCaptain` by leadership (`bestLeaderOutfieldStarter`).
- [x] 1.4 `engine/expectedgoals.go`: effective shooters, specialty effects and counters (`shotConversion`, `lineupHasSpecialty`).
- [x] 1.5 `common/aimarket.go`: `cpuPositionSkillSQL` (experience and specialty in SQL) and `MarketPreselectMargin`.
- [x] 1.6 `common/transferscoring.go`: `leadershipBonus`, `TargetScore.Leadership`.
- [x] 1.7 Engine decisions: `CpuSlotValue` in `aitransfers.go`, `aiteams.go`, `aibusiness.go`.
- [x] 1.8 Tests: `common/cpuvalue_test.go`, `common/cpu_market_abilities_integration_test.go`, `engine/cpu_specialty_points_test.go`.

## 2. Specs and checks

- [x] 2.1 Update `openspec/specs/cpu-team-management/spec.md` (abilities requirement, captain, code map) and `cpu-transfer-market/spec.md` (candidate score, code map).
- [ ] 2.2 `go build ./... && go vet ./... && go test ./...` against Postgres (`STRIKER_TEST_DB_DSN`).
