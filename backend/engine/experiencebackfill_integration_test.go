package engine

import (
	"sync"
	"sync/atomic"
	"testing"
)

// Runs against a real Postgres (STRIKER_TEST_DB_DSN; skipped when unset). See openspec player-leadership
// "Existing players get a leadership once" and player-experience "Starting experience".

func TestBackfillPlayerExperienceLeadership_FourReplicasRollEachPlayerOnce(t *testing.T) {
	db, dbCtx := openReplicaTestDb(t)

	// 1,200 players as they exist before this shipped: teamless, leadership and experience at -1, ages 18-32.
	const seeded = 1200
	if _, err := db.Exec(`INSERT INTO players (first_name, last_name, birth_day, goal_keeper, defense, "lateral", pass, midfield, dribbling, shot, avatar, age, leadership, experience_xp)
		SELECT 'XpBackfill', 'Player', 0, 40, 40, 40, 40, 40, 40, 40, '', 18 + (i % 15), -1, -1
		FROM generate_series(1, $1) AS i`, seeded); err != nil {
		t.Fatalf("seeding unrolled players: %s", err)
	}
	var unrolledBefore int
	if err := db.QueryRow(`SELECT count(*) FROM players WHERE leadership = -1`).Scan(&unrolledBefore); err != nil {
		t.Fatal(err)
	}

	var rolled atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rolled.Add(int64(BackfillPlayerExperienceLeadership(dbCtx)))
		}()
	}
	wg.Wait()

	if got := int(rolled.Load()); got != unrolledBefore {
		t.Fatalf("the 4 replicas rolled %d players between them, want exactly the %d that were unrolled", got, unrolledBefore)
	}
	var still int
	if err := db.QueryRow(`SELECT count(*) FROM players WHERE leadership = -1 OR experience_xp < 0`).Scan(&still); err != nil {
		t.Fatal(err)
	}
	if still != 0 {
		t.Fatalf("%d players are still unrolled", still)
	}
	var bad int
	var mean float64
	if err := db.QueryRow(`SELECT count(*) FILTER (WHERE leadership NOT BETWEEN 1 AND 99
			OR experience_xp < 12 * GREATEST(age - 17, 0) * 0.5 - 0.01 OR experience_xp > 12 * GREATEST(age - 17, 0) * 1.5 + 0.01),
			avg(leadership) FROM players WHERE first_name = 'XpBackfill'`).Scan(&bad, &mean); err != nil {
		t.Fatal(err)
	}
	if bad != 0 {
		t.Errorf("%d backfilled players have a leadership outside 1-99 or experience outside the range of their age", bad)
	}
	if mean < 47 || mean > 53 {
		t.Errorf("mean leadership of the backfilled players %.1f, want about 50", mean)
	}

	// A second start changes nothing.
	checksum := func() (float64, int) {
		var sum float64
		var count int
		if err := db.QueryRow(`SELECT coalesce(sum(leadership * 31 + experience_xp), 0), count(*) FROM players`).Scan(&sum, &count); err != nil {
			t.Fatal(err)
		}
		return sum, count
	}
	sumBefore, countBefore := checksum()
	if n := BackfillPlayerExperienceLeadership(dbCtx); n != 0 {
		t.Fatalf("a second run rolled %d players, want 0", n)
	}
	if sumAfter, countAfter := checksum(); sumAfter != sumBefore || countAfter != countBefore {
		t.Fatal("a second run changed the players' leadership or experience")
	}
}
