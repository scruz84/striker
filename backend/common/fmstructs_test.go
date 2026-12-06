package common

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRedactFinancials_ZeroesRosteredPlayer(t *testing.T) {
	p := Player{TeamId: 42, Wage: 500, ContractYearsRemaining: 2}
	p.RedactFinancials()
	if p.Wage != 0 || p.ContractYearsRemaining != 0 {
		t.Fatalf("expected wage and contract to be zeroed, got wage=%d contractYearsRemaining=%d", p.Wage, p.ContractYearsRemaining)
	}
}

func TestRedactFinancials_LeavesFreeAgentUntouched(t *testing.T) {
	p := Player{TeamId: 0, Wage: 500, ContractYearsRemaining: 0}
	p.RedactFinancials()
	if p.Wage != 500 {
		t.Fatalf("expected a free agent's wage to stay visible, got %d", p.Wage)
	}
}

func fullSkillPlayer(teamId int64) Player {
	return Player{
		TeamId: teamId, GoalKeeper: 80, Defense: 70, Lateral: 60, Pass: 90, Midfield: 55,
		Dribbling: 65, Shot: 75, Specialty: SpecialtyPlaymaker, Leadership: 70, Experience: 63, ExperienceXP: 150,
	}
}

func TestRedactSkills_ZeroesRosteredUnlistedPlayerButKeepsSpecialty(t *testing.T) {
	p := fullSkillPlayer(42)
	p.RedactSkills(false)
	if p.GoalKeeper != 0 || p.Defense != 0 || p.Lateral != 0 || p.Pass != 0 || p.Midfield != 0 ||
		p.Dribbling != 0 || p.Shot != 0 {
		t.Fatalf("expected every skill to be zeroed, got %+v", p)
	}
	if p.Specialty != SpecialtyPlaymaker {
		t.Fatalf("expected the specialty to stay public, got %d", p.Specialty)
	}
	if p.Experience != 63 {
		t.Fatalf("expected the experience level to stay public, got %d", p.Experience)
	}
	if p.Leadership != 0 {
		t.Fatalf("expected the leadership of another club's player to be hidden, got %d", p.Leadership)
	}
}

func TestRedactSkills_LeavesTransferListedPlayerUntouched(t *testing.T) {
	p := fullSkillPlayer(42)
	want := p
	p.RedactSkills(true)
	if p != want {
		t.Fatalf("expected a transfer-listed player's skills to stay visible, got %+v, want %+v", p, want)
	}
}

func TestRedactSkills_LeavesFreeAgentUntouched(t *testing.T) {
	p := fullSkillPlayer(0)
	want := p
	p.RedactSkills(false)
	if p != want {
		t.Fatalf("expected a free agent's skills to stay visible, got %+v, want %+v", p, want)
	}
}

func TestAverageSkill_RoundsToNearestPoint(t *testing.T) {
	p := fullSkillPlayer(42) // 80+70+60+90+55+65+75 = 495, 495/7 = 70.71...
	if got := AverageSkill(p); got != 71 {
		t.Fatalf("expected average skill 71, got %d", got)
	}
}

func TestPlayerJSON_CarriesTheSpecialtyAndNoLegacyTraits(t *testing.T) {
	raw, err := json.Marshal(fullSkillPlayer(42))
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	if got := fields["specialty"]; got != float64(SpecialtyPlaymaker) {
		t.Errorf("specialty = %v, want %d", got, SpecialtyPlaymaker)
	}
	for _, legacy := range []string{"header", "quick", "creative", "technical"} {
		if _, ok := fields[legacy]; ok {
			t.Errorf("the legacy trait %q is still sent", legacy)
		}
	}
}

// Transfer comparables stay free of traits (openspec transfer-comparables): no specialty either.
func TestTransferComparableJSON_HasNoSpecialty(t *testing.T) {
	raw, err := json.Marshal(TransferComparable{PlayerId: 1})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "pecialty") {
		t.Errorf("a transfer comparable exposes a specialty: %s", raw)
	}
}

func TestPlayerJSON_CarriesExperienceAndLeadershipButNotThePoints(t *testing.T) {
	raw, err := json.Marshal(fullSkillPlayer(42))
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	if fields["experience"] != float64(63) || fields["leadership"] != float64(70) {
		t.Errorf("experience/leadership = %v/%v, want 63/70", fields["experience"], fields["leadership"])
	}
	for _, key := range []string{"experienceXp", "experienceXP", "experience_xp", "xp", "points"} {
		if _, ok := fields[key]; ok {
			t.Errorf("the experience points are sent as %q", key)
		}
	}
}

func TestPlayerLeadershipIsVisibleOnATransferListedAndAFreeAgent(t *testing.T) {
	listed := fullSkillPlayer(42)
	listed.RedactSkills(true)
	if listed.Leadership != 70 {
		t.Errorf("a transfer-listed player's leadership = %d, want 70", listed.Leadership)
	}
	free := fullSkillPlayer(0)
	free.RedactSkills(false)
	if free.Leadership != 70 {
		t.Errorf("a free agent's leadership = %d, want 70", free.Leadership)
	}
}

func TestNormalizeRolled_MapsTheUnrolledMarkersAndWorksOutTheLevel(t *testing.T) {
	unrolled := Player{Specialty: SpecialtyUnrolled, Leadership: -1, ExperienceXP: -1}
	unrolled.normalizeRolled()
	if unrolled.Specialty != SpecialtyNone || unrolled.Leadership != 0 || unrolled.ExperienceXP != 0 || unrolled.Experience != 0 {
		t.Errorf("an unrolled player reads as %+v, want none / 0 / 0 / 0", unrolled)
	}
	rolled := Player{Specialty: SpecialtyIronman, Leadership: 80, ExperienceXP: 150}
	rolled.normalizeRolled()
	if rolled.Specialty != SpecialtyIronman || rolled.Leadership != 80 || rolled.Experience != 63 {
		t.Errorf("a rolled player reads as %+v, want his own values and level 63", rolled)
	}
}
