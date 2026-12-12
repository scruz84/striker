package common

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	log "github.com/sirupsen/logrus"
)

// LiveMatchMessage is one message of a live match's broadcast stream - see engine's
// BroadcastMatchLive, which paces a match's already-computed events/instants out to any
// subscribed WebSocket viewers to give the appearance of a match unfolding in real time.
type LiveMatchMessage struct {
	Type    string        `json:"type"` // "lineups", "instant", "event", "halftime", or "complete"
	Instant *MatchInstant `json:"instant,omitempty"`
	Event   *Event        `json:"event,omitempty"`
	// Seq is a per-channel, strictly increasing sequence number Publish assigns (see its own
	// comment) - a client catching up on History() and then continuing to read live off the
	// channel it Subscribe-d to (see handlers.serveLiveMatch) uses this, not a message's own
	// minute, to tell a genuine duplicate delivered on both paths (the small window between
	// Subscribe and History - see History's comment) from a brand new message that merely shares
	// a minute with one already delivered. A single simulated minute can carry more than one
	// message (an event followed by its instant, or two events back to back - see
	// BroadcastMatchLive), so "have I already seen this minute" is not the same question as "have
	// I already seen this message", and answering the wrong one silently drops the second message
	// of such a minute for a client unlucky enough to reconnect in that exact window.
	Seq int64 `json:"seq"`
	// HomeLineup/AwayLineup/HomePlayers/AwayPlayers are only set on the one "lineups" message
	// published right before the first "instant" (see BroadcastMatchLive) - the starting XI each
	// manager picked, which stays fixed for the whole match (substitutions swap who occupies a
	// position in *PlayersByPosition, never the Lineup.Positions each side kicked off with - see
	// SubstitutionSimulation.Apply). Together with each instant's PlayerContributions and the
	// events, lets a live viewer compute the same per-player match ratings a played match's report
	// shows (common.ComputePlayerRatings), evolving minute to minute.
	HomeLineup  *Lineup           `json:"homeLineup,omitempty"`
	AwayLineup  *Lineup           `json:"awayLineup,omitempty"`
	HomePlayers *map[int64]Player `json:"homePlayers,omitempty"`
	AwayPlayers *map[int64]Player `json:"awayPlayers,omitempty"`
	HomeGoals   int               `json:"homeGoals"`
	AwayGoals   int               `json:"awayGoals"`
	// Minute/AddedMinute are set on "halftime" and "complete": the minute the first half or the
	// whole replay ended on (45+N, 90+N - see engine.BroadcastMatchLive), so a reader never has to
	// guess the added time.
	Minute      int `json:"minute,omitempty"`
	AddedMinute int `json:"addedMinute,omitempty"`
}

// liveMatchChannelBuffer is generous enough that a momentarily slow consumer (a WS write in
// progress) doesn't lose a message forwarded from Redis.
const liveMatchChannelBuffer = 8

// liveMatchKeyPrefix namespaces every live-match Redis pub/sub channel from anything else that
// might use this same Redis instance.
const liveMatchKeyPrefix = "livematch:"

// liveMatchHistoryTTL bounds how long a broadcast's message history sticks around in Redis -
// comfortably longer than the broadcast itself (up to 108 real minutes) (see engine.liveMatchMinuteDelay/
// engine.liveMatchHalftimeDelay) so a viewer connecting even quite late still gets the full catch-up (see History/serveLiveMatch),
// but not indefinitely - this is purely cosmetic replay data, not the source of truth (that's the
// match's own played/events columns).
const liveMatchHistoryTTL = 4 * time.Hour

func historyKey(channel string) string { return liveMatchKeyPrefix + "history:" + channel }

// lastPublishKey namespaces the timestamp Publish records of its own most recent call for
// channel - see LastPublishedAt, which is what engine.RecoverLiveBroadcasts reads to decide whether
// a channel has gone quiet for too long. A separate key from historyKey's list rather than a
// field on the stored message itself, so adding this doesn't touch the message schema every
// existing consumer (the frontend's useLiveMatch, History's callers) already decodes.
func lastPublishKey(channel string) string { return liveMatchKeyPrefix + "lastpublish:" + channel }

// seqKey namespaces the atomic counter Publish uses to assign each channel's messages their own
// strictly increasing Seq (see LiveMatchMessage.Seq) - a separate key from historyKey's list so
// the counter (a single INCR) never has to agree with the list's own length, which would require
// combining both into one round trip to stay race-free.
func seqKey(channel string) string { return liveMatchKeyPrefix + "seq:" + channel }

// leaseKey namespaces the broadcaster lease of channel - see AcquireBroadcastLease.
func leaseKey(channel string) string { return liveMatchKeyPrefix + "lease:" + channel }

