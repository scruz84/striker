package engine

import (
	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
)

// experiencePointsOfMatch is the experience each player who featured earns (openspec player-experience
// "Points from matches played"): min(minutes, 90) / 90 x the weight of the fixture's competition. A
// player's minutes are the sum over the positions he played; one who did not play earns nothing.
func experiencePointsOfMatch(competition int, homeMinutes, awayMinutes map[int64]map[int]int) map[int64]float64 {
	points := make(map[int64]float64)
	for _, side := range []map[int64]map[int]int{homeMinutes, awayMinutes} {
		for playerId, byPosition := range side {
			if p := common.ExperiencePointsFor(competition, minutesPlayedSoFar(byPosition)); p > 0 {
				points[playerId] += p
			}
		}
	}
	return points
}

// applyExperienceAfterMatch adds the points of a played fixture to every player who featured. It runs from
// applyPostMatchEffects, so only after the live replay has finished, and once per match: the post-match
// record is claimed by whoever deletes it. A fixture settled by default never gets here (its payload skips
// the progression steps).
func applyExperienceAfterMatch(dbCtx *common.DatabaseContext, kind string, matchId int64, match *common.MatchSimulation) {
	competition, err := common.GetFixtureCompetition(dbCtx, kind, matchId)
	if err != nil {
		log.Errorf("error reading the competition of %s %d for the experience of its players: %s", kind, matchId, err)
		return
	}
	points := experiencePointsOfMatch(competition, match.HomeMinutesByPosition, match.AwayMinutesByPosition)
	if err := common.AddExperiencePoints(dbCtx, points); err != nil {
		log.Errorf("error adding the experience of %s %d: %s", kind, matchId, err)
	}
}
