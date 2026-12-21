package common

import (
	"encoding/json"
	"errors"
	"slices"

	log "github.com/sirupsen/logrus"
)

// Club identity (openspec/specs/club-identity): an owner builds the club's crest from fixed lists of
// shapes, patterns and colours. Only the keys are stored and sent; frontend/src/utils/crest.ts draws
// them, so it must know every key listed here. There is no image upload, and so nothing to moderate.

var (
	CrestShapes   = []string{"shield", "pointed", "round", "hexagon", "square"}
	CrestPatterns = []string{"plain", "halves", "stripes", "hoops", "sash"}
	CrestColors   = []string{"red", "maroon", "pink", "orange", "yellow", "lime", "green", "teal",
		"sky", "blue", "navy", "purple", "brown", "black", "grey", "white"}
)

var (
	ErrInvalidCrest = errors.New("unknown crest shape, pattern or colour, or both colours are the same")
	ErrTeamNotOwned = errors.New("the team does not belong to the user")
)

// Crest is a club's own crest. A club without one shows the automatic crest.
type Crest struct {
	Shape     string `json:"shape"`
	Pattern   string `json:"pattern"`
	Primary   string `json:"primary"`
	Secondary string `json:"secondary"`
}

// TeamCrest is one entry of the crest list every client draws the clubs with.
type TeamCrest struct {
	TeamId int64 `json:"teamId"`
	Crest
}

const (
	SetTeamCrestStmtSql  = "UPDATE teams SET crest = $1 WHERE team_id = $2 AND owner_id = $3"
	GetTeamCrestsStmtSql = "SELECT team_id, crest FROM teams WHERE crest IS NOT NULL ORDER BY team_id"
)

// ValidateCrest accepts only listed keys and two different colours: with one colour twice, neither
// the pattern nor the edge would show.
func ValidateCrest(crest Crest) error {
	if !slices.Contains(CrestShapes, crest.Shape) || !slices.Contains(CrestPatterns, crest.Pattern) ||
		!slices.Contains(CrestColors, crest.Primary) || !slices.Contains(CrestColors, crest.Secondary) ||
		crest.Primary == crest.Secondary {
		return ErrInvalidCrest
	}
	return nil
}

// SetTeamCrest stores the crest of a club owned by ownerId, as often as they like; nil goes back to the
// automatic one.
func SetTeamCrest(dbCtx *DatabaseContext, teamId int64, ownerId int64, crest *Crest) error {
	var stored any
	if crest != nil {
		if err := ValidateCrest(*crest); err != nil {
			return err
		}
		encoded, err := json.Marshal(crest)
		if err != nil {
			return err
		}
		stored = string(encoded)
	}
	result, err := dbCtx.Db.Exec(SetTeamCrestStmtSql, stored, teamId, ownerId)
	if err != nil {
		return err
	}
	if rows, err := result.RowsAffected(); err != nil {
		return err
	} else if rows == 0 {
		return ErrTeamNotOwned
	}
	return nil
}

// GetTeamCrests lists every club with a crest of its own. Only owned clubs can have one, so the list
// stays small and a client can read it once instead of every endpoint repeating it per club.
func GetTeamCrests(dbCtx *DatabaseContext) ([]TeamCrest, error) {
	rows, err := dbCtx.Db.Query(GetTeamCrestsStmtSql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	crests := []TeamCrest{}
	for rows.Next() {
		var entry TeamCrest
		var stored []byte
		if err := rows.Scan(&entry.TeamId, &stored); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(stored, &entry.Crest); err != nil {
			log.Warnf("ignoring the unreadable crest of team %d: %s", entry.TeamId, err)
			continue
		}
		crests = append(crests, entry)
	}
	return crests, rows.Err()
}
