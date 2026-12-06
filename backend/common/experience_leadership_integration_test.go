package common

import "testing"

// Runs against a real Postgres (STRIKER_TEST_DB_DSN; skipped when unset), like accounts_integration_test.go.

func TestScannedPlayerReadsExperienceAndLeadership(t *testing.T) {
	dbCtx := accDb(t)
	leagueId := accSeedLeague(t, dbCtx.Db)
	teamId := accSeedTeam(t, dbCtx, leagueId, nil, 0)
	var rolledId, unrolledId int64
	accMust(t, dbCtx.Db.QueryRow(`SELECT player_id FROM players WHERE team_id = $1 AND NOT in_academy ORDER BY player_id LIMIT 1`, teamId).Scan(&rolledId), "picking a player")
	accMust(t, dbCtx.Db.QueryRow(`SELECT player_id FROM players WHERE team_id = $1 AND NOT in_academy ORDER BY player_id DESC LIMIT 1`, teamId).Scan(&unrolledId), "picking another player")
	if _, err := dbCtx.Db.Exec(`UPDATE players SET leadership = 82, experience_xp = 150 WHERE player_id = $1`, rolledId); err != nil {
		t.Fatal(err)
	}
	if _, err := dbCtx.Db.Exec(`UPDATE players SET leadership = -1, experience_xp = -1, specialty = -1 WHERE player_id = $1`, unrolledId); err != nil {
		t.Fatal(err)
	}

	rolled, err := GetPlayerById(dbCtx, rolledId)
	accMust(t, err, "reading the rolled player")
	if rolled.Leadership != 82 || rolled.Experience != 63 {
		t.Errorf("rolled player: leadership %d experience %d, want 82 and 63", rolled.Leadership, rolled.Experience)
	}
	unrolled, err := GetPlayerById(dbCtx, unrolledId)
	accMust(t, err, "reading the unrolled player")
	if unrolled.Leadership != 0 || unrolled.Experience != 0 || unrolled.Specialty != SpecialtyNone {
		t.Errorf("unrolled player reads as leadership %d experience %d specialty %d, want 0 0 0", unrolled.Leadership, unrolled.Experience, unrolled.Specialty)
	}

	// The squad listing and the lookup by ids go through the other two scans.
	squad, err := GetPlayersFromTeamId(dbCtx, teamId)
	accMust(t, err, "reading the squad")
	byIds, err := GetPlayersByIds(dbCtx, []int64{rolledId, unrolledId})
	accMust(t, err, "reading the players by id")
	seen := 0
	for _, p := range append(append([]*Player{}, *squad...), *byIds...) {
		if p.Id == rolledId && p.Leadership == 82 && p.Experience == 63 {
			seen++
		}
		if p.Id == unrolledId && p.Leadership == 0 && p.Experience == 0 {
			seen++
		}
	}
	if seen != 4 {
		t.Errorf("the squad listing and the lookup by ids read %d of the 4 expected rows correctly", seen)
	}
}

