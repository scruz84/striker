package engine

import (
	"testing"

	"github.com/scruz84/striker/common"
)

func withExperience(p common.Player, level int) common.Player {
	p.Experience = level
	return p
}

// Spec "A veteran against a rookie": Shot 60 is 63 at experience 90 and 60 at 10, with no fatigue.
func TestApplyFatigue_ExperienceRaisesEverySkill(t *testing.T) {
	veteran := effectiveOf(withExperience(skilled(common.SpecialtyNone, 99), 90), 0, common.MENTALITY_BALANCED)
	rookie := effectiveOf(withExperience(skilled(common.SpecialtyNone, 99), 10), 0, common.MENTALITY_BALANCED)
	for name, got := range map[string][2]int{
		"Shot":       {veteran.Shot, rookie.Shot},
		"Defense":    {veteran.Defense, rookie.Defense},
		"Lateral":    {veteran.Lateral, rookie.Lateral},
		"Pass":       {veteran.Pass, rookie.Pass},
		"Midfield":   {veteran.Midfield, rookie.Midfield},
		"Dribbling":  {veteran.Dribbling, rookie.Dribbling},
		"GoalKeeper": {veteran.GoalKeeper, rookie.GoalKeeper},
	} {
		if got[0] != 63 || got[1] != 60 {
			t.Errorf("%s: veteran %d rookie %d, want 63 and 60", name, got[0], got[1])
		}
	}
}

func TestApplyFatigue_NoExperienceChangesNothing(t *testing.T) {
	p := effectiveOf(withExperience(skilled(common.SpecialtyNone, 99), 0), 0, common.MENTALITY_ATTACKING)
	if p.Shot != 60 || p.Defense != 60 || p.Pass != 60 {
		t.Errorf("got %+v, want every skill at 60", p)
	}
}

// A tired veteran is fatigued first and boosted by the same factor: 60 x 0.70 (Stamina 0, 90 minutes) = 42,
// and 60 x 0.70 x 1.0455 = 43.9 at experience 90.
func TestApplyFatigue_ExperienceAndFatigueCombine(t *testing.T) {
	plain := effectiveOf(withExperience(skilled(common.SpecialtyNone, 0), 0), 90, common.MENTALITY_BALANCED)
	veteran := effectiveOf(withExperience(skilled(common.SpecialtyNone, 0), 90), 90, common.MENTALITY_BALANCED)
	if plain.Shot != 42 || veteran.Shot != 44 {
		t.Errorf("tired Shot: plain %d veteran %d, want 42 and 44", plain.Shot, veteran.Shot)
	}
}

func TestApplyFatigue_ExperienceBonusIsCappedAt99(t *testing.T) {
	p := withExperience(skilled(common.SpecialtyNone, 99), 99)
	p.Shot = 97
	if got := effectiveOf(p, 0, common.MENTALITY_BALANCED).Shot; got != 99 {
		t.Errorf("Shot %d, want 99", got)
	}
}

// Experience and a specialty stack: the specialty's effect is applied to the experienced skills.
func TestApplyFatigue_ExperienceComesBeforeTheSpecialty(t *testing.T) {
	p := withExperience(skilled(common.SpecialtyEnforcer, 99), 90)
	got := effectiveOf(p, 0, common.MENTALITY_BALANCED)
	// Defense 60 -> 63 (experience) -> 67 (Enforcer x1.06 of 63 = 66.8).
	if got.Defense != 67 || got.Shot != 63 {
		t.Errorf("Defense %d Shot %d, want 67 and 63", got.Defense, got.Shot)
	}
}

func TestExperiencePointsOfMatch_SumsMinutesOverPositionsAndSkipsTheBench(t *testing.T) {
	home := map[int64]map[int]int{1: {common.STRIKER: 90}, 2: {common.MIDFIELD: 30, common.DEFENSE: 15}, 3: {}}
	away := map[int64]map[int]int{4: {common.STRIKER: 96}}
	got := experiencePointsOfMatch(common.StatsCompetitionWorldCup, home, away)
	want := map[int64]float64{1: 2, 2: 1, 4: 2}
	if len(got) != len(want) {
		t.Fatalf("points for %d players, want %d: %v", len(got), len(want), got)
	}
	for id, w := range want {
		if d := got[id] - w; d > 1e-9 || d < -1e-9 {
			t.Errorf("player %d: %v points, want %v", id, got[id], w)
		}
	}
}
