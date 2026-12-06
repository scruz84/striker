package common

import (
	"math"
	"math/rand"
	"testing"
)

func TestRollLeadership_DistributionAndRange(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	const n = 200000
	sum, high := 0, 0
	for i := 0; i < n; i++ {
		l := RollLeadership(r)
		if l < LeadershipMin || l > LeadershipMax {
			t.Fatalf("leadership %d outside 1-99", l)
		}
		sum += l
		if l >= 77 {
			high++
		}
	}
	if mean := float64(sum) / n; math.Abs(mean-50) > 1 {
		t.Errorf("mean leadership %.2f, want 50 ± 1", mean)
	}
	if share := float64(high) / n; math.Abs(share-0.05) > 0.01 {
		t.Errorf("share with 77 or more %.3f, want 0.05 ± 0.01", share)
	}
}

func TestCaptainCardCancelChance_SpecScenarios(t *testing.T) {
	cases := []struct {
		leadership int
		want       float64
	}{{50, 0.1008}, {99, 0.18}, {1, 0.0216}, {0, 0.02}, {-1, 0.02}, {250, 0.18}}
	for _, c := range cases {
		if got := CaptainCardCancelChance(c.leadership); math.Abs(got-c.want) > 1e-3 {
			t.Errorf("leadership %d: %.4f, want %.4f", c.leadership, got, c.want)
		}
	}
}
