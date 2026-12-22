package engine

import (
	"math"
	"math/rand"
	"testing"

	"github.com/scruz84/striker/common"
)

// openspec match-simulation "Outcome of a missed chance".
func TestMissOutcome_Shares(t *testing.T) {
	const draws = 200_000
	r := rand.New(rand.NewSource(1))
	for name, c := range map[string]struct {
		kind              int
		saved, post, wide float64
	}{
		"open play": {common.SET_PIECE_NONE, 0.45, 0.07, 0.48},
		"penalty":   {common.SET_PIECE_PENALTY, 0.75, 0.10, 0.15},
		"free kick": {common.SET_PIECE_DIRECT_FREE_KICK, 0.40, 0.08, 0.52},
	} {
		counts := map[int]int{}
		for i := 0; i < draws; i++ {
			counts[missOutcome(r, c.kind)]++
		}
		for outcome, want := range map[int]float64{common.SHOT_SAVED: c.saved, common.SHOT_POST: c.post, common.SHOT_OFF_TARGET: c.wide} {
			if got := float64(counts[outcome]) / draws; math.Abs(got-want) > 0.01 {
				t.Errorf("%s: outcome %d in %.3f of the misses, want %.2f", name, outcome, got, want)
			}
		}
	}
}
