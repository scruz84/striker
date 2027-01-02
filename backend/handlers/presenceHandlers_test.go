package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"

	ginjwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/common"
)

// openspec user-accounts "Online managers". Needs STRIKER_TEST_DB_DSN and Redis.
func TestOnlineTeams(t *testing.T) {
	redisReachableForTest(t)
	dbCtx, db, team, _, _ := projectionTeam(t)
	dbCtx.Presence = common.NewPresence()
	newUser := func(name string) (id int64) {
		t.Helper()
		if err := db.QueryRow(`INSERT INTO users (name, provider, email) VALUES ($1, 'dev', $2) RETURNING user_id`,
			name, name+strconv.FormatInt(team, 10)+"@example.test").Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = dbCtx.Presence.Left(id) })
		return id
	}
	owner, rival := newUser("presence-owner"), newUser("presence-rival")
	if _, err := db.Exec(`UPDATE teams SET owner_id = $1 WHERE team_id = $2`, owner, team); err != nil {
		t.Fatal(err)
	}

	request := func(userId int64, method, path string) *httptest.ResponseRecorder {
		gin.SetMode(gin.TestMode)
		router := gin.New()
		router.Use(func(c *gin.Context) {
			c.Set("JWT_PAYLOAD", ginjwt.MapClaims{common.UserId: strconv.FormatInt(userId, 10)})
		}, ActivityMiddleware(dbCtx))
		router.GET("/online", OnlineTeamsHandler(dbCtx))
		router.POST("/logout", PresenceLogoutMiddleware(dbCtx), func(c *gin.Context) { c.Status(http.StatusOK) })
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %s = %d %s", method, path, rec.Code, rec.Body)
		}
		return rec
	}
	online := func(viewer int64) bool {
		t.Helper()
		var teams []int64
		if err := json.Unmarshal(request(viewer, http.MethodGet, "/online").Body.Bytes(), &teams); err != nil || teams == nil {
			t.Fatalf("not a list: %v", err)
		}
		return slices.Contains(teams, team)
	}

	if online(rival) {
		t.Fatal("online before the owner made any request")
	}
	if online(owner) {
		t.Error("the caller's own club must be left out")
	}
	if !online(rival) {
		t.Fatal("offline right after a request of the owner")
	}
	request(owner, http.MethodPost, "/logout")
	if online(rival) {
		t.Error("online after signing out")
	}

	// Without Redis nobody reads as online, and the request still succeeds.
	dbCtx.Presence = nil
	if online(rival) {
		t.Error("online without presence")
	}
}
