package engine

import (
	"sort"

	"github.com/scruz84/striker/common"
)

// LineupRatingMinutes is the minutes played every starter is rated at (openspec lineup-rating
// "Same inputs as the match's zone ratings"): fatigue is linear in minutes played and every zone
// formula is linear in the effective skills, so the zone ratings at mid-match equal their average
// over the 90 minutes.
const LineupRatingMinutes = 45

// LineupRatingMax is the top of the rating scale, the same 0-99 as a player's skills.
const LineupRatingMax = 99

// LineupZoneRatings is a lineup's nine zone ratings on the 0-99 scale (see RateLineup); nil for a
// zone its formation's reference rates 0.
type LineupZoneRatings struct {
	LeftDefense   *float64 `json:"leftDefense"`
	Defense       *float64 `json:"defense"`
	RightDefense  *float64 `json:"rightDefense"`
	LeftMidfield  *float64 `json:"leftMidfield"`
	Midfield      *float64 `json:"midfield"`
	RightMidfield *float64 `json:"rightMidfield"`
	LeftAttack    *float64 `json:"leftAttack"`
	Attack        *float64 `json:"attack"`
	RightAttack   *float64 `json:"rightAttack"`
}

// LineupRating is a lineup's overall rating, its four line ratings and its nine zone ratings, all
// on the 0-99 scale and unrounded (openspec lineup-rating).
type LineupRating struct {
	Overall    float64
	Goalkeeper float64
	Defense    float64
	Midfield   float64
	Attack     float64
	Zones      LineupZoneRatings
}

// RateLineup rates an XI drawn from squad as the match would field it: at LineupRatingMinutes
// played, with mentality and the home multiplier homeAdvantage (1 for neutral ground) - see
// openspec lineup-rating. The lineup is used as given (the caller applies any kickoff refill).
//
// Overall is the level s of a reference XI (referenceLineup: a Balanced 4-4-2 whose every player
// has all seven skills and stamina at s) that the lineup would draw with on expected goals: found
// by bisection over integer s, then interpolated between the two levels either side of the draw.
// Zones and lines are 99 x the lineup's zone (or sum of a line's three zones) over the same for
// its own formation filled with 99s. Pure.
func RateLineup(lineup *common.Lineup, squad []*common.Player, mentality int, homeAdvantage float32) LineupRating {
	own := ZoneDuelSide{Lineup: lineup, Squad: squad}
	diff := func(level int) float64 {
		reference := referenceSide(common.FormationBalanced, level)
		zones := projectZones(own, reference, projectionOptions{
			minutesPlayed: LineupRatingMinutes,
			ownMentality:  mentality,
			homeAdvantage: homeAdvantage,
			ownIsHome:     true,
		})
		xg := expectedGoalsFromZones(
			zoneSide{qua: zones.own, keeper: effectiveKeeper(zones.ownByPosition, zones.ownEffective), lineup: lineup, players: zones.ownEffective, mentality: mentality},
			zoneSide{qua: zones.opponent, keeper: effectiveKeeper(zones.opponentByPosition, zones.opponentEffective), lineup: reference.Lineup, players: zones.opponentEffective},
		)
		return xg.Own - xg.Opponent
	}

	rating := LineupRating{Overall: equivalentLevel(diff)}

	reference := referenceSide(referenceFormation(lineup.Formation), LineupRatingMax)
	zones := projectZones(own, reference, projectionOptions{
		minutesPlayed: LineupRatingMinutes,
		ownMentality:  mentality,
		homeAdvantage: homeAdvantage,
		ownIsHome:     true,
	})
	// The reference's own zones: stamina 99 means no fatigue, Balanced, no home advantage.
	base := projectZones(reference, reference, projectionOptions{minutesPlayed: LineupRatingMinutes}).own
	q := zones.own

	rating.Goalkeeper = clampRating(float64(effectiveKeeper(zones.ownByPosition, zones.ownEffective)))
	rating.Defense = lineRating(q.LeftDefense+q.Defense+q.RightDefense, base.LeftDefense+base.Defense+base.RightDefense)
	rating.Midfield = lineRating(q.LeftMidfield+q.Midfield+q.RightMidfield, base.LeftMidfield+base.Midfield+base.RightMidfield)
	rating.Attack = lineRating(q.LeftAttack+q.Attack+q.RightAttach, base.LeftAttack+base.Attack+base.RightAttach)
	rating.Zones = LineupZoneRatings{
		LeftDefense:   zoneRating(q.LeftDefense, base.LeftDefense),
		Defense:       zoneRating(q.Defense, base.Defense),
		RightDefense:  zoneRating(q.RightDefense, base.RightDefense),
		LeftMidfield:  zoneRating(q.LeftMidfield, base.LeftMidfield),
		Midfield:      zoneRating(q.Midfield, base.Midfield),
		RightMidfield: zoneRating(q.RightMidfield, base.RightMidfield),
		LeftAttack:    zoneRating(q.LeftAttack, base.LeftAttack),
		Attack:        zoneRating(q.Attack, base.Attack),
		RightAttack:   zoneRating(q.RightAttach, base.RightAttach),
	}
	return rating
}

