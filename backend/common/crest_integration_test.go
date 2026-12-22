package common

import (
	"sync"
	"testing"
)

// openspec club-identity "Random starting crest", against a real Postgres (needs STRIKER_TEST_DB_DSN).
func TestBackfillCrests(t *testing.T) {
	r := newCounterRig(t)
	const country = "zcrs"
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := r.db.Exec(query, args...); err != nil {
			t.Fatalf("%s: %s", query, err)
		}
	}
	cleanup := func() {
		exec(`DELETE FROM teams WHERE country = $1`, country)
		exec(`DELETE FROM leagues WHERE country = $1`, country)
	}
	cleanup()
	t.Cleanup(cleanup)
	seedTransfersCountry(t, r.db, country)

	cpu := seedTransfersTeam(t, r.db, "Crest Cpu", country)
	designed := seedTransfersTeam(t, r.db, "Crest Kept", country)
	exec(`UPDATE teams SET crest = '{"shape": "round", "pattern": "plain", "primary": "maroon", "secondary": "teal"}' WHERE team_id = $1`, designed)
	owned := seedTransfersTeam(t, r.db, "Crest Owned", country)
	r.own(owned, "crest-owner")
	national := seedTransfersTeam(t, r.db, "Crest National", country)
	exec(`UPDATE teams SET is_national_team = true WHERE team_id = $1`, national)
	dissolved := seedTransfersTeam(t, r.db, "Crest Dissolved", country)
	exec(`UPDATE teams SET dissolved_season = 1 WHERE team_id = $1`, dissolved)

	crests := func() map[int64]Crest {
		t.Helper()
		list, err := GetTeamCrests(r.dbCtx)
		if err != nil {
			t.Fatal(err)
		}
		byTeam := map[int64]Crest{}
		for _, entry := range list {
			byTeam[entry.TeamId] = entry.Crest
		}
		return byTeam
	}

	// Two replicas starting at once.
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := BackfillCrests(r.dbCtx); err != nil {
				t.Errorf("BackfillCrests: %s", err)
			}
		}()
	}
	wg.Wait()

	first := crests()
	if err := ValidateCrest(first[cpu]); err != nil {
		t.Errorf("the CPU club's crest %+v: %s", first[cpu], err)
	}
	if first[designed] != (Crest{"round", "plain", "maroon", "teal"}) {
		t.Errorf("a stored crest changed to %+v", first[designed])
	}
	for name, id := range map[string]int64{"user's club": owned, "national team": national, "dissolved club": dissolved} {
		if crest, ok := first[id]; ok {
			t.Errorf("the %s was given %+v", name, crest)
		}
	}
	if given, err := BackfillCrests(r.dbCtx); err != nil || given != 0 {
		t.Errorf("a second start gave %d crests (%v), want none", given, err)
	}
	if again := crests(); again[cpu] != first[cpu] {
		t.Errorf("the crest changed from %+v to %+v on a second start", first[cpu], again[cpu])
	}
}
