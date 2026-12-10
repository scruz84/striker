package engine

import (
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/scruz84/striker/common"
)

// domesticCupFixture seeds a made-up country whose leagues already have their season-2 fixtures,
// one matchday a day from tomorrow, so startCupForCountry reads its calendar from them.
type domesticCupFixture struct {
	t       *testing.T
	db      *sql.DB
	dbCtx   *common.DatabaseContext
	country string
	teams   map[int64][]int64 // by league
	tierOf  map[int64]int     // team -> tier
}

func newDomesticCupFixture(t *testing.T) *domesticCupFixture {
	db, dbCtx := openReplicaTestDb(t)
	f := &domesticCupFixture{t: t, db: db, dbCtx: dbCtx, country: uniqueCountryCode(), teams: map[int64][]int64{}, tierOf: map[int64]int{}}
	f.exec(`INSERT INTO countries (name, current_season) VALUES ($1, 1)`, f.country)
	return f
}

func (f *domesticCupFixture) scan(query string, args ...any) int64 {
	f.t.Helper()
	var v int64
	if err := f.db.QueryRow(query, args...).Scan(&v); err != nil {
		f.t.Fatalf("%s: %s", query, err)
	}
	return v
}

func (f *domesticCupFixture) exec(query string, args ...any) {
	f.t.Helper()
	if _, err := f.db.Exec(query, args...); err != nil {
		f.t.Fatalf("%s: %s", query, err)
	}
}

// league adds a league of 4 teams to tier, with matchdays season-2 fixtures, and returns its id.
func (f *domesticCupFixture) league(tier, group, matchdays int) int64 {
	f.t.Helper()
	leagueId := f.scan(`INSERT INTO leagues (country, group_number, name, tier) VALUES ($1, $2, 'L', $3) RETURNING league_id`, f.country, group, tier)
	for i := 0; i < 4; i++ {
		teamId := f.scan(`INSERT INTO teams (name, country, league_id) VALUES ('T', $1, $2) RETURNING team_id`, f.country, leagueId)
		f.teams[leagueId] = append(f.teams[leagueId], teamId)
		f.tierOf[teamId] = tier
	}
	ids := f.teams[leagueId]
	now := time.Now()
	for week := 1; week <= matchdays; week++ {
		f.exec(`INSERT INTO matches (league_id, season, week_number, match_date, home_team_id, away_team_id) VALUES ($1, 2, $2, $3, $4, $5)`,
			leagueId, week, now.Add(time.Duration(week)*24*time.Hour), ids[0], ids[1])
	}
	return leagueId
}

func (f *domesticCupFixture) nationalCupId() int64 {
	f.t.Helper()
	return f.scan(`SELECT cup_id FROM cups WHERE country = $1 AND season = 2 AND league_id IS NULL`, f.country)
}

// roundTies returns cupId's ties of round as [home, away] (away 0 for a bye) with their dates.
func (f *domesticCupFixture) roundTies(cupId int64, round int) ([][2]int64, []sql.NullTime) {
	f.t.Helper()
	rows, err := f.db.Query(`SELECT home_team_id, COALESCE(away_team_id, 0), match_date FROM cup_ties WHERE cup_id = $1 AND round = $2 ORDER BY slot_number`, cupId, round)
	if err != nil {
		f.t.Fatal(err)
	}
	defer rows.Close()
	var pairs [][2]int64
	var dates []sql.NullTime
	for rows.Next() {
		var pair [2]int64
		var date sql.NullTime
		if err := rows.Scan(&pair[0], &pair[1], &date); err != nil {
			f.t.Fatal(err)
		}
		pairs = append(pairs, pair)
		dates = append(dates, date)
	}
	return pairs, dates
}

