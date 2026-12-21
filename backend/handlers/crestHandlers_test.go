package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	ginjwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/common"
)

// openspec club-identity "Crest design" and "Crest shown everywhere". Needs STRIKER_TEST_DB_DSN.
func TestCrestHandlers(t *testing.T) {
	dbCtx, db, team, _, _ := projectionTeam(t)
	newUser := func(name string) (id int64) {
		t.Helper()
		if err := db.QueryRow(`INSERT INTO users (name, provider, email) VALUES ($1, 'dev', $2) RETURNING user_id`,
			name, name+strconv.FormatInt(team, 10)+"@example.test").Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	owner, clubless := newUser("crest-owner"), newUser("crest-clubless")
	if _, err := db.Exec(`UPDATE teams SET owner_id = $1 WHERE team_id = $2`, owner, team); err != nil {
		t.Fatal(err)
	}

	request := func(userId int64, method, path, body string) *httptest.ResponseRecorder {
		gin.SetMode(gin.TestMode)
		router := gin.New()
		router.Use(func(c *gin.Context) {
			c.Set("JWT_PAYLOAD", ginjwt.MapClaims{common.UserId: strconv.FormatInt(userId, 10)})
		})
		router.PUT("/crest", SetCrestHandler(dbCtx))
		router.DELETE("/crest", ResetCrestHandler(dbCtx))
		router.GET("/crests", TeamCrestsHandler(dbCtx))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec
	}
	// The crest any other user sees for the club, nil for the automatic one.
	seen := func() *common.TeamCrest {
		t.Helper()
		rec := request(clubless, http.MethodGet, "/crests", "")
		var crests []common.TeamCrest
		if err := json.Unmarshal(rec.Body.Bytes(), &crests); rec.Code != http.StatusOK || err != nil {
			t.Fatalf("GET /crests = %d %s (%v)", rec.Code, rec.Body.String(), err)
		}
		for _, crest := range crests {
			if crest.TeamId == team {
				return &crest
			}
		}
		return nil
	}

	if got := seen(); got != nil {
		t.Fatalf("a club starts with crest %+v, want none", got)
	}
	const design = `{"shape":"round","pattern":"stripes","primary":"red","secondary":"white"}`
	if rec := request(owner, http.MethodPut, "/crest", design); rec.Code != http.StatusOK {
		t.Fatalf("PUT = %d %s", rec.Code, rec.Body.String())
	}
	want := common.Crest{Shape: "round", Pattern: "stripes", Primary: "red", Secondary: "white"}
	if got := seen(); got == nil || got.Crest != want {
		t.Fatalf("crest seen by others = %+v, want %+v", got, want)
	}

	for _, body := range []string{``, `{}`, `{"shape":"round","pattern":"plain","primary":"red","secondary":"red"}`,
		`{"shape":"round","pattern":"plain","primary":"url(x)","secondary":"red"}`} {
		if rec := request(owner, http.MethodPut, "/crest", body); rec.Code != http.StatusBadRequest {
			t.Errorf("PUT %q = %d, want 400", body, rec.Code)
		}
	}
	if rec := request(clubless, http.MethodPut, "/crest", design); rec.Code != http.StatusNotFound {
		t.Errorf("PUT without a club = %d, want 404", rec.Code)
	}
	if got := seen(); got == nil || got.Crest != want {
		t.Errorf("a refused crest changed the stored one: %+v", got)
	}

	if rec := request(owner, http.MethodDelete, "/crest", ""); rec.Code != http.StatusOK {
		t.Errorf("DELETE = %d %s", rec.Code, rec.Body.String())
	}
	if got := seen(); got != nil {
		t.Errorf("crest after going back to the automatic one = %+v", got)
	}
}
