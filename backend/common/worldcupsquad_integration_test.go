package common

import (
	"database/sql"
	"testing"
)

// worldCupSquadFixture is one country entered in a fresh, running World Cup: its national team,
// an opponent's, the club (owned by ownerId) that employs every one of its players, and the
// players themselves, strongest first.
type worldCupSquadFixture struct {
	db         *sql.DB
	dbCtx      *DatabaseContext
	country    string
	worldCupId int64
	groupId    int64
	national   int64
	opponent   int64
	club       int64
	ownerId    int64
	players    []int64
}

// newWorldCupSquadFixture creates country (and opponentCountry) with 30 eligible players - 4
// goalkeepers and 26 outfield players - at one owned club, and a running World Cup with both
// national teams in its group A. When the test ends the players are deleted and the World Cup is
// marked completed, so it never pauses another test's friendlies.
func newWorldCupSquadFixture(t *testing.T, country string, opponentCountry string) *worldCupSquadFixture {
	t.Helper()
	db, dbCtx := openEngineLocksTestDb(t)
	f := &worldCupSquadFixture{db: db, dbCtx: dbCtx, country: country}
	f.exec(t, `INSERT INTO countries (name, current_season) VALUES ($1, 1), ($2, 1) ON CONFLICT (name) DO NOTHING`, country, opponentCountry)
	f.exec(t, `UPDATE players SET birth_country = NULL WHERE birth_country = $1`, country)
	// The players this creates are strong, so they would crowd other tests' market searches in this
	// shared database; every reference to a player cascades or nulls out on delete.
	t.Cleanup(func() {
		if _, err := db.Exec(`DELETE FROM players WHERE birth_country = $1`, country); err != nil {
			t.Logf("removing %s's test players: %s", country, err)
		}
	})
	league := f.scan(t, `INSERT INTO leagues (country, group_number, name, tier) VALUES ($1, 1, $2, 1) RETURNING league_id`, country, country+"1")
	f.ownerId = f.scan(t, `INSERT INTO users (name, provider, email) VALUES ($1::text, 'dev', $1::text || '-' || extract(epoch from clock_timestamp())::text || '@example.test') RETURNING user_id`, country+"-owner")
	f.club = f.scan(t, `INSERT INTO teams (name, country, league_id, budget, owner_id) VALUES ($1, $2, $3, 100000, $4) RETURNING team_id`, country+" Club", country, league, f.ownerId)
	var err error
	if f.national, err = ensureNationalTeam(dbCtx, country); err != nil {
		t.Fatal(err)
	}
	if f.opponent, err = ensureNationalTeam(dbCtx, opponentCountry); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		f.players = append(f.players, f.addPlayer(t, 85-i, 10, 10, 10))
	}
	for i := 0; i < 26; i++ {
		skill := 80 - i
		switch i % 3 {
		case 0:
			f.players = append(f.players, f.addPlayer(t, 5, skill, 30, 20))
		case 1:
			f.players = append(f.players, f.addPlayer(t, 5, 30, skill, 30))
		default:
			f.players = append(f.players, f.addPlayer(t, 5, 20, 40, skill))
		}
	}

	if f.worldCupId, err = CreateWorldCup(dbCtx, 0, "Squad Test World Cup"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`UPDATE world_cups SET completed = true WHERE world_cup_id = $1`, f.worldCupId)
	})
	if f.groupId, err = CreateWorldCupGroup(dbCtx, f.worldCupId, "A"); err != nil {
		t.Fatal(err)
	}
	for _, teamId := range []int64{f.national, f.opponent} {
		if err := AddWorldCupGroupTeam(dbCtx, f.groupId, teamId); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *worldCupSquadFixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := f.db.Exec(query, args...); err != nil {
		t.Fatalf("%s: %s", query, err)
	}
}

func (f *worldCupSquadFixture) scan(t *testing.T, query string, args ...any) int64 {
	t.Helper()
	var id int64
	if err := f.db.QueryRow(query, args...).Scan(&id); err != nil {
		t.Fatalf("%s: %s", query, err)
	}
	return id
}

