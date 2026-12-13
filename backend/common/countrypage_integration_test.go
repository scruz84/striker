package common

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// TestCountryPage_FromTheStoredData runs against a real Postgres (STRIKER_TEST_DB_DSN, skipped when
// unset) and pins openspec/specs/country-page: the players of the year and national players
// rankings (all divisions, players abroad, minimums, nothing still on air), the summary's counts,
// history, human clubs, record signing, national team and World Cup finish, and the transfers.
func TestCountryPage_FromTheStoredData(t *testing.T) {
	db, dbCtx := openTransfersTestDB(t)
	mustScan := func(dest any, query string, args ...any) {
		t.Helper()
		if err := db.QueryRow(query, args...).Scan(dest); err != nil {
			t.Fatalf("%s: %s", query, err)
		}
	}
	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatalf("%s: %s", query, err)
		}
	}
	league := func(country string, tier int, name string) int64 {
		var id int64
		mustScan(&id, `INSERT INTO leagues (country, group_number, name, tier) VALUES ($1, 1, $2, $3) RETURNING league_id`, country, name, tier)
		return id
	}
	team := func(name, country string, leagueId int64) int64 {
		var id int64
		mustScan(&id, `INSERT INTO teams (name, country, league_id) VALUES ($1, $2, $3) RETURNING team_id`, name, country, leagueId)
		return id
	}
	daysAgo := func(d int) time.Time { return time.Now().Add(-time.Duration(d) * 24 * time.Hour) }
	match := func(leagueId, home, away int64, at time.Time) int64 {
		var id int64
		mustScan(&id, `INSERT INTO matches (league_id, season, played, match_date, home_team_id, away_team_id, home_goals, away_goals)
			VALUES ($1, 1, true, $2, $3, $4, 1, 0) RETURNING match_id`, leagueId, at, home, away)
		return id
	}
	stat := func(matchId, playerId, teamId, leagueId int64, at time.Time, rating float64, goals, yellows int) {
		mustExec(`INSERT INTO player_match_stats (kind, match_id, player_id, team_id, kickoff, season, competition, competition_id,
			appeared, started, minutes, rated, rating, goals, yellow_cards) VALUES ('league', $1, $2, $3, $4, 1, 1, $5, true, true, 90, true, $6, $7, $8)`,
			matchId, playerId, teamId, at, leagueId, rating, goals, yellows)
	}

	cx := unusedTestCountryCode(t, db, 'x')
	cy := unusedTestCountryCode(t, db, 'y')
	seedTransfersCountry(t, db, cx)
	seedTransfersCountry(t, db, cy)
	l1, l2, ly := league(cx, 1, "X Primera"), league(cx, 2, "X Segunda"), league(cy, 1, "Y Primera")
	x1, x2, x3, x4 := team("X One", cx, l1), team("X Two", cx, l1), team("X Three", cx, l2), team("X Four", cx, l2)
	y1, y2 := team("Y One", cy, ly), team("Y Two", cy, ly)
	var userId int64
	mustScan(&userId, `INSERT INTO users (name, provider, email, country) VALUES ('Secret Name', 'test', $1, $2) RETURNING user_id`,
		cx+"-owner@example.test", cx)
	mustExec(`UPDATE teams SET owner_id = $1 WHERE team_id = $2`, userId, x1)

	pA := seedTransfersPlayer(t, db, x1, cx) // home-grown, top flight
	pB := seedTransfersPlayer(t, db, y1, cx) // abroad
	pC := seedTransfersPlayer(t, db, x3, cy) // foreigner in the second division
	pD := seedTransfersPlayer(t, db, x2, cx) // too few matches
	mustExec(`UPDATE players SET first_name = CASE player_id WHEN $1 THEN 'A' WHEN $2 THEN 'B' WHEN $3 THEN 'C' ELSE 'D' END
		WHERE player_id IN ($1, $2, $3, $4)`, pA, pB, pC, pD)

	// Top flight: four matches, pA scores in each (4 goals, one yellow, MVP 11); pD plays one.
	for d := 1; d <= 4; d++ {
		m := match(l1, x1, x2, daysAgo(d))
		yellows := 0
		if d == 1 {
			yellows = 1
		}
		stat(m, pA, x1, l1, daysAgo(d), 7.0, 1, yellows)
		if d == 1 {
			stat(m, pD, x2, l1, daysAgo(d), 9.5, 0, 0)
		}
	}
	// Still on air: five goals that must not count yet.
	live := match(l1, x1, x2, time.Now())
	stat(live, pA, x1, l1, time.Now(), 10, 5, 0)
	// Second division: two matches, pC scores 3 with an 8.0 average.
	for d := 1; d <= 2; d++ {
		m := match(l2, x3, x4, daysAgo(d))
		stat(m, pC, x3, l2, daysAgo(d), 8.0, d, 0)
	}
	// Abroad: four matches with a 7.5 average and one goal.
	for d := 1; d <= 4; d++ {
		m := match(ly, y1, y2, daysAgo(d))
		goals := 0
		if d == 2 {
			goals = 1
		}
		stat(m, pB, y1, ly, daysAgo(d), 7.5, goals, 0)
	}

	ids := func(lines []CountryPlayerLine) []int64 {
		out := make([]int64, 0, len(lines))
		for _, l := range lines {
			out = append(out, l.PlayerId)
		}
		return out
	}
	same := func(got, want []int64) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range got {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}

	goals, err := GetCountryLeaders(dbCtx, cx, LeadersGoals)
	if err != nil {
		t.Fatalf("goals leaders: %s", err)
	}
	if !same(ids(goals), []int64{pA, pC}) || goals[0].Goals != 4 || goals[0].LeagueId != l1 || goals[1].LeagueTier != 2 {
		t.Errorf("goals leaders = %+v, want A (4, the live goals left out) then C from the second division", goals)
	}
	rating, err := GetCountryLeaders(dbCtx, cx, LeadersRating)
	if err != nil {
		t.Fatalf("rating leaders: %s", err)
	}
	// The busiest team played 4 matches: 144 minutes needed, so D's single 9.5 is out.
	if !same(ids(rating), []int64{pC, pA}) {
		t.Errorf("rating leaders = %v, want C then A", ids(rating))
	}
	mvp, err := GetCountryLeaders(dbCtx, cx, LeadersMvp)
	if err != nil {
		t.Fatalf("mvp leaders: %s", err)
	}
	if !same(ids(mvp), []int64{pA, pC}) || mvp[0].MvpScore != 11 || mvp[1].MvpScore != 9 {
		t.Errorf("mvp leaders = %+v, want A (11) then C (9)", mvp)
	}

	nationals, err := GetCountryNationals(dbCtx, cx)
	if err != nil {
		t.Fatalf("nationals: %s", err)
	}
	if !same(ids(nationals), []int64{pB, pA}) || nationals[0].TeamCountry != cy || nationals[0].TeamId != y1 {
		t.Errorf("nationals = %+v, want B abroad (7.5) then A (7.0), D without enough matches", nationals)
	}

	// History, human clubs, transfers.
	for season, champion := range map[int]int64{1: x1, 2: x1, 3: x2} {
		mustExec(`INSERT INTO season_history (team_id, season, league_id, league_name, final_position, points) VALUES ($1, $2, $3, 'X Primera', 1, 60)`,
			champion, season, l1)
	}
	if err := RecordPlayerSeasonAward(dbCtx, l1, 3, AwardGoldenBoot, pA, 20); err != nil {
		t.Fatalf("award: %s", err)
	}
	mustExec(`INSERT INTO classification (league_id, team_id, season, matches, points) VALUES ($1, $2, 1, 4, 10), ($1, $3, 1, 4, 3)`, l1, x1, x2)
	mustExec(InsertPlayerTransferStmtSql, pC, y1, x3, 500000, PLAYER_TRANSFER_OFFER, STRIKER, 25, 60)
	mustExec(InsertPlayerTransferStmtSql, pB, x1, y1, 900000, PLAYER_TRANSFER_OFFER, STRIKER, 25, 60)

	// National team: a played friendly where A started, an upcoming one, and a World Cup final lost.
	ntX, err := CreateNationalTeam(dbCtx, cx)
	if err != nil {
		t.Fatalf("national team: %s", err)
	}
	ntY, err := CreateNationalTeam(dbCtx, cy)
	if err != nil {
		t.Fatalf("national team: %s", err)
	}
	var friendly, lineup, upcoming int64
	mustScan(&friendly, `INSERT INTO friendly_matches (home_team_id, away_team_id, match_date, played, home_goals, away_goals)
		VALUES ($1, $2, $3, true, 2, 1) RETURNING match_id`, ntX, ntY, daysAgo(3))
	mustScan(&lineup, `INSERT INTO friendly_lineup (match_id, team_id) VALUES ($1, $2) RETURNING lineup_id`, friendly, ntX)
	mustExec(`INSERT INTO friendly_lineup_positions (lineup_id, player_id, position) VALUES ($1, $2, 1)`, lineup, pA)
	// Slots whose player was deleted keep a NULL player_id (ON DELETE SET NULL) and count for nobody:
	// they used to group into one NULL row that made the whole country page answer 500.
	mustExec(`INSERT INTO friendly_lineup_positions (lineup_id, player_id, position) VALUES ($1, NULL, 2), ($1, NULL, 3)`, lineup)
	mustScan(&upcoming, `INSERT INTO friendly_matches (home_team_id, away_team_id, match_date) VALUES ($2, $1, $3) RETURNING match_id`,
		ntX, ntY, time.Now().Add(72*time.Hour))
	var cupId, worldCupId, groupId int64
	mustScan(&cupId, `INSERT INTO cups (region, season, name, completed) VALUES ('europe', 1, 'WC knockout', true) RETURNING cup_id`)
	mustScan(&worldCupId, `INSERT INTO world_cups (season, name, stage, completed, champion_team_id, knockout_cup_id)
		VALUES (1, 'Test World Cup', 'knockout', true, $1, $2) RETURNING world_cup_id`, x1, cupId)
	mustScan(&groupId, `INSERT INTO world_cup_groups (world_cup_id, group_name) VALUES ($1, 'A') RETURNING group_id`, worldCupId)
	mustExec(`INSERT INTO world_cup_group_teams (group_id, team_id) VALUES ($1, $2), ($1, $3)`, groupId, ntX, ntY)
	mustExec(`INSERT INTO cup_ties (cup_id, round, slot_number, home_team_id, away_team_id, match_date, played, home_goals, away_goals) VALUES
		($1, 1, 1, $2, $3, $5, true, 2, 0), ($1, 1, 2, $4, $6, $5, true, 1, 0), ($1, 2, 1, $2, $4, $7, true, 0, 1)`,
		cupId, ntX, ntY, x1, daysAgo(10), x2, daysAgo(9))

	overview, err := GetCountryOverview(dbCtx, cx)
	if err != nil {
		t.Fatalf("overview: %s", err)
	}
	if overview.Season != 1 || overview.Counts != (CountryCounts{Divisions: 2, Clubs: 4, HumanClubs: 1, Players: 3}) || len(overview.Leagues) != 2 {
		t.Errorf("header = season %d, %+v, %d leagues", overview.Season, overview.Counts, len(overview.Leagues))
	}
	if len(overview.Champions) != 3 || overview.Champions[0].Season != 3 || overview.Champions[0].TeamId != x2 {
		t.Errorf("champions = %+v, want season 3 first", overview.Champions)
	}
	if len(overview.MostTitles) != 2 || overview.MostTitles[0].TeamId != x1 || overview.MostTitles[0].Titles != 2 {
		t.Errorf("most titles = %+v, want X One with 2", overview.MostTitles)
	}
	if len(overview.Awards) != 1 || overview.Awards[0].PlayerId != pA || overview.Awards[0].Value != 20 {
		t.Errorf("awards = %+v", overview.Awards)
	}
	if overview.RecordSigning == nil || overview.RecordSigning.Fee != 500000 || overview.RecordSigning.BuyerTeamId != x3 {
		t.Errorf("record signing = %+v, want the 500000 paid by X Three (the 900000 was a sale)", overview.RecordSigning)
	}
	if len(overview.HumanClubs) != 1 || overview.HumanClubs[0].TeamId != x1 || overview.HumanClubs[0].Position == nil || *overview.HumanClubs[0].Position != 1 {
		t.Errorf("human clubs = %+v, want X One first in its league", overview.HumanClubs)
	}
	encoded, _ := json.Marshal(overview)
	if strings.Contains(string(encoded), "Secret Name") || strings.Contains(string(encoded), "example.test") {
		t.Error("the summary leaks a user field")
	}
	nt := overview.NationalTeam
	if nt == nil || nt.TeamId != ntX {
		t.Fatalf("national team = %+v", nt)
	}
	if nt.NextMatch == nil || nt.NextMatch.Id != upcoming || nt.NextMatch.Status != NationalMatchScheduled {
		t.Errorf("next match = %+v, want the upcoming friendly", nt.NextMatch)
	}
	if len(nt.RecentResults) == 0 || len(nt.MostCaps) != 1 || nt.MostCaps[0].PlayerId != pA || nt.MostCaps[0].Caps != 1 {
		t.Errorf("results = %d, caps = %+v", len(nt.RecentResults), nt.MostCaps)
	}
	if nt.WorldCupAppearances != 1 || nt.WorldCupTitles != 0 || nt.BestWorldCupFinish == nil ||
		nt.BestWorldCupFinish.Stage != WorldCupStageFinal || nt.BestWorldCupFinish.WorldCupId != worldCupId {
		t.Errorf("World Cups = %d apps, %d titles, best %+v, want a lost final", nt.WorldCupAppearances, nt.WorldCupTitles, nt.BestWorldCupFinish)
	}

	for _, country := range []string{cx, cy} {
		transfers, err := GetRecentCountryTransfers(dbCtx, country, 10)
		if err != nil {
			t.Fatalf("transfers: %s", err)
		}
		if len(transfers) != 2 {
			t.Errorf("%s transfers = %d, want both moves", country, len(transfers))
		}
	}
	if err := CheckCountryActive(dbCtx, cx); err != nil {
		t.Errorf("active country: %s", err)
	}
	if err := CheckCountryActive(dbCtx, "jm"+cx[:1]); err != ErrCountryNotActive {
		t.Errorf("inactive country: %v", err)
	}
}
