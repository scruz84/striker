package engine

import (
	"math/rand"
	"testing"

	"github.com/scruz84/striker/common"
)

// four defenders and a striker; player 1 carries the specialty under test.
func pickFixture(s common.Specialty) (*map[int][]int64, *map[int64]common.Player) {
	byPosition := map[int][]int64{common.DEFENSE: {1, 2, 3, 4}, common.STRIKER: {5}}
	players := map[int64]common.Player{1: {Id: 1, Specialty: s}, 2: {Id: 2}, 3: {Id: 3}, 4: {Id: 4}, 5: {Id: 5}}
	return &byPosition, &players
}

func pickShares(weightOf func(*map[int64]common.Player) func(int64) float64, s common.Specialty) (target, defenders float64) {
	byPosition, players := pickFixture(s)
	r := rand.New(rand.NewSource(11))
	const n = 300000
	hits, inDefence := 0, 0
	for i := 0; i < n; i++ {
		id, position := pickOutfieldPlayerWeighted(r, byPosition, weightOf(players))
		if id == 1 {
			hits++
		}
		if position == common.DEFENSE {
			inDefence++
		}
	}
	return float64(hits) / n, float64(inDefence) / n
}

// An Enforcer is picked with weight 1.6 against 1 for each of the three other defenders: 1.6 / 4.6.
func TestCardDraw_EnforcerIsPickedMoreOften(t *testing.T) {
	target, defenders := pickShares(cardWeight, common.SpecialtyEnforcer)
	if want := 0.5 * 1.6 / 4.6; !within(target, want, 0.005) {
		t.Errorf("Enforcer share %.4f, want %.4f", target, want)
	}
	// The defence as a whole keeps its half of the cards.
	if !within(defenders, 0.5, 0.005) {
		t.Errorf("defence share %.4f, want 0.5", defenders)
	}
}

func TestCardDraw_OtherSpecialtiesAreNotWeighted(t *testing.T) {
	target, _ := pickShares(cardWeight, common.SpecialtyDribbler)
	if !within(target, 0.5*0.25, 0.005) {
		t.Errorf("share %.4f, want 0.125", target)
	}
}

// An Ironman is picked with weight 0.3 against 1 for each of the three other defenders: 0.3 / 3.3.
func TestInjuryDraw_IronmanIsPickedLessOften(t *testing.T) {
	target, defenders := pickShares(injuryWeight, common.SpecialtyIronman)
	if want := 0.5 * 0.3 / 3.3; !within(target, want, 0.005) {
		t.Errorf("Ironman share %.4f, want %.4f", target, want)
	}
	if !within(defenders, 0.5, 0.005) {
		t.Errorf("defence share %.4f, want 0.5", defenders)
	}
}

// With nobody weighted the draw is the one it always was, number for number.
func TestPickOutfieldPlayerWeighted_UnweightedSquadDrawsAsBefore(t *testing.T) {
	byPosition, players := pickFixture(common.SpecialtyNone)
	a, b := rand.New(rand.NewSource(21)), rand.New(rand.NewSource(21))
	for i := 0; i < 2000; i++ {
		idA, posA := pickOutfieldPlayer(a, byPosition)
		idB, posB := pickOutfieldPlayerWeighted(b, byPosition, cardWeight(players))
		if idA != idB || posA != posB {
			t.Fatalf("draw %d differs: %d/%d vs %d/%d", i, idA, posA, idB, posB)
		}
	}
}

func TestInjuryMatches_IronmanIsOutOneMatchLessButNeverUnderOne(t *testing.T) {
	cases := []struct {
		rolled    int
		specialty common.Specialty
		want      int
	}{
		{3, common.SpecialtyIronman, 2},
		{1, common.SpecialtyIronman, 1},
		{5, common.SpecialtyIronman, 4},
		{3, common.SpecialtyNone, 3},
		{1, common.SpecialtyEnforcer, 1},
	}
	for _, c := range cases {
		if got := injuryMatches(c.rolled, c.specialty); got != c.want {
			t.Errorf("rolled %d specialty %d: %d matches, want %d", c.rolled, c.specialty, got, c.want)
		}
	}
}

// Through InjurySimulation itself: a lone Ironman outfielder is out for 1 to 4 matches, never 5.
func TestInjurySimulation_IronmanMissesAtMostFourMatches(t *testing.T) {
	players := map[int64]common.Player{1: {Id: 1}, 2: {Id: 2, Specialty: common.SpecialtyIronman}}
	cache := &setPieceTestCache{values: map[string]string{PlayerNameKey + "2": "Iron Man", PlayerNameKey + "1": "Plain Player"}}
	dbCtx := &common.DatabaseContext{ObjectCache: cache}
	seen := map[int]int{}
	r := rand.New(rand.NewSource(31))
	for seenTotal(seen) < 400 {
		// Each try has its own pitch: an injury removes the player from his position group. The away
		// side has no injured-prone outfielder in it that this test counts (only player 2's matches are).
		home := map[int][]int64{common.GOALKEEPER: {1}, common.STRIKER: {2}}
		away := map[int][]int64{common.GOALKEEPER: {1}, common.STRIKER: {1}}
		match, _ := injuryMatch(home, players)
		match.AwayPlayersByPosition = &away
		match.AwayPlayers = &players
		for i := 0; i < 5000 && len(match.PendingUnavailabilities) == 0; i++ {
			InjurySimulation{r: r}.Apply(dbCtx, match)
		}
		for _, u := range match.PendingUnavailabilities {
			if u.PlayerId == 2 {
				seen[u.Matches]++
			}
		}
	}
	if seen[5] != 0 || seen[0] != 0 {
		t.Fatalf("an Ironman's injuries lasted %v matches, want only 1 to 4", seen)
	}
	if seen[1] == 0 || seen[4] == 0 {
		t.Fatalf("expected both 1 and 4 matches to occur, got %v", seen)
	}
}

func seenTotal(m map[int]int) int {
	total := 0
	for _, n := range m {
		total += n
	}
	return total
}
