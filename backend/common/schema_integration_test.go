package common

import (
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/scruz84/striker/resources"
)

// TestEnsureSchema_RestartDoesNotTouchPlayerData runs EnsureSchema against a real, empty Postgres
// (STRIKER_TEST_DB_DSN, e.g. "host=/tmp port=5544 user=postgres dbname=striker_test sslmode=disable";
// the database must not hold a schema yet) and checks that a second call - what every --svc/--engine
// restart does - leaves existing rows alone. Skipped when the variable isn't set.
func TestEnsureSchema_RestartDoesNotTouchPlayerData(t *testing.T) {
	dsn := os.Getenv("STRIKER_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("STRIKER_TEST_DB_DSN not set")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("opening database: %s", err)
	}
	defer db.Close()
	dbCtx := &DatabaseContext{Db: db}

	if err := EnsureSchema(dbCtx); err != nil {
		t.Fatalf("first EnsureSchema: %s", err)
	}

	// EnsureSchema creates tables only; the world (countries, teams, players) is seeded
	// elsewhere, so a minimal owned player is inserted here.
	var teamId, playerId int64
	if _, err := db.Exec(`INSERT INTO countries (name) VALUES ('zz') ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seeding country: %s", err)
	}
	if err := db.QueryRow(`INSERT INTO teams (name, country) VALUES ('t', 'zz') RETURNING team_id`).Scan(&teamId); err != nil {
		t.Fatalf("seeding team: %s", err)
	}
	if err := db.QueryRow(`INSERT INTO players (birth_day, team_id) VALUES (0, $1) RETURNING player_id`, teamId).Scan(&playerId); err != nil {
		t.Fatalf("seeding player: %s", err)
	}
	// 9 is outside the [2, 4] range init21_contracts.sql would re-randomize into.
	if _, err := db.Exec(`UPDATE players SET contract_years_remaining = 9 WHERE player_id = $1`, playerId); err != nil {
		t.Fatalf("setting contract: %s", err)
	}
	var namesBefore int
	if err := db.QueryRow(`SELECT count(*) FROM names_en`).Scan(&namesBefore); err != nil {
		t.Fatalf("counting names_en: %s", err)
	}

	poolsBefore := namePoolCounts(t, db)
	started := time.Now()
	if err := EnsureSchema(dbCtx); err != nil {
		t.Fatalf("second EnsureSchema: %s", err)
	}
	t.Logf("warm EnsureSchema (everything already migrated) took %s", time.Since(started).Round(time.Millisecond))
	checkNamePools(t, db, poolsBefore)
	for _, country := range KnownCountries {
		first, last, err := GetRandomName(dbCtx, country.Code)
		if err != nil || first == "" || last == "" {
			t.Errorf("GetRandomName(%q) = %q, %q, %v", country.Code, first, last, err)
		}
	}

	var contract, namesAfter int
	if err := db.QueryRow(`SELECT contract_years_remaining FROM players WHERE player_id = $1`, playerId).Scan(&contract); err != nil {
		t.Fatalf("reading contract: %s", err)
	}
	if contract != 9 {
		t.Errorf("contract_years_remaining changed across EnsureSchema: got %d, want 9", contract)
	}
	if err := db.QueryRow(`SELECT count(*) FROM names_en`).Scan(&namesAfter); err != nil {
		t.Fatalf("counting names_en: %s", err)
	}
	if namesAfter != namesBefore {
		t.Errorf("names_en rows changed across EnsureSchema: %d -> %d", namesBefore, namesAfter)
	}
}

// namePoolCounts returns "<table> -> row count" for every known country's name tables.
func namePoolCounts(t *testing.T, db *sql.DB) map[string]int {
	t.Helper()
	counts := map[string]int{}
	for _, country := range KnownCountries {
		for _, table := range []string{"names_" + country.Code, "lastnames_" + country.Code} {
			var n int
			if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
				t.Fatalf("counting %s: %s", table, err)
			}
			counts[table] = n
		}
	}
	return counts
}

// checkNamePools asserts what re-applying the schema must leave behind: the name pools are
// unchanged by the second run, every generated pool is at least 300 first names / 500 surnames,
// the pre-existing 30-name pool of Russia kept its rows, and name_pool_versions holds version 2 for
// the 210 countries with a generated pool (every known country but Spain).
func checkNamePools(t *testing.T, db *sql.DB, before map[string]int) {
	t.Helper()
	after := namePoolCounts(t, db)
	for table, n := range before {
		if after[table] != n {
			t.Errorf("%s rows changed across EnsureSchema: %d -> %d", table, n, after[table])
		}
	}
	for _, country := range KnownCountries {
		if country.Code == "es" {
			continue
		}
		if n := after["names_"+country.Code]; n < minPoolFirstNames {
			t.Errorf("names_%s has %d rows, want at least %d", country.Code, n, minPoolFirstNames)
		}
		if n := after["lastnames_"+country.Code]; n < minPoolLastNames {
			t.Errorf("lastnames_%s has %d rows, want at least %d", country.Code, n, minPoolLastNames)
		}
	}
	// init69 seeded Russia with 30 first names and 30 surnames; the generated pool extends it.
	for _, name := range []string{"Ivan", "Dmitri", "Alexei", "Sergei", "Grigori"} {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM names_ru WHERE "name" = $1`, name).Scan(&n); err != nil || n != 1 {
			t.Errorf("names_ru lost or duplicated the original name %q: count=%d err=%v", name, n, err)
		}
	}
	var versions int
	if err := db.QueryRow(`SELECT count(*) FROM name_pool_versions WHERE version = 2`).Scan(&versions); err != nil {
		t.Fatalf("counting name_pool_versions: %s", err)
	}
	if want := len(KnownCountries) - 1; versions != want {
		t.Errorf("name_pool_versions has %d countries at version 2, want %d", versions, want)
	}
}

