package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	ginjwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/common"
)

// rateLineup posts a draft to RateLineupHandler as userId. Uses the preview rig's clubs (needs
// STRIKER_TEST_DB_DSN; skipped when unset).
func (r *previewRig) rateLineup(userId int64, req RateLineupRequest) (*httptest.ResponseRecorder, LineupRatingResponse) {
	r.t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("JWT_PAYLOAD", ginjwt.MapClaims{common.UserId: strconv.FormatInt(userId, 10)})
	})
	router.POST("/lineup/rating", RateLineupHandler(r.dbCtx))
	body, _ := json.Marshal(req)
	rec := httptest.NewRecorder()
	httpReq := httptest.NewRequest(http.MethodPost, "/lineup/rating", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, httpReq)
	var got LineupRatingResponse
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			r.t.Fatalf("decoding the rating: %s", err)
		}
	}
	return rec, got
}

// ownDraft is the owner's saved default lineup as a draft for kind.
func (r *previewRig) ownDraft(kind string, id int64) RateLineupRequest {
	r.t.Helper()
	lineup, err := common.GetDefaultLineup(r.dbCtx, r.ownerTeam)
	if err != nil {
		r.t.Fatal(err)
	}
	positions := append([]common.LineupPosition(nil), lineup.Positions...)
	return RateLineupRequest{Formation: common.FormationBalanced, Positions: positions, Context: RateLineupContext{Kind: kind, Id: id}}
}

func (r *previewRig) outfieldStarter(draft RateLineupRequest) int64 {
	for _, p := range draft.Positions {
		if p.Position != common.GOALKEEPER {
			return p.PlayerId
		}
	}
	r.t.Fatal("no outfield starter")
	return 0
}

func TestRateLineupHandler_RatesADraftWithoutSavingIt(t *testing.T) {
	r := newPreviewRig(t)
	before, err := common.GetDefaultLineup(r.dbCtx, r.ownerTeam)
	if err != nil {
		t.Fatal(err)
	}
	draft := r.ownDraft(RatingContextDefault, 0)
	// An incomplete XI still rates. Always an outfield player: the lineup's order varies, and without
	// the keeper there is no goalkeeping to check below.
	missing := r.outfieldStarter(draft)
	draft.Positions = slices.DeleteFunc(draft.Positions, func(p common.LineupPosition) bool { return p.PlayerId == missing })

	rec, got := r.rateLineup(r.ownerUser, draft)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	// the keeper's 80 is rated at mid-match fatigue (stamina 80), so a little under 80
	if got.Overall <= 0 || got.Overall > 99 || got.Goalkeeper >= 80 || got.Goalkeeper < 70 || got.Zones.Midfield == nil {
		t.Fatalf("unexpected rating %+v", got)
	}
	if got.HomeAdvantage != 1 || got.Replaced != 0 {
		t.Fatalf("a default lineup is rated neutral with nothing replaced, got %+v", got)
	}
	after, err := common.GetDefaultLineup(r.dbCtx, r.ownerTeam)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before.Positions, after.Positions) {
		t.Fatal("rating a draft must not change the saved lineup")
	}
}

func TestRateLineupHandler_RejectsAMalformedDraft(t *testing.T) {
	r := newPreviewRig(t)
	var opponentPlayer int64
	if err := r.db.QueryRow(`SELECT player_id FROM players WHERE team_id = $1 LIMIT 1`, r.opponent).Scan(&opponentPlayer); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*RateLineupRequest){
		"another club's player": func(d *RateLineupRequest) { d.Positions[1].PlayerId = opponentPlayer },
		"duplicate player":      func(d *RateLineupRequest) { d.Positions[2].PlayerId = d.Positions[1].PlayerId },
		"invalid formation":     func(d *RateLineupRequest) { d.Formation = 42 },
		"invalid mentality":     func(d *RateLineupRequest) { d.Mentality = 2 },
		"unknown context":       func(d *RateLineupRequest) { d.Context.Kind = "nope" },
		"too many keepers": func(d *RateLineupRequest) {
			d.Positions[1].Position = common.GOALKEEPER
		},
	}
	for name, mutate := range cases {
		draft := r.ownDraft(RatingContextDefault, 0)
		mutate(&draft)
		if rec, _ := r.rateLineup(r.ownerUser, draft); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400: %s", name, rec.Code, rec.Body.String())
		}
	}
}