func (f *worldCupSquadFixture) addPlayer(t *testing.T, gk, def, mid, shot int) int64 {
	t.Helper()
	return f.scan(t, `INSERT INTO players (team_id, first_name, last_name, birth_day, goal_keeper, defense, "lateral", pass, midfield,
		dribbling, shot, "header", quick, creative, technical, avatar, wage, age, contract_years_remaining, birth_country)
		VALUES ($1, 'Wc', 'Player', 0, $2, $3, 30, $4, $4, $5, $5, false, false, false, false, '', 100, 27, 3, $6) RETURNING player_id`,
		f.club, gk, def, mid, shot, f.country)
}

func (f *worldCupSquadFixture) squad(t *testing.T) map[int64]bool {
	t.Helper()
	ids, err := GetWorldCupSquadPlayerIds(f.dbCtx, f.worldCupId, f.national)
	if err != nil {
		t.Fatal(err)
	}
	squad := make(map[int64]bool, len(ids))
	for _, id := range ids {
		squad[id] = true
	}
	return squad
}

func (f *worldCupSquadFixture) callUpNotifications(t *testing.T) int64 {
	t.Helper()
	return f.scan(t, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND notification_type = $2`, f.ownerId, NOTIFICATION_CALL_UP)
}

func (f *worldCupSquadFixture) groupMatch(t *testing.T, round int) int64 {
	t.Helper()
	matchId := f.scan(t, `INSERT INTO friendly_matches (home_team_id, away_team_id, match_date) VALUES ($1, $2, now() + interval '20 hours') RETURNING match_id`, f.national, f.opponent)
	if err := LinkWorldCupGroupMatch(f.dbCtx, f.groupId, round, matchId); err != nil {
		t.Fatal(err)
	}
	return matchId
}

// world-cup "World Cup squad": "Squad named at the start" - calling up a squad saves 23 players and
// notifies their club once each, linking to the World Cup tab; calling it up again changes nothing.
func TestCallUpWorldCupSquad_SavesOnceAndNotifiesOnce(t *testing.T) {
	f := newWorldCupSquadFixture(t, "wq", "wr")

	for i := 0; i < 2; i++ {
		if err := CallUpWorldCupSquad(f.dbCtx, f.worldCupId, f.national, f.country, true); err != nil {
			t.Fatalf("CallUpWorldCupSquad #%d: %s", i+1, err)
		}
	}
	if got := len(f.squad(t)); got != WorldCupSquadSize {
		t.Errorf("squad of %d, want %d", got, WorldCupSquadSize)
	}
	if got := f.callUpNotifications(t); got != WorldCupSquadSize {
		t.Errorf("%d call-up notifications, want one per squad player (%d)", got, WorldCupSquadSize)
	}
	linked := f.scan(t, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND notification_type = $2 AND link = $3`, f.ownerId, NOTIFICATION_CALL_UP, worldCupSquadNotificationLink)
	if linked != WorldCupSquadSize {
		t.Errorf("%d notifications link to the World Cup tab, want %d", linked, WorldCupSquadSize)
	}

	squads, err := GetWorldCupSquads(f.dbCtx, f.worldCupId, f.club)
	if err != nil {
		t.Fatal(err)
	}
	if len(squads) != 1 || squads[0].TeamId != f.national || len(squads[0].Players) != WorldCupSquadSize {
		t.Fatalf("GetWorldCupSquads = %+v, want one squad of %d for team %d", squads, WorldCupSquadSize, f.national)
	}
	for _, p := range squads[0].Players {
		if !p.MyPlayer || p.ClubTeamId != f.club {
			t.Errorf("player %d: myPlayer=%v club=%d, want marked as the viewer's club %d", p.PlayerId, p.MyPlayer, p.ClubTeamId, f.club)
		}
	}
	if squads[0].Players[0].BestPosition != GOALKEEPER {
		t.Errorf("squad starts with position %d, want goalkeepers first", squads[0].Players[0].BestPosition)
	}
}

