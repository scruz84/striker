package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
)

// OnlineTeamsHandler lists the ids of the clubs whose manager is online, other than the caller's.
// Presence is an extra on the pages that show it, so without Redis it reads as nobody online.
func OnlineTeamsHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := GetUserIdFromCookie(c)
		if userId == nil {
			c.JSON(http.StatusForbidden, nil)
			return
		}
		teams, err := common.GetOnlineTeams(dbCtx, *userId)
		if err != nil {
			log.Errorf("error reading the online managers: %s", err)
		}
		c.JSON(http.StatusOK, teams)
	}
}

// PresenceLogoutMiddleware takes the user offline at once when they sign out, instead of when their
// presence expires.
func PresenceLogoutMiddleware(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		if userId := GetUserIdFromCookie(c); userId != nil {
			if err := dbCtx.Presence.Left(*userId); err != nil {
				log.Errorf("error clearing the presence of user %d: %s", *userId, err)
			}
		}
		c.Next()
	}
}
