package common

import "math"

// Player leadership (openspec/specs/player-leadership): a figure from 1 to 99 rolled once when a player
// is created and never changed after. Its one effect in a match is through the captain: it sets how
// likely his calming effect is to cancel a team-mate's card.

const (
	LeadershipMin = 1
	LeadershipMax = 99
)

// RollLeadership rolls a new player's leadership: the rounded mean of three uniform draws from 1 to 99,
// so the mean is 50, the spread about 16.5 and only about 5% of players reach 77.
func RollLeadership(r GameRand) int {
	sum := 0
	for i := 0; i < 3; i++ {
		sum += LeadershipMin + r.Intn(LeadershipMax-LeadershipMin+1)
	}
	return int(math.Round(float64(sum) / 3))
}

// Captain's calming effect: the chance that a card drawn for a team-mate of the on-pitch captain is
// cancelled is CaptainCardCancelBase + CaptainCardCancelSpread x his leadership / 99 - 10% at 50, 18% at 99.
const (
	CaptainCardCancelBase   = 0.02
	CaptainCardCancelSpread = 0.16
)

// CaptainCardCancelChance is that chance for a captain of leadership. A leadership of 0 (not visible or
// not rolled yet) gives the base.
func CaptainCardCancelChance(leadership int) float64 {
	if leadership < 0 {
		leadership = 0
	}
	if leadership > LeadershipMax {
		leadership = LeadershipMax
	}
	return CaptainCardCancelBase + CaptainCardCancelSpread*float64(leadership)/LeadershipMax
}
