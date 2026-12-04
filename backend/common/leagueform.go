package common

import "time"

// LeagueFormLength is how many of a team's latest league results the classification shows as its
// "form" (the V/E/D strip next to each row).
const LeagueFormLength = 5

// Form results, from the team's own point of view - the same letters the frontend maps to its
// win/draw/loss chips.
const (
	FormWin  = "W"
	FormDraw = "D"
	FormLoss = "L"
)

// GetLeagueFormMatchesStmtSql lists a league season's finished matches oldest first. match_date <= $3
// leaves out a match still inside its live-broadcast window (see LiveBroadcastWindow), exactly like
// the head-to-head summary: a result must not show up in a table while the same match still reads
// "LIVE" everywhere else.
const GetLeagueFormMatchesStmtSql = "SELECT home_team_id, away_team_id, home_goals, away_goals " +
	"FROM matches WHERE league_id = $1 AND season = $2 AND played = true AND match_date <= $3 " +
	"ORDER BY match_date ASC, match_id ASC"

type leagueFormMatch struct {
	homeTeamId int64
	awayTeamId int64
	homeGoals  int
	awayGoals  int
}

// GetLeagueForm returns, for every team that has played in the league this season, its last
// LeagueFormLength results oldest first (so the latest is last, as the dashboard's own form strip
// reads). Teams with no finished match are absent from the map.
func GetLeagueForm(dbCtx *DatabaseContext, leagueId int64, season int) (map[int64][]string, error) {
	return getLeagueFormAt(dbCtx, leagueId, season, LiveBroadcastCutoff())
}

func getLeagueFormAt(dbCtx *DatabaseContext, leagueId int64, season int, cutoff time.Time) (map[int64][]string, error) {
	rows, err := dbCtx.Db.Query(GetLeagueFormMatchesStmtSql, leagueId, season, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := make([]leagueFormMatch, 0)
	for rows.Next() {
		var m leagueFormMatch
		if err := rows.Scan(&m.homeTeamId, &m.awayTeamId, &m.homeGoals, &m.awayGoals); err != nil {
			return nil, err
		}
		matches = append(matches, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return buildLeagueForm(matches, LeagueFormLength), nil
}

// buildLeagueForm folds matches (oldest first) into each team's latest `limit` results. Pure so it
// is testable without a database.
func buildLeagueForm(matches []leagueFormMatch, limit int) map[int64][]string {
	form := make(map[int64][]string)
	add := func(teamId int64, own, other int) {
		result := FormDraw
		switch {
		case own > other:
			result = FormWin
		case own < other:
			result = FormLoss
		}
		results := append(form[teamId], result)
		if len(results) > limit {
			results = results[len(results)-limit:]
		}
		form[teamId] = results
	}
	for _, m := range matches {
		add(m.homeTeamId, m.homeGoals, m.awayGoals)
		add(m.awayTeamId, m.awayGoals, m.homeGoals)
	}
	return form
}
