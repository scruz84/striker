package engine

import (
	"math/rand"
	"testing"

	"github.com/scruz84/striker/common"
)

// specialistMatch is the set-piece fixture with home player 2 turned into a Set-piece specialist of
// Shot 60 and Pass 60, against the striker (3) with Shot 65.
func specialistMatch() (*common.MatchSimulation, *common.DatabaseContext) {
	match, dbCtx := newSetPieceTestMatch()
	home := *match.EffectiveHomePlayers
	home[2] = common.Player{Shot: 60, Pass: 60, Specialty: common.SpecialtySetPiece}
	home[3] = common.Player{Shot: 65, Pass: 40}
	home[4] = common.Player{Shot: 10, Pass: 10}
	return match, dbCtx
}

func TestSetPieceBonus(t *testing.T) {
	specialist := common.Player{Specialty: common.SpecialtySetPiece}
	if got := setPieceBonus(specialist, common.SET_PIECE_PENALTY); got != 0.05 {
		t.Errorf("penalty bonus %v, want 0.05", got)
	}
	if got := setPieceBonus(specialist, common.SET_PIECE_DIRECT_FREE_KICK); got != 0.04 {
		t.Errorf("free-kick bonus %v, want 0.04", got)
	}
	if got := setPieceBonus(common.Player{Specialty: common.SpecialtyMaverick}, common.SET_PIECE_PENALTY); got != 0 {
		t.Errorf("another specialty got a set-piece bonus of %v", got)
	}
}

func TestSetPieceBonusIsAddedBeforeTheBounds(t *testing.T) {
	// Even Shot and GoalKeeper: 78% + 5 points = 83%; a taker already at the 92% cap stays there.
	if got := penaltyConversionProbabilityWithBonus(50, 50, 0.05); !within(float64(got), 0.83, 1e-4) {
		t.Errorf("penalty %v, want 0.83", got)
	}
	if got := penaltyConversionProbabilityWithBonus(99, 0, 0.05); got != PenaltyConversionMax {
		t.Errorf("penalty at the cap %v, want %v", got, PenaltyConversionMax)
	}
	// Free kick: 6% + 4 points = 10%.
	if got := freeKickConversionProbabilityWithBonus(40, 40, 0.04); !within(float64(got), 0.10, 1e-4) {
		t.Errorf("free kick %v, want 0.10", got)
	}
	if got := freeKickConversionProbabilityWithBonus(99, 0, 0.04); got != FreeKickConversionMax {
		t.Errorf("free kick at the cap %v, want %v", got, FreeKickConversionMax)
	}
}

// No taker named: the specialist (Shot 60, scored 70) takes it over a Shot 65 teammate.
func TestProcessSetPiece_AutomaticPenaltyTakerPrefersTheSpecialist(t *testing.T) {
	match, dbCtx := specialistMatch()
	processSetPiece(ScorerSimulation{r: rand.New(rand.NewSource(1))}, dbCtx, match, match.Home, common.SET_PIECE_PENALTY)
	if got := (*match.Events)[0].TeamOwnerPlayers[0]; got != 2 {
		t.Fatalf("penalty taken by %d, want the specialist 2", got)
	}
}

// A better shooter still takes it when the specialist's pick score does not beat him: Shot 60 + 10 < Shot 75.
func TestProcessSetPiece_AutomaticTakerStillNeedsToBeCloseInSkill(t *testing.T) {
	match, dbCtx := specialistMatch()
	(*match.EffectiveHomePlayers)[3] = common.Player{Shot: 75, Pass: 40}
	processSetPiece(ScorerSimulation{r: rand.New(rand.NewSource(1))}, dbCtx, match, match.Home, common.SET_PIECE_PENALTY)
	if got := (*match.Events)[0].TeamOwnerPlayers[0]; got != 3 {
		t.Fatalf("penalty taken by %d, want the Shot 75 striker 3", got)
	}
}

// A named taker on the pitch takes it and no bonus applies to him.
func TestProcessSetPiece_NamedTakerKeepsTheKickAndGetsNoBonus(t *testing.T) {
	match, dbCtx := specialistMatch()
	withHomeRoles(match, common.LineupRoles{PenaltyTakerId: id(3)})
	s := ScorerSimulation{r: rand.New(rand.NewSource(1))}
	const n = 6000
	goals := 0
	for i := 0; i < n; i++ {
		processSetPiece(s, dbCtx, match, match.Home, common.SET_PIECE_PENALTY)
	}
	for _, e := range *match.Events {
		if e.TeamOwnerPlayers[0] != 3 {
			t.Fatalf("penalty taken by %d, want the named taker 3", e.TeamOwnerPlayers[0])
		}
		if e.EventType == common.GOAL {
			goals++
		}
	}
	want := float64(penaltyConversionProbability(65, 50))
	if got := float64(goals) / n; !within(got, want, 0.02) {
		t.Errorf("conversion %.3f, want about %.3f without a bonus", got, want)
	}
}

func TestProcessSetPiece_SpecialistScoresMoreThanThePlainTaker(t *testing.T) {
	const n = 8000
	rate := func(specialty common.Specialty) float64 {
		match, dbCtx := specialistMatch()
		(*match.EffectiveHomePlayers)[2] = common.Player{Shot: 60, Pass: 60, Specialty: specialty}
		withHomeRoles(match, common.LineupRoles{PenaltyTakerId: id(2)})
		s := ScorerSimulation{r: rand.New(rand.NewSource(5))}
		for i := 0; i < n; i++ {
			processSetPiece(s, dbCtx, match, match.Home, common.SET_PIECE_PENALTY)
		}
		return float64(match.HomeGoals) / n
	}
	plain, specialist := rate(common.SpecialtyNone), rate(common.SpecialtySetPiece)
	if diff := specialist - plain; !within(diff, 0.05, 0.02) {
		t.Errorf("specialist %.3f vs plain %.3f: difference %.3f, want about 0.05", specialist, plain, diff)
	}
}