func TestRateLineupHandler_AnotherClubsFixtureIsRefused(t *testing.T) {
	r := newPreviewRig(t)
	match := r.insertLeagueMatch(24*time.Hour, false, r.ownerTeam, r.opponent)
	draft := r.ownDraft(common.MatchKindLeague, match)
	// the outsider rates his own players against a fixture his club does not play
	var outsiderTeam int64
	if err := r.db.QueryRow(`SELECT team_id FROM teams WHERE owner_id = $1`, r.outsider).Scan(&outsiderTeam); err != nil {
		t.Fatal(err)
	}
	best, err := common.BestLineupForTeam(r.dbCtx, outsiderTeam)
	if err != nil {
		t.Fatal(err)
	}
	draft.Positions = best.Positions
	if rec, _ := r.rateLineup(r.outsider, draft); rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403: %s", rec.Code, rec.Body.String())
	}
}

func TestRateLineupHandler_InjuredStarterIsReplacedInALeagueDraft(t *testing.T) {
	r := newPreviewRig(t)
	match := r.insertLeagueMatch(24*time.Hour, false, r.opponent, r.ownerTeam)
	draft := r.ownDraft(common.MatchKindLeague, match)
	if _, err := r.db.Exec(`INSERT INTO player_unavailability (player_id, reason, matches_remaining) VALUES ($1, $2, 3)`,
		r.outfieldStarter(draft), common.UNAVAILABLE_INJURY); err != nil {
		t.Fatal(err)
	}
	rec, got := r.rateLineup(r.ownerUser, draft)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if got.Replaced != 1 {
		t.Fatalf("replaced = %d, want 1", got.Replaced)
	}
	if got.HomeAdvantage != 1 {
		t.Fatalf("the visitor gets no home advantage, got %v", got.HomeAdvantage)
	}
}

func TestRateLineupHandler_SuspensionDoesNotBarAFriendlyDraft(t *testing.T) {
	r := newPreviewRig(t)
	draft := r.ownDraft(RatingContextFriendlyDefault, 0)
	if _, err := r.db.Exec(`INSERT INTO player_unavailability (player_id, reason, matches_remaining) VALUES ($1, $2, 2)`,
		r.outfieldStarter(draft), common.UNAVAILABLE_SUSPENSION); err != nil {
		t.Fatal(err)
	}
	if _, friendly := r.rateLineup(r.ownerUser, draft); friendly.Replaced != 0 {
		t.Fatalf("a suspension must not bar a friendly, replaced = %d", friendly.Replaced)
	}
	draft.Context.Kind = RatingContextDefault
	if _, league := r.rateLineup(r.ownerUser, draft); league.Replaced != 1 {
		t.Fatalf("a suspension bars a league/cup lineup, replaced = %d", league.Replaced)
	}
}

func TestRateLineupHandler_HomeFixtureCarriesItsHomeAdvantage(t *testing.T) {
	r := newPreviewRig(t)
	match := r.insertLeagueMatch(24*time.Hour, false, r.ownerTeam, r.opponent)

	_, home := r.rateLineup(r.ownerUser, r.ownDraft(common.MatchKindLeague, match))
	_, neutral := r.rateLineup(r.ownerUser, r.ownDraft(RatingContextDefault, 0))
	if home.HomeAdvantage <= 1 {
		t.Fatalf("a home fixture should carry its expected home advantage, got %v", home.HomeAdvantage)
	}
	if home.Midfield <= neutral.Midfield || home.Overall <= neutral.Overall {
		t.Fatalf("the home rating %+v should beat the neutral one %+v", home, neutral)
	}
}

func TestRateLineupHandler_MentalityMovesTheLines(t *testing.T) {
	r := newPreviewRig(t)
	balanced := r.ownDraft(RatingContextDefault, 0)
	attacking := r.ownDraft(RatingContextDefault, 0)
	attacking.Mentality = common.MENTALITY_ATTACKING
	_, b := r.rateLineup(r.ownerUser, balanced)
	_, a := r.rateLineup(r.ownerUser, attacking)
	if a.Attack <= b.Attack || a.Defense >= b.Defense {
		t.Fatalf("Attacking should raise Attack and lower Defense: %+v vs %+v", a, b)
	}
}