// TestStartCupForCountry_TierOneAndDivisionCups: six matchdays leave five cup days, so a round
// every three matchdays plans 2 rounds (4 places): tier 1's 4 teams fill the national cup, and each
// of the six lower leagues gets a division cup of its own. Two callers at once, and a third call
// afterwards, still leave one cup of each. Needs STRIKER_TEST_DB_DSN.
func TestStartCupForCountry_TierOneAndDivisionCups(t *testing.T) {
	f := newDomesticCupFixture(t)
	tier1 := f.league(1, 1, 6)
	lower := []int64{f.league(2, 1, 6), f.league(2, 2, 6)}
	for group := 1; group <= 4; group++ {
		lower = append(lower, f.league(3, group, 6))
	}

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := StartCupForCountry(f.dbCtx, f.country, 2); err != nil {
				t.Errorf("StartCupForCountry: %s", err)
			}
		}()
	}
	wg.Wait()
	if err := StartCupForCountry(f.dbCtx, f.country, 2); err != nil {
		t.Fatalf("StartCupForCountry again: %s", err)
	}

	if n := f.scan(`SELECT count(*) FROM cups WHERE country = $1 AND season = 2 AND league_id IS NULL`, f.country); n != 1 {
		t.Fatalf("%d national cups, want 1", n)
	}
	national := f.nationalCupId()
	if n := f.scan(`SELECT count(*) FROM cup_round_kickoffs WHERE cup_id = $1`, national); n != 2 {
		t.Fatalf("national cup has %d planned rounds, want 2", n)
	}
	pairs, dates := f.roundTies(national, 1)
	if len(pairs) != 2 {
		t.Fatalf("national cup round 1 has %d ties, want 2", len(pairs))
	}
	planned := f.scan(`SELECT extract(epoch FROM kickoff)::bigint FROM cup_round_kickoffs WHERE cup_id = $1 AND round = 1`, national)
	for i, pair := range pairs {
		for _, team := range pair {
			if f.tierOf[team] != 1 {
				t.Errorf("national cup entrant %d plays in tier %d", team, f.tierOf[team])
			}
		}
		if !dates[i].Valid || dates[i].Time.Unix() != planned {
			t.Errorf("national cup tie %d kicks off at %v, want the planned round 1 kickoff", i, dates[i])
		}
	}
	_ = tier1

	if n := f.scan(`SELECT count(*) FROM cups WHERE country = $1 AND season = 2 AND league_id IS NOT NULL`, f.country); n != int64(len(lower)) {
		t.Fatalf("%d division cups, want %d", n, len(lower))
	}
	for _, leagueId := range lower {
		cupId := f.scan(`SELECT cup_id FROM cups WHERE league_id = $1 AND season = 2`, leagueId)
		if name := f.scan(`SELECT count(*) FROM cups WHERE cup_id = $1 AND name = $2`, cupId, DivisionCupName); name != 1 {
			t.Errorf("division cup %d is not named %q", cupId, DivisionCupName)
		}
		inLeague := map[int64]bool{}
		for _, team := range f.teams[leagueId] {
			inLeague[team] = true
		}
		pairs, _ := f.roundTies(cupId, 1)
		if len(pairs) != 2 {
			t.Errorf("division cup of league %d has %d round-1 ties, want 2", leagueId, len(pairs))
		}
		for _, pair := range pairs {
			if !inLeague[pair[0]] || !inLeague[pair[1]] {
				t.Errorf("division cup of league %d drew %v from outside the league", leagueId, pair)
			}
		}
		if latest, err := common.GetLatestDivisionCup(f.dbCtx, leagueId); err != nil || latest != cupId {
			t.Errorf("GetLatestDivisionCup(%d) = %d, %v; want %d", leagueId, latest, err, cupId)
		}
	}
	if latest, err := common.GetLatestCupForCountry(f.dbCtx, f.country); err != nil || latest != national {
		t.Errorf("GetLatestCupForCountry = %d, %v; want the national cup %d", latest, err, national)
	}
}

