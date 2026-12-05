package engine

import (
	"math"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"sync"
	"testing"

	"github.com/scruz84/striker/common"
)

// Specialty calibration (openspec player-specialties "Specialties keep goals per match stable"):
// simulates even matches between two random squads, once with nobody holding a specialty and once
// with players rolling theirs as the game does (30% of outfield players), and requires the average
// goals per match to differ by no more than 0.05. A match takes about 2 ms, and telling 0.05 from
// noise takes tens of thousands of them, so the full run is opt-in:
//
//	SPECIALTY_SIM=1 go test ./engine -run TestSpecialtyCalibration -v -timeout 30m
//
// SPECIALTY_SIM_MATCHES sets the matches per arm (default 40000). Without SPECIALTY_SIM a short run
// still catches a specialty that moves goals grossly. SPECIALTY_SIM=sweep also prints, for each
// specialty, the goals per match when every outfield player of both squads has it.

// specialtyArm describes how one arm of the calibration gives players their specialty.
type specialtyArm func(rng *rand.Rand, p *common.Player)

func noSpecialty(*rand.Rand, *common.Player) {}

// rolledSpecialty gives the player the specialty the game would roll for him.
func rolledSpecialty(rng *rand.Rand, p *common.Player) {
	p.Specialty = common.RollSpecialty(rng, *p)
}

// everyoneHas gives every outfield player (not a keeper profile) the same specialty.
func everyoneHas(s common.Specialty) specialtyArm {
	return func(rng *rand.Rand, p *common.Player) {
		// RollSpecialty returns none for a keeper profile; keep that and force the kind otherwise.
		for tries := 0; tries < 100; tries++ {
			if common.RollSpecialty(rng, *p) != common.SpecialtyNone {
				p.Specialty = s
				return
			}
		}
	}
}

// goalsPerMatch plays n even matches of two random squads and returns the average total goals.
func goalsPerMatch(arm specialtyArm, n int, seed int64) float64 {
	workers := runtime.NumCPU()
	if workers > 8 {
		workers = 8
	}
	var wg sync.WaitGroup
	totals := make([]int, workers)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(seed + int64(w)*7919))
			for i := w; i < n; i += workers {
				home, away := randomSquad(rng, 1), randomSquad(rng, 1000)
				for _, p := range append(append([]*common.Player(nil), home...), away...) {
					arm(rng, p)
				}
				h, a, _ := playSides(rng,
					simSide{squad: home, formation: common.FormationBalanced},
					simSide{squad: away, formation: common.FormationBalanced}, 0)
				totals[w] += h + a
			}
		}(w)
	}
	wg.Wait()
	sum := 0
	for _, t := range totals {
		sum += t
	}
	return float64(sum) / float64(n)
}

func calibrationMatches(t *testing.T, fallback int) int {
	if v := os.Getenv("SPECIALTY_SIM_MATCHES"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			t.Fatalf("SPECIALTY_SIM_MATCHES=%q is not a positive number", v)
		}
		return n
	}
	return fallback
}

func TestSpecialtyCalibration(t *testing.T) {
	full := os.Getenv("SPECIALTY_SIM") != ""
	n, bound := calibrationMatches(t, 1500), 0.25
	if full {
		n, bound = calibrationMatches(t, 40000), 0.05
	}
	plain := goalsPerMatch(noSpecialty, n, 1)
	rolled := goalsPerMatch(rolledSpecialty, n, 2)
	diff := rolled - plain
	t.Logf("%d matches per arm: no specialties %.3f goals, 30%% specialists %.3f goals, difference %+.3f (bound %.2f)", n, plain, rolled, diff, bound)
	if math.Abs(diff) > bound {
		t.Errorf("specialists move goals per match by %+.3f, want at most %.2f", diff, bound)
	}
}

func TestSpecialtyCalibration_PerSpecialtySweep(t *testing.T) {
	if os.Getenv("SPECIALTY_SIM") != "sweep" {
		t.Skip("set SPECIALTY_SIM=sweep")
	}
	n := calibrationMatches(t, 20000)
	plain := goalsPerMatch(noSpecialty, n, 3)
	t.Logf("%d matches per arm, no specialties: %.3f goals per match", n, plain)
	for s := common.SpecialtyAerial; s <= common.SpecialtySetPiece; s++ {
		got := goalsPerMatch(everyoneHas(s), n, 10+int64(s))
		t.Logf("everyone %-10s %.3f goals (%+.3f)", s.Key(), got, got-plain)
	}
}