// BroadcastLeaseTTL is how long a broadcaster's lease on a channel outlives its last renewal. The
// broadcaster renews it every BroadcastLeaseRenewInterval, so a live broadcaster never loses it,
// and a dead one (an engine restart or crash kills its goroutine) lets it lapse within this long -
// after which engine.RecoverLiveBroadcasts resumes the replay on whichever replica claims it.
const BroadcastLeaseTTL = 60 * time.Second

// BroadcastLeaseRenewInterval is how often a running broadcaster renews its lease - a third of
// BroadcastLeaseTTL, so two missed renewals in a row still leave it held.
const BroadcastLeaseRenewInterval = 20 * time.Second

// renewLeaseScript extends the lease when the caller still holds it, takes it back when it has
// vanished (a Redis restart that lost it), and refuses when another broadcaster holds it.
var renewLeaseScript = redis.NewScript(`
local v = redis.call('GET', KEYS[1])
if v == ARGV[1] then
  redis.call('PEXPIRE', KEYS[1], ARGV[2])
  return 1
end
if not v then
  redis.call('SET', KEYS[1], ARGV[1], 'PX', ARGV[2])
  return 1
end
return 0`)

// releaseLeaseScript deletes the lease only when the caller still holds it.
var releaseLeaseScript = redis.NewScript(`
if redis.call('GET', KEYS[1]) == ARGV[1] then
  return redis.call('DEL', KEYS[1])
end
return 0`)

func newLeaseToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// AcquireBroadcastLease claims the right to publish channel's replay, so exactly one broadcaster
// (the one that simulated the match, or the one engine.RecoverLiveBroadcasts resumes it on) runs
// at a time on any replica. It returns the token to renew and release the lease with, and whether
// the lease was taken; a Redis error is returned as is, and callers that already own the match
// (the simulation that just played it) carry on as if they held it, as before leases existed.
func (h *LiveMatchHub) AcquireBroadcastLease(channel string) (string, bool, error) {
	token := newLeaseToken()
	ok, err := h.client.SetNX(context.Background(), leaseKey(channel), token, BroadcastLeaseTTL).Result()
	if err != nil {
		return token, false, err
	}
	return token, ok, nil
}

// RenewBroadcastLease extends the lease token holds on channel. It reports false only when another
// broadcaster holds it now; a Redis error is logged and reported as still held, so a blip never
// stops a healthy broadcast.
func (h *LiveMatchHub) RenewBroadcastLease(channel string, token string) bool {
	res, err := renewLeaseScript.Run(context.Background(), h.client, []string{leaseKey(channel)},
		token, BroadcastLeaseTTL.Milliseconds()).Int()
	if err != nil {
		log.Errorf("error renewing the broadcast lease of %s: %s", channel, err)
		return true
	}
	return res == 1
}

// ReleaseBroadcastLease frees channel's lease if token still holds it.
func (h *LiveMatchHub) ReleaseBroadcastLease(channel string, token string) {
	if err := releaseLeaseScript.Run(context.Background(), h.client, []string{leaseKey(channel)}, token).Err(); err != nil && err != redis.Nil {
		log.Errorf("error releasing the broadcast lease of %s: %s", channel, err)
	}
}

// HasBroadcastLease reports whether some broadcaster currently holds channel's lease. A Redis
// error reads as held, so recovery never starts a second broadcaster on a guess.
func (h *LiveMatchHub) HasBroadcastLease(channel string) bool {
	n, err := h.client.Exists(context.Background(), leaseKey(channel)).Result()
	if err != nil {
		log.Errorf("error reading the broadcast lease of %s: %s", channel, err)
		return true
	}
	return n > 0
}

// LiveMatchHub fans out a match's live messages to every WebSocket client currently watching
// it. Backed by Redis pub/sub rather than an in-process map: the API server (svc, where clients
// subscribe - see handlers.LiveMatchHandler) and the simulation engine (engine, where
// BroadcastMatchLive publishes) run as separate processes - separate containers in
// docker-compose, and still separate *DatabaseContext/*LiveMatchHub instances even when both
// modes run in one combined process (see cmd/striker.go) - so a plain in-memory hub local to
// one process could never be reached by a subscriber registered in the other. Redis is already
// a shared dependency both processes connect to (see NewRedisCache), so publishing through it
// instead makes delivery actually work regardless of which process does which job.
type LiveMatchHub struct {
	client *redis.Client
}

func NewLiveMatchHub() *LiveMatchHub {
	host := os.Getenv("REDIS_HOST")
	port := os.Getenv("REDIS_PORT")
	pwd := os.Getenv("REDIS_PASSWORD")
	db, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	client := redis.NewClient(&redis.Options{
		Addr:     host + ":" + port,
		Password: pwd,
		DB:       db,
	})
	return &LiveMatchHub{client: client}
}