// equivalentLevel is the level in [0, 99] where diff (the lineup's expected goal difference
// against the reference XI of that level, falling as the level rises) crosses 0: 99 when the
// lineup still wins against the top level, 0 when it loses against the bottom one.
func equivalentLevel(diff func(level int) float64) float64 {
	top := diff(LineupRatingMax)
	if top >= 0 {
		return LineupRatingMax
	}
	bottom := diff(0)
	if bottom <= 0 {
		return 0
	}
	lo, hi, dLo, dHi := 0, LineupRatingMax, bottom, top
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if d := diff(mid); d > 0 {
			lo, dLo = mid, d
		} else {
			hi, dHi = mid, d
		}
	}
	return float64(lo) + dLo/(dLo-dHi)
}

// referenceSide is the reference XI of a formation at a level: every slot filled by a synthetic
// player with all seven skills and stamina at level and no specialty, numbered -1, -2, ... in
// position order.
func referenceSide(formation int, level int) ZoneDuelSide {
	counts := common.FormationPositionCounts(formation)
	positions := make([]int, 0, len(counts))
	for position := range counts {
		positions = append(positions, position)
	}
	sort.Ints(positions)
	side := ZoneDuelSide{Lineup: &common.Lineup{TeamId: -1, Formation: formation}}
	id := int64(0)
	for _, position := range positions {
		for i := 0; i < counts[position]; i++ {
			id--
			side.Squad = append(side.Squad, &common.Player{
				Id: id, GoalKeeper: level, Defense: level, Lateral: level, Pass: level,
				Midfield: level, Dribbling: level, Shot: level, Stamina: level,
			})
			side.Lineup.Positions = append(side.Lineup.Positions, common.LineupPosition{PlayerId: id, Position: position})
		}
	}
	return side
}

// referenceFormation is formation, or the Balanced 4-4-2 for an unknown one.
func referenceFormation(formation int) int {
	if common.IsValidFormation(formation) {
		return formation
	}
	return common.FormationBalanced
}

// effectiveKeeper is the effective goalkeeping of the XI's keeper (0 with none), as a chance reads
// it (see processChance).
func effectiveKeeper(byPosition *map[int][]int64, effective *map[int64]common.Player) float32 {
	keepers := (*byPosition)[common.GOALKEEPER]
	if len(keepers) == 0 {
		return 0
	}
	return float32((*effective)[keepers[0]].GoalKeeper)
}

// lineRating is 99 x value / reference, capped to [0, 99]; 0 when the reference is 0.
func lineRating(value float32, reference float32) float64 {
	if reference <= 0 {
		return 0
	}
	return clampRating(LineupRatingMax * float64(value) / float64(reference))
}

// zoneRating is lineRating for one zone, nil when its reference zone is 0.
func zoneRating(value float32, reference float32) *float64 {
	if reference <= 0 {
		return nil
	}
	r := lineRating(value, reference)
	return &r
}

func clampRating(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > LineupRatingMax {
		return LineupRatingMax
	}
	return v
}
