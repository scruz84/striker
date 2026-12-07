package common

import (
	"strings"
	"testing"
)

// A player with no experience and no specialty is worth exactly what PositionValue says, at every
// slot: the CPU's valuation only departs from the raw skills for the new abilities.
func TestCpuSlotValue_PlainPlayerIsPositionValue(t *testing.T) {
	p := Player{GoalKeeper: 33, Defense: 71, Lateral: 58, Pass: 44, Midfield: 67, Dribbling: 52, Shot: 79, Stamina: 40}
	for position := range SlotWeights {
		if got, want := CpuSlotValue(position, p), PositionValue(position, p); got != want {
			t.Errorf("position %d: %d, want %d", position, got, want)
		}
		if got, want := CpuFreshValue(position, p), PositionValue(position, p); got != want {
			t.Errorf("position %d fresh: %d, want %d", position, got, want)
		}
	}
}

// Experience lifts every skill the way the match does: at level 99 a striker of 60 plays like 63.
func TestEffectivePlayer_ExperienceAndSpecialtyAsTheMatchSees(t *testing.T) {
	p := Player{Defense: 60, Lateral: 60, Pass: 60, Midfield: 60, Dribbling: 60, Shot: 60, Experience: 99}
	e := EffectivePlayer(p, MENTALITY_BALANCED)
	if e.Shot != 63 || e.Defense != 63 {
		t.Errorf("level 99 gives Shot %d Defense %d, want 63 and 63", e.Shot, e.Defense)
	}
	enforcer := EffectivePlayer(Player{Defense: 60, Midfield: 60, Specialty: SpecialtyEnforcer}, MENTALITY_BALANCED)
	if enforcer.Defense != 64 || enforcer.Midfield != 64 { // 63.6 rounds to 64
		t.Errorf("an Enforcer reads Defense %d Midfield %d, want 64 and 64", enforcer.Defense, enforcer.Midfield)
	}
	playmaker := EffectivePlayer(Player{Defense: 60, Pass: 60, Midfield: 60, Specialty: SpecialtyPlaymaker}, MENTALITY_ATTACKING)
	if playmaker.Pass != 66 || playmaker.Defense != 48 { // 60 x 1.10, 60 x 0.8
		t.Errorf("an attacking Playmaker reads Pass %d Defense %d, want 66 and 48", playmaker.Pass, playmaker.Defense)
	}
}

// With equal skills a veteran is the better pick for every slot, and the best XI takes him.
func TestSelectBestLineup_PrefersTheExperiencedPlayer(t *testing.T) {
	squad := make([]*Player, 0)
	squad = append(squad, keeperPlayer(1, 80, 90, 28))
	for id := int64(2); id <= 11; id++ {
		squad = append(squad, fieldPlayer(id, 60, 90, 28))
	}
	rookie := fieldPlayer(12, 60, 90, 20)
	veteran := fieldPlayer(13, 60, 90, 34)
	veteran.Experience = 80
	squad = append(squad[:5], append([]*Player{rookie, veteran}, squad[5:]...)...)
	// Two too many outfielders compete for ten slots: ids 2-11 are the same as the rookie.
	picked := map[int64]bool{}
	for _, ids := range SelectBestLineup(squad) {
		for _, id := range ids {
			picked[id] = true
		}
	}
	if !picked[veteran.Id] {
		t.Errorf("the veteran of equal skills is not in the best XI: %v", picked)
	}
}

