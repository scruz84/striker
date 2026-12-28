package common

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	log "github.com/sirupsen/logrus"
)

// A played fixture's instants (openspec/specs/match-data-retention "One row per fixture") are stored
// together, as the JSON of its []MatchInstant in one row: about 96 minutes that are always written and
// read whole, and that Postgres compresses to about a tenth because they are one large value. See
// init132_instants_one_row.sql.

// instantsTable is where one kind of fixture keeps its instants.
type instantsTable struct {
	name     string
	idColumn string
}

var (
	leagueInstants   = instantsTable{"match_instants", "match_id"}
	cupTieInstants   = instantsTable{"cup_tie_instants", "tie_id"}
	friendlyInstants = instantsTable{"friendly_instants", "match_id"}
)

// replaceTx stores a fixture's instants instead of any it had. A fixture without instants (a default
// result) has no row.
func (t instantsTable) replaceTx(tx *sql.Tx, id int64, instants []MatchInstant) error {
	if len(instants) == 0 {
		_, err := tx.Exec(fmt.Sprintf("DELETE FROM %s WHERE %s = $1", t.name, t.idColumn), id)
		return err
	}
	encoded, err := json.Marshal(instants)
	if err != nil {
		return fmt.Errorf("encoding the instants of %s %d: %w", t.name, id, err)
	}
	_, err = tx.Exec(fmt.Sprintf("INSERT INTO %[1]s (%[2]s, instants) VALUES ($1, $2) "+
		"ON CONFLICT (%[2]s) DO UPDATE SET instants = EXCLUDED.instants", t.name, t.idColumn), id, string(encoded))
	return err
}

// read returns a fixture's instants in match order, none if it has no row (not played, a default
// result or archived).
func (t instantsTable) read(dbCtx *DatabaseContext, id int64) (*[]MatchInstant, error) {
	instants := make([]MatchInstant, 0)
	var encoded []byte
	err := dbCtx.Db.QueryRow(fmt.Sprintf("SELECT instants FROM %s WHERE %s = $1", t.name, t.idColumn), id).Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return &instants, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(encoded, &instants); err != nil {
		return nil, fmt.Errorf("reading the instants of %s %d: %w", t.name, id, err)
	}
	for i := range instants {
		instants[i].MatchId = id
	}
	return &instants, nil
}

// readOrNil is read for the callers that show a match without its minute detail when it cannot be read.
func (t instantsTable) readOrNil(dbCtx *DatabaseContext, id int64) *[]MatchInstant {
	instants, err := t.read(dbCtx, id)
	if err != nil {
		log.Errorf("%s", err)
		return nil
	}
	return instants
}

// GetMatchInstants returns a league match's per-minute instants (see SaveLeagueMatchResultTx).
func GetMatchInstants(dbCtx *DatabaseContext, matchId int64) *[]MatchInstant {
	return leagueInstants.readOrNil(dbCtx, matchId)
}

// GetFriendlyInstants returns a friendly's per-minute instants (see SaveFriendlyResultTx).
func GetFriendlyInstants(dbCtx *DatabaseContext, matchId int64) *[]MatchInstant {
	return friendlyInstants.readOrNil(dbCtx, matchId)
}

// GetCupTieInstants returns a cup tie's per-minute instants (see SaveCupTieResultTx).
func GetCupTieInstants(dbCtx *DatabaseContext, tieId int64) (*[]MatchInstant, error) {
	return cupTieInstants.read(dbCtx, tieId)
}