// Ping reports whether the underlying Redis connection is reachable - used by tests (in this
// package and others, like engine's BroadcastMatchLive tests) that need the real pub/sub round
// trip and should skip rather than fail when no Redis is available to test against.
func (h *LiveMatchHub) Ping() error {
	return h.client.Ping(context.Background()).Err()
}

// LeagueMatchChannel, CupTieChannel and FriendlyMatchChannel are the id namespaces a live
// channel key can come from - use these rather than formatting the string inline, so every
// caller stays consistent.
func LeagueMatchChannel(matchId int64) string   { return "match:" + strconv.FormatInt(matchId, 10) }
func CupTieChannel(tieId int64) string          { return "cup:" + strconv.FormatInt(tieId, 10) }
func FriendlyMatchChannel(matchId int64) string { return "friendly:" + strconv.FormatInt(matchId, 10) }

// Subscribe registers a new listener for channel and returns its message channel plus an
// unsubscribe function the caller must run (typically deferred) once it's done reading.
func (h *LiveMatchHub) Subscribe(channel string) (chan LiveMatchMessage, func()) {
	pubsub := h.client.Subscribe(context.Background(), liveMatchKeyPrefix+channel)
	out := make(chan LiveMatchMessage, liveMatchChannelBuffer)

	go func() {
		defer close(out)
		for redisMsg := range pubsub.Channel() {
			var msg LiveMatchMessage
			if err := json.Unmarshal([]byte(redisMsg.Payload), &msg); err != nil {
				log.Errorf("error decoding live match message on %s: %s", channel, err)
				continue
			}
			select {
			case out <- msg:
			default:
			}
		}
	}()

	unsubscribe := func() {
		_ = pubsub.Close()
	}
	return out, unsubscribe
}

// HasSubscribers reports whether anyone is currently watching channel, on any process connected
// to this Redis instance. Not used to gate BroadcastMatchLive (see its comment for why a
// snapshot-then-decide check like this one would race a subscriber arriving right after it),
// but kept as a small, independently useful/testable piece of the hub's API.
func (h *LiveMatchHub) HasSubscribers(channel string) bool {
	key := liveMatchKeyPrefix + channel
	counts, err := h.client.PubSubNumSub(context.Background(), key).Result()
	if err != nil {
		log.Errorf("error checking live match subscribers for %s: %s", channel, err)
		return false
	}
	return counts[key] > 0
}

// Publish sends msg to every current subscriber of channel, on any process connected to this
// Redis instance. It also records msg into channel's history (see History) so a viewer who
// connects after msg was published - the common case for anyone checking in on a match already
// under way - can still be caught up on everything they missed instead of only seeing whatever
// happens to be published from the moment they connect onward.
func (h *LiveMatchHub) Publish(channel string, msg LiveMatchMessage) {
	ctx := context.Background()
	msg.Seq = h.nextSeq(ctx, channel)

	payload, err := json.Marshal(msg)
	if err != nil {
		log.Errorf("error encoding live match message for %s: %s", channel, err)
		return
	}
	hKey := historyKey(channel)
	if err := h.client.RPush(ctx, hKey, payload).Err(); err != nil {
		log.Errorf("error recording live match history for %s: %s", channel, err)
	} else if msg.Type == "complete" {
		// Once the replay is over nobody needs its minutes again - a viewer who connects now is
		// sent "complete" and switches to the finished match's REST view - so keep only the final
		// message (what LastMessage and serveLiveMatch read). A matchday's histories otherwise sit
		// in Redis for liveMatchHistoryTTL after full time, on top of the next matchday's, and a
		// Redis that runs out of memory refuses every history write while PUBLISH keeps working.
		if err := h.client.LTrim(ctx, hKey, -1, -1).Err(); err != nil {
			log.Errorf("error trimming the finished live match history of %s: %s", channel, err)
		}
		if err := h.client.Expire(ctx, hKey, liveMatchHistoryTTL).Err(); err != nil {
			log.Errorf("error setting live match history TTL for %s: %s", channel, err)
		}
	} else if err := h.client.Expire(ctx, hKey, liveMatchHistoryTTL).Err(); err != nil {
		log.Errorf("error setting live match history TTL for %s: %s", channel, err)
	}
	// Recorded alongside history, same TTL - see LastPublishedAt/lastPublishKey.
	if err := h.client.Set(ctx, lastPublishKey(channel), time.Now().UnixNano(), liveMatchHistoryTTL).Err(); err != nil {
		log.Errorf("error recording last-publish time for %s: %s", channel, err)
	}
	if err := h.client.Publish(ctx, liveMatchKeyPrefix+channel, payload).Err(); err != nil {
		log.Errorf("error publishing live match message for %s: %s", channel, err)
	}
}