// An Enforcer takes the defender's place of an equal teammate, and a Playmaker does not defend.
func TestCpuSlotValue_SpecialtiesMoveTheValueWhereTheyWork(t *testing.T) {
	base := Player{Defense: 60, Lateral: 60, Pass: 60, Midfield: 60, Dribbling: 60, Shot: 60, Stamina: 60}
	with := func(s Specialty) Player { p := base; p.Specialty = s; return p }
	if CpuSlotValue(DEFENSE, with(SpecialtyEnforcer)) <= CpuSlotValue(DEFENSE, base) {
		t.Error("an Enforcer should be worth more than a plain player at centre-back")
	}
	if CpuSlotValue(DEFENSE, with(SpecialtyPlaymaker)) >= CpuSlotValue(DEFENSE, base) {
		t.Error("a Playmaker should be worth less than a plain player at centre-back")
	}
	if CpuSlotValue(MIDFIELD, with(SpecialtyPlaymaker)) <= CpuSlotValue(MIDFIELD, base) {
		t.Error("a Playmaker should be worth more than a plain player in midfield")
	}
	for _, s := range []Specialty{SpecialtyDribbler, SpecialtySpeedster, SpecialtyMaverick} {
		if CpuSlotValue(STRIKER, with(s)) <= CpuSlotValue(STRIKER, base) {
			t.Errorf("specialty %d should be worth more than a plain player up front", s)
		}
		if CpuSlotValue(GOALKEEPER, with(s)) != CpuSlotValue(GOALKEEPER, base) {
			t.Errorf("specialty %d should add nothing for a goalkeeper", s)
		}
		if up, mid := CpuSlotValue(STRIKER, with(s))-CpuSlotValue(STRIKER, base), CpuSlotValue(MIDFIELD, with(s))-CpuSlotValue(MIDFIELD, base); mid >= up {
			t.Errorf("specialty %d adds %d in midfield and %d up front, want less in midfield", s, mid, up)
		}
	}
	if CpuSlotValue(MIDFIELD, with(SpecialtySetPiece)) <= CpuSlotValue(MIDFIELD, base) {
		t.Error("a set-piece specialist is worth more wherever he plays")
	}
}

// Over a whole match an Ironman keeps more of his value than a plain player of the same Stamina
// and a Speedster loses more of his; a fresh value (a substitution models fatigue itself) is equal.
func TestCpuSlotValue_FatigueOfIronmanAndSpeedster(t *testing.T) {
	base := Player{Defense: 80, Lateral: 80, Pass: 80, Midfield: 80, Dribbling: 80, Shot: 80, Stamina: 10}
	ironman, speedster := base, base
	ironman.Specialty, speedster.Specialty = SpecialtyIronman, SpecialtySpeedster
	if !(CpuSlotValue(DEFENSE, ironman) > CpuSlotValue(DEFENSE, base)) {
		t.Errorf("an Ironman of Stamina 10 should be worth more than a plain player: %d vs %d", CpuSlotValue(DEFENSE, ironman), CpuSlotValue(DEFENSE, base))
	}
	if !(CpuSlotValue(DEFENSE, speedster) < CpuSlotValue(DEFENSE, base)) {
		t.Errorf("a Speedster of Stamina 10 should be worth less at the back: %d vs %d", CpuSlotValue(DEFENSE, speedster), CpuSlotValue(DEFENSE, base))
	}
	if CpuFreshValue(DEFENSE, ironman) != CpuFreshValue(DEFENSE, base) {
		t.Error("a fresh Ironman is worth the same as a plain player")
	}
}

// The captain is the best leader among the outfield starters still on the pitch (cpu-team-management
// "CPU captain"): leadership first, then age, then the lowest id.
func TestAiCaptain_HighestLeadership(t *testing.T) {
	young := fieldPlayer(2, 50, 90, 22)
	young.Leadership = 90
	veteran := fieldPlayer(3, 50, 90, 36)
	veteran.Leadership = 60
	twin := fieldPlayer(4, 50, 90, 36)
	twin.Leadership = 60
	squad := []*Player{keeperPlayer(1, 80, 90, 40), young, veteran, twin}
	positions := []LineupPosition{{PlayerId: 1, Position: GOALKEEPER}, {PlayerId: 2, Position: DEFENSE}, {PlayerId: 3, Position: MIDFIELD}, {PlayerId: 4, Position: STRIKER}}
	if got := AiCaptain(squad, positions, nil); got == nil || *got != 2 {
		t.Errorf("captain %v, want the 22-year-old leader 2", got)
	}
	off := []LineupSubstitution{{PlayerOutId: 2, PlayerInId: 9, Minute: 70}}
	if got := AiCaptain(squad, positions, off); got == nil || *got != 3 {
		t.Errorf("captain %v with the leader due off, want the older of the two equal leaders, lowest id 3", got)
	}
	allOff := []LineupSubstitution{{PlayerOutId: 2, PlayerInId: 7}, {PlayerOutId: 3, PlayerInId: 8}, {PlayerOutId: 4, PlayerInId: 9}}
	if got := AiCaptain(squad, positions, allOff); got == nil || *got != 2 {
		t.Errorf("captain %v with every outfielder due off, want the best leader 2", got)
	}
}

