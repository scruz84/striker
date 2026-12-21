package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
)

// BestLineupRequest asks for the caller's best XI in one formation, for a fixture or a default
// lineup (see RateLineupContext).
type BestLineupRequest struct {
	Formation int               `json:"formation"`
	Context   RateLineupContext `json:"context"`
}

// BestLineupResponse is that XI, goalkeeper first. It has fewer than 11 players when fewer can play.
type BestLineupResponse struct {
	Formation int                     `json:"formation"`
	Positions []common.LineupPosition `json:"positions"`
}

// BestLineupHandler picks the caller's best XI for a formation (openspec team-lineups "Best XI
// button") without saving anything: the assignment of the players who can play to its slots with the
// highest total slot value, as CPU clubs pick theirs. 400 for an invalid formation; other errors as
// in RateLineupHandler.
func BestLineupHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := GetUserIdFromCookie(c)
		if userId == nil {
			c.JSON(http.StatusForbidden, nil)
			return
		}
		var req BestLineupRequest
		if err := c.BindJSON(&req); err != nil || !common.IsValidFormation(req.Formation) {
			c.JSON(http.StatusBadRequest, GetError(0, "a valid formation is required"))
			return
		}
		target, ok := resolveLineupTarget(c, dbCtx, *userId, req.Context)
		if !ok {
			return
		}
		squad, err := common.GetPlayersFromTeamId(dbCtx, target.team.Id)
		if err != nil {
			log.Errorf("error getting players for the best XI of team %d: %s", target.team.Id, err)
			respondInternalError(c, err)
			return
		}
		unavailable, err := target.unavailable(dbCtx)
		if err != nil {
			log.Errorf("error getting unavailable players for the best XI of team %d: %s", target.team.Id, err)
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, BestLineupResponse{
			Formation: req.Formation,
			Positions: common.BestAvailableLineup(*squad, unavailable, req.Formation),
		})
	}
}
