package engine

import (
	"math"
	"testing"

	"github.com/scruz84/striker/common"
)

// uniformXI is formation's XI with every player at skill in all seven skills and at stamina, ids
// from firstId on.
func uniformXI(formation int, firstId int64, skill int, stamina int) ZoneDuelSide {
	side := referenceSide(formation, skill)
	for i, p := range side.Squad {
		id := firstId + int64(i)
		p.Id, p.Stamina = id, stamina
		side.Lineup.Positions[i].PlayerId = id
	}
	return side
}

// playerAt is the squad player in the lineup's index-th slot of position.
func playerAt(side ZoneDuelSide, position int, index int) *common.Player {
	for _, lp := range side.Lineup.Positions {
		if lp.Position != position {
			continue
		}
		if index > 0 {
			index--
			continue
		}
		for _, p := range side.Squad {
			if p.Id == lp.PlayerId {
				return p
			}
		}
	}
	return nil
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func nearRating(t *testing.T, name string, got float64, want float64) {
	t.Helper()
	if math.Abs(got-want) > 0.05 {
		t.Fatalf("%s = %.3f, want %.1f", name, got, want)
	}
}

func TestRateLineup_ReferenceXIRatesItsOwnLevel(t *testing.T) {
	side := uniformXI(common.FormationBalanced, 1, 70, 70)
	got := RateLineup(side.Lineup, side.Squad, common.MENTALITY_BALANCED, 1)
	nearRating(t, "overall", got.Overall, 70)
}

func TestRateLineup_StrongerPlayerRaisesTheOverall(t *testing.T) {
	side := uniformXI(common.FormationBalanced, 1, 70, 70)
	star := playerAt(side, common.MIDFIELD, 0)
	star.GoalKeeper, star.Defense, star.Lateral, star.Pass, star.Midfield, star.Dribbling, star.Shot, star.Stamina = 90, 90, 90, 90, 90, 90, 90, 90
	got := RateLineup(side.Lineup, side.Squad, common.MENTALITY_BALANCED, 1)
	if round1(got.Overall) <= 70 {
		t.Fatalf("overall = %.3f, want above 70.0", got.Overall)
	}
}

func TestRateLineup_CappedAtTheTopAndBottom(t *testing.T) {
	top := uniformXI(common.FormationBalanced, 1, 99, 99)
	if got := RateLineup(top.Lineup, top.Squad, common.MENTALITY_ATTACKING, 1.11); got.Overall != 99 {
		t.Fatalf("an XI beating the 99s rates %.3f, want 99", got.Overall)
	}
	empty := &common.Lineup{Formation: common.FormationBalanced}
	if got := RateLineup(empty, nil, common.MENTALITY_BALANCED, 1); got.Overall != 0 || got.Goalkeeper != 0 {
		t.Fatalf("an empty XI rates %+v, want 0", got)
	}
}

func TestRateLineup_UniformXIRatesItsLevelInEveryZone(t *testing.T) {
	side := uniformXI(common.FormationFourThreeThree, 1, 60, 99)
	got := RateLineup(side.Lineup, side.Squad, common.MENTALITY_BALANCED, 1)
	nearRating(t, "goalkeeper", got.Goalkeeper, 60)
	nearRating(t, "defense", got.Defense, 60)
	nearRating(t, "midfield", got.Midfield, 60)
	nearRating(t, "attack", got.Attack, 60)
	for name, z := range zoneMap(got.Zones) {
		if z == nil {
			t.Fatalf("zone %s is nil", name)
		}
		nearRating(t, name, *z, 60)
	}
}

func TestRateLineup_MentalityScalesTheZonesAsInTheMatch(t *testing.T) {
	side := uniformXI(common.FormationFourThreeThree, 1, 60, 99)
	got := RateLineup(side.Lineup, side.Squad, common.MENTALITY_ATTACKING, 1)
	nearRating(t, "attack", got.Attack, 64.8)
	nearRating(t, "defense", got.Defense, 55.2)
	nearRating(t, "midfield", got.Midfield, 60)
	nearRating(t, "left attack", *got.Zones.LeftAttack, 64.8)
	nearRating(t, "right defense", *got.Zones.RightDefense, 55.2)

	defensive := RateLineup(side.Lineup, side.Squad, common.MENTALITY_DEFENSIVE, 1)
	if defensive.Defense <= got.Defense || defensive.Attack >= got.Attack {
		t.Fatalf("Defensive should raise Defense and lower Attack: %+v vs %+v", defensive, got)
	}
}

func TestRateLineup_HomeAdvantageScalesEveryZone(t *testing.T) {
	side := uniformXI(common.FormationFourThreeThree, 1, 60, 99)
	neutral := RateLineup(side.Lineup, side.Squad, common.MENTALITY_BALANCED, 1)
	home := RateLineup(side.Lineup, side.Squad, common.MENTALITY_BALANCED, 1.075)
	nearRating(t, "home midfield", home.Midfield, 64.5)
	nearRating(t, "home left defense", *home.Zones.LeftDefense, 64.5)
	if home.Overall <= neutral.Overall {
		t.Fatalf("home overall %.3f should beat neutral %.3f", home.Overall, neutral.Overall)
	}
	if home.Goalkeeper != neutral.Goalkeeper {
		t.Fatal("home advantage must not touch the keeper")
	}
}

func TestRateLineup_LowStaminaLowersTheRating(t *testing.T) {
	fresh := uniformXI(common.FormationBalanced, 1, 70, 99)
	tired := uniformXI(common.FormationBalanced, 1, 70, 99)
	playerAt(tired, common.MIDFIELD, 0).Stamina = 40
	a := RateLineup(fresh.Lineup, fresh.Squad, common.MENTALITY_BALANCED, 1)
	b := RateLineup(tired.Lineup, tired.Squad, common.MENTALITY_BALANCED, 1)
	if b.Overall >= a.Overall || b.Midfield >= a.Midfield {
		t.Fatalf("a stamina-40 midfielder should rate lower: %+v vs %+v", b, a)
	}
}

func TestRateLineup_WeakLeftBackHitsTheLeftFlankMost(t *testing.T) {
	side := uniformXI(common.FormationFourThreeThree, 1, 60, 99)
	lb := playerAt(side, common.LATERAL_DEFENSE_LEFT, 0)
	lb.GoalKeeper, lb.Defense, lb.Lateral, lb.Pass, lb.Midfield, lb.Dribbling, lb.Shot = 30, 30, 30, 30, 30, 30, 30
	got := RateLineup(side.Lineup, side.Squad, common.MENTALITY_BALANCED, 1)
	if round1(got.Defense) >= 60 || round1(got.Midfield) >= 60 {
		t.Fatalf("Defense %.3f and Midfield %.3f should drop below 60", got.Defense, got.Midfield)
	}
	nearRating(t, "attack", got.Attack, 60)
	// In a 4-3-3 the full-back is the whole left flank's defense and midfield, so those two zones
	// take the hit; every other zone stays above both.
	lowest := math.Max(*got.Zones.LeftDefense, *got.Zones.LeftMidfield)
	for name, z := range zoneMap(got.Zones) {
		if name != "leftDefense" && name != "leftMidfield" && *z <= lowest {
			t.Fatalf("zone %s (%.2f) dropped as far as the left flank (%.2f)", name, *z, lowest)
		}
	}
}

func TestRateLineup_EnforcersRaiseTheCentralMidfield(t *testing.T) {
	plain := uniformXI(common.FormationFourThreeThree, 1, 60, 99)
	enforcers := uniformXI(common.FormationFourThreeThree, 1, 60, 99)
	for i := 0; i < 3; i++ {
		playerAt(enforcers, common.MIDFIELD, i).Specialty = common.SpecialtyEnforcer
	}
	a := RateLineup(plain.Lineup, plain.Squad, common.MENTALITY_BALANCED, 1)
	b := RateLineup(enforcers.Lineup, enforcers.Squad, common.MENTALITY_BALANCED, 1)
	if *b.Zones.Midfield <= *a.Zones.Midfield {
		t.Fatalf("Enforcers' central midfield %.2f should beat %.2f", *b.Zones.Midfield, *a.Zones.Midfield)
	}
}

func TestRateLineup_EmptySlotAndNoKeeper(t *testing.T) {
	full := uniformXI(common.FormationBalanced, 1, 70, 70)
	short := uniformXI(common.FormationBalanced, 1, 70, 70)
	positions := short.Lineup.Positions[:0]
	removedStriker, removedKeeper := false, false
	for _, p := range short.Lineup.Positions {
		if p.Position == common.STRIKER && !removedStriker {
			removedStriker = true
			continue
		}
		positions = append(positions, p)
	}
	short.Lineup.Positions = positions
	a := RateLineup(full.Lineup, full.Squad, common.MENTALITY_BALANCED, 1)
	b := RateLineup(short.Lineup, short.Squad, common.MENTALITY_BALANCED, 1)
	if b.Overall >= a.Overall {
		t.Fatalf("ten men %.3f should rate below eleven %.3f", b.Overall, a.Overall)
	}

	noKeeper := uniformXI(common.FormationBalanced, 1, 70, 70)
	positions = noKeeper.Lineup.Positions[:0]
	for _, p := range noKeeper.Lineup.Positions {
		if p.Position == common.GOALKEEPER {
			removedKeeper = true
			continue
		}
		positions = append(positions, p)
	}
	noKeeper.Lineup.Positions = positions
	if !removedKeeper {
		t.Fatal("no keeper to remove")
	}
	if got := RateLineup(noKeeper.Lineup, noKeeper.Squad, common.MENTALITY_BALANCED, 1); got.Goalkeeper != 0 {
		t.Fatalf("goalkeeper = %.1f with no keeper, want 0", got.Goalkeeper)
	}
}

// The goal difference against the reference must never rise with the reference's level, or the
// bisection could settle on the wrong level.
func TestRateLineup_GoalDifferenceFallsAsTheReferenceRises(t *testing.T) {
	lineups := []ZoneDuelSide{
		uniformXI(common.FormationBalanced, 1, 55, 70),
		uniformXI(common.FormationFourThreeThree, 1, 80, 40),
		uniformXI(common.FormationDefensive, 1, 30, 99),
	}
	for _, own := range lineups {
		for _, mentality := range []int{common.MENTALITY_BALANCED, common.MENTALITY_ATTACKING} {
			for _, home := range []float32{1, 1.11} {
				previous := math.Inf(1)
				for level := 0; level <= LineupRatingMax; level++ {
					reference := referenceSide(common.FormationBalanced, level)
					zones := projectZones(own, reference, projectionOptions{minutesPlayed: LineupRatingMinutes, ownMentality: mentality, homeAdvantage: home, ownIsHome: true})
					xg := expectedGoalsFromZones(
						zoneSide{qua: zones.own, keeper: effectiveKeeper(zones.ownByPosition, zones.ownEffective), lineup: own.Lineup, players: zones.ownEffective, mentality: mentality},
						zoneSide{qua: zones.opponent, keeper: effectiveKeeper(zones.opponentByPosition, zones.opponentEffective), lineup: reference.Lineup, players: zones.opponentEffective},
					)
					d := xg.Own - xg.Opponent
					if d > previous+1e-9 {
						t.Fatalf("formation %d mentality %d home %.2f: difference rose from %.6f to %.6f at level %d",
							own.Lineup.Formation, mentality, home, previous, d, level)
					}
					previous = d
				}
			}
		}
	}
}

func TestExpectedGoalsFromZones_AttackingSidesOpenTheMatchUp(t *testing.T) {
	a := uniformXI(common.FormationBalanced, 1, 70, 99)
	b := uniformXI(common.FormationBalanced, 100, 70, 99)
	zones := projectZones(a, b, projectionOptions{})
	side := func(qua common.TeamQualification, s ZoneDuelSide, mentality int) zoneSide {
		return zoneSide{qua: qua, keeper: 70, lineup: s.Lineup, players: playersToMapById(&s.Squad), mentality: mentality}
	}
	balanced := expectedGoalsFromZones(side(zones.own, a, 0), side(zones.opponent, b, 0))
	open := expectedGoalsFromZones(side(zones.own, a, 1), side(zones.opponent, b, 1))
	want := (ProbChance + 2*common.MentalityChanceShift) / ProbChance
	if got := (open.Own + open.Opponent) / (balanced.Own + balanced.Opponent); math.Abs(got-want) > 1e-9 {
		t.Fatalf("two Attacking sides scale expected goals by %.6f, want %.6f", got, want)
	}
}

func zoneMap(z LineupZoneRatings) map[string]*float64 {
	return map[string]*float64{
		"leftDefense": z.LeftDefense, "defense": z.Defense, "rightDefense": z.RightDefense,
		"leftMidfield": z.LeftMidfield, "midfield": z.Midfield, "rightMidfield": z.RightMidfield,
		"leftAttack": z.LeftAttack, "attack": z.Attack, "rightAttack": z.RightAttack,
	}
}

func TestRateLineup_ExperienceRaisesTheRating(t *testing.T) {
	rookies := uniformXI(common.FormationBalanced, 1, 70, 99)
	veterans := uniformXI(common.FormationBalanced, 1, 70, 99)
	for _, p := range veterans.Squad {
		p.Experience = 99
	}
	a := RateLineup(rookies.Lineup, rookies.Squad, common.MENTALITY_BALANCED, 1)
	b := RateLineup(veterans.Lineup, veterans.Squad, common.MENTALITY_BALANCED, 1)
	if b.Overall <= a.Overall || b.Midfield <= a.Midfield {
		t.Fatalf("experienced players should rate higher: %+v vs %+v", b, a)
	}
}
