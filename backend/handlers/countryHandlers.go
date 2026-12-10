package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
)

// CountryCode is the route parameter of the country page endpoints.
const CountryCode = "code"

// RecentCountryTransfersLimit bounds the country page's recent transfers.
const RecentCountryTransfersLimit = 10

// countryParam reads :code: 400 for anything that is not a known country, 404 for a known country
// that is not active. It returns false once it has answered.
func countryParam(c *gin.Context, dbCtx *common.DatabaseContext) (string, bool) {
	code := c.Param(CountryCode)
	if !isCountryCodeShape(code) || !common.IsKnownCountry(code) {
		c.JSON(http.StatusBadRequest, GetError(0, "invalid country"))
		return "", false
	}
	if err := common.CheckCountryActive(dbCtx, code); err != nil {
		if errors.Is(err, common.ErrCountryNotActive) {
			c.JSON(http.StatusNotFound, GetError(0, "country not active"))
			return "", false
		}
		log.Errorf("error checking country %s: %s", code, err)
		c.JSON(http.StatusInternalServerError, GetError(0, err.Error()))
		return "", false
	}
	return code, true
}

// CountryOverviewHandler returns the country page summary (see common.GetCountryOverview). Public
// to any signed-in user, like the league pages.
func CountryOverviewHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		country, ok := countryParam(c, dbCtx)
		if !ok {
			return
		}
		overview, err := common.GetCountryOverview(dbCtx, country)
		if err != nil {
			log.Errorf("error getting the overview of country %s: %s", country, err)
			c.JSON(http.StatusInternalServerError, GetError(0, err.Error()))
			return
		}
		c.JSON(http.StatusOK, overview)
	}
}

// CountryLeadersHandler returns the country's players of the year in ?category=goals|rating|mvp
// (see common.GetCountryLeaders).
func CountryLeadersHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		category := c.DefaultQuery("category", common.LeadersGoals)
		if !common.IsCountryLeadersCategory(category) {
			c.JSON(http.StatusBadRequest, GetError(0, "invalid category"))
			return
		}
		country, ok := countryParam(c, dbCtx)
		if !ok {
			return
		}
		leaders, err := common.GetCountryLeaders(dbCtx, country, category)
		if err != nil {
			log.Errorf("error getting %s leaders of country %s: %s", category, country, err)
			c.JSON(http.StatusInternalServerError, GetError(0, err.Error()))
			return
		}
		c.JSON(http.StatusOK, leaders)
	}
}

// CountryNationalsHandler returns the country's best national players this season (see
// common.GetCountryNationals).
func CountryNationalsHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		country, ok := countryParam(c, dbCtx)
		if !ok {
			return
		}
		nationals, err := common.GetCountryNationals(dbCtx, country)
		if err != nil {
			log.Errorf("error getting the national players of country %s: %s", country, err)
			c.JSON(http.StatusInternalServerError, GetError(0, err.Error()))
			return
		}
		c.JSON(http.StatusOK, nationals)
	}
}

// CountryTransfersHandler returns the newest moves with a club of the country on either side (see
// common.GetRecentCountryTransfers).
func CountryTransfersHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		country, ok := countryParam(c, dbCtx)
		if !ok {
			return
		}
		transfers, err := common.GetRecentCountryTransfers(dbCtx, country, RecentCountryTransfersLimit)
		if err != nil {
			log.Errorf("error getting the recent transfers of country %s: %s", country, err)
			c.JSON(http.StatusInternalServerError, GetError(0, err.Error()))
			return
		}
		c.JSON(http.StatusOK, transfers)
	}
}
