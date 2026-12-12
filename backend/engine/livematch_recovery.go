package engine

import (
	"time"

	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
)

// RecoverLiveBroadcasts resumes the replay of every played league match, cup tie or friendly
// currently inside its live-broadcast window (see common.GetLiveMatches) whose broadcaster has
// died - an engine restart, crash or redeploy kills BroadcastMatchLive's goroutine outright, and
// since every match of a matchday is broadcast by the same engine, one restart silences the whole
// matchday at once. A broadcaster holds its channel's lease while it runs (see
// common.LiveMatchHub.AcquireBroadcastLease), so a channel that has not completed and whose lease
// has lapsed has nobody publishing to it any more.
//
// Such a replay is resumed, not closed: it is rebuilt from the stored result (see
// common.LoadStoredReplay), the messages the channel already carries are skipped, any minutes
// whose time has already passed are caught up at once, and the rest keep their normal pace - so
// viewers go on watching the match live instead of being handed its final score halfway through
// (which is what closing a silent channel used to do, 18 minutes after it went quiet). Only when
// the stored result cannot be read is the channel closed with the final score, once it has been
// silent for common.LiveMatchStaleTimeout, as before.
func RecoverLiveBroadcasts(dbCtx *common.DatabaseContext) {
	matches, err := common.GetLiveMatches(dbCtx)
	if err != nil {
		log.Errorf("error listing live matches for live-broadcast recovery: %s", err)
		return
	}

	for _, match := range matches {
		recoverBroadcast(dbCtx, match)
	}
}

func liveMatchChannelForSummary(match common.LiveMatchSummary) string {
	switch match.Kind {
	case common.MatchKindCup:
		return common.CupTieChannel(match.MatchId)
	case common.MatchKindFriendly:
		return common.FriendlyMatchChannel(match.MatchId)
	default:
		return common.LeagueMatchChannel(match.MatchId)
	}
}

func recoverBroadcast(dbCtx *common.DatabaseContext, match common.LiveMatchSummary) {
	channel := liveMatchChannelForSummary(match)

	if last, ok := dbCtx.LiveHub.LastMessage(channel); ok && last.Type == "complete" {
		return // already closed itself normally
	}
	if dbCtx.LiveHub.HasBroadcastLease(channel) {
		return // its broadcaster is alive, renewing the lease while it paces the replay
	}
	// A broadcaster publishes at least once a minute outside the half-time break, so one that
	// published within the lease's own lifetime is presumably alive but lost its lease (a Redis
	// restart) - it takes it back on its next renewal. Waiting that out never resumes a second
	// replay next to a live one.
	if publishedAt, ok := dbCtx.LiveHub.LastPublishedAt(channel); ok && time.Since(publishedAt) < common.BroadcastLeaseTTL {
		return
	}

	token, acquired, err := dbCtx.LiveHub.AcquireBroadcastLease(channel)
	if err != nil || !acquired {
		return // Redis is unreachable, or another replica is resuming it right now
	}
	if !resumeBroadcast(dbCtx, channel, token, match) {
		dbCtx.LiveHub.ReleaseBroadcastLease(channel, token)
		closeIfStale(dbCtx, channel, match)
	}
}

// resumeBroadcast restarts channel's replay from the stored result, holding the lease token
// already took, and reports whether it did.
func resumeBroadcast(dbCtx *common.DatabaseContext, channel string, token string, match common.LiveMatchSummary) bool {
	replay, err := common.LoadStoredReplay(dbCtx, match.Kind, match.MatchId)
	if err != nil {
		log.Errorf("error reading the stored replay of %s to resume its live broadcast: %s", channel, err)
		return false
	}
	history, err := dbCtx.LiveHub.History(channel)
	if err != nil {
		log.Errorf("error reading the live history of %s to resume its broadcast: %s", channel, err)
		return false
	}

	plan := broadcastPlan(storedReplayToSimulation(match.MatchId, replay))
	from := resumeOffset(plan, history)
	log.Warnf("live broadcast for %s had stopped - resuming it at message %d of %d", channel, from+1, len(plan))
	kind := match.Kind
	id := match.MatchId
	go runBroadcast(dbCtx, channel, token, plan, from, match.MatchDate, func() {
		completePostMatchEffects(dbCtx, kind, id)
	})
	return true
}

// storedReplayToSimulation shapes a stored replay as the MatchSimulation broadcastPlan reads.
func storedReplayToSimulation(id int64, replay *common.StoredReplay) *common.MatchSimulation {
	events := replay.Events
	instants := replay.Instants
	return &common.MatchSimulation{
		Id:                  id,
		Home:                replay.Home,
		Away:                replay.Away,
		HomeGoals:           replay.HomeGoals,
		AwayGoals:           replay.AwayGoals,
		FirstHalfAddedTime:  replay.FirstHalfAddedTime,
		SecondHalfAddedTime: replay.SecondHalfAddedTime,
		Events:              &events,
		MatchInstants:       &instants,
		HomeLineup:          replay.HomeLineup,
		AwayLineup:          replay.AwayLineup,
		HomePlayers:         replay.HomePlayers,
		AwayPlayers:         replay.AwayPlayers,
	}
}

// closeIfStale is the last resort for a replay that cannot be resumed: once its channel has been
// silent for common.LiveMatchStaleTimeout (measured from kickoff when nothing was ever published),
// it is closed with the already-known final score, once, for every viewer.
func closeIfStale(dbCtx *common.DatabaseContext, channel string, match common.LiveMatchSummary) {
	publishedAt, everPublished := dbCtx.LiveHub.LastPublishedAt(channel)
	if !everPublished {
		publishedAt = match.MatchDate
	}
	if time.Since(publishedAt) < common.LiveMatchStaleTimeout {
		return
	}

	log.Warnf("live broadcast for %s stale (no message for %s) and not resumable - closing with final result", channel, time.Since(publishedAt))
	dbCtx.LiveHub.Publish(channel, common.LiveMatchMessage{Type: "complete", HomeGoals: match.HomeGoals, AwayGoals: match.AwayGoals})
}
