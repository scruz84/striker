package engine

import (
	"encoding/json"
	"math"
	"sync"
	"testing"

	"github.com/scruz84/striker/common"
)

// Experience points after a played fixture (openspec player-experience "Points from matches played" and
// "Points are earned once"). Needs STRIKER_TEST_DB_DSN. The post-match payloads are written by hand, so
// the minutes - and the points they earn - are exact.

type xpFixture struct {
	*simEnv
	// starter and sub play for home (90 and 45 minutes), longPlayer for away (96 minutes, added time included);
	// benched is on away's squad and does not play; unrolled plays 90 minutes but is still marked -1.
	starter, sub, longPlayer, benched, unrolled int64
}

func newXpFixture(t *testing.T, country string) *xpFixture {
	t.Helper()
	e := newSimEnv(t, country)
	ids := func(teamId int64) []int64 {
		rows, err := e.db.Query(`SELECT player_id FROM players WHERE team_id = $1 ORDER BY player_id`, teamId)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			out = append(out, id)
		}
		return out
	}
	home, away := ids(e.home), ids(e.away)
	f := &xpFixture{simEnv: e, starter: home[0], sub: home[1], unrolled: home[2], longPlayer: away[0], benched: away[1]}
	e.exec(`UPDATE players SET experience_xp = 10, leadership = 50 WHERE team_id IN ($1, $2)`, e.home, e.away)
	e.exec(`UPDATE players SET experience_xp = -1, leadership = -1 WHERE player_id = $1`, f.unrolled)
	return f
}

func (f *xpFixture) xp(playerId int64) float64 {
	f.t.Helper()
	var v float64
	if err := f.db.QueryRow(`SELECT experience_xp FROM players WHERE player_id = $1`, playerId).Scan(&v); err != nil {
		f.t.Fatal(err)
	}
	return v
}

// queue stores a pending post-match record for the fixture, due in the past unless future is set.
func (f *xpFixture) queue(kind string, matchId int64, skipGrowth, future bool) {
	f.t.Helper()
	payload, err := json.Marshal(common.PostMatchPayload{
		Home: f.home, Away: f.away, HomeGoals: 1, AwayGoals: 0, SkipSkillGrowth: skipGrowth,
		HomeMinutesByPosition: map[int64]map[int]int{
			f.starter:  {common.STRIKER: 90},
			f.sub:      {common.MIDFIELD: 45},
			f.unrolled: {common.DEFENSE: 90},
		},
		AwayMinutesByPosition: map[int64]map[int]int{f.longPlayer: {common.STRIKER: 70, common.MIDFIELD: 26}},
	})
	if err != nil {
		f.t.Fatal(err)
	}
	due := "now() - interval '1 minute'"
	if future {
		due = "now() + interval '1 hour'"
	}
	f.exec(`INSERT INTO pending_post_match_effects (kind, match_id, due_at, payload) VALUES ($1, $2, `+due+`, $3)`, kind, matchId, payload)
}

func (f *xpFixture) expect(name string, playerId int64, want float64) {
	f.t.Helper()
	if got := f.xp(playerId); math.Abs(got-want) > 1e-3 {
		f.t.Errorf("%s: %.4f points, want %.4f", name, got, want)
	}
}

// expectPoints checks every player of the fixture after a match worth `weight` per 90 minutes.
func (f *xpFixture) expectPoints(weight float64) {
	f.t.Helper()
	f.expect("starter, 90 minutes", f.starter, 10+weight)
	f.expect("substitute, 45 minutes", f.sub, 10+weight/2)
	f.expect("away player, 96 minutes with added time", f.longPlayer, 10+weight)
	f.expect("a squad player who did not play", f.benched, 10)
	f.expect("a player not rolled yet", f.unrolled, -1)
}

func TestExperience_LeagueMatchWorthOnePointPerNinetyMinutes(t *testing.T) {
	f := newXpFixture(t, "xp1")
	f.queue("league", f.leagueMatch(1), false, false)

	ApplyDuePostMatchEffects(f.dbCtx)

	f.expectPoints(1)
}