// A squad whose leadership is unknown (0 for everybody) keeps the old rule: the oldest.
func TestAiCaptain_WithoutLeadershipFallsBackToAge(t *testing.T) {
	squad := []*Player{keeperPlayer(1, 80, 90, 40), fieldPlayer(2, 50, 90, 24), fieldPlayer(3, 50, 90, 33)}
	positions := []LineupPosition{{PlayerId: 1, Position: GOALKEEPER}, {PlayerId: 2, Position: DEFENSE}, {PlayerId: 3, Position: STRIKER}}
	if got := AiCaptain(squad, positions, nil); got == nil || *got != 3 {
		t.Errorf("captain %v, want the oldest, 3", got)
	}
}

// A signing who would start and lead better than anyone in the XI scores a leadership bonus, scaled
// by how far he tops them; one who would not start, or leads worse, scores none.
func TestScoreTarget_LeadershipBonus(t *testing.T) {
	squad := settledSquad()
	for _, p := range squad {
		p.Leadership = 40
	}
	profile := AiTransferProfileFor(AiLevelDirector)
	leader := midfielderAged(70, 95, 27)
	leader.Leadership = 90
	follower := midfielderAged(71, 95, 27)
	follower.Leadership = 20
	bench := midfielderAged(72, 30, 27)
	bench.Leadership = 99

	l := ScoreTarget(profile, scoreContext(squad, leader), newRng(1))
	f := ScoreTarget(profile, scoreContext(squad, follower), newRng(1))
	b := ScoreTarget(profile, scoreContext(squad, bench), newRng(1))
	if want := leadershipBonusWeight * 50 / LeadershipMax; l.Leadership < want-1e-9 || l.Leadership > want+1e-9 {
		t.Errorf("a 90 leader over a 40 captain scores %.3f, want %.3f", l.Leadership, want)
	}
	if f.Leadership != 0 || b.Leadership != 0 {
		t.Errorf("a worse leader scores %.3f and a bench player %.3f, want 0 and 0", f.Leadership, b.Leadership)
	}
	if l.Total <= f.Total {
		t.Errorf("the leader's total %.3f should beat the follower's %.3f of equal skills", l.Total, f.Total)
	}
}

// The market search ranks players with the expression of their CPU value: it names the experience
// and, for each slot, the specialties that move it.
func TestCpuPositionSkillSQL_NamesTheAbilities(t *testing.T) {
	for _, position := range CorePositions {
		expr, ok := cpuPositionSkillSQL[position]
		if !ok {
			t.Fatalf("no CPU market expression for core position %d", position)
		}
		if !strings.Contains(expr, "p.experience_xp") {
			t.Errorf("position %d: %q does not use experience", position, expr)
		}
	}
	if !strings.Contains(cpuPositionSkillSQL[STRIKER], "WHEN 2 THEN 7") {
		t.Errorf("the striker expression %q should give a Dribbler 7 points", cpuPositionSkillSQL[STRIKER])
	}
	if strings.Contains(cpuPositionSkillSQL[GOALKEEPER], "WHEN 2 THEN") {
		t.Errorf("the goalkeeper expression %q should give no specialty points for shots", cpuPositionSkillSQL[GOALKEEPER])
	}
}

// A CPU team's XI takes the specialist over the plain player of the same skills, and the veteran
// over the rookie, through the whole planner (formation ranking included).
func TestPlanAiMatchLineup_FieldsSpecialistAndVeteran(t *testing.T) {
	squad := aiSquad(70, 90) // ids 2-11 and the bench 13-18 all at 70: ten starters, six equal reserves
	dribbler, veteran := squad[12], squad[13]
	dribbler.Specialty = SpecialtyDribbler
	veteran.Experience = 90
	for _, level := range []int{AiLevelManager, AiLevelDirector} {
		plan := PlanAiMatchLineup(squad, nil, nil, level, false, seeded())
		starts := map[int64]bool{}
		for _, p := range plan.Positions {
			starts[p.PlayerId] = true
		}
		if !starts[veteran.Id] {
			t.Errorf("level %d: the veteran %d of equal skills is not in the XI", level, veteran.Id)
		}
		if !starts[dribbler.Id] {
			t.Errorf("level %d: the Dribbler %d of equal skills is not in the XI", level, dribbler.Id)
		}
	}
}