// nextSeqScript returns the channel's next sequence number: one more than the last, or the
// caller's clock in microseconds (ARGV[1]) when that is higher. A counter alone restarts from 1
// when Redis loses its data (a restart without persistence, or an older snapshot reloaded), and
// serveLiveMatch would then drop every later message as an already-delivered duplicate, leaving a
// connected viewer frozen until its stale timeout reported the final score.
var nextSeqScript = redis.NewScript(`
local nxt = tonumber(redis.call('GET', KEYS[1]) or '0') + 1
local now = tonumber(ARGV[1])
if now > nxt then nxt = now end
redis.call('SET', KEYS[1], nxt, 'PX', ARGV[2])
return nxt`)

// nextSeq assigns the next Seq of channel (see LiveMatchMessage.Seq and nextSeqScript). When
// Redis refuses the write (out of memory, unreachable) the message's history write fails too, so
// it can never be delivered twice: the clock alone, still above every earlier Seq, is used.
func (h *LiveMatchHub) nextSeq(ctx context.Context, channel string) int64 {
	now := time.Now().UnixMicro()
	seq, err := nextSeqScript.Run(ctx, h.client, []string{seqKey(channel)}, now, liveMatchHistoryTTL.Milliseconds()).Int64()
	if err != nil {
		log.Errorf("error assigning live match sequence for %s: %s", channel, err)
		return now
	}
	return seq
}

// History returns every message published for channel so far, in order - see Publish. Callers
// should Subscribe before calling History (never the reverse): any message not yet visible in
// the returned slice is then guaranteed to still arrive on the channel Subscribe returned, so
// nothing published in between the two calls can be missed.
//
// A Redis read error is returned rather than swallowed into an empty history: serveLiveMatch
// reads "no history for a played match" as "its broadcast is long over" and reports the final
// score, which for a read that merely failed mid-broadcast would reveal the result live.
func (h *LiveMatchHub) History(channel string) ([]LiveMatchMessage, error) {
	raw, err := h.client.LRange(context.Background(), historyKey(channel), 0, -1).Result()
	if err != nil {
		return nil, err
	}
	messages := make([]LiveMatchMessage, 0, len(raw))
	for _, payload := range raw {
		var msg LiveMatchMessage
		if err := json.Unmarshal([]byte(payload), &msg); err != nil {
			log.Errorf("error decoding live match history message on %s: %s", channel, err)
			continue
		}
		messages = append(messages, msg)
	}
	return messages, nil
}

// LastMessage returns the most recently published message for channel, if any - the same source
// of truth a live viewer's own connection (handlers.serveLiveMatch) ultimately reads off, used by
// GetLiveMatchesOverview's dashboard suggestion so it reports the broadcast's actual current
// state (minute, score, or "complete") instead of estimating one from elapsed real time (see
// CurrentMatchMinute), which can drift from the real broadcast whenever it stalls, lags, or has
// already finished. Reads only the list's tail (LRange ... -1 -1) rather than the whole history,
// since every other caller of that already-published data is History's own, catch-up use case.
func (h *LiveMatchHub) LastMessage(channel string) (LiveMatchMessage, bool) {
	raw, err := h.client.LRange(context.Background(), historyKey(channel), -1, -1).Result()
	if err != nil {
		log.Errorf("error reading last live match message for %s: %s", channel, err)
		return LiveMatchMessage{}, false
	}
	if len(raw) == 0 {
		return LiveMatchMessage{}, false
	}
	var msg LiveMatchMessage
	if err := json.Unmarshal([]byte(raw[0]), &msg); err != nil {
		log.Errorf("error decoding last live match message for %s: %s", channel, err)
		return LiveMatchMessage{}, false
	}
	return msg, true
}

// LastPublishedAt returns when Publish was last called for channel, if ever - see
// engine.RecoverLiveBroadcasts, which uses this (rather than LastMessage's own content) to decide
// whether a played match's broadcast has gone silent for longer than LiveMatchStaleTimeout,
// including the case where nothing has ever been published for it at all (ok is false).
func (h *LiveMatchHub) LastPublishedAt(channel string) (time.Time, bool) {
	raw, err := h.client.Get(context.Background(), lastPublishKey(channel)).Result()
	if err == redis.Nil {
		return time.Time{}, false
	}
	if err != nil {
		log.Errorf("error reading last-publish time for %s: %s", channel, err)
		return time.Time{}, false
	}
	nanos, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		log.Errorf("error parsing last-publish time for %s: %s", channel, err)
		return time.Time{}, false
	}
	return time.Unix(0, nanos), true
}
