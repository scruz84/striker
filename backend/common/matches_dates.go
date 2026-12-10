package common

import (
	"database/sql"
	"time"
)

// Scoped to country - current_season now advances per country (see
// init75_season_per_country.sql), so "the previous season's last match date" must mean this one
// country's own previous season, not the latest match_date across every country. Unscoped, this
// could pick up another, still-ongoing country's own future-dated fixtures (spanning weeks
// ahead) as the "latest previous" date, pushing a freshly-generated season's first round out by
// however far that other country's season happens to run - see engine.generateMatchesForLeagueIds.
const getLatestMatchDateBeforeSeasonStmtSql = "SELECT max(m.match_date) FROM matches m " +
	"JOIN leagues l ON l.league_id = m.league_id WHERE l.country = $1 AND m.season < $2"

const getLatestStartedMatchDateStmtSql = "SELECT max(match_date) FROM matches " +
	"WHERE league_id = $1 AND season = $2 AND (played = true OR in_simulation = true)"

// GetLatestMatchDateBeforeSeason returns the latest match_date among country's own league
// matches of seasons before `season`, or nil if there are none. A match flips to played 15
// minutes before its match_date (see GetSimulableMatches), so a season can close while its last
// round is still dated in the future - the next season's first round has to be scheduled after
// it, not on top.
func GetLatestMatchDateBeforeSeason(dbCtx *DatabaseContext, country string, season int) (*time.Time, error) {
	return queryOptionalTime(dbCtx, getLatestMatchDateBeforeSeasonStmtSql, country, season)
}

// GetLatestStartedMatchDate returns the latest match_date among leagueId's already simulated (or
// being simulated) matches of `season`, or nil if none has started - the earliest a rescheduled
// round may be dated without landing on top of one of them.
func GetLatestStartedMatchDate(dbCtx *DatabaseContext, leagueId int64, season int) (*time.Time, error) {
	return queryOptionalTime(dbCtx, getLatestStartedMatchDateStmtSql, leagueId, season)
}

func queryOptionalTime(dbCtx *DatabaseContext, query string, args ...any) (*time.Time, error) {
	var latest sql.NullTime
	if err := dbCtx.Db.QueryRow(query, args...).Scan(&latest); err != nil {
		return nil, err
	}
	if !latest.Valid {
		return nil, nil
	}
	return &latest.Time, nil
}

const getLeagueMatchdayDatesStmtSql = "SELECT league_id, week_number, min(match_date) FROM matches " +
	"WHERE league_id = ANY($1) AND season = $2 GROUP BY league_id, week_number ORDER BY league_id, week_number"

// GetLeagueMatchdayDates returns, for each of leagueIds that already has fixtures for season, the
// kickoff of each of its matchdays in order (the earliest match of each week_number). A league
// with no fixtures for season is left out.
func GetLeagueMatchdayDates(dbCtx *DatabaseContext, leagueIds []int64, season int) (map[int64][]time.Time, error) {
	dates := make(map[int64][]time.Time, len(leagueIds))
	if len(leagueIds) == 0 {
		return dates, nil
	}
	rows, err := dbCtx.Db.Query(getLeagueMatchdayDatesStmtSql, leagueIds, season)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var leagueId int64
		var week int
		var date time.Time
		if err := rows.Scan(&leagueId, &week, &date); err != nil {
			return nil, err
		}
		dates[leagueId] = append(dates[leagueId], date)
	}
	return dates, rows.Err()
}
