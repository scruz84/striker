package common

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/scruz84/striker/resources"
)

// match-data-retention "Existing instants kept": init132 turns a row per minute into a row per fixture
// that reads back the same, keeps the keys, and does nothing when applied again. It runs on a schema of
// its own with the tables as they were. Needs STRIKER_TEST_DB_DSN.
func TestInstantsOneRowMigration(t *testing.T) {
	dsn := os.Getenv("STRIKER_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("STRIKER_TEST_DB_DSN not set")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // search_path belongs to the connection
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatalf("%s: %s", query, err)
		}
	}
	schema := fmt.Sprintf("old_instants_%d", time.Now().UnixNano())
	exec("CREATE SCHEMA " + schema)
	defer func() { _, _ = db.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE") }()
	exec("SET search_path = " + schema)

	migration, err := resources.SQLFiles.ReadFile("sql/init132_instants_one_row.sql")
	if err != nil {
		t.Fatal(err)
	}
	kinds := []struct {
		table    instantsTable
		fixtures string
	}{{leagueInstants, "matches"}, {cupTieInstants, "cup_ties"}, {friendlyInstants, "friendly_matches"}}
	for _, k := range kinds {
		exec(fmt.Sprintf(`CREATE TABLE %[1]s (%[2]s bigint PRIMARY KEY)`, k.fixtures, k.table.idColumn))
		exec(fmt.Sprintf(`INSERT INTO %s VALUES (1), (2), (3)`, k.fixtures))
		exec(fmt.Sprintf(`CREATE TABLE %[1]s (%[2]s bigint NOT NULL REFERENCES %[3]s (%[2]s), minute int NOT NULL,
			home_goals int DEFAULT 0, away_goals int DEFAULT 0, home_qua varchar(500), away_qua varchar(500),
			midfield_diff double precision, homeattack_right_diff double precision, homeattack_left_diff double precision,
			homeattack_center_diff double precision, awayattack_right_diff double precision, awayattack_left_diff double precision,
			awayattack_center_diff double precision, player_contributions text, added_minute smallint NOT NULL DEFAULT 0,
			PRIMARY KEY (%[2]s, minute, added_minute))`, k.table.name, k.table.idColumn, k.fixtures))
		insert := fmt.Sprintf(`INSERT INTO %s VALUES ($1, $2, 2, 1, $3, $4, $5, $6, 0, $7, 0, 0, $8, $9, $10)`, k.table.name)
		// Out of order, with the values the engine used to store: float32 figures in double columns.
		exec(insert, 1, 46, `{"midfield":51.3}`, `{}`, float32(-3.3), float32(0), float32(1e-7), float32(12.25), nil, 0)
		exec(insert, 1, 45, `{"rightAttach":0.1}`, `{"attack":99.9}`, float32(0.1), float32(2.7), float32(1.0/3), float32(-1.0/3),
			`{"h":{"7":{"p":9,"o":52.3,"r":47.1}},"a":{}}`, 1)
		exec(insert, 1, 45, `{}`, `{}`, float32(1e9), float32(0), float32(0), float32(0), nil, 0)
		// The least an old row can hold.
		exec(fmt.Sprintf(`INSERT INTO %s (%s, minute, home_qua) VALUES (2, 1, '')`, k.table.name, k.table.idColumn))
	}

	exec(string(migration))
	exec(string(migration))

	want := []MatchInstant{
		{MatchId: 1, Minute: 45, HomeGoals: 2, AwayGoals: 1, MidfieldDiff: 1e9},
		{MatchId: 1, Minute: 45, AddedMinute: 1, HomeGoals: 2, AwayGoals: 1, HomeQua: TeamQualification{RightAttach: 0.1}, AwayQua: TeamQualification{Attack: 99.9},
			MidfieldDiff: 0.1, HomeAttackRightDiff: 2.7, HomeAttackCenterDiff: 1.0 / 3, AwayAttackCenterDiff: -1.0 / 3,
			PlayerContributions: &InstantContributions{Home: map[int64]PlayerContribution{7: {Position: 9, Own: 52.3, Rival: 47.1}}, Away: map[int64]PlayerContribution{}}},
		{MatchId: 1, Minute: 46, HomeGoals: 2, AwayGoals: 1, HomeQua: TeamQualification{Midfield: 51.3}, MidfieldDiff: -3.3, HomeAttackCenterDiff: 1e-7, AwayAttackCenterDiff: 12.25},
	}
	dbCtx := &DatabaseContext{Db: db}
	for _, k := range kinds {
		for id, want := range map[int64][]MatchInstant{1: want, 2: {{MatchId: 2, Minute: 1}}, 3: {}} {
			got, err := k.table.read(dbCtx, id)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(*got, want) {
				t.Errorf("%s %d:\n got %+v\nwant %+v", k.table.name, id, *got, want)
			}
		}
		for _, id := range []int{1, 99} { // stored already, no such fixture
			if _, err := db.Exec(fmt.Sprintf(`INSERT INTO %s VALUES ($1, '[]')`, k.table.name), id); err == nil {
				t.Errorf("%s accepted a second row or an unknown fixture (%d)", k.table.name, id)
			}
		}
	}
}
