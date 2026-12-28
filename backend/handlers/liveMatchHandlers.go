package handlers

import (
	"context"
	"database/sql"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/scruz84/striker/common"
	log "github.com/sirupsen/logrus"
	"net/http"
	"time"
)

var liveMatchUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// The frontend is served from a different origin than the API in dev and in the Docker
	// Compose setup (nginx vs the API container), same as the REST API's CORS configuration - so
	// the handshake accepts exactly the origins CORS does. A browser always sends Origin on a
	// WebSocket handshake and the session cookie rides along, so without this check any page the
	// victim visits could open the stream with their credentials (cross-site WebSocket hijacking).
	CheckOrigin: liveMatchOriginAllowed,
}

// liveMatchOriginAllowed accepts a handshake with no Origin header (not a browser, so not a
// cross-site attack - it can't ride a victim's cookie) or one from common.CorsAllowedOrigins.
func liveMatchOriginAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	for _, allowed := range common.CorsAllowedOrigins() {
		if origin == allowed {
			return true
		}
	}
	return false
}

const liveMatchWriteTimeout = 10 * time.Second

// liveMatchMaxConnectionLifetime caps how long serveLiveMatch will hold a connection open
// waiting for messages that may never come - comfortably above the broadcast itself (up to 108
// real minutes) (see engine.liveMatchMinuteDelay/engine.liveMatchHalftimeDelay) plus scheduler lag, so it never cuts off a genuinely
// in-progress match, but still bounds the damage of a channel that's stuck for any reason (a
// downed Redis, a bug, a match that somehow never gets a "complete" published) - without this, a
// stuck connection's goroutines and file descriptor stay held indefinitely, and enough of those
// accumulating under real traffic can degrade the rest of the service, not just this one match's
// viewers. The client-side reconnect/give-up logic (useLiveMatch) treats a close here exactly
// like any other dropped connection, so this is a safe, ordinary case for it to handle.
const liveMatchMaxConnectionLifetime = 3 * time.Hour

// LiveMatchHandler streams a league match's events live over a WebSocket - see
// engine.BroadcastMatchLive, which is what actually paces the messages out once the match
// finishes simulating.
func LiveMatchHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		matchId, err := common.StringToInt64(c.Param(ID))
		if err != nil {
			c.JSON(http.StatusBadRequest, GetError(0, "invalid match id"))
			return
		}

		match, err := common.WeekMatchById(dbCtx, matchId)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, GetError(0, "match not found"))
				return
			}
			respondInternalError(c, err)
			return
		}

		serveLiveMatch(c, dbCtx, common.LeagueMatchChannel(matchId), match.Played, match.MatchDate, match.HomeGoals, match.AwayGoals)
	}
}

// LiveCupTieHandler is the cup-tie equivalent of LiveMatchHandler - see
// common.CupTieChannel for why cup ties need their own id namespace in the hub.
func LiveCupTieHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tieId, err := common.StringToInt64(c.Param(ID))
		if err != nil {
			c.JSON(http.StatusBadRequest, GetError(0, "invalid cup tie id"))
			return
		}

		tie, err := common.GetCupTieById(dbCtx, tieId)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, GetError(0, "cup tie not found"))
				return
			}
			respondInternalError(c, err)
			return
		}

		var matchDate time.Time
		if tie.MatchDate != nil {
			matchDate = *tie.MatchDate
		}
		serveLiveMatch(c, dbCtx, common.CupTieChannel(tieId), tie.Played, matchDate, tie.HomeGoals, tie.AwayGoals)
	}
}

// LiveFriendlyHandler is the friendly-match equivalent of LiveMatchHandler - see
// common.FriendlyMatchChannel, which engine.simulateFriendly already broadcasts to.
func LiveFriendlyHandler(dbCtx *common.DatabaseContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		matchId, err := common.StringToInt64(c.Param(ID))
		if err != nil {
			c.JSON(http.StatusBadRequest, GetError(0, "invalid match id"))
			return
		}

		match, err := common.GetFriendlyMatchById(dbCtx, matchId)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, GetError(0, "friendly not found"))
				return
			}
			respondInternalError(c, err)
			return
		}

		serveLiveMatch(c, dbCtx, common.FriendlyMatchChannel(matchId), match.Played, match.MatchDate, match.HomeGoals, match.AwayGoals)
	}
}

