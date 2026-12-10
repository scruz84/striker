package engine

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestEconomySimulationCupPrizes sweeps domestic cup prize sets through the economy simulator
// (see economysim_test.go) and compares each with the cup as it was before
// openspec/specs/domestic-cups (tier 1 only, 5,000 × round, 100,000 bonus), averaged over several
// seeds: the money supply late in the run, and each tier's income/expense ratio. The what-if rows
// show levers the shipped game does not use (wages for cup ties, no sponsorship in division cups).
// Run with ECON_SIM=1 go test ./engine -run TestEconomySimulationCupPrizes -v (ECON_SIM_SEEDS=5 by
// default; ECON_SIM_CUP_PRIZES="nRound/nBonus/dRound/dBonus;..." adds sets, ECON_SIM_CUP_WAGES=all
// or division plays them with cup wages).
func TestEconomySimulationCupPrizes(t *testing.T) {
	if os.Getenv("ECON_SIM") == "" {
		t.Skip("economy simulator: set ECON_SIM=1 to run")
	}
	seasons, seeds := 40, 5
	if v, err := strconv.Atoi(os.Getenv("ECON_SIM_SEEDS")); err == nil && v > 0 {
		seeds = v
	}
	type config struct {
		name          string
		old           bool
		prizes        simCupPrizes
		wages         bool
		noDivSponsors bool
		divWages      bool
	}
	configs := []config{
		{name: "before (tier-1 cup only)", old: true, prizes: simCupPrizes{5000, 0, 100000, 0}},
		{name: "shipped", prizes: shippedScenario().prizes()},
		{name: "first release: national 5000/100k, div 2000/25k", prizes: simCupPrizes{5000, 2000, 100000, 25000}},
		{name: "national 5000/100k, div 0/0", prizes: simCupPrizes{5000, 0, 100000, 0}},
		{name: "national 0/0, div 0/0", prizes: simCupPrizes{0, 0, 0, 0}},
		{name: "what-if: no div sponsorship, 0 prizes", prizes: simCupPrizes{0, 0, 0, 0}, noDivSponsors: true},
		{name: "what-if: cup wages, 0 prizes", prizes: simCupPrizes{0, 0, 0, 0}, wages: true},
		{name: "what-if: cup wages, first-release prizes", prizes: simCupPrizes{5000, 2000, 100000, 25000}, wages: true},
	}
	if extra := os.Getenv("ECON_SIM_CUP_PRIZES"); extra != "" {
		// "nationalRound/nationalBonus/divisionRound/divisionBonus;..." adds more sets to try.
		for _, set := range strings.Split(extra, ";") {
			var p simCupPrizes
			if _, err := fmt.Sscanf(set, "%d/%d/%d/%d", &p.nationalRound, &p.nationalBonus, &p.divisionRound, &p.divisionBonus); err != nil {
				t.Fatalf("ECON_SIM_CUP_PRIZES %q: %s", set, err)
			}
			mode := os.Getenv("ECON_SIM_CUP_WAGES")
			name := fmt.Sprintf("national %d/%d, div %d/%d", p.nationalRound, p.nationalBonus, p.divisionRound, p.divisionBonus)
			if mode != "" {
				name = mode + " wages, " + name
			}
			configs = append(configs, config{name: name, prizes: p, wages: mode == "all", divWages: mode == "division"})
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "\n%-50s | %11s %11s %11s | %s\n", "cup prizes", "money S20", "money S36", "median S36", "S2-N income/expense by tier (cup income per team-season)")
	var baseline20, baseline36 float64
	for i, c := range configs {
		sc := shippedScenario()
		sc.name = c.name
		sc.tierOneCupOnly = c.old
		prizes := c.prizes
		sc.cupPrizes = &prizes
		sc.cupWages = c.wages
		sc.divisionCupWages = c.divWages
		sc.divisionCupNoSponsorship = c.noDivSponsors
		var money20, money36, median36 float64
		income := map[int]int64{}
		expense := map[int]int64{}
		cupIncome := map[int]int64{}
		teamSeasons := map[int]int64{}
		for seed := int64(1); seed <= int64(seeds); seed++ {
			out := runEconomySim(sc, seasons, seed)
			for _, snap := range out.snaps {
				switch snap.season {
				case 20:
					money20 += float64(snap.totalBudget) / float64(seeds)
				case 36:
					money36 += float64(snap.totalBudget) / float64(seeds)
					median36 += float64(snap.medianBudget) / float64(seeds)
				}
			}
			for key, st := range out.stats {
				tier, _ := strconv.Atoi(key[strings.Index(key, "|T")+2:])
				rest := windowLedger(st, 1, seasons)
				income[tier] += sumKeys(rest, incomeKeys, 1)
				expense[tier] += sumKeys(rest, expenseKeys, -1)
				cupIncome[tier] += rest["cupPrize"] + rest["cupTicket"] + rest["cupSponsorship"]
				teamSeasons[tier] += int64(st.teams * (seasons - 1))
			}
		}
		if i == 0 {
			baseline20, baseline36 = money20, money36
		}
		tiers := make([]int, 0, len(income))
		for tier := range income {
			tiers = append(tiers, tier)
		}
		sort.Ints(tiers)
		parts := make([]string, 0, len(tiers))
		for _, tier := range tiers {
			parts = append(parts, fmt.Sprintf("T%d %.2f (%d)", tier, ratio(income[tier], expense[tier]), cupIncome[tier]/teamSeasons[tier]))
		}
		fmt.Fprintf(&b, "%-50s | %10.0fM %10.0fM %10.0fk | %s\n", c.name, money20/1e6, money36/1e6, median36/1e3, strings.Join(parts, "  "))
		fmt.Fprintf(&b, "%-50s | %+10.0f%% %+10.0f%%\n", "", (money20/baseline20-1)*100, (money36/baseline36-1)*100)
	}
	fmt.Print(b.String())
}