// TestQueryPerformanceIndexes_RestartTakesNoTableLocks re-applies init120 - as every --svc/--engine
// restart does - on a database that already has its indexes, and checks it holds no SHARE lock on
// any table: CREATE INDEX IF NOT EXISTS takes one even when the index exists, and holding them all
// in one transaction deadlocked with a lineup save writing two of those tables, failing the
// startup. It also drops one index in the same transaction to check a missing one is still built.
// Needs STRIKER_TEST_DB_DSN.
func TestQueryPerformanceIndexes_RestartTakesNoTableLocks(t *testing.T) {
	dsn := os.Getenv("STRIKER_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("STRIKER_TEST_DB_DSN not set")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("opening database: %s", err)
	}
	defer db.Close()
	if err := EnsureSchema(&DatabaseContext{Db: db}); err != nil {
		t.Fatalf("EnsureSchema: %s", err)
	}
	contents, err := resources.SQLFiles.ReadFile("sql/init120_query_performance_indexes.sql")
	if err != nil {
		t.Fatal(err)
	}

	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	shareLocks := func() int {
		var n int
		if err := tx.QueryRow(`SELECT count(*) FROM pg_locks
			WHERE pid = pg_backend_pid() AND locktype = 'relation' AND mode = 'ShareLock'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if _, err := tx.Exec(string(contents)); err != nil {
		t.Fatalf("re-applying init120: %s", err)
	}
	if n := shareLocks(); n != 0 {
		t.Errorf("re-applying init120 with every index in place holds %d SHARE table locks, want 0", n)
	}

	if _, err := tx.Exec(`DROP INDEX lineup_positions_player_id_idx`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(string(contents)); err != nil {
		t.Fatalf("applying init120 with an index missing: %s", err)
	}
	var exists bool
	if err := tx.QueryRow(`SELECT to_regclass('lineup_positions_player_id_idx') IS NOT NULL`).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if !exists {
		t.Error("init120 did not recreate the missing lineup_positions_player_id_idx")
	}
}

// TestStatsMigrations_RestartTakesNoBlockingLocks pins the same rule for init122-init127 and init131-init133, which
// every svc and engine startup re-applies too: once applied, re-applying each holds no lock that
// blocks writers (SHARE from CREATE INDEX IF NOT EXISTS, ACCESS EXCLUSIVE from ALTER TABLE) on the
// tables a transfer, a result save or a best XI writes, and does not run the stats backfill again.
// Needs STRIKER_TEST_DB_DSN.
func TestStatsMigrations_RestartTakesNoBlockingLocks(t *testing.T) {
	dsn := os.Getenv("STRIKER_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("STRIKER_TEST_DB_DSN not set")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("opening database: %s", err)
	}
	defer db.Close()
	if err := EnsureSchema(&DatabaseContext{Db: db}); err != nil {
		t.Fatalf("EnsureSchema: %s", err)
	}
	for _, file := range []string{"init122_retired_players.sql", "init123_player_match_stats.sql", "init124_best_xi.sql", "init125_player_specialties.sql", "init126_player_experience_leadership.sql", "init127_domestic_cups.sql", "init131_maintenance_mode.sql", "init132_instants_one_row.sql", "init133_event_counter_attack.sql"} {
		contents, err := resources.SQLFiles.ReadFile("sql/" + file)
		if err != nil {
			t.Fatal(err)
		}
		func() {
			tx, err := db.Begin()
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if _, err := tx.Exec(string(contents)); err != nil {
				t.Fatalf("re-applying %s: %s", file, err)
			}
			var locks []string
			rows, err := tx.Query(`SELECT c.relname || ' ' || l.mode FROM pg_locks l JOIN pg_class c ON c.oid = l.relation
				WHERE l.pid = pg_backend_pid() AND l.locktype = 'relation'
				AND l.mode IN ('ShareLock', 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock')`)
			if err != nil {
				t.Fatal(err)
			}
			for rows.Next() {
				var lock string
				if err := rows.Scan(&lock); err != nil {
					t.Fatal(err)
				}
				locks = append(locks, lock)
			}
			rows.Close()
			if len(locks) != 0 {
				t.Errorf("re-applying %s holds blocking locks %v, want none", file, locks)
			}
		}()
	}
}
