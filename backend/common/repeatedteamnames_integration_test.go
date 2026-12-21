package common

import (
	"strings"
	"sync"
	"testing"
)

// openspec/specs/country-catalog "Repeated names of existing worlds", against a real Postgres (needs
// STRIKER_TEST_DB_DSN).
func TestRenameRepeatedCpuClubs(t *testing.T) {
	r := newCounterRig(t)
	const countryA, countryB = "ztra", "ztrb"
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := r.db.Exec(query, args...); err != nil {
			t.Fatalf("%s: %s", query, err)
		}
	}
	cleanup := func() {
		for _, country := range []string{countryA, countryB} {
			exec(`DELETE FROM teams WHERE country = $1`, country)
			exec(`DELETE FROM leagues WHERE country = $1`, country)
		}
		exec(`DELETE FROM schema_backfills WHERE name = $1`, repeatedTeamNamesBackfill)
	}
	cleanup()
	t.Cleanup(cleanup)
	seedTransfersCountry(t, r.db, countryA)
	seedTransfersCountry(t, r.db, countryB)

	inTier := func(name string, tier int) int64 {
		id := seedTransfersTeam(t, r.db, name, countryA)
		exec(`UPDATE leagues SET tier = $1 WHERE league_id = (SELECT league_id FROM teams WHERE team_id = $2)`, tier, id)
		return id
	}
	name := func(id int64) string {
		t.Helper()
		var n string
		if err := r.db.QueryRow(`SELECT name FROM teams WHERE team_id = $1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	cpuOfOwned := inTier("Shared With User", 1)
	owned := inTier("shared with USER", 3)
	alsoOwned := inTier("Shared With User", 2)
	r.own(owned, "owned-"+name(r.seller))
	r.own(alsoOwned, "also-"+name(r.seller))
	lowTier := inTier("Shared By Cpu", 4)
	topTier := inTier("Shared By Cpu", 1)
	dissolved := inTier("Alone When Active", 1)
	exec(`UPDATE teams SET dissolved_season = 1 WHERE team_id = $1`, dissolved)
	active := inTier("Alone When Active", 2)
	abroad := seedTransfersTeam(t, r.db, "Shared By Cpu", countryB)

	// Two replicas starting at once.
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := RenameRepeatedCpuClubs(r.dbCtx); err != nil {
				t.Errorf("RenameRepeatedCpuClubs: %s", err)
			}
		}()
	}
	wg.Wait()

	for id, want := range map[int64]string{
		owned: "shared with USER", alsoOwned: "Shared With User", topTier: "Shared By Cpu",
		dissolved: "Alone When Active", active: "Alone When Active", abroad: "Shared By Cpu",
	} {
		if got := name(id); got != want {
			t.Errorf("club %d is now called %q, want it to keep %q", id, got, want)
		}
	}
	first, second := name(cpuOfOwned), name(lowTier)
	if strings.HasPrefix(first, "Shared") || strings.HasPrefix(second, "Shared") || first == second {
		t.Errorf("repeated CPU clubs are called %q and %q, want two new names", first, second)
	}

	// Once per database: a name repeated later (an owner's rename) changes nothing.
	exec(`UPDATE teams SET name = 'Shared By Cpu' WHERE team_id = $1`, lowTier)
	if n, err := RenameRepeatedCpuClubs(r.dbCtx); err != nil || n != 0 {
		t.Errorf("second run renamed %d clubs (%v), want 0", n, err)
	}
	if got := name(lowTier); got != "Shared By Cpu" {
		t.Errorf("second run renamed a club to %q", got)
	}
}
