package engine

import (
	"testing"

	"github.com/scruz84/striker/common"
)

func effectiveOf(p common.Player, minutes int, mentality int) common.Player {
	players := map[int64]common.Player{1: p}
	byPosition := map[int64]map[int]int{}
	if minutes > 0 {
		byPosition[1] = map[int]int{common.STRIKER: minutes}
	}
	return (*applyFatigue(&players, byPosition, mentality))[1]
}

func skilled(s common.Specialty, stamina int) common.Player {
	return common.Player{Id: 1, Stamina: stamina, Specialty: s, GoalKeeper: 60, Defense: 60, Lateral: 60, Pass: 60, Midfield: 60, Dribbling: 60, Shot: 60}
}

func TestApplySpecialtySkills_PlaymakerFollowsMentality(t *testing.T) {
	cases := []struct {
		mentality int
		pass      int
	}{{common.MENTALITY_ATTACKING, 66}, {common.MENTALITY_BALANCED, 65}, {common.MENTALITY_DEFENSIVE, 62}}
	for _, c := range cases {
		p := effectiveOf(skilled(common.SpecialtyPlaymaker, 99), 0, c.mentality)
		if p.Pass != c.pass || p.Midfield != c.pass {
			t.Errorf("mentality %d: Pass %d Midfield %d, want %d both", c.mentality, p.Pass, p.Midfield, c.pass)
		}
		if p.Defense != 48 {
			t.Errorf("mentality %d: Defense %d, want 48 (60 x 0.8)", c.mentality, p.Defense)
		}
		if p.Shot != 60 || p.Dribbling != 60 {
			t.Errorf("mentality %d: a Playmaker's Shot/Dribbling must not move, got %d/%d", c.mentality, p.Shot, p.Dribbling)
		}
	}
}

func TestApplySpecialtySkills_EnforcerRaisesDefenseAndMidfieldOnly(t *testing.T) {
	p := effectiveOf(skilled(common.SpecialtyEnforcer, 99), 0, common.MENTALITY_BALANCED)
	if p.Defense != 64 || p.Midfield != 64 {
		t.Errorf("Defense %d Midfield %d, want 64 both (60 x 1.06)", p.Defense, p.Midfield)
	}
	if p.Pass != 60 || p.Shot != 60 {
		t.Errorf("Pass %d Shot %d, want 60 both", p.Pass, p.Shot)
	}
}

func TestApplySpecialtySkills_BonusIsCappedAt99(t *testing.T) {
	p := skilled(common.SpecialtyEnforcer, 99)
	p.Defense = 98
	if got := effectiveOf(p, 0, common.MENTALITY_BALANCED).Defense; got != 99 {
		t.Errorf("Defense %d, want 99", got)
	}
}

func TestApplyFatigue_SpeedsterTiresFasterAndIronmanSlower(t *testing.T) {
	// Stamina 0 after 90 minutes in a Balanced side: -30% for anyone, -37.5% for a Speedster, -18% for an Ironman.
	for _, c := range []struct {
		s    common.Specialty
		want int
	}{{common.SpecialtyNone, 42}, {common.SpecialtySpeedster, 38}, {common.SpecialtyIronman, 49}} {
		if got := effectiveOf(skilled(c.s, 0), 90, common.MENTALITY_BALANCED).Shot; got != c.want {
			t.Errorf("specialty %d: Shot %d after 90 minutes at Stamina 0, want %d", c.s, got, c.want)
		}
	}
}

func TestApplyFatigue_PlayerWithoutSpecialtyIsUntouchedBySpecialtyRules(t *testing.T) {
	p := effectiveOf(skilled(common.SpecialtyNone, 99), 0, common.MENTALITY_ATTACKING)
	if p.Defense != 60 || p.Pass != 60 || p.Midfield != 60 {
		t.Errorf("got %+v, want every skill at 60", p)
	}
}