// TestStartCupForCountry_LowerTierHostsAndPlannedRounds: ten matchdays leave nine cup days, so 3
// rounds (8 places) are planned: tiers 1 and 2 fill the national cup and tier 3 gets a division
// cup. In every tie between tiers the tier-2 side is at home, and round 2, created when round 1
// is resolved, kicks off at its planned time. Needs STRIKER_TEST_DB_DSN.
func TestStartCupForCountry_LowerTierHostsAndPlannedRounds(t *testing.T) {
	f := newDomesticCupFixture(t)
	f.league(1, 1, 10)
	f.league(2, 1, 10)
	tier3 := f.league(3, 1, 10)

	if err := StartCupForCountry(f.dbCtx, f.country, 2); err != nil {
		t.Fatalf("StartCupForCountry: %s", err)
	}
	national := f.nationalCupId()
	if n := f.scan(`SELECT count(*) FROM cup_round_kickoffs WHERE cup_id = $1`, national); n != 3 {
		t.Fatalf("national cup has %d planned rounds, want 3", n)
	}
	pairs, _ := f.roundTies(national, 1)
	if len(pairs) != 4 {
		t.Fatalf("national cup round 1 has %d ties, want 4", len(pairs))
	}
	for _, pair := range pairs {
		if f.tierOf[pair[0]] < f.tierOf[pair[1]] {
			t.Errorf("tie %v: the tier-%d side should be at home against tier %d", pair, f.tierOf[pair[1]], f.tierOf[pair[0]])
		}
		if f.tierOf[pair[0]] == 3 || f.tierOf[pair[1]] == 3 {
			t.Errorf("tie %v: tier 3 is not in the national cup", pair)
		}
	}
	if n := f.scan(`SELECT count(*) FROM cups WHERE league_id = $1 AND season = 2`, tier3); n != 1 {
		t.Fatalf("tier 3 has %d division cups, want 1", n)
	}

	// Resolve round 1 outside its live broadcast, home side winning, and advance.
	f.exec(`UPDATE cup_ties SET played = true, winner_team_id = home_team_id, match_date = now() - interval '3 hours' WHERE cup_id = $1 AND round = 1`, national)
	cup, err := common.GetCup(f.dbCtx, national)
	if err != nil {
		t.Fatal(err)
	}
	if err := advanceCup(f.dbCtx, *cup); err != nil {
		t.Fatalf("advanceCup: %s", err)
	}
	planned := f.scan(`SELECT extract(epoch FROM kickoff)::bigint FROM cup_round_kickoffs WHERE cup_id = $1 AND round = 2`, national)
	round2, dates := f.roundTies(national, 2)
	if len(round2) != 2 {
		t.Fatalf("round 2 has %d ties, want 2", len(round2))
	}
	for i, pair := range round2 {
		if !dates[i].Valid || dates[i].Time.Unix() != planned {
			t.Errorf("round 2 tie %v kicks off at %v, want the planned round 2 kickoff", pair, dates[i])
		}
		if f.tierOf[pair[0]] < f.tierOf[pair[1]] {
			t.Errorf("round 2 tie %v: the lower-tier side should be at home", pair)
		}
	}
}

// A division cup pays DivisionCupPrizePerRound per round and DivisionCupChampionBonus to its
// champion, under their own ledger descriptions, and records its title as a division cup title.
// Needs STRIKER_TEST_DB_DSN.
func TestDivisionCupPrizesAndTitle(t *testing.T) {
	f := newDomesticCupFixture(t)
	leagueId := f.league(3, 1, 6)
	team := f.teams[leagueId][0]
	cupId := f.scan(`INSERT INTO cups (country, season, name, league_id) VALUES ($1, 2, $2, $3) RETURNING cup_id`, f.country, DivisionCupName, leagueId)

	awardCupRoundPrize(f.dbCtx, cupId, team, 2)
	cup, err := common.GetCup(f.dbCtx, cupId)
	if err != nil {
		t.Fatal(err)
	}
	if !cup.IsDivisionCup() || cup.LeagueId == nil || *cup.LeagueId != leagueId {
		t.Fatalf("GetCup did not read the division cup's league: %+v", cup)
	}
	awardCupChampionBonus(f.dbCtx, *cup, team)
	recordCupTitle(f.dbCtx, *cup, team)

	for description, want := range map[string]int64{
		"Division cup round 2 prize money": DivisionCupPrizePerRound * 2,
		"Division cup champion bonus":      DivisionCupChampionBonus,
	} {
		if got := f.scan(`SELECT COALESCE(sum(amount), 0) FROM team_transactions WHERE team_id = $1 AND reason = $2 AND description = $3`,
			team, common.TRANSACTION_PRIZE_MONEY, description); got != want {
			t.Errorf("%q = %d, want %d", description, got, want)
		}
	}
	if n := f.scan(`SELECT count(*) FROM season_history WHERE team_id = $1 AND season = 2 AND cup_result = $2`, team, common.CupResultDivisionChampion); n != 1 {
		t.Errorf("division cup title not recorded")
	}
}
