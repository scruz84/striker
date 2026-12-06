package common

import (
	"math"
	"math/rand"
	"testing"
)

func TestExperienceLevel_AtTheSpecsPointTotals(t *testing.T) {
	cases := []struct {
		points float64
		level  int
	}{{0, 0}, {18, 11}, {90, 45}, {150, 63}, {180, 69}, {300, 86}, {-1, 0}}
	for _, c := range cases {
		if got := ExperienceLevel(c.points); got != c.level {
			t.Errorf("%v points: level %d, want %d", c.points, got, c.level)
		}
	}
}

func TestExperienceLevel_NeverFallsAndStaysBelow100(t *testing.T) {
	previous := 0
	for points := 0.0; points < 5000; points += 7.5 {
		level := ExperienceLevel(points)
		if level < previous || level > 99 {
			t.Fatalf("%v points: level %d after %d", points, level, previous)
		}
		previous = level
	}
}

func TestExperiencePointsFor_SpecScenarios(t *testing.T) {
	cases := []struct {
		name        string
		competition int
		minutes     int
		want        float64
	}{
		{"full league match", StatsCompetitionLeague, 90, 1},
		{"substitute for 45 minutes of a club friendly", StatsCompetitionClubFriendly, 45, 0.125},
		{"full World Cup match", StatsCompetitionWorldCup, 90, 2},
		{"domestic cup", StatsCompetitionDomesticCup, 90, 1},
		{"promotion playoff", StatsCompetitionPlayoff, 90, 1},
		{"national-team friendly", StatsCompetitionNationalFriendly, 90, 1.25},
		{"club international cup", StatsCompetitionInternationalCup, 90, 1.5},
		{"added time does not earn more than 90 minutes", StatsCompetitionLeague, 96, 1},
		{"a player who did not play", StatsCompetitionLeague, 0, 0},
		{"a competition it does not know", 99, 90, 0},
	}
	for _, c := range cases {
		if got := ExperiencePointsFor(c.competition, c.minutes); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s: %v points, want %v", c.name, got, c.want)
		}
	}
}

func TestExperienceWeights_OfficialBeatFriendliesAndInternationalBeatDomestic(t *testing.T) {
	friendly, league := ExperienceWeight(StatsCompetitionClubFriendly), ExperienceWeight(StatsCompetitionLeague)
	if !(friendly < league) {
		t.Errorf("a club friendly (%v) must teach less than a league match (%v)", friendly, league)
	}
	for _, international := range []int{StatsCompetitionNationalFriendly, StatsCompetitionInternationalCup, StatsCompetitionWorldCup} {
		if !(ExperienceWeight(international) > league) {
			t.Errorf("competition %d (%v) must teach more than a league match (%v)", international, ExperienceWeight(international), league)
		}
	}
}

func TestStartingExperiencePoints_RangeByAge(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 2000; i++ {
		if got := StartingExperiencePoints(r, 30); got < 78 || got > 234 {
			t.Fatalf("a 30-year-old starts with %v points, want 78 to 234", got)
		}
		if got := StartingExperiencePoints(r, 17); got != 0 {
			t.Fatalf("a 17-year-old starts with %v points, want 0", got)
		}
		if got := StartingExperiencePoints(r, 15); got != 0 {
			t.Fatalf("a 15-year-old starts with %v points, want 0", got)
		}
	}
}

func TestExperienceBonusFactor(t *testing.T) {
	if got := ExperienceBonusFactor(0); got != 1 {
		t.Errorf("level 0: %v, want 1", got)
	}
	if got := ExperienceBonusFactor(99); math.Abs(got-1.05) > 1e-9 {
		t.Errorf("level 99: %v, want 1.05", got)
	}
	// Spec: Shot 60 becomes 63 at experience 90 and stays 60 at 10.
	if got := math.Round(60 * ExperienceBonusFactor(90)); got != 63 {
		t.Errorf("Shot 60 at experience 90 -> %v, want 63", got)
	}
	if got := math.Round(60 * ExperienceBonusFactor(10)); got != 60 {
		t.Errorf("Shot 60 at experience 10 -> %v, want 60", got)
	}
}