// world-cup "World Cup squad": "Injured during the tournament" - a group match's XI is picked only
// from the squad's fit players: a squad player injured since the squad was named sits it out, a
// player who was not called up is never picked however strong he becomes, and no club is notified
// again.
func TestSetNationalTeamLineup_WorldCupGroupMatchUsesSquad(t *testing.T) {
	f := newWorldCupSquadFixture(t, "wt", "wu")
	if err := CallUpWorldCupSquad(f.dbCtx, f.worldCupId, f.national, f.country, true); err != nil {
		t.Fatal(err)
	}
	squad := f.squad(t)
	notifiedBefore := f.callUpNotifications(t)

	// The first-choice keeper is injured after the squad was named, and a new star appears.
	keeper := f.players[0]
	if !squad[keeper] {
		t.Fatalf("the best keeper %d should be in the squad", keeper)
	}
	f.exec(t, `INSERT INTO player_unavailability (player_id, reason, matches_remaining) VALUES ($1, $2, 2)`, keeper, UNAVAILABLE_INJURY)
	star := f.addPlayer(t, 5, 20, 60, 99)

	matchId := f.groupMatch(t, 1)
	if err := SetNationalTeamLineup(f.dbCtx, matchId, f.national, f.country); err != nil {
		t.Fatalf("SetNationalTeamLineup: %s", err)
	}
	lineup, ok, err := GetFriendlyLineup(f.dbCtx, matchId, f.national)
	if err != nil || !ok {
		t.Fatalf("GetFriendlyLineup: ok=%v err=%v", ok, err)
	}
	if len(lineup.Positions) != 11 {
		t.Fatalf("%d starters, want 11", len(lineup.Positions))
	}
	for _, p := range lineup.Positions {
		if !squad[p.PlayerId] {
			t.Errorf("starter %d is not in the World Cup squad", p.PlayerId)
		}
		if p.PlayerId == keeper {
			t.Errorf("the injured keeper %d was picked", keeper)
		}
		if p.PlayerId == star {
			t.Errorf("the uncalled star %d was picked", star)
		}
	}
	if got := f.callUpNotifications(t); got != notifiedBefore {
		t.Errorf("%d call-up notifications after the group match's XI, want still %d", got, notifiedBefore)
	}
}

// world-cup "World Cup squad": a knockout tie's XI also comes from the squad.
func TestSetNationalTeamCupTieLineup_WorldCupKnockoutUsesSquad(t *testing.T) {
	f := newWorldCupSquadFixture(t, "wv", "ww")
	if err := CallUpWorldCupSquad(f.dbCtx, f.worldCupId, f.national, f.country, false); err != nil {
		t.Fatal(err)
	}
	squad := f.squad(t)
	star := f.addPlayer(t, 5, 20, 60, 99)

	cupId, err := CreateInternationalCup(f.dbCtx, "world", 0, "Squad Test World Cup")
	if err != nil {
		t.Fatal(err)
	}
	tieId := f.scan(t, `INSERT INTO cup_ties (cup_id, round, slot_number, home_team_id, away_team_id, match_date) VALUES ($1, 1, 1, $2, $3, now() + interval '20 hours') RETURNING tie_id`, cupId, f.national, f.opponent)
	if err := SetNationalTeamCupTieLineup(f.dbCtx, tieId, f.national, f.country); err != nil {
		t.Fatalf("SetNationalTeamCupTieLineup: %s", err)
	}
	lineup, ok, err := GetCupTieLineup(f.dbCtx, tieId, f.national)
	if err != nil || !ok {
		t.Fatalf("GetCupTieLineup: ok=%v err=%v", ok, err)
	}
	if len(lineup.Positions) != 11 {
		t.Fatalf("%d starters, want 11", len(lineup.Positions))
	}
	for _, p := range lineup.Positions {
		if !squad[p.PlayerId] || p.PlayerId == star {
			t.Errorf("starter %d is not in the World Cup squad", p.PlayerId)
		}
	}
	if got := f.callUpNotifications(t); got != 0 {
		t.Errorf("%d call-up notifications, want none for a knockout XI", got)
	}
}

