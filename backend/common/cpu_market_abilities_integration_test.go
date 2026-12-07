package common

import "testing"

// The CPU's market search (needs STRIKER_TEST_DB_DSN) ranks players by what they are worth in a match
// (openspec/specs/cpu-transfer-market "Candidate score"): of strikers with the same skills, the
// experienced one and the Dribbler come before the plain one, a Playmaker is out of a centre-back
// search that a plain player of the same skills is in, and a bar a plain player just misses lets an
// experienced one through.
func TestMarketSearch_RanksByAbilities(t *testing.T) {
	db, dbCtx := openTransfersTestDB(t)
	seedTransfersCountry(t, db, "zq")
	searcher := seedTransfersTeam(t, db, "Ability Searcher", "zq")
	seller := seedTransfersTeam(t, db, "Ability Seller", "zq")

	striker := func(name string, shot int, specialty Specialty, xp float64) int64 {
		id := seedTransfersPlayer(t, db, seller, "zq")
		if _, err := db.Exec(`UPDATE players SET goal_keeper = 10, defense = 20, "lateral" = 50, pass = 50, midfield = 20, dribbling = 50, shot = $2,
			age = 25, specialty = $3, experience_xp = $4 WHERE player_id = $1`, id, shot, int(specialty), xp); err != nil {
			t.Fatalf("%s: %s", name, err)
		}
		return id
	}
	plain := striker("plain", 60, SpecialtyNone, 0)
	veteran := striker("veteran", 60, SpecialtyNone, 400)
	dribbler := striker("dribbler", 60, SpecialtyDribbler, 0)
	weakerVeteran := striker("weaker veteran", 57, SpecialtyNone, 600)

	ids, err := GetMarketCandidatesForPosition(dbCtx, searcher, STRIKER, 56, 40, 500)
	if err != nil {
		t.Fatal(err)
	}
	rank := map[int64]int{}
	for i, id := range ids {
		rank[id] = i
	}
	for _, id := range []int64{plain, veteran, dribbler, weakerVeteran} {
		if _, ok := rank[id]; !ok {
			t.Fatalf("player %d missing from the search %v", id, ids)
		}
	}
	if !(rank[dribbler] < rank[veteran] && rank[veteran] < rank[plain]) {
		t.Errorf("order %v: want the Dribbler (7 points) before the veteran (about 3) before the plain striker", ids)
	}
	if rank[weakerVeteran] > rank[plain] {
		t.Errorf("a 57 with 600 experience points (level 97, +4.9%%) should rank with the plain 60, order %v", ids)
	}

	// A bar one point over a plain 60 striker's value: the veteran's experience lifts him over it.
	bar := PositionValue(STRIKER, Player{Lateral: 50, Pass: 50, Dribbling: 50, Shot: 60}) + 2
	ids, err = GetMarketCandidatesForPosition(dbCtx, searcher, STRIKER, bar, 40, 500)
	if err != nil {
		t.Fatal(err)
	}
	found := map[int64]bool{}
	for _, id := range ids {
		found[id] = true
	}
	if !found[veteran] {
		t.Errorf("the veteran should clear a bar of %d: found %v", bar, ids)
	}

	// A Playmaker's Defense is 0.8x: he drops out of a centre-back search at a bar a plain player clears.
	defender := func(specialty Specialty) int64 {
		id := seedTransfersPlayer(t, db, seller, "zq")
		if _, err := db.Exec(`UPDATE players SET goal_keeper = 10, defense = 70, "lateral" = 40, pass = 40, midfield = 40, dribbling = 40, shot = 30,
			age = 25, specialty = $2, experience_xp = 0 WHERE player_id = $1`, id, int(specialty)); err != nil {
			t.Fatal(err)
		}
		return id
	}
	plainBack, playmakerBack, enforcerBack := defender(SpecialtyNone), defender(SpecialtyPlaymaker), defender(SpecialtyEnforcer)
	ids, err = GetMarketCandidatesForPosition(dbCtx, searcher, DEFENSE, 66, 40, 500)
	if err != nil {
		t.Fatal(err)
	}
	found = map[int64]bool{}
	for _, id := range ids {
		found[id] = true
	}
	if !found[plainBack] || !found[enforcerBack] || found[playmakerBack] {
		t.Errorf("centre-back search at 60 found %v, want the plain %d and the Enforcer %d but not the Playmaker %d",
			ids, plainBack, enforcerBack, playmakerBack)
	}
}