// Players created by the game roll their leadership and start with experience by age.
func TestCreatedPlayersRollLeadershipAndStartingExperience(t *testing.T) {
	dbCtx := accDb(t)
	leagueId := accSeedLeague(t, dbCtx.Db)
	teamId := accSeedTeam(t, dbCtx, leagueId, nil, 0)

	tx, err := dbCtx.Db.Begin()
	accMust(t, err, "begin")
	stmt, err := tx.Prepare(InsertNewPlayerStmtSql)
	accMust(t, err, "prepare")
	doCreatePlayers(dbCtx, teamId, stmt, tx, 1200, SeniorSkillMin, SeniorSkillMax, SeniorAgeMin, SeniorAgeMax, accTestCountry, false)
	doCreatePlayers(dbCtx, teamId, stmt, tx, 600, AcademySkillMin, AcademySkillMax, AcademyAgeMin, AcademyAgeMax, accTestCountry, true)
	stmt.Close()
	accMust(t, tx.Commit(), "commit")

	for _, academy := range []bool{false, true} {
		bad := accInt(t, dbCtx.Db, `SELECT count(*) FROM players WHERE team_id = $1 AND in_academy = $2 AND (leadership NOT BETWEEN 1 AND 99
			OR experience_xp < 12 * GREATEST(age - 17, 0) * 0.5 - 0.01 OR experience_xp > 12 * GREATEST(age - 17, 0) * 1.5 + 0.01)`, teamId, academy)
		if bad != 0 {
			t.Errorf("academy=%v: %d players were created with a leadership outside 1-99 or experience outside the range of their age", academy, bad)
		}
	}
	var mean float64
	accMust(t, dbCtx.Db.QueryRow(`SELECT avg(leadership) FROM players WHERE team_id = $1 AND NOT in_academy AND player_id > (SELECT max(player_id) - 1200 FROM players WHERE team_id = $1)`, teamId).Scan(&mean), "mean leadership")
	if mean < 47 || mean > 53 {
		t.Errorf("mean leadership of the new seniors %.1f, want about 50", mean)
	}
	var seniorAvg, prospectAvg float64
	accMust(t, dbCtx.Db.QueryRow(`SELECT avg(experience_xp) FROM players WHERE team_id = $1 AND NOT in_academy AND player_id > (SELECT max(player_id) - 1800 FROM players WHERE team_id = $1)`, teamId).Scan(&seniorAvg), "senior points")
	accMust(t, dbCtx.Db.QueryRow(`SELECT avg(experience_xp) FROM players WHERE team_id = $1 AND in_academy`, teamId).Scan(&prospectAvg), "prospect points")
	if !(seniorAvg > 3*prospectAvg) {
		t.Errorf("seniors start with %.0f points on average and prospects with %.0f, want a veteran gap", seniorAvg, prospectAvg)
	}
}

func TestPromotedProspectKeepsHisLeadershipAndExperience(t *testing.T) {
	dbCtx := accDb(t)
	leagueId := accSeedLeague(t, dbCtx.Db)
	teamId := accSeedTeam(t, dbCtx, leagueId, nil, 0)
	var playerId int64
	accMust(t, dbCtx.Db.QueryRow(`SELECT player_id FROM players WHERE team_id = $1 AND in_academy ORDER BY player_id LIMIT 1`, teamId).Scan(&playerId), "picking a prospect")
	if _, err := dbCtx.Db.Exec(`UPDATE players SET leadership = 91, experience_xp = 33.5 WHERE player_id = $1`, playerId); err != nil {
		t.Fatal(err)
	}
	accMust(t, PromoteFromAcademy(dbCtx, playerId, teamId), "promoting")
	var leadership int64
	var xp float64
	accMust(t, dbCtx.Db.QueryRow(`SELECT leadership, experience_xp FROM players WHERE player_id = $1 AND NOT in_academy`, playerId).Scan(&leadership, &xp), "reading the promoted player")
	if leadership != 91 || xp != 33.5 {
		t.Fatalf("the promoted prospect has leadership %d and %.1f points, want 91 and 33.5", leadership, xp)
	}
}

func TestInjectedFreeAgentsRollLeadershipAndStartingExperience(t *testing.T) {
	dbCtx := accDb(t)
	before := accInt(t, dbCtx.Db, `SELECT coalesce(max(player_id), 0) FROM players`)
	accMust(t, InjectFreeAgents(dbCtx, 500), "injecting")
	total := accInt(t, dbCtx.Db, `SELECT count(*) FROM players WHERE player_id > $1 AND team_id IS NULL`, before)
	if total < 490 {
		t.Skipf("only %d free agents injected; name pools are probably missing", total)
	}
	bad := accInt(t, dbCtx.Db, `SELECT count(*) FROM players WHERE player_id > $1 AND team_id IS NULL AND (leadership NOT BETWEEN 1 AND 99
		OR experience_xp < 12 * GREATEST(age - 17, 0) * 0.5 - 0.01 OR experience_xp > 12 * GREATEST(age - 17, 0) * 1.5 + 0.01)`, before)
	if bad != 0 {
		t.Errorf("%d injected free agents were created with a leadership or experience out of range", bad)
	}
}
