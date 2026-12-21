package handlers

import (
	"errors"
	"fmt"
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/common"
	"github.com/scruz84/striker/engine"
	log "github.com/sirupsen/logrus"
)

// Lineup rating contexts that are not a fixture: the two standing default lineups.
const (
	RatingContextDefault         = "default"
	RatingContextFriendlyDefault = "friendlyDefault"
)

// RateLineupContext is what a rated draft is for: a fixture of the caller's club (Kind league, cup
// or friendly, with its Id), or one of his standing default lineups (Kind default or
// friendlyDefault, no Id).
type RateLineupContext struct {
	Kind string `json:"kind"`
	Id   int64  `json:"id"`
}

// RateLineupRequest is a draft lineup to rate (openspec lineup-rating "Rating a draft lineup"):
// up to 11 positioned players of the caller's squad, its formation and its mentality.
type RateLineupRequest struct {
	Formation int                     `json:"formation"`
	Mentality int                     `json:"mentality"`
	Positions []common.LineupPosition `json:"positions"`
	Context   RateLineupContext       `json:"context"`
}

// LineupRatingResponse is a draft's rating, every value on the 0-99 scale with one decimal:
// overall, the four lines and the nine zones (null for a zone its formation does not rate), plus
// how many starters the kickoff refill replaced and the home multiplier it was rated with.
type LineupRatingResponse struct {
	Overall       float64                  `json:"overall"`
	Goalkeeper    float64                  `json:"goalkeeper"`
	Defense       float64                  `json:"defense"`
	Midfield      float64                  `json:"midfield"`
	Attack        float64                  `json:"attack"`
	Zones         engine.LineupZoneRatings `json:"zones"`
	Replaced      int                      `json:"replaced"`
	HomeAdvantage float64                  `json:"homeAdvantage"`
}

// RateLineupHandler rates a draft lineup of the caller's own squad without saving anything
// (openspec lineup-rating): the XI the kickoff refill would field, at mid-match fatigue, with the
// draft's mentality and the fixture's expected home advantage (neutral for a default lineup).
// 400 for a malformed draft, 403 for a fixture the caller's club does not play, 404 without a club
// or for an unknown fixture.
func RateLineupHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := GetUserIdFromCookie(c)
		if userId == nil {
			c.JSON(http.StatusForbidden, nil)
			return
		}
		var req RateLineupRequest
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, GetError(0, "invalid lineup payload"))
			return
		}
		if err := common.ValidateMentality(req.Mentality); err != nil {
			c.JSON(http.StatusBadRequest, GetError(0, err.Error()))
			return
		}

		target, ok := resolveLineupTarget(c, dbCtx, *userId, req.Context)
		if !ok {
			return
		}
		team, homeAdvantage := target.team, target.homeAdvantage

		squad, err := common.GetPlayersFromTeamId(dbCtx, team.Id)
		if err != nil {
			log.Errorf("error getting players for team %d rating: %s", team.Id, err)
			respondInternalError(c, err)
			return
		}
		if err := validateDraftLineup(req.Formation, req.Positions, *squad); err != nil {
			c.JSON(http.StatusBadRequest, GetError(0, err.Error()))
			return
		}
		unavailable, err := target.unavailable(dbCtx)
		if err != nil {
			log.Errorf("error getting unavailable players for team %d rating: %s", team.Id, err)
			respondInternalError(c, err)
			return
		}

		lineup := &common.Lineup{TeamId: team.Id, Formation: req.Formation, Mentality: req.Mentality, Positions: req.Positions}
		replacements := common.ProjectKickoffReplacements(lineup, *squad, unavailable)
		lineup = common.ApplyProjectedReplacements(lineup, replacements)
		c.JSON(http.StatusOK, lineupRatingResponse(engine.RateLineup(lineup, *squad, req.Mentality, homeAdvantage), len(replacements), homeAdvantage))
	}
}

// lineupTarget is what a draft lineup is for, resolved from its RateLineupContext: the caller's club,
// whether it is a friendly (or the friendly default) and the home multiplier of its fixture (1 when
// away, on neutral ground or for a default lineup).
type lineupTarget struct {
	team          *common.Team
	friendly      bool
	homeAdvantage float32
}

