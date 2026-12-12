package engine

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/scruz84/striker/common"
)

func liveHubForRecoveryTest(t *testing.T) *common.LiveMatchHub {
	t.Helper()
	hub := common.NewLiveMatchHub()
	if err := hub.Ping(); err != nil {
		t.Skipf("redis not reachable, skipping: %s", err)
	}
	return hub
}

// rawRedisForTest is a plain client on the hub's Redis, for the test setups the hub's own API
// can't express (trimming a channel's history to fake a replay that stopped partway).
func rawRedisForTest(t *testing.T) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{Addr: os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"), Password: os.Getenv("REDIS_PASSWORD")})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

// collectLiveMessages records every message published on channel from now until its "complete",
// through a plain Redis subscription that never drops a message (the hub's own Subscribe drops
// what a slow reader can't take, and a resumed replay publishes its overdue minutes in a burst).
func collectLiveMessages(t *testing.T, raw *redis.Client, channel string) func() []common.LiveMatchMessage {
	t.Helper()
	ctx := context.Background()
	ps := raw.Subscribe(ctx, "livematch:"+channel)
	if _, err := ps.Receive(ctx); err != nil {
		t.Fatalf("subscribing to %s: %s", channel, err)
	}
	done := make(chan []common.LiveMatchMessage, 1)
	go func() {
		var got []common.LiveMatchMessage
		for m := range ps.Channel() {
			var msg common.LiveMatchMessage
			if err := json.Unmarshal([]byte(m.Payload), &msg); err != nil {
				continue
			}
			got = append(got, msg)
			if msg.Type == "complete" {
				break
			}
		}
		done <- got
	}()
	return func() []common.LiveMatchMessage {
		t.Helper()
		defer ps.Close()
		select {
		case got := <-done:
			return got
		case <-time.After(15 * time.Second):
			t.Fatalf("no complete message on %s", channel)
			return nil
		}
	}
}

func TestLiveMatchChannelForSummary(t *testing.T) {
	cases := []struct {
		match common.LiveMatchSummary
		want  string
	}{
		{common.LiveMatchSummary{Kind: common.MatchKindLeague, MatchId: 9}, common.LeagueMatchChannel(9)},
		{common.LiveMatchSummary{Kind: common.MatchKindCup, MatchId: 9}, common.CupTieChannel(9)},
		{common.LiveMatchSummary{Kind: common.MatchKindFriendly, MatchId: 9}, common.FriendlyMatchChannel(9)},
	}
	for _, c := range cases {
		if got := liveMatchChannelForSummary(c.match); got != c.want {
			t.Errorf("liveMatchChannelForSummary(%+v) = %q, want %q", c.match, got, c.want)
		}
	}
}

// planTestMatch is a short replay with lineups, a goal, a substitution, first-half added time and
// a half-time break.
func planTestMatch() *common.MatchSimulation {
	instants := []common.MatchInstant{{Minute: 1}, {Minute: 2}, {Minute: 3}, {Minute: 45}, {Minute: 45, AddedMinute: 1}, {Minute: 46}, {Minute: 90}}
	events := []common.Event{
		{EventType: common.GOAL, Minute: 2, HomeGoals: 1},
		{EventType: common.YELLOW_CARD, Minute: 2, HomeGoals: 1},
		{EventType: common.SUBSTITUTION, Minute: 46, HomeGoals: 1},
		{EventType: common.GOAL, Minute: 90, HomeGoals: 1, AwayGoals: 1},
	}
	lineup := &common.Lineup{}
	players := map[int64]common.Player{}
	return &common.MatchSimulation{
		HomeGoals: 1, AwayGoals: 1, FirstHalfAddedTime: 1,
		Events: &events, MatchInstants: &instants,
		HomeLineup: lineup, AwayLineup: lineup, HomePlayers: &players, AwayPlayers: &players,
	}
}

func planTypes(plan []plannedMessage) []string {
	types := make([]string, len(plan))
	for i, p := range plan {
		types[i] = p.msg.Type
	}
	return types
}

func TestBroadcastPlan_Layout(t *testing.T) {
	plan := broadcastPlan(planTestMatch())
	want := []string{"lineups", "instant", "event", "event", "instant", "instant", "instant", "instant", "halftime",
		"event", "instant", "event", "instant", "complete"}
	got := planTypes(plan)
	if len(got) != len(want) {
		t.Fatalf("plan = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("plan = %v, want %v", got, want)
		}
	}
	if plan[0].paced {
		t.Error("the lineups must publish as soon as the broadcast starts")
	}
	if last := plan[len(plan)-1]; last.msg.HomeGoals != 1 || last.msg.AwayGoals != 1 || last.msg.Minute != 90 {
		t.Errorf("complete = %+v, want 1-1 at minute 90", last.msg)
	}
	if plan[9].offset != minutePublishOffset(46, 0) || plan[9].msg.HomeLineup == nil {
		t.Errorf("the minute-46 substitution must publish at minute 46 with the updated lineups, got %+v", plan[9])
	}
}

// TestResumeOffset_SkipsExactlyWhatWasPublished: whatever prefix of the replay an interrupted
// broadcast managed to publish, a resumed one carries on with the very next message - nothing
// published twice, nothing left out.
func TestResumeOffset_SkipsExactlyWhatWasPublished(t *testing.T) {
	plan := broadcastPlan(planTestMatch())
	for k := 0; k <= len(plan); k++ {
		history := make([]common.LiveMatchMessage, 0, k)
		for _, p := range plan[:k] {
			history = append(history, p.msg)
		}
		if got := resumeOffset(plan, history); got != k {
			t.Errorf("after %d published messages, resumeOffset = %d", k, got)
		}
	}
}

// TestResumeOffset_NeverResendsTheLineups: a broadcast that published no lineups (it had no
// squads) resumed from a stored result that does have them must not send them mid-match - they
// are the starting XI and would undo the substitutions a viewer has seen.
func TestResumeOffset_NeverResendsTheLineups(t *testing.T) {
	plan := broadcastPlan(planTestMatch())
	history := []common.LiveMatchMessage{plan[1].msg, plan[2].msg}
	if got := resumeOffset(plan, history); got != 3 {
		t.Errorf("resumeOffset = %d, want 3 (lineups skipped, then the two published messages)", got)
	}
}

// TestRunBroadcast_ResumesWhereItStopped reproduces the reported bug: an engine restart killed
// every replay of a matchday partway, and they were later closed with their final score. A
// resumed replay must publish exactly the messages the channel was still missing, in order.
func TestRunBroadcast_ResumesWhereItStopped(t *testing.T) {
	hub := liveHubForRecoveryTest(t)
	raw := rawRedisForTest(t)
	dbCtx := &common.DatabaseContext{LiveHub: hub}
	channel := common.LeagueMatchChannel(time.Now().UnixNano())
	plan := broadcastPlan(planTestMatch())

	for _, p := range plan[:6] {
		hub.Publish(channel, p.msg)
	}
	history, err := hub.History(channel)
	if err != nil {
		t.Fatalf("History: %s", err)
	}
	token, acquired, err := hub.AcquireBroadcastLease(channel)
	if err != nil || !acquired {
		t.Fatalf("expected to take the lease of a dead broadcast: acquired=%v err=%v", acquired, err)
	}
	collect := collectLiveMessages(t, raw, channel)
	done := make(chan struct{})
	runBroadcast(dbCtx, channel, token, plan, resumeOffset(plan, history), time.Now().Add(-3*time.Hour), func() { close(done) })
	<-done

	resumed := collect()
	if len(resumed) != len(plan)-6 {
		t.Fatalf("expected the %d missing messages after resuming, got %d", len(plan)-6, len(resumed))
	}
	for i, msg := range resumed {
		if msg.Type != plan[6+i].msg.Type {
			t.Fatalf("resumed message %d is %q, want %q", i, msg.Type, plan[6+i].msg.Type)
		}
	}
	if hub.HasBroadcastLease(channel) {
		t.Error("a finished broadcast must release its lease")
	}
}

// TestBroadcastMatchLive_DoesNotRunNextToAnotherBroadcaster: when recovery already resumed a
// replay, the simulation's own broadcast must not publish a second copy of it.
func TestBroadcastMatchLive_DoesNotRunNextToAnotherBroadcaster(t *testing.T) {
	hub := liveHubForRecoveryTest(t)
	dbCtx := &common.DatabaseContext{LiveHub: hub}
	channel := common.LeagueMatchChannel(time.Now().UnixNano())

	token, acquired, err := hub.AcquireBroadcastLease(channel)
	if err != nil || !acquired {
		t.Fatalf("AcquireBroadcastLease: acquired=%v err=%v", acquired, err)
	}
	t.Cleanup(func() { hub.ReleaseBroadcastLease(channel, token) })

	completed := make(chan struct{})
	BroadcastMatchLive(dbCtx, channel, planTestMatch(), time.Now().Add(-3*time.Hour), func() { close(completed) })

	select {
	case <-completed:
		t.Fatal("a second broadcaster must not run the replay")
	case <-time.After(300 * time.Millisecond):
	}
	if _, ok := hub.LastMessage(channel); ok {
		t.Fatal("a second broadcaster must not publish anything")
	}
}

// TestRecoverBroadcast_LeavesAHealthyBroadcastAlone: a broadcaster that holds its lease - merely
// between minutes, or in the half-time break - is never resumed or closed.
func TestRecoverBroadcast_LeavesAHealthyBroadcastAlone(t *testing.T) {
	hub := liveHubForRecoveryTest(t)
	dbCtx := &common.DatabaseContext{LiveHub: hub}

	old := common.LiveMatchStaleTimeout
	common.LiveMatchStaleTimeout = 50 * time.Millisecond
	t.Cleanup(func() { common.LiveMatchStaleTimeout = old })

	match := common.LiveMatchSummary{
		Kind: common.MatchKindFriendly, MatchId: time.Now().UnixNano() + 1,
		MatchDate: time.Now().Add(-50 * time.Minute),
	}
	channel := liveMatchChannelForSummary(match)
	token, _, _ := hub.AcquireBroadcastLease(channel)
	t.Cleanup(func() { hub.ReleaseBroadcastLease(channel, token) })
	hub.Publish(channel, common.LiveMatchMessage{Type: "halftime"})
	time.Sleep(100 * time.Millisecond)

	recoverBroadcast(dbCtx, match)

	last, ok := hub.LastMessage(channel)
	if !ok || last.Type != "halftime" {
		t.Fatalf("expected the healthy broadcast's own last message to be left alone, got: %+v (ok=%v)", last, ok)
	}
}

// TestRecoverBroadcast_LeavesAnAlreadyCompletedBroadcastAlone makes sure a channel that already
// closed itself out normally is never republished to.
func TestRecoverBroadcast_LeavesAnAlreadyCompletedBroadcastAlone(t *testing.T) {
	hub := liveHubForRecoveryTest(t)
	dbCtx := &common.DatabaseContext{LiveHub: hub}

	match := common.LiveMatchSummary{
		Kind: common.MatchKindFriendly, MatchId: time.Now().UnixNano() + 2,
		MatchDate: time.Now().Add(-110 * time.Minute), HomeGoals: 4, AwayGoals: 2,
	}
	channel := liveMatchChannelForSummary(match)
	hub.Publish(channel, common.LiveMatchMessage{Type: "complete", HomeGoals: 4, AwayGoals: 2})

	before, _ := hub.LastMessage(channel)
	recoverBroadcast(dbCtx, match)
	after, _ := hub.LastMessage(channel)
	if before.Seq != after.Seq {
		t.Fatalf("expected no new message published for an already-completed channel: before %+v, after %+v", before, after)
	}
}

// TestCloseIfStale_ClosesAChannelThatCannotBeResumed: the last resort for a replay whose stored
// result can't be read - it is closed once, with the final score, after LiveMatchStaleTimeout.
func TestCloseIfStale_ClosesAChannelThatCannotBeResumed(t *testing.T) {
	hub := liveHubForRecoveryTest(t)
	dbCtx := &common.DatabaseContext{LiveHub: hub}

	old := common.LiveMatchStaleTimeout
	common.LiveMatchStaleTimeout = 50 * time.Millisecond
	t.Cleanup(func() { common.LiveMatchStaleTimeout = old })

	match := common.LiveMatchSummary{
		Kind: common.MatchKindFriendly, MatchId: time.Now().UnixNano() + 3,
		MatchDate: time.Now().Add(-20 * time.Minute), HomeGoals: 2, AwayGoals: 1,
	}
	channel := liveMatchChannelForSummary(match)
	hub.Publish(channel, common.LiveMatchMessage{Type: "instant", HomeGoals: 1, AwayGoals: 1})

	closeIfStale(dbCtx, channel, match)
	if last, _ := hub.LastMessage(channel); last.Type != "instant" {
		t.Fatalf("a channel that published just now must not be closed, got %+v", last)
	}

	time.Sleep(100 * time.Millisecond)
	closeIfStale(dbCtx, channel, match)
	last, ok := hub.LastMessage(channel)
	if !ok || last.Type != "complete" || last.HomeGoals != 2 || last.AwayGoals != 1 {
		t.Fatalf("expected the channel closed with the final 2-1, got: %+v (ok=%v)", last, ok)
	}
}

// TestRecoverLiveBroadcast_ResumesFromTheStoredResult plays a league match, cuts its live history
// back to the first 40 messages as if the engine had died there, and checks the recovery resumes
// it from the stored result: it publishes exactly the messages the original replay published after
// those 40, in the same order and with the same content.
func TestRecoverLiveBroadcast_ResumesFromTheStoredResult(t *testing.T) {
	requireRedisForTest(t)
	e := newSimEnv(t, "zlr")
	raw := rawRedisForTest(t)
	matchId := e.leagueMatch(0)
	channel := common.LeagueMatchChannel(matchId)

	collectOriginal := collectLiveMessages(t, raw, channel)
	if _, err := simulateMatch(e.dbCtx, e.weekMatch(matchId)); err != nil {
		t.Fatalf("simulateMatch: %s", err)
	}
	original := collectOriginal()

	const cut = 40
	if len(original) <= cut {
		t.Fatalf("expected a replay longer than %d messages, got %d", cut, len(original))
	}
	ctx := context.Background()
	historyKey := "livematch:history:" + channel
	if err := raw.Del(ctx, historyKey, "livematch:lastpublish:"+channel).Err(); err != nil {
		t.Fatalf("clearing the channel: %s", err)
	}
	for _, msg := range original[:cut] {
		payload, _ := json.Marshal(msg)
		if err := raw.RPush(ctx, historyKey, payload).Err(); err != nil {
			t.Fatalf("restoring the cut history: %s", err)
		}
	}

	var homeGoals, awayGoals int
	if err := e.db.QueryRow(`SELECT home_goals, away_goals FROM matches WHERE match_id = $1`, matchId).Scan(&homeGoals, &awayGoals); err != nil {
		t.Fatalf("reading the score: %s", err)
	}
	collectResumed := collectLiveMessages(t, raw, channel)
	recoverBroadcast(e.dbCtx, common.LiveMatchSummary{
		Kind: common.MatchKindLeague, MatchId: matchId, MatchDate: time.Now().Add(-3 * time.Hour),
		HomeGoals: homeGoals, AwayGoals: awayGoals,
	})
	resumed := collectResumed()

	want := original[cut:]
	if len(resumed) != len(want) {
		t.Fatalf("the resumed replay published %d messages, want the original's remaining %d", len(resumed), len(want))
	}
	for i := range want {
		o, r := want[i], resumed[i]
		if o.Type != r.Type || o.HomeGoals != r.HomeGoals || o.AwayGoals != r.AwayGoals || o.Minute != r.Minute || o.AddedMinute != r.AddedMinute {
			t.Fatalf("message %d differs: original %+v, resumed %+v", cut+i, o, r)
		}
		if (o.Instant == nil) != (r.Instant == nil) || (o.Instant != nil && (o.Instant.Minute != r.Instant.Minute || o.Instant.AddedMinute != r.Instant.AddedMinute)) {
			t.Fatalf("instant %d differs: original %+v, resumed %+v", cut+i, o.Instant, r.Instant)
		}
		if (o.Event == nil) != (r.Event == nil) || (o.Event != nil && (o.Event.EventType != r.Event.EventType || o.Event.Minute != r.Event.Minute)) {
			t.Fatalf("event %d differs: original %+v, resumed %+v", cut+i, o.Event, r.Event)
		}
		if (o.HomeLineup == nil) != (r.HomeLineup == nil) {
			t.Fatalf("message %d lineups differ: original %v, resumed %v", cut+i, o.HomeLineup != nil, r.HomeLineup != nil)
		}
		if r.Seq <= original[cut-1].Seq {
			t.Fatalf("resumed message %d has Seq %d, not above the last one already published (%d)", cut+i, r.Seq, original[cut-1].Seq)
		}
	}
}
