package engine

import (
	"math"
	"testing"

	"github.com/scruz84/striker/common"
)

// The slot-value points the CPU gives an attacking specialty (common.SpecialtyAttackPoints) are the
// expected-goals projection's own worth of it: for a striker of a 4-4-2 playing an even match, the
// goal difference a specialty adds divided by what one point of his slot value adds (measured by
// raising all his skills by 5), within a quarter. A set-piece specialist is not in the open-play
// projection, so his figure is derived in common.SetPiecePoints' comment instead.
func TestSpecialtyPointsMatchProjection(t *testing.T) {
	home, away := evenSquad(1), evenSquad(101)
	lineupMap := common.SelectBestLineupForFormation(home, common.FormationBalanced)
	var striker *common.Player
	for _, p := range home {
		if p.Id == lineupMap[common.STRIKER][0] {
			striker = p
		}
	}
	awayLineup := lineupFor(2, common.FormationBalanced, common.SelectBestLineupForFormation(away, common.FormationBalanced))
	diff := func() float64 {
		xg := ProjectExpectedGoals(ZoneDuelSide{Squad: home, Lineup: lineupFor(1, common.FormationBalanced, lineupMap)},
			ZoneDuelSide{Squad: away, Lineup: awayLineup}, 1, true)
		return xg.Own - xg.Opponent
	}
	base := diff()
	original := *striker
	striker.Defense, striker.Lateral, striker.Pass = original.Defense+5, original.Lateral+5, original.Pass+5
	striker.Midfield, striker.Dribbling, striker.Shot = original.Midfield+5, original.Dribbling+5, original.Shot+5
	perPoint := (diff() - base) / float64(common.PositionValue(common.STRIKER, *striker)-common.PositionValue(common.STRIKER, original))
	*striker = original

	for _, s := range []common.Specialty{common.SpecialtyAerial, common.SpecialtyDribbler, common.SpecialtySpeedster, common.SpecialtyMaverick} {
		striker.Specialty = s
		measured := (diff() - base) / perPoint
		striker.Specialty = common.SpecialtyNone
		want := common.SpecialtyAttackPoints(s, common.STRIKER)
		if math.Abs(measured-want) > 0.25*want {
			t.Errorf("%s: projection says %.2f slot-value points, SpecialtyAttackPoints gives %.2f", s.Key(), measured, want)
		}
	}
}
