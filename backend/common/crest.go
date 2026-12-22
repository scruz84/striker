package common

import (
	"encoding/json"
	"errors"
	"math/rand"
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

// crestColorPairs are the colours a random crest may wear, in either order: pairs that football clubs
// do wear and that stand out from each other, so the pattern can be read. An owner may mix any two.
var crestColorPairs = [][2]string{
	{"red", "white"}, {"red", "black"}, {"red", "yellow"}, {"red", "navy"},
	{"maroon", "white"}, {"maroon", "sky"}, {"maroon", "yellow"}, {"pink", "black"}, {"pink", "white"},
	{"orange", "black"}, {"orange", "white"}, {"orange", "navy"}, {"yellow", "black"}, {"yellow", "blue"},
	{"yellow", "green"}, {"yellow", "navy"}, {"yellow", "purple"}, {"lime", "black"}, {"lime", "navy"},
	{"green", "white"}, {"green", "black"}, {"teal", "white"}, {"teal", "black"}, {"sky", "white"},
	{"sky", "navy"}, {"sky", "black"}, {"blue", "white"}, {"blue", "black"}, {"navy", "white"},
	{"purple", "white"}, {"brown", "white"}, {"brown", "yellow"}, {"black", "white"}, {"grey", "navy"},
}

// RandomCrest is the crest a club gets when it is created, when a new owner takes it over and when it
// is reset. Its owner can change it like any other.
func RandomCrest() Crest {
	pair := crestColorPairs[rand.Intn(len(crestColorPairs))]
	if rand.Intn(2) == 0 {
		pair[0], pair[1] = pair[1], pair[0]
	}
	return Crest{
		Shape:     CrestShapes[rand.Intn(len(CrestShapes))],
		Pattern:   CrestPatterns[rand.Intn(len(CrestPatterns))],
		Primary:   pair[0],
		Secondary: pair[1],
	}
}

// randomCrestJSON is a RandomCrest as teams.crest stores it.
func randomCrestJSON() string {
	encoded, _ := json.Marshal(RandomCrest()) // four strings: it cannot fail
	return string(encoded)
}

// Crest is a club's own crest. A club without one shows the basic crest: its initials on a shield.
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
	SetTeamCrestStmtSql = "UPDATE teams SET crest = $1 WHERE team_id = $2 AND owner_id = $3"
	// Only CPU clubs still in play: a user's club keeps the look its owner knows (or chose, by going
	// back to the basic crest), and a national team or a dissolved club is left as it is.
	getCpuTeamsWithoutCrestStmtSql = "SELECT team_id FROM teams WHERE crest IS NULL AND owner_id IS NULL " +
		"AND is_national_team = false AND dissolved_season IS NULL"
	// The conditions again, so a club claimed or given a crest in the meantime is not touched.
	giveTeamCrestsStmtSql = "UPDATE teams t SET crest = v.crest::jsonb FROM unnest($1::bigint[], $2::text[]) AS v(team_id, crest) " +
		"WHERE t.team_id = v.team_id AND t.crest IS NULL AND t.owner_id IS NULL"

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
// basic one.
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

// BackfillCrests gives a random crest to every CPU club without one - called once at service startup
// (see service.StartSvc), so a world created before clubs were born with a crest gets them. Returns how
// many it gave.
func BackfillCrests(dbCtx *DatabaseContext) (int64, error) {
	ids, err := queryIds(dbCtx, getCpuTeamsWithoutCrestStmtSql)
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	crests := make([]string, len(ids))
	for i := range crests {
		crests[i] = randomCrestJSON()
	}
	result, err := dbCtx.Db.Exec(giveTeamCrestsStmtSql, ids, crests)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// GetTeamCrests lists every club with a crest of its own, nearly all of them. A client reads the list
// once instead of every endpoint repeating the crest of each club it names.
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
