package engine

import (
	"sync"
	"sync/atomic"
	"testing"
)

// Runs against a real Postgres (STRIKER_TEST_DB_DSN; skipped when unset). See openspec
// player-specialties "Backfill of existing players" and engine-replicas.

func TestBackfillPlayerSpecialties_FourReplicasRollEachPlayerOnce(t *testing.T) {
	db, dbCtx := openReplicaTestDb(t)

	// 1,200 players as they exist before the specialties shipped: teamless, specialty -1.
	const seeded = 1200
	if _, err := db.Exec(`INSERT INTO players (first_name, last_name, birth_day, goal_keeper, defense, "lateral", pass, midfield, dribbling, shot, specialty, avatar)
		SELECT 'Backfill', 'Player', 0, 30 + (random() * 30)::int, 30 + (random() * 30)::int, 30 + (random() * 30)::int,
		       30 + (random() * 30)::int, 30 + (random() * 30)::int, 30 + (random() * 30)::int, 30 + (random() * 30)::int, -1, ''
		FROM generate_series(1, $1)`, seeded); err != nil {
		t.Fatalf("seeding unrolled players: %s", err)
	}
	var unrolledBefore int
	if err := db.QueryRow(`SELECT count(*) FROM players WHERE specialty = -1`).Scan(&unrolledBefore); err != nil {
		t.Fatal(err)
	}

	var rolled atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rolled.Add(int64(BackfillPlayerSpecialties(dbCtx)))
		}()
	}
	wg.Wait()

	if got := int(rolled.Load()); got != unrolledBefore {
		t.Fatalf("the 4 replicas rolled %d players between them, want exactly the %d that were unrolled", got, unrolledBefore)
	}
	var still int
	if err := db.QueryRow(`SELECT count(*) FROM players WHERE specialty = -1`).Scan(&still); err != nil {
		t.Fatal(err)
	}
	if still != 0 {
		t.Fatalf("%d players are still unrolled", still)
	}
	var with, total int
	if err := db.QueryRow(`SELECT count(*) FILTER (WHERE specialty > 0), count(*) FROM players WHERE first_name = 'Backfill'`).Scan(&with, &total); err != nil {
		t.Fatal(err)
	}
	if share := float64(with) / float64(total); share < 0.22 || share > 0.34 {
		t.Errorf("share of backfilled players with a specialty = %.3f, want about 0.28", share)
	}

	// A second start changes nothing.
	checksum := func() (int, int) {
		var sum, count int
		if err := db.QueryRow(`SELECT coalesce(sum(specialty * player_id % 997), 0), count(*) FROM players`).Scan(&sum, &count); err != nil {
			t.Fatal(err)
		}
		return sum, count
	}
	sumBefore, countBefore := checksum()
	if n := BackfillPlayerSpecialties(dbCtx); n != 0 {
		t.Fatalf("a second run rolled %d players, want 0", n)
	}
	if sumAfter, countAfter := checksum(); sumAfter != sumBefore || countAfter != countBefore {
		t.Fatal("a second run changed the players' specialties")
	}
}
