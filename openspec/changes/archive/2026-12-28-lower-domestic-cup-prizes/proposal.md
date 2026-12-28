# Proposal

## Why

The national cup and division cups (change `add-national-cup`) inflated the economy: in the
economy simulator, money after 36 seasons rose 87% over the old tier-1-only cup. The owner asked
to lower the prizes, with no inflation, and to choose the values from measurements.

## What Changes

- National cup: 2,000 × round per tie won and 40,000 to the champion (was 5,000 and 100,000).
- Division cup: 100 × round and 1,000 to the champion (was 2,000 and 25,000).
- Regional cups keep 5,000 × round and 100,000 (new constants `NationalCupPrizePerRound` and
  `NationalCupChampionBonus` split them from `CupPrizePerRound` / `CupChampionBonus`).
- `TestEconomySimulationCupPrizes` (ECON_SIM=1) sweeps prize sets over several seeds against the
  old cup.

## Measurements

`ECON_SIM=1 ECON_SIM_SEEDS=10 go test ./engine -run TestEconomySimulationCupPrizes -v`, money of
all teams after 36 seasons vs the old tier-1-only cup, and income/expense of tiers III-V:

| cup prizes | money S36 | tiers III-V |
|---|---|---|
| old tier-1 cup (5,000/100k) | +0% | 1.01 |
| first release (national 5,000/100k, division 2,000/25k) | +87% | 1.17-1.18 |
| **shipped (national 2,000/40k, division 100/1,000)** | **+53%** | 1.10-1.11 |
| every cup prize 0 | +49% | 1.10-1.11 |

The values are chosen so the cups pay in total about what the old cup did (~234,000 against
~200,000 a country a season with the default pyramid): prizes then add almost nothing on top of the
floor. That floor (+49% with no prize at all) is the gate and sponsorship of the extra cup matches,
which pay no wages, and no prize value can remove it.

## Out of scope (owner decision)

The levers that would remove the rest were measured and not taken: cup ties paying matchday wages
(0 prizes: −7%; national 5,000/100k and no division prize: −1%, but tier I falls from 1.29 to 1.15),
wages for division cup ties only (+8% to +12%), no sponsorship in division cups (+32%).

## Capabilities

### Modified Capabilities
- `team-finances`: domestic cup prize amounts.

## Impact

- Backend: `engine/prizemoney.go`, `engine/economysim_test.go` (cup levers),
  `engine/economysim_cups_test.go` (new), `engine/cup_round_prize_integration_test.go`.
