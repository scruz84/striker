package engine

import (
	"math"
	"math/rand"
	"testing"

	"github.com/scruz84/striker/common"
)

func within(got, want, tolerance float64) bool { return math.Abs(got-want) <= tolerance }

func TestAerialAttackFactor(t *testing.T) {
	cases := []struct {
		shooter       common.Specialty
		flank, defAer bool
		want          float32
	}{
		{common.SpecialtyAerial, true, false, 1.08},
		{common.SpecialtyAerial, true, true, 1.04}, // header against header
		{common.SpecialtyAerial, false, false, 0.95},
		{common.SpecialtyAerial, false, true, 0.95}, // the Aerial defender only matters on a flank
		{common.SpecialtyDribbler, true, false, 1},
		{common.SpecialtyNone, true, true, 1},
	}
	for _, c := range cases {
		if got := aerialAttackFactor(c.shooter, c.flank, c.defAer); got != c.want {
			t.Errorf("shooter %d flank %v defender %v: %v, want %v", c.shooter, c.flank, c.defAer, got, c.want)
		}
	}
	// A left-flank chance with attack value 100 becomes 108.
	if got := 100 * aerialAttackFactor(common.SpecialtyAerial, true, false); !within(float64(got), 108, 1e-4) {
		t.Errorf("attack value 100 becomes %v, want 108", got)
	}
}

func TestDribblerClearCutBonus(t *testing.T) {
	if got := dribblerClearCutBonus(common.SpecialtyDribbler, false); got != 0.10 {
		t.Errorf("Dribbler bonus %v, want 0.10", got)
	}
	if got := dribblerClearCutBonus(common.SpecialtyDribbler, true); got != 0.05 {
		t.Errorf("Dribbler bonus against a Speedster centre-back %v, want 0.05", got)
	}
	if got := dribblerClearCutBonus(common.SpecialtySpeedster, false); got != 0 {
		t.Errorf("a Speedster gets no Dribbler bonus, got %v", got)
	}
}

func TestOnPitchSpecialty_CountersFollowTheDefendersLeftOnThePitch(t *testing.T) {
	players := map[int64]common.Player{
		1: {Id: 1, Specialty: common.SpecialtySpeedster},
		2: {Id: 2, Specialty: common.SpecialtyAerial},
		3: {Id: 3},
	}
	byPosition := map[int][]int64{common.DEFENSE: {1, 3}, common.LATERAL_DEFENSE_LEFT: {2}}
	if !onPitchSpecialty(&byPosition, &players, common.SpecialtySpeedster, centralDefenderPositions) {
		t.Error("a Speedster central defender is a counter")
	}
	// An Aerial full-back is not an Aerial central defender.
	if onPitchSpecialty(&byPosition, &players, common.SpecialtyAerial, centralDefenderPositions) {
		t.Error("an Aerial full-back must not count as an Aerial central defender")
	}
	if !onPitchSpecialty(&byPosition, &players, common.SpecialtyAerial, defenderPositions) {
		t.Error("an Aerial full-back is a defender")
	}
	// The Speedster centre-back is sent off: removed from his position group.
	byPosition[common.DEFENSE] = []int64{3}
	if onPitchSpecialty(&byPosition, &players, common.SpecialtySpeedster, centralDefenderPositions) {
		t.Error("a sent-off Speedster must no longer counter")
	}
}

func TestOnPitchSpecialty_SpeedsterFullBackCountersABreakawayButNotADribbler(t *testing.T) {
	players := map[int64]common.Player{1: {Id: 1, Specialty: common.SpecialtySpeedster}}
	byPosition := map[int][]int64{common.LATERAL_DEFENSE_RIGHT: {1}}
	if onPitchSpecialty(&byPosition, &players, common.SpecialtySpeedster, centralDefenderPositions) {
		t.Error("a Speedster full-back must not counter a Dribbler")
	}
	if !onPitchSpecialty(&byPosition, &players, common.SpecialtySpeedster, defenderPositions) {
		t.Error("a Speedster full-back counters a breakaway")
	}
}

