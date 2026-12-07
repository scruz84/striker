package common

import (
	"math"
	"math/rand"
	"testing"
)

// randomSeniorPlayer has skills drawn like a generated senior player (doCreatePlayers).
func randomSeniorPlayer(r *rand.Rand) Player {
	sk := func() int { return SeniorSkillMin + r.Intn(SeniorSkillMax-SeniorSkillMin+1) }
	return Player{GoalKeeper: sk(), Defense: sk(), Lateral: sk(), Pass: sk(), Midfield: sk(), Dribbling: sk(), Shot: sk()}
}

func TestRollSpecialty_ShareAmongOutfieldPlayersIsThirtyPercent(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	const n = 100000
	outfield, with := 0, 0
	for i := 0; i < n; i++ {
		p := randomSeniorPlayer(r)
		_, isOutfield := bestSpecialtyFamily(p)
		s := RollSpecialty(r, p)
		if !isOutfield {
			if s != SpecialtyNone {
				t.Fatalf("a goalkeeper profile rolled specialty %d", s)
			}
			continue
		}
		outfield++
		if s != SpecialtyNone {
			with++
		}
	}
	share := float64(with) / float64(outfield)
	if math.Abs(share-SpecialtyShare) > 0.01 {
		t.Fatalf("share of outfield players with a specialty = %.3f, want %.2f ± 0.01", share, SpecialtyShare)
	}
	// A squad of 18 averages about 5: 6% of generated players have a goalkeeper profile.
	overall := float64(with) / n * 18
	if overall < 4.7 || overall > 5.5 {
		t.Fatalf("specialists per squad of 18 = %.2f, want about 5", overall)
	}
}

func TestRollSpecialty_KindFollowsTheWeightsOfTheBestSlot(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	const n = 400000
	var counts [familyCount][9]int
	var totals [familyCount]int
	for i := 0; i < n; i++ {
		p := randomSeniorPlayer(r)
		family, isOutfield := bestSpecialtyFamily(p)
		if !isOutfield {
			continue
		}
		if s := RollSpecialty(r, p); s != SpecialtyNone {
			counts[family][s]++
			totals[family]++
		}
	}
	for family := 0; family < familyCount; family++ {
		weightSum := 0
		for _, w := range specialtyWeights {
			weightSum += w[family]
		}
		for kind, w := range specialtyWeights {
			want := float64(w[family]) / float64(weightSum)
			got := float64(counts[family][kind+1]) / float64(totals[family])
			if math.Abs(got-want) > 0.02 {
				t.Errorf("family %d specialty %d: share %.3f, want %.3f ± 0.02", family, kind+1, got, want)
			}
			if w[family] == 0 && counts[family][kind+1] != 0 {
				t.Errorf("family %d rolled specialty %d, whose weight is 0", family, kind+1)
			}
		}
	}
}

func TestRollSpecialty_GoalkeeperProfileNeverRolls(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	keeper := Player{GoalKeeper: 80, Defense: 30, Lateral: 30, Pass: 30, Midfield: 30, Dribbling: 30, Shot: 30}
	for i := 0; i < 5000; i++ {
		if s := RollSpecialty(r, keeper); s != SpecialtyNone {
			t.Fatalf("a keeper rolled specialty %d", s)
		}
	}
}

func TestBestSpecialtyFamily_KeeperMarginBoundary(t *testing.T) {
	// A striker-like player: Shot 60 and Dribbling 60 give the striker slot a value of 55, the best outfield one.
	base := Player{Defense: 30, Lateral: 30, Pass: 30, Midfield: 30, Dribbling: 60, Shot: 60}
	best := 0
	for _, slot := range specialtySlots {
		if v := PositionValue(slot, base); v > best {
			best = v
		}
	}
	base.GoalKeeper = best + KeeperProfileMargin - 1
	if _, outfield := bestSpecialtyFamily(base); !outfield {
		t.Fatalf("GoalKeeper %d (margin %d under) was taken for a keeper", base.GoalKeeper, 1)
	}
	base.GoalKeeper = best + KeeperProfileMargin
	if _, outfield := bestSpecialtyFamily(base); outfield {
		t.Fatalf("GoalKeeper %d (margin %d) was not taken for a keeper", base.GoalKeeper, KeeperProfileMargin)
	}
}

