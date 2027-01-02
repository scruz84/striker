package engine

import (
	"math"
	"math/rand"
	"testing"

	"github.com/scruz84/striker/common"
)

// openspec match-simulation "Counter-attacks": 8% of the missed open-play chances give the defending
// side a chance in the same minute, against 70% of the defending line and the whole goalkeeper.

// chancesOf runs processChance n times for the home side between even sides and returns each call's
// events.
func chancesOf(t *testing.T, n int, seed int64) ([][]common.Event, *common.MatchSimulation) {
	t.Helper()
	dbCtx, match := newEvenMatch(1)
	match.Minute = 1
	InitialSimulation{}.Apply(dbCtx, match)
	s := ScorerSimulation{r: rand.New(rand.NewSource(seed))}
	calls := make([][]common.Event, n)
	for i := range calls {
		*match.Events = nil
		processChance(s, dbCtx, match, match.Home)
		calls[i] = *match.Events
	}
	return calls, match
}

func TestCounterAttack_OnlyFollowsAMissedOpenPlayChance(t *testing.T) {
	calls, match := chancesOf(t, 60000, 3)
	misses, counters, counterGoals := 0, 0, 0
	for _, events := range calls {
		first := events[0]
		if first.CounterAttack || first.TeamOwner != match.Home {
			t.Fatalf("the first event must be the home side's ordinary chance, got %+v", first)
		}
		canCounter := first.EventType == common.NO_GOAL && first.SetPiece == common.SET_PIECE_NONE
		if canCounter {
			misses++
		}
		if len(events) == 1 {
			continue
		}
		if !canCounter {
			t.Fatalf("a goal or a set piece must not start a counter-attack: %+v", events)
		}
		if len(events) != 2 {
			t.Fatalf("a counter-attack must not start another: %+v", events)
		}
		counter := events[1]
		if !counter.CounterAttack || counter.TeamOwner != match.Away || counter.OtherTeam != match.Home ||
			counter.SetPiece != common.SET_PIECE_NONE || counter.Minute != first.Minute {
			t.Fatalf("want an open-play counter-attack of the away side in the same minute, got %+v", counter)
		}
		if keeper := (*match.HomePlayersByPosition)[common.GOALKEEPER][0]; len(counter.OtherTeamPlayers) != 1 || counter.OtherTeamPlayers[0] != keeper {
			t.Fatalf("a counter-attack names the keeper it beats or not, want %d, got %+v", keeper, counter)
		}
		counters++
		if counter.EventType == common.GOAL {
			counterGoals++
		} else if counter.ShotOutcome == 0 {
			t.Fatalf("a missed counter-attack must say how it ended: %+v", counter)
		}
	}
	if share := float64(counters) / float64(misses); math.Abs(share-ProbCounterAttack) > 0.005 {
		t.Errorf("%.4f of the misses started a counter-attack, want %.2f", share, ProbCounterAttack)
	}
	if counterGoals == 0 {
		t.Error("no counter-attack was ever scored")
	}
	if match.AwayGoals != counterGoals {
		t.Errorf("the away side has %d goals, want its %d counter-attack goals", match.AwayGoals, counterGoals)
	}
}

// Between even sides a counter-attack is scored more often than an ordinary open-play chance,
// because the defending line counts for 70%.
func TestCounterAttack_IsScoredMoreOften(t *testing.T) {
	dbCtx, match := newEvenMatch(1)
	match.Minute = 1
	InitialSimulation{}.Apply(dbCtx, match)
	s := ScorerSimulation{r: rand.New(rand.NewSource(4))}
	rate := func(counter bool) float64 {
		const n = 40000
		goals := 0
		for i := 0; i < n; i++ {
			if missed, _ := processOpenPlayChance(s, dbCtx, match, match.Home, counter); !missed {
				goals++
			}
			*match.Events = (*match.Events)[:0]
		}
		return float64(goals) / n
	}
	if ordinary, counter := rate(false), rate(true); counter < ordinary+0.02 {
		t.Errorf("counter-attacks are scored %.3f of the time, ordinary chances %.3f", counter, ordinary)
	}
}

func TestCaughtOnTheCounter_OnlyTheDefensesDrop(t *testing.T) {
	before := common.TeamQualification{Attack: 100, LeftAttack: 50, RightAttach: 50, Midfield: 150, LeftMidfield: 40, RightMidfield: 40, Defense: 100, LeftDefense: 60, RightDefense: 40, Goalkeeper: 70}
	got := caughtOnTheCounter(before)
	if !near(float64(got.Defense), 70) || !near(float64(got.LeftDefense), 42) || !near(float64(got.RightDefense), 28) {
		t.Errorf("defenses %+v, want 70%% of each", got)
	}
	got.Defense, got.LeftDefense, got.RightDefense = before.Defense, before.LeftDefense, before.RightDefense
	if got != before {
		t.Errorf("another rating changed: %+v, want %+v", got, before)
	}
}

// The projection the CPU and the lineup rating use counts the counter-attacks: a side's own chances
// and the other side's misses. With even sides the two are the same, and the total is what the
// formula gives.
func TestExpectedGoalsFromZones_CountsCounterAttacks(t *testing.T) {
	_, match := newEvenMatch(1)
	qua := common.TeamQualification{Attack: 110, LeftAttack: 50, RightAttach: 50, Midfield: 150, LeftMidfield: 50, RightMidfield: 50, Defense: 110, LeftDefense: 50, RightDefense: 50}
	side := zoneSide{qua: qua, keeper: 50, lineup: match.HomeLineup, players: match.HomePlayers}
	xg := expectedGoalsFromZones(side, side)
	conversion := expectedConversion(qua, qua, 50, side.lineup, side.players, side.lineup, side.players)
	onTheCounter := expectedConversion(qua, caughtOnTheCounter(qua), 50, side.lineup, side.players, side.lineup, side.players)
	chances := ProbChance * (1 - ProbPenaltyPerChance - ProbDirectFreeKickPerChance) * 90 / 2
	want := chances*conversion + chances*(1-conversion)*ProbCounterAttack*onTheCounter
	if math.Abs(xg.Own-want) > 1e-6 || math.Abs(xg.Opponent-want) > 1e-6 {
		t.Errorf("even sides expect %.4f and %.4f, want %.4f each", xg.Own, xg.Opponent, want)
	}
}

// openspec match-simulation "Chance generation": the share follows the midfield, up to 71%.
func TestHomeChanceShare_Figures(t *testing.T) {
	for _, c := range []struct{ home, away, want float64 }{{50, 50, 0.5}, {60, 40, 0.559}, {73, 27, 0.625}, {100, 0, 0.708}, {27, 73, 0.375}} {
		match := &common.MatchSimulation{HomeQua: &common.TeamQualification{Midfield: float32(c.home)}, AwayQua: &common.TeamQualification{Midfield: float32(c.away)}}
		if got := float64(homeChanceShare(match)); math.Abs(got-c.want) > 0.001 {
			t.Errorf("midfield %v-%v: share %.4f, want %.3f", c.home, c.away, got, c.want)
		}
	}
}
