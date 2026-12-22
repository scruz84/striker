package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
)

// SetCrestHandler stores the crest the caller designed for their own club (openspec club-identity).
// Unlike the name, it can be changed as often as they like.
func SetCrestHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var crest common.Crest
		if err := c.ShouldBindJSON(&crest); err != nil {
			c.JSON(http.StatusBadRequest, GetError(0, "shape, pattern, primary and secondary are required"))
			return
		}
		saveCrest(c, dbCtx, &crest)
	}
}

// ResetCrestHandler gives the caller's club its automatic crest back.
func ResetCrestHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		saveCrest(c, dbCtx, nil)
	}
}

func saveCrest(c *gin.Context, dbCtx *common.DatabaseContext, crest *common.Crest) {
	userId := GetUserIdFromCookie(c)
	if userId == nil {
		c.JSON(http.StatusForbidden, nil)
		return
	}
	team, err := common.GetTeamByOwner(*userId, dbCtx)
	if err != nil {
		c.JSON(http.StatusNotFound, GetError(0, "team not found for user"))
		return
	}
	switch err := common.SetTeamCrest(dbCtx, team.Id, *userId, crest); {
	case err == nil:
		c.JSON(http.StatusOK, common.HttpResponse{Message: "crest saved"})
	case errors.Is(err, common.ErrInvalidCrest):
		c.JSON(http.StatusBadRequest, GetError(0, err.Error()))
	case errors.Is(err, common.ErrTeamNotOwned): // the club was released between both queries
		c.JSON(http.StatusNotFound, GetError(0, "team not found for user"))
	default:
		log.Errorf("error saving the crest of team %d: %s", team.Id, err)
		respondInternalError(c, err)
	}
}

// TeamCrestsHandler lists the clubs with a crest of their own; every other club shows the automatic one.
func TeamCrestsHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		crests, err := common.GetTeamCrests(dbCtx)
		if err != nil {
			log.Errorf("error reading the club crests: %s", err)
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, crests)
	}
}