func TestSpecialty_ValidKeyAndNormalize(t *testing.T) {
	if SpecialtyUnrolled.Valid() || Specialty(9).Valid() {
		t.Fatal("-1 and 9 must not be valid specialties")
	}
	for s := SpecialtyAerial; s <= SpecialtySetPiece; s++ {
		if !s.Valid() || s.Key() == "" {
			t.Errorf("specialty %d: valid=%v key=%q", s, s.Valid(), s.Key())
		}
	}
	if SpecialtyNone.Key() != "" {
		t.Error("none has no key")
	}
	p := Player{Specialty: SpecialtyUnrolled}
	p.normalizeSpecialty()
	if p.Specialty != SpecialtyNone {
		t.Errorf("an unrolled player reads as %d, want none", p.Specialty)
	}
	p = Player{Specialty: SpecialtyIronman}
	p.normalizeSpecialty()
	if p.Specialty != SpecialtyIronman {
		t.Errorf("a rolled specialty changed to %d", p.Specialty)
	}
}

func TestFatigueMultiplierForPlayer_SpeedsterAndIronman(t *testing.T) {
	// Stamina 0 after 90 minutes in a Balanced side: 30% off, 37.5% for a Speedster, 18% for an Ironman.
	cases := []struct {
		s    Specialty
		want float64
	}{{SpecialtyNone, 0.70}, {SpecialtySpeedster, 0.625}, {SpecialtyIronman, 0.82}}
	for _, c := range cases {
		got := FatigueMultiplierForPlayer(Player{Stamina: 0, Specialty: c.s}, 90, FatigueMaxPenalty)
		if math.Abs(got-c.want) > 1e-9 {
			t.Errorf("specialty %d: multiplier %.4f, want %.4f", c.s, got, c.want)
		}
	}
}

func TestPlaymakerMentalityFactor(t *testing.T) {
	if PlaymakerMentalityFactor(MENTALITY_ATTACKING) != 1.25 || PlaymakerMentalityFactor(MENTALITY_BALANCED) != 1 || PlaymakerMentalityFactor(MENTALITY_DEFENSIVE) != 0.5 {
		t.Fatal("playmaker mentality factors must be 1.25, 1 and 0.5")
	}
}

func TestAiSubstitutionGain_ReadsTheSpecialtyFatigue(t *testing.T) {
	bench := &Player{Stamina: 80, Defense: 55, Shot: 55, Dribbling: 55, Pass: 55}
	plain := &Player{Stamina: 30, Defense: 60, Shot: 60, Dribbling: 60, Pass: 60}
	speedster := &Player{Stamina: 30, Defense: 60, Shot: 60, Dribbling: 60, Pass: 60, Specialty: SpecialtySpeedster}
	ironman := &Player{Stamina: 30, Defense: 60, Shot: 60, Dribbling: 60, Pass: 60, Specialty: SpecialtyIronman}
	// A defender, whose shots are rare, so a Speedster's breakaways (worth points at the striker slots)
	// do not hide what is measured here: the fatigue.
	gain := func(p *Player) float64 { return aiSubstitutionGain(aiStarter{player: p, position: DEFENSE}, bench, 60) }
	if !(gain(speedster) > gain(plain) && gain(plain) > gain(ironman)) {
		t.Fatalf("the planner should want to take off a tired Speedster more than a plain player and an Ironman least, gains %.1f / %.1f / %.1f",
			gain(speedster), gain(plain), gain(ironman))
	}
}