func TestExperience_ClubFriendlyWorthAQuarter(t *testing.T) {
	f := newXpFixture(t, "xp2")
	_, friendlyId := f.friendlyMatch()
	f.queue("friendly", friendlyId, false, false)

	ApplyDuePostMatchEffects(f.dbCtx)

	f.expectPoints(0.25)
}

func TestExperience_NationalTeamFriendlyWorthMoreThanALeagueMatch(t *testing.T) {
	f := newXpFixture(t, "xp3")
	// One national team per country; the fixture's competition is read from the home side.
	f.exec(`UPDATE teams SET is_national_team = true WHERE team_id = $1`, f.home)
	_, friendlyId := f.friendlyMatch()
	f.queue("friendly", friendlyId, false, false)

	ApplyDuePostMatchEffects(f.dbCtx)

	f.expectPoints(1.25)
}

func TestExperience_DomesticCupTieWorthOnePoint(t *testing.T) {
	f := newXpFixture(t, "xp4")
	_, tieId := f.cupTie(1)
	f.queue("cup", tieId, false, false)

	ApplyDuePostMatchEffects(f.dbCtx)

	f.expectPoints(1)
}

func TestExperience_InternationalCupTieWorthOneAndAHalf(t *testing.T) {
	f := newXpFixture(t, "xp5")
	cupId := f.scan(`INSERT INTO cups (region, season, name) VALUES ('europe', 1, 'Regional') RETURNING cup_id`)
	tieId := f.scan(`INSERT INTO cup_ties (cup_id, round, slot_number, home_team_id, away_team_id, match_date, simulation_attempts)
		VALUES ($1, 1, 1, $2, $3, now() - interval '3 hours', 1) RETURNING tie_id`, cupId, f.home, f.away)
	f.queue("cup", tieId, false, false)

	ApplyDuePostMatchEffects(f.dbCtx)

	f.expectPoints(1.5)
}

func TestExperience_WorldCupTieWorthTwoPoints(t *testing.T) {
	f := newXpFixture(t, "xp6")
	cupId := f.scan(`INSERT INTO cups (region, season, name) VALUES ('world', 1, 'World Cup') RETURNING cup_id`)
	tieId := f.scan(`INSERT INTO cup_ties (cup_id, round, slot_number, home_team_id, away_team_id, match_date, simulation_attempts)
		VALUES ($1, 1, 1, $2, $3, now() - interval '3 hours', 1) RETURNING tie_id`, cupId, f.home, f.away)
	f.queue("cup", tieId, false, false)

	ApplyDuePostMatchEffects(f.dbCtx)

	f.expectPoints(2)
}

func TestExperience_NothingBeforeTheReplayEndsAndThenOnce(t *testing.T) {
	f := newXpFixture(t, "xp7")
	matchId := f.leagueMatch(1)
	f.queue("league", matchId, false, true)

	ApplyDuePostMatchEffects(f.dbCtx)
	f.expectPoints(0)

	f.exec(`UPDATE pending_post_match_effects SET due_at = now() - interval '1 minute' WHERE match_id = $1`, matchId)
	ApplyDuePostMatchEffects(f.dbCtx)
	ApplyDuePostMatchEffects(f.dbCtx)
	f.expectPoints(1)
}

func TestExperience_NothingForAMatchSettledByDefault(t *testing.T) {
	f := newXpFixture(t, "xp8")
	f.queue("league", f.leagueMatch(1), true, false)

	ApplyDuePostMatchEffects(f.dbCtx)

	f.expectPoints(0)
}

func TestExperience_FourReplicasApplyingTheSameMatchAddThePointsOnce(t *testing.T) {
	f := newXpFixture(t, "xp9")
	f.queue("league", f.leagueMatch(1), false, false)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ApplyDuePostMatchEffects(f.dbCtx)
		}()
	}
	wg.Wait()

	f.expectPoints(1)
}
