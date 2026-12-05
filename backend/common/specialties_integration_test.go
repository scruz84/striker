package common

import (
	"testing"
)

// Runs against a real Postgres (STRIKER_TEST_DB_DSN; skipped when unset), like accounts_integration_test.go.

// specialtyShare is the share of the team's players with a specialty and the number rolled -1.
func specialtyShare(t *testing.T, dbCtx *DatabaseContext, teamId int64, academy bool) (share float64, unrolled int64) {
	t.Helper()
	total := accInt(t, dbCtx.Db, `SELECT count(*) FROM players WHERE team_id = $1 AND in_academy = $2`, teamId, academy)
	with := accInt(t, dbCtx.Db, `SELECT count(*) FROM players WHERE team_id = $1 AND in_academy = $2 AND specialty > 0`, teamId, academy)
	unrolled = accInt(t, dbCtx.Db, `SELECT count(*) FROM players WHERE team_id = $1 AND specialty NOT BETWEEN 0 AND 8`, teamId)
	return float64(with) / float64(total), unrolled
}

func TestCreatedPlayersRollTheirSpecialty(t *testing.T) {
	dbCtx := accDb(t)
	leagueId := accSeedLeague(t, dbCtx.Db)
	teamId := accSeedTeam(t, dbCtx, leagueId, nil, 0)

	// A big batch of senior and academy players, so the share is measured, not guessed.
	tx, err := dbCtx.Db.Begin()
	accMust(t, err, "begin")
	stmt, err := tx.Prepare(InsertNewPlayerStmtSql)
	accMust(t, err, "prepare")
	doCreatePlayers(dbCtx, teamId, stmt, tx, 1500, SeniorSkillMin, SeniorSkillMax, SeniorAgeMin, SeniorAgeMax, accTestCountry, false)
	doCreatePlayers(dbCtx, teamId, stmt, tx, 1500, AcademySkillMin, AcademySkillMax, AcademyAgeMin, AcademyAgeMax, accTestCountry, true)
	stmt.Close()
	accMust(t, tx.Commit(), "commit")

	// About 94% of players are not keepers and 30% of those roll one: 27% to 29%.
	for _, academy := range []bool{false, true} {
		share, unrolled := specialtyShare(t, dbCtx, teamId, academy)
		if unrolled != 0 {
			t.Fatalf("academy=%v: %d players were stored unrolled", academy, unrolled)
		}
		if share < 0.22 || share > 0.34 {
			t.Errorf("academy=%v: share with a specialty = %.3f, want about 0.28", academy, share)
		}
	}
}

func TestPromotedProspectKeepsHisSpecialty(t *testing.T) {
	dbCtx := accDb(t)
	leagueId := accSeedLeague(t, dbCtx.Db)
	teamId := accSeedTeam(t, dbCtx, leagueId, nil, 0)

	var playerId int64
	accMust(t, dbCtx.Db.QueryRow(`SELECT player_id FROM players WHERE team_id = $1 AND in_academy ORDER BY player_id LIMIT 1`, teamId).Scan(&playerId), "picking a prospect")
	accMust(t, setSpecialtyForTest(dbCtx, playerId, SpecialtyMaverick), "setting the specialty")
	accMust(t, PromoteFromAcademy(dbCtx, playerId, teamId), "promoting")
	got := accInt(t, dbCtx.Db, `SELECT specialty FROM players WHERE player_id = $1 AND NOT in_academy`, playerId)
	if got != int64(SpecialtyMaverick) {
		t.Fatalf("the promoted prospect has specialty %d, want %d", got, SpecialtyMaverick)
	}
}

func TestInjectedFreeAgentsRollTheirSpecialty(t *testing.T) {
	dbCtx := accDb(t)
	before := accInt(t, dbCtx.Db, `SELECT count(*) FROM players WHERE team_id IS NULL`)
	accMust(t, InjectFreeAgents(dbCtx, 600), "injecting")
	total := accInt(t, dbCtx.Db, `SELECT count(*) FROM players WHERE team_id IS NULL`) - before
	if total < 590 {
		t.Skipf("only %d free agents injected; name pools are probably missing", total)
	}
	with := accInt(t, dbCtx.Db, `SELECT count(*) FROM (SELECT specialty FROM players WHERE team_id IS NULL ORDER BY player_id DESC LIMIT $1) x WHERE specialty > 0`, total)
	unrolled := accInt(t, dbCtx.Db, `SELECT count(*) FROM (SELECT specialty FROM players WHERE team_id IS NULL ORDER BY player_id DESC LIMIT $1) x WHERE specialty NOT BETWEEN 0 AND 8`, total)
	if unrolled != 0 {
		t.Fatalf("%d injected free agents were stored unrolled", unrolled)
	}
	if share := float64(with) / float64(total); share < 0.20 || share > 0.36 {
		t.Errorf("share of injected free agents with a specialty = %.3f, want about 0.28", share)
	}
}

func setSpecialtyForTest(dbCtx *DatabaseContext, playerId int64, s Specialty) error {
	_, err := dbCtx.Db.Exec(`UPDATE players SET specialty = $1 WHERE player_id = $2`, int(s), playerId)
	return err
}