// resolveLineupTarget resolves ctx for userId. When it can't, it has already written the response:
// 403 for a fixture the caller's club does not play, 404 without a club or for an unknown fixture.
func resolveLineupTarget(c *gin.Context, dbCtx *common.DatabaseContext, userId int64, ctx RateLineupContext) (lineupTarget, bool) {
	switch ctx.Kind {
	case RatingContextDefault, RatingContextFriendlyDefault:
		team, err := common.GetTeamByOwner(userId, dbCtx)
		if err != nil {
			c.JSON(http.StatusNotFound, GetError(0, "team not found for user"))
			return lineupTarget{}, false
		}
		return lineupTarget{team: team, friendly: ctx.Kind == RatingContextFriendlyDefault, homeAdvantage: 1}, true
	}
	team, fixture, err := loadPreviewFixture(dbCtx, userId, ctx.Kind, ctx.Id)
	if err != nil {
		writePreviewLookupError(c, ctx.Kind, ctx.Id, err)
		return lineupTarget{}, false
	}
	target := lineupTarget{team: team, friendly: fixture.friendly, homeAdvantage: 1}
	if fixture.ownIsHome && fixture.homeAdvantage > 0 {
		target.homeAdvantage = fixture.homeAdvantage
	}
	return target, true
}

// unavailable is who of the club can't play: injured and suspended players, injured ones only for a
// friendly.
func (t lineupTarget) unavailable(dbCtx *common.DatabaseContext) (map[int64]bool, error) {
	if t.friendly {
		return common.GetUnavailablePlayerIdsForFriendly(dbCtx, t.team.Id)
	}
	return common.GetUnavailablePlayerIds(dbCtx, t.team.Id)
}

var errDraftTooManyAtPosition = errors.New("too many players at a position for this formation")

// validateDraftLineup checks a draft that may still be incomplete: a valid formation, no more
// players at any position than the formation has slots there, no player twice, every player in
// squad.
func validateDraftLineup(formation int, positions []common.LineupPosition, squad []*common.Player) error {
	if !common.IsValidFormation(formation) {
		return fmt.Errorf("invalid formation %d", formation)
	}
	slots := common.FormationPositionCounts(formation)
	inSquad := make(map[int64]bool, len(squad))
	for _, p := range squad {
		inSquad[p.Id] = true
	}
	used := make(map[int]int, len(slots))
	seen := make(map[int64]bool, len(positions))
	for _, p := range positions {
		used[p.Position]++
		if used[p.Position] > slots[p.Position] {
			return errDraftTooManyAtPosition
		}
		if seen[p.PlayerId] {
			return fmt.Errorf("player %d assigned to more than one position", p.PlayerId)
		}
		seen[p.PlayerId] = true
		if !inSquad[p.PlayerId] {
			return fmt.Errorf("player %d does not belong to this team", p.PlayerId)
		}
	}
	return nil
}

// lineupRatingResponse rounds a rating to one decimal, half away from zero.
func lineupRatingResponse(r engine.LineupRating, replaced int, homeAdvantage float32) LineupRatingResponse {
	z := r.Zones
	return LineupRatingResponse{
		Overall:    round1(r.Overall),
		Goalkeeper: round1(r.Goalkeeper),
		Defense:    round1(r.Defense),
		Midfield:   round1(r.Midfield),
		Attack:     round1(r.Attack),
		Zones: engine.LineupZoneRatings{
			LeftDefense: round1Ptr(z.LeftDefense), Defense: round1Ptr(z.Defense), RightDefense: round1Ptr(z.RightDefense),
			LeftMidfield: round1Ptr(z.LeftMidfield), Midfield: round1Ptr(z.Midfield), RightMidfield: round1Ptr(z.RightMidfield),
			LeftAttack: round1Ptr(z.LeftAttack), Attack: round1Ptr(z.Attack), RightAttack: round1Ptr(z.RightAttack),
		},
		Replaced:      replaced,
		HomeAdvantage: math.Round(float64(homeAdvantage)*1000) / 1000,
	}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func round1Ptr(v *float64) *float64 {
	if v == nil {
		return nil
	}
	r := round1(*v)
	return &r
}
