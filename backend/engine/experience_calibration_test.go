package engine

import (
	"math"
	"math/rand"
	"os"
	"testing"

	"github.com/scruz84/striker/common"
)

// Experience calibration (openspec player-experience "Stable goals"): simulates even matches between two
// random squads, once with nobody holding any experience and once with players of the experience a new
// player of his age starts with (ages 18 to 32, so levels from 0 to about 65), and requires the average
// goals per match to differ by no more than 0.05. A match takes about 2 ms and telling 0.05 from noise takes
// tens of thousands of them, so the full run is opt-in:
//
//	EXPERIENCE_SIM=1 go test ./engine -run TestExperienceCalibration -v -timeout 30m
//
// SPECIALTY_SIM_MATCHES sets the matches per arm (default 40000), as for the specialties. Without
// EXPERIENCE_SIM a short run still catches a bonus that moves goals grossly. EXPERIENCE_SIM=stress also prints
// the goals when every player has the highest level.

// randomExperience gives a player the experience of a random age from 18 to 32.
func randomExperience(rng *rand.Rand, p *common.Player) {
	age := 18 + rng.Intn(15)
	p.Experience = common.ExperienceLevel(common.StartingExperiencePoints(rng, age))
}

func everyoneExperienced(level int) specialtyArm {
	return func(_ *rand.Rand, p *common.Player) { p.Experience = level }
}

func TestExperienceCalibration(t *testing.T) {
	full := os.Getenv("EXPERIENCE_SIM") != ""
	n, bound := calibrationMatches(t, 1500), 0.25
	if full {
		n, bound = calibrationMatches(t, 40000), 0.05
	}
	plain := goalsPerMatch(noSpecialty, n, 21)
	experienced := goalsPerMatch(randomExperience, n, 22)
	diff := experienced - plain
	t.Logf("%d matches per arm: no experience %.3f goals, experience by age %.3f goals, difference %+.3f (bound %.2f)", n, plain, experienced, diff, bound)
	if math.Abs(diff) > bound {
		t.Errorf("experience moves goals per match by %+.3f, want at most %.2f", diff, bound)
	}
}

func TestExperienceCalibration_Stress(t *testing.T) {
	if os.Getenv("EXPERIENCE_SIM") != "stress" {
		t.Skip("set EXPERIENCE_SIM=stress")
	}
	n := calibrationMatches(t, 20000)
	plain := goalsPerMatch(noSpecialty, n, 23)
	top := goalsPerMatch(everyoneExperienced(99), n, 24)
	t.Logf("%d matches per arm, no experience: %.3f goals; everyone at level 99: %.3f goals (%+.3f)", n, plain, top, top-plain)
}