// serveLiveMatch upgrades the connection and streams a match/tie's live broadcast (see
// engine.BroadcastMatchLive) to it, catching the client up on anything already published before
// it connected rather than deciding purely from the played flag whether there's anything left to
// show it - `played` flips true in the DB the instant the match is simulated, well before its
// broadcast (up to 108 real minutes, added time included) finishes pacing out to viewers, so a client connecting any time after
// that (the common case - see issue #37) would otherwise be told the match is already "complete"
// with no events at all, even while the broadcast is still very much in progress for everyone
// else watching.
func serveLiveMatch(c *gin.Context, dbCtx *common.DatabaseContext, channel string, played bool, matchDate time.Time, homeGoals int, awayGoals int) {
	conn, err := liveMatchUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Errorf("error upgrading live match websocket for %s: %s", channel, err)
		return
	}
	defer conn.Close()

	// Counted from a successful upgrade until the handler returns, on every exit path.
	common.LiveConnections.Add(context.Background(), 1)
	defer common.LiveConnections.Add(context.Background(), -1)

	// Subscribed before reading history so nothing published in between the two calls can be
	// missed (see LiveMatchHub.History's own comment on this ordering requirement).
	ch, unsubscribe := dbCtx.LiveHub.Subscribe(channel)
	defer unsubscribe()

	history, err := dbCtx.LiveHub.History(channel)
	if err != nil {
		// Closing (rather than carrying on as if there were no history, which for a played match
		// would report "complete" with the final score) leaves the client to reconnect and try
		// again - see useLiveMatch's reconnect logic.
		log.Errorf("error reading live match history for %s: %s", channel, err)
		return
	}
	var lastSeq int64
	for _, msg := range history {
		if msg.Type == "complete" {
			_ = conn.WriteJSON(msg)
			return
		}
		_ = conn.SetWriteDeadline(time.Now().Add(liveMatchWriteTimeout))
		if err := conn.WriteJSON(msg); err != nil {
			return
		}
		if msg.Seq > lastSeq {
			lastSeq = msg.Seq
		}
	}

	// No broadcast history at all for a played match whose broadcast window is over: its history
	// has expired out of Redis (see liveMatchHistoryTTL), so there's nothing left to stream -
	// report the final score directly rather than waiting forever on a channel nobody will ever
	// publish to again. Inside the window an empty history means the replay has not reached Redis
	// yet or Redis lost it (a restart): engine.RecoverLiveBroadcasts replays it from the stored
	// result, so wait for it like any other live viewer instead of revealing the score mid-match.
	if len(history) == 0 && played && !matchDate.After(common.LiveBroadcastCutoff()) {
		_ = conn.WriteJSON(common.LiveMatchMessage{Type: "complete", HomeGoals: homeGoals, AwayGoals: awayGoals})
		return
	}

	// The client never sends application messages on this connection - this goroutine only
	// exists to notice when it disconnects (a read error, including the close frame a browser
	// sends when the tab/page goes away) and unblock the write loop below via done.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	maxLifetime := time.NewTimer(liveMatchMaxConnectionLifetime)
	defer maxLifetime.Stop()

	// broadcastStarted tracks whether we know engine.BroadcastMatchLive has actually begun
	// publishing for this channel (either it already had before we connected - non-empty
	// history - or we've now seen a message live) - see the staleC comment below for why the
	// stale-broadcast timeout must only apply once that's true.
	// A played match whose kickoff has passed counts as started too: its replay should be
	// publishing, so a channel that stays silent is caught by the same timeout.
	broadcastStarted := len(history) > 0 || (played && !time.Now().Before(matchDate))

	// Maintenance starting closes every viewer's connection but an admin's.
	maintenanceStarted := dbCtx.Maintenance.Started()

	for {
		// Rebuilt fresh every iteration (rather than Reset/Stop on a single shared Timer) so
		// each new wait starts its own common.LiveMatchStaleTimeout window - simpler than the
		// stop-drain-reset dance a shared Timer would need here, at the cost of a small timer
		// allocation per message, which is negligible next to the once-a-minute pace these
		// messages already come at. Left nil (blocking forever in the select below) until the
		// broadcast is known to have started, so a match whose kickoff is still hours away
		// doesn't get falsely declared dead just for sitting quiet that long.
		var staleC <-chan time.Time
		if broadcastStarted {
			staleC = time.After(common.LiveMatchStaleTimeout)
		}

		select {
		case msg, ok := <-ch:
			if !ok {
				return
			}
			broadcastStarted = true
			// Already delivered as part of the history catch-up above - skip the duplicate that
			// arrives here whenever it was published in the small window between subscribing and
			// reading history. Compared by Seq (a strictly increasing per-message counter - see
			// LiveMatchMessage.Seq), not by minute: a single minute can carry more than one
			// message (an event and its trailing instant, or two events back to back), and a
			// minute-based comparison would wrongly treat the second one as a duplicate of the
			// first just for sharing a minute, dropping it for good.
			if msg.Seq != 0 && msg.Seq <= lastSeq {
				continue
			}
			_ = conn.SetWriteDeadline(time.Now().Add(liveMatchWriteTimeout))
			if err := conn.WriteJSON(msg); err != nil {
				return
			}
			if msg.Type == "complete" {
				return
			}
		case <-done:
			return
		case <-maintenanceStarted:
			if !isAdminRequest(c, dbCtx) {
				return
			}
			maintenanceStarted = nil
		case <-staleC:
			// The match is already fully simulated and persisted by the time
			// engine.BroadcastMatchLive ever starts publishing (see simulateMatch/
			// simulateCupTie/simulateFriendly), so homeGoals/awayGoals here are already the
			// correct final score regardless of how much of the broadcast itself the viewer
			// actually got to see.
			log.Warnf("live match broadcast for %s went stale (no message for %s) - reporting final result", channel, common.LiveMatchStaleTimeout)
			_ = conn.WriteJSON(common.LiveMatchMessage{Type: "complete", HomeGoals: homeGoals, AwayGoals: awayGoals})
			return
		case <-maxLifetime.C:
			log.Warnf("live match connection for %s exceeded max lifetime without completing - closing", channel)
			return
		}
	}
}
