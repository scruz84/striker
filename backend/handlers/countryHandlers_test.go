package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// A code that is not a known country, or an unknown leaders category, is rejected before the
// database is touched (openspec/specs/country-page "Country endpoints").
func TestCountryHandlers_Validation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/countries/:"+CountryCode, CountryOverviewHandler(nil))
	router.GET("/countries/:"+CountryCode+"/leaders", CountryLeadersHandler(nil))
	router.GET("/countries/:"+CountryCode+"/nationals", CountryNationalsHandler(nil))
	router.GET("/countries/:"+CountryCode+"/transfers", CountryTransfersHandler(nil))
	for _, path := range []string{
		"/countries/zz",
		"/countries/ES",
		"/countries/es%27--",
		"/countries/zz/leaders",
		"/countries/es/leaders?category=cards",
		"/countries/zz/nationals",
		"/countries/x/transfers",
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d", path, rec.Code, http.StatusBadRequest)
		}
	}
}