func TestSpeedsterBreakaway_ProbabilityAndNoDrawForOthers(t *testing.T) {
	const n = 200000
	r := rand.New(rand.NewSource(1))
	hits, hitsCountered := 0, 0
	for i := 0; i < n; i++ {
		if speedsterBreakaway(r, common.SpecialtySpeedster, false) {
			hits++
		}
		if speedsterBreakaway(r, common.SpecialtySpeedster, true) {
			hitsCountered++
		}
	}
	if share := float64(hits) / n; !within(share, 0.10, 0.005) {
		t.Errorf("breakaway share %.4f, want 0.10", share)
	}
	if share := float64(hitsCountered) / n; !within(share, 0.05, 0.005) {
		t.Errorf("breakaway share against a Speedster defender %.4f, want 0.05", share)
	}
	// Anyone else draws no random number, so a league without specialists is unchanged.
	a, b := rand.New(rand.NewSource(7)), rand.New(rand.NewSource(7))
	speedsterBreakaway(a, common.SpecialtyDribbler, false)
	if a.Float32() != b.Float32() {
		t.Error("a non-Speedster shot consumed a random number")
	}
}

func TestBreakawayDefenseValue(t *testing.T) {
	if got := breakawayDefenseValue(50, 50); !within(float64(got), 70, 1e-4) {
		t.Errorf("breakaway defence %v, want 70 instead of 100", got)
	}
}

func TestShotQuality_MaverickForcesBothExtremes(t *testing.T) {
	const n = 300000
	r := rand.New(rand.NewSource(2))
	clear := 0
	for i := 0; i < n; i++ {
		if shotQuality(r, 100, 100, common.SpecialtyMaverick, 0) == ClearCutQualityMultiplier {
			clear++
		}
	}
	// 10% forced clear-cut, 10% forced half-chance, 80% rolled as usual with a 20% clear-cut chance.
	if share := float64(clear) / n; !within(share, 0.10+0.80*0.20, 0.006) {
		t.Errorf("Maverick clear-cut share %.4f, want 0.26", share)
	}
}

func TestShotQuality_DribblerAddsPointsToTheClearCutRoll(t *testing.T) {
	const n = 300000
	share := func(bonus float32) float64 {
		r := rand.New(rand.NewSource(3))
		clear := 0
		for i := 0; i < n; i++ {
			if shotQuality(r, 100, 100, common.SpecialtyDribbler, bonus) == ClearCutQualityMultiplier {
				clear++
			}
		}
		return float64(clear) / n
	}
	if got := share(0.10); !within(got, 0.30, 0.006) {
		t.Errorf("Dribbler clear-cut share %.4f, want 0.30", got)
	}
	if got := share(0.05); !within(got, 0.25, 0.006) {
		t.Errorf("Dribbler clear-cut share against a Speedster centre-back %.4f, want 0.25", got)
	}
}

func TestShotQuality_ClearCutBoundsStillHold(t *testing.T) {
	// A hopeless attack: the base probability is already at its 5% floor and 10 points lift it to 15%, never above 50%.
	r := rand.New(rand.NewSource(4))
	const n = 200000
	clear := 0
	for i := 0; i < n; i++ {
		if chanceQualityMultiplierWithBonus(r, 1, 1000, 5) == ClearCutQualityMultiplier {
			clear++
		}
	}
	if share := float64(clear) / n; !within(share, 0.50, 0.006) {
		t.Errorf("clear-cut share with an absurd bonus %.4f, want the 50%% cap", share)
	}
}

func TestShotQuality_PlainShooterUnchanged(t *testing.T) {
	a, b := rand.New(rand.NewSource(9)), rand.New(rand.NewSource(9))
	for i := 0; i < 1000; i++ {
		if shotQuality(a, 60, 40, common.SpecialtyNone, 0) != chanceQualityMultiplier(b, 60, 40) {
			t.Fatal("a shooter without a specialty must roll exactly as before")
		}
	}
}
