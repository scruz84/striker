package common

import (
	"database/sql"
	"strings"
)

const repeatedTeamNamesBackfill = "repeated_cpu_club_names"

// The marker row is also the lock: a second replica starting at the same time waits here for the
// first one to commit, then finds the row and does nothing.
const ClaimSchemaBackfillStmtSql = "INSERT INTO schema_backfills (name) VALUES ($1) ON CONFLICT (name) DO NOTHING"

const GetAllTeamNamesStmtSql = "SELECT country, name FROM teams"

// Clubs in the order they get to keep a repeated name: owned ones first, then the higher tier, then
// the older club.
const GetClubsByNamePriorityStmtSql = "SELECT t.team_id, t.country, t.name, t.owner_id IS NOT NULL FROM teams t " +
	"LEFT JOIN leagues l ON l.league_id = t.league_id " +
	"WHERE NOT t.is_national_team AND t.dissolved_season IS NULL " +
	"ORDER BY t.country, t.owner_id IS NULL, l.tier NULLS LAST, t.team_id"

// The owner is checked again in case a user claimed the club since it was read.
const RenameCpuClubStmtSql = "UPDATE teams SET name = $1 WHERE team_id = $2 AND owner_id IS NULL"

// RenameRepeatedCpuClubs gives a new name to the CPU clubs that share theirs with another club of
// their country, from worlds created before names were unique (see UniqueTeamName). One club keeps
// each repeated name - a user's club always does - and no user's club is ever renamed. It runs once
// per database and returns how many clubs it renamed.
func RenameRepeatedCpuClubs(dbCtx *DatabaseContext) (int, error) {
	tx, err := dbCtx.Db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	claimed, err := tx.Exec(ClaimSchemaBackfillStmtSql, repeatedTeamNamesBackfill)
	if err != nil {
		return 0, err
	}
	if n, err := claimed.RowsAffected(); err != nil || n == 0 {
		return 0, err
	}
	renamed, err := renameRepeatedCpuClubsTx(tx)
	if err != nil {
		return 0, err
	}
	return renamed, tx.Commit()
}

func renameRepeatedCpuClubsTx(tx *sql.Tx) (int, error) {
	// Every name in use, dissolved clubs and national teams included: a new name repeats none.
	taken := make(map[string]map[string]bool)
	names, err := tx.Query(GetAllTeamNamesStmtSql)
	if err != nil {
		return 0, err
	}
	defer names.Close()
	for names.Next() {
		var country, name string
		if err := names.Scan(&country, &name); err != nil {
			return 0, err
		}
		if taken[country] == nil {
			taken[country] = make(map[string]bool)
		}
		taken[country][strings.ToLower(name)] = true
	}
	if err := names.Err(); err != nil {
		return 0, err
	}

	type club struct {
		id      int64
		country string
	}
	var repeated []club
	seen := make(map[string]bool)
	clubs, err := tx.Query(GetClubsByNamePriorityStmtSql)
	if err != nil {
		return 0, err
	}
	defer clubs.Close()
	for clubs.Next() {
		var c club
		var name string
		var owned bool
		if err := clubs.Scan(&c.id, &c.country, &name, &owned); err != nil {
			return 0, err
		}
		key := c.country + "\x00" + strings.ToLower(name)
		if seen[key] && !owned {
			repeated = append(repeated, c)
		}
		seen[key] = true
	}
	if err := clubs.Err(); err != nil {
		return 0, err
	}

	renamed := 0
	for _, c := range repeated {
		name := pickFreeTeamName(c.country, taken[c.country])
		result, err := tx.Exec(RenameCpuClubStmtSql, name, c.id)
		if err != nil {
			return 0, err
		}
		if n, err := result.RowsAffected(); err != nil {
			return 0, err
		} else if n == 1 {
			taken[c.country][strings.ToLower(name)] = true
			renamed++
		}
	}
	return renamed, nil
}
