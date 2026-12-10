package common

import "testing"

// TestWorldCupFinishStage pins openspec/specs/country-page "National team summary".
func TestWorldCupFinishStage(t *testing.T) {
	cases := []struct {
		champion       bool
		reached, total int
		want           string
	}{
		{true, 4, 4, WorldCupStageChampion},
		{false, 4, 4, WorldCupStageFinal},
		{false, 3, 4, WorldCupStageSemiFinal}, // "World Cup semi-final"
		{false, 2, 4, WorldCupStageQuarterFinal},
		{false, 1, 4, WorldCupStageRoundOf16},
		{false, 1, 5, WorldCupStageKnockout},
		{false, 0, 4, WorldCupStageGroupStage},
	}
	for _, c := range cases {
		if got := WorldCupFinishStage(c.champion, c.reached, c.total); got != c.want {
			t.Errorf("WorldCupFinishStage(%v, %d, %d) = %s, want %s", c.champion, c.reached, c.total, got, c.want)
		}
	}
	// "Champion beats a final"
	if !BetterWorldCupStage(WorldCupStageChampion, WorldCupStageFinal) || BetterWorldCupStage(WorldCupStageGroupStage, WorldCupStageKnockout) {
		t.Error("stage order is wrong")
	}
}