// world-cup "World Cup squad": "World Cup started before squads" - a running World Cup with no
// squad saved calls one up on first use, without notifying anyone, and keeps using it.
func TestSetNationalTeamLineup_WorldCupWithoutSquadCallsOneUp(t *testing.T) {
	f := newWorldCupSquadFixture(t, "wx", "wy")

	first := f.groupMatch(t, 1)
	if err := SetNationalTeamLineup(f.dbCtx, first, f.national, f.country); err != nil {
		t.Fatalf("SetNationalTeamLineup: %s", err)
	}
	squad := f.squad(t)
	if len(squad) != WorldCupSquadSize {
		t.Fatalf("squad of %d after first use, want %d", len(squad), WorldCupSquadSize)
	}
	if got := f.callUpNotifications(t); got != 0 {
		t.Errorf("%d call-up notifications, want none for a squad named mid-tournament", got)
	}

	star := f.addPlayer(t, 5, 20, 60, 99)
	second := f.groupMatch(t, 2)
	if err := SetNationalTeamLineup(f.dbCtx, second, f.national, f.country); err != nil {
		t.Fatalf("SetNationalTeamLineup: %s", err)
	}
	if got := len(f.squad(t)); got != WorldCupSquadSize {
		t.Errorf("squad of %d after second use, want it unchanged at %d", got, WorldCupSquadSize)
	}
	lineup, _, err := GetFriendlyLineup(f.dbCtx, second, f.national)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range lineup.Positions {
		if p.PlayerId == star {
			t.Errorf("the uncalled star %d was picked", star)
		}
	}
}

// national-teams "Friendly pairing": "World Cup running" - while a World Cup is active the pairing
// pass schedules no national-team friendly, and once it is over it pairs those countries again.
func TestScheduleNationalTeamFriendlies_SkipsWhileWorldCupRunning(t *testing.T) {
	db, dbCtx := openEngineLocksTestDb(t)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatalf("%s: %s", query, err)
		}
	}
	// Any World Cup another test left active is paused, so this test controls whether one runs.
	activeWorldCups, err := GetActiveWorldCupIds(dbCtx)
	if err != nil {
		t.Fatal(err)
	}
	if len(activeWorldCups) > 0 {
		exec(`UPDATE world_cups SET completed = true WHERE world_cup_id = ANY($1)`, activeWorldCups)
		t.Cleanup(func() {
			db.Exec(`UPDATE world_cups SET completed = false WHERE world_cup_id = ANY($1)`, activeWorldCups)
		})
	}

	countries := []string{"wz1", "wz2"}
	teamIds := make([]int64, 0, len(countries))
	for _, country := range countries {
		exec(`INSERT INTO countries (name, current_season) VALUES ($1, 1) ON CONFLICT (name) DO NOTHING`, country)
		teamId, err := ensureNationalTeam(dbCtx, country)
		if err != nil {
			t.Fatal(err)
		}
		teamIds = append(teamIds, teamId)
	}
	// No fixture of theirs, played or not, so both are free and rested.
	exec(`DELETE FROM friendly_matches WHERE home_team_id = ANY($1) OR away_team_id = ANY($1)`, teamIds)
	pending := func() int {
		t.Helper()
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM friendly_matches WHERE played = false AND (home_team_id = ANY($1) OR away_team_id = ANY($1))`, teamIds).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	worldCupId, err := CreateWorldCup(dbCtx, 0, "Friendly Pause World Cup")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`UPDATE world_cups SET completed = true WHERE world_cup_id = $1`, worldCupId)
		db.Exec(`DELETE FROM friendly_matches WHERE played = false AND (home_team_id = ANY($1) OR away_team_id = ANY($1))`, teamIds)
	})

	if err := ScheduleNationalTeamFriendlies(dbCtx); err != nil {
		t.Fatalf("ScheduleNationalTeamFriendlies: %s", err)
	}
	if n := pending(); n != 0 {
		t.Errorf("%d national-team friendlies scheduled for %v during a World Cup, want 0", n, countries)
	}

	exec(`UPDATE world_cups SET completed = true WHERE world_cup_id = $1`, worldCupId)
	if err := ScheduleNationalTeamFriendlies(dbCtx); err != nil {
		t.Fatalf("ScheduleNationalTeamFriendlies: %s", err)
	}
	if n := pending(); n == 0 {
		t.Errorf("no friendly scheduled for %v once the World Cup is over", countries)
	}
}
