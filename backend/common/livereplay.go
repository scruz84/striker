package common

import "fmt"

// StoredReplay is everything a live broadcast replays, read back from a played fixture's stored
// result rather than from the simulation that produced it - see LoadStoredReplay.
type StoredReplay struct {
	Home                int64
	Away                int64
	HomeGoals           int
	AwayGoals           int
	FirstHalfAddedTime  int
	SecondHalfAddedTime int
	Events              []Event
	Instants            []MatchInstant
	// HomeLineup/AwayLineup are the XIs the match kicked off with (substitutions not applied), and
	// HomePlayers/AwayPlayers their squads; either side may be nil when it could not be read.
	HomeLineup  *Lineup
	AwayLineup  *Lineup
	HomePlayers *map[int64]Player
	AwayPlayers *map[int64]Player
}

const getLeagueReplayHeaderStmtSql = "SELECT home_team_id, away_team_id, home_goals, away_goals, first_half_added_time, second_half_added_time " +
	"FROM matches WHERE match_id = $1 AND played = true"
const getCupTieReplayHeaderStmtSql = "SELECT home_team_id, away_team_id, home_goals, away_goals, first_half_added_time, second_half_added_time " +
	"FROM cup_ties WHERE tie_id = $1 AND played = true"
const getFriendlyReplayHeaderStmtSql = "SELECT home_team_id, away_team_id, home_goals, away_goals, first_half_added_time, second_half_added_time " +
	"FROM friendly_matches WHERE match_id = $1 AND played = true"

// LoadStoredReplay reads what a played fixture's live broadcast publishes - its events, its
// minute-by-minute instants, the starting XIs and squads, the added time and the final score -
// from the stored result (kind is MatchKindLeague, MatchKindCup or MatchKindFriendly). The engine
// uses it to resume a broadcast whose replay stopped with the engine that ran it.
func LoadStoredReplay(dbCtx *DatabaseContext, kind string, id int64) (*StoredReplay, error) {
	var headerSql string
	switch kind {
	case MatchKindLeague:
		headerSql = getLeagueReplayHeaderStmtSql
	case MatchKindCup:
		headerSql = getCupTieReplayHeaderStmtSql
	case MatchKindFriendly:
		headerSql = getFriendlyReplayHeaderStmtSql
	default:
		return nil, fmt.Errorf("unknown match kind %q", kind)
	}
	replay := &StoredReplay{}
	if err := dbCtx.Db.QueryRow(headerSql, id).Scan(&replay.Home, &replay.Away, &replay.HomeGoals, &replay.AwayGoals,
		&replay.FirstHalfAddedTime, &replay.SecondHalfAddedTime); err != nil {
		return nil, err
	}

	teams := []int64{replay.Home, replay.Away}
	var lineups *map[int64]*Lineup
	var err error
	switch kind {
	case MatchKindLeague:
		if events := GetMatchEvents(dbCtx, id); events != nil {
			replay.Events = *events
		} else {
			return nil, fmt.Errorf("could not read the events of league match %d", id)
		}
		if instants := GetMatchInstants(dbCtx, id); instants != nil {
			replay.Instants = *instants
		} else {
			return nil, fmt.Errorf("could not read the instants of league match %d", id)
		}
		lineups, err = GetLineupsForMatch(dbCtx, id, &teams)
	case MatchKindCup:
		if replay.Events, err = GetCupTieEvents(dbCtx, id); err != nil {
			return nil, err
		}
		instants, err := GetCupTieInstants(dbCtx, id)
		if err != nil {
			return nil, err
		}
		replay.Instants = *instants
		lineups, err = GetLineupsForCupTie(dbCtx, id, teams)
	case MatchKindFriendly:
		if events := GetFriendlyEvents(dbCtx, id); events != nil {
			replay.Events = *events
		} else {
			return nil, fmt.Errorf("could not read the events of friendly %d", id)
		}
		if instants := GetFriendlyInstants(dbCtx, id); instants != nil {
			replay.Instants = *instants
		} else {
			return nil, fmt.Errorf("could not read the instants of friendly %d", id)
		}
		lineups, err = GetLineupsForFriendly(dbCtx, id, teams)
	}
	// Without the lineups the replay still has every event and minute; only the lineups message
	// (already published, in every case but a broadcast that died before its first message) and
	// the pitch updates after a substitution are left out.
	if err != nil || lineups == nil {
		return replay, nil
	}
	replay.HomeLineup = (*lineups)[replay.Home]
	replay.AwayLineup = (*lineups)[replay.Away]
	if replay.HomeLineup != nil && replay.AwayLineup != nil {
		homePlayers, errHome := GetPlayersForMatchTeam(dbCtx, replay.Home, replay.HomeLineup)
		awayPlayers, errAway := GetPlayersForMatchTeam(dbCtx, replay.Away, replay.AwayLineup)
		if errHome == nil && errAway == nil {
			home, away := playerListToMap(homePlayers), playerListToMap(awayPlayers)
			replay.HomePlayers, replay.AwayPlayers = &home, &away
		}
	}
	return replay, nil
}
