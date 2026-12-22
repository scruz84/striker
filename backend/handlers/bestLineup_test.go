package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	ginjwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/common"
)

// bestLineup posts to BestLineupHandler as userId, with the preview rig's clubs (needs
// STRIKER_TEST_DB_DSN; skipped when unset).
func (r *previewRig) bestLineup(userId int64, req BestLineupRequest) (int, BestLineupResponse) {
	r.t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("JWT_PAYLOAD", ginjwt.MapClaims{common.UserId: strconv.FormatInt(userId, 10)})
	})
	router.POST("/lineup/best", BestLineupHandler(r.dbCtx))
	body, _ := json.Marshal(req)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/lineup/best", bytes.NewReader(body)))
	var got BestLineupResponse
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			r.t.Fatalf("decoding the best XI: %s", err)
		}
	}
	return rec.Code, got
}

func fields(positions []common.LineupPosition, playerId int64) bool {
	for _, p := range positions {
		if p.PlayerId == playerId {
			return true
		}
	}
	return false
}

func TestBestLineupHandler_PicksWhoCanPlayWithoutSaving(t *testing.T) {
	r := newPreviewRig(t)
	before, err := common.GetDefaultLineup(r.dbCtx, r.ownerTeam)
	if err != nil {
		t.Fatal(err)
	}
	league := BestLineupRequest{Formation: common.FormationBalanced, Context: RateLineupContext{Kind: RatingContextDefault}}
	friendly := BestLineupRequest{Formation: common.FormationBalanced, Context: RateLineupContext{Kind: RatingContextFriendlyDefault}}

	code, best := r.bestLineup(r.ownerUser, league)
	if code != http.StatusOK || best.Formation != common.FormationBalanced || len(best.Positions) != 11 {
		t.Fatalf("status %d, %+v; want an XI for the asked formation", code, best)
	}

	// A star nobody could leave out - until he is suspended, which only bars him from the league.
	star := best.Positions[len(best.Positions)-1].PlayerId
	if _, err := r.db.Exec(`UPDATE players SET defense = 99, "lateral" = 99, pass = 99, midfield = 99, dribbling = 99, shot = 99 WHERE player_id = $1`, star); err != nil {
		t.Fatal(err)
	}
	if _, best = r.bestLineup(r.ownerUser, league); !fields(best.Positions, star) {
		t.Error("the best player of the squad is not in the best XI")
	}
	if _, err := r.db.Exec(`INSERT INTO player_unavailability (player_id, reason, matches_remaining) VALUES ($1, $2, 2)`,
		star, common.UNAVAILABLE_SUSPENSION); err != nil {
		t.Fatal(err)
	}
	if _, best = r.bestLineup(r.ownerUser, league); fields(best.Positions, star) {
		t.Error("a suspended player is in the league XI")
	}
	if _, best = r.bestLineup(r.ownerUser, friendly); !fields(best.Positions, star) {
		t.Error("a suspension kept a player out of the friendly XI")
	}

	after, err := common.GetDefaultLineup(r.dbCtx, r.ownerTeam)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Positions) != len(before.Positions) {
		t.Fatalf("the saved lineup changed: %d positions, had %d", len(after.Positions), len(before.Positions))
	}
	for i := range after.Positions {
		if after.Positions[i] != before.Positions[i] {
			t.Errorf("the saved lineup changed at %d: %+v, was %+v", i, after.Positions[i], before.Positions[i])
		}
	}
}

func TestBestLineupHandler_Refusals(t *testing.T) {
	r := newPreviewRig(t)
	fixture := r.insertLeagueMatch(24*time.Hour, false, r.ownerTeam, r.opponent)
	if code, _ := r.bestLineup(r.ownerUser, BestLineupRequest{Formation: 99, Context: RateLineupContext{Kind: RatingContextDefault}}); code != http.StatusBadRequest {
		t.Errorf("invalid formation: status %d, want 400", code)
	}
	req := BestLineupRequest{Formation: common.FormationBalanced, Context: RateLineupContext{Kind: common.MatchKindLeague, Id: fixture}}
	if code, _ := r.bestLineup(r.ownerUser, req); code != http.StatusOK {
		t.Errorf("own fixture: status %d, want 200", code)
	}
	if code, _ := r.bestLineup(r.outsider, req); code != http.StatusForbidden {
		t.Errorf("another club's fixture: status %d, want 403", code)
	}
}
