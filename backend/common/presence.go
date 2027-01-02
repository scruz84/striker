package common

import (
	"context"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// PresenceTTL is how long after their last request a user still counts as online. An open page
	// asks for its notifications every 30 seconds while it is on screen (the frontend's
	// useNotifications), so this only ends for somebody who closed the game, left its tab or lost
	// their connection, and tolerates a couple of missed requests.
	PresenceTTL = 2 * time.Minute
	// PresenceWriteInterval throttles presence writes to one per user per replica.
	PresenceWriteInterval = 20 * time.Second

	// presenceTimeout bounds every presence call, so a slow or missing Redis never holds up the
	// request that happens to record it.
	presenceTimeout = 500 * time.Millisecond

	// presenceKey is a sorted set of user ids scored by the unix time of their last request. Ids, not
	// clubs: a club changing hands or released is right at once.
	presenceKey = "presence:users"
)

// Presence knows which users are online right now (openspec user-accounts "Online managers"). It
// lives in Redis, which every --svc replica shares, and only there: nothing is written to the
// database and nothing remains of a user minutes after they leave. A nil Presence knows nobody.
type Presence struct {
	client *redis.Client
	key    string
	now    func() time.Time

	lastWrite sync.Map // userId -> time.Time
}

func NewPresence() *Presence {
	db, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	return &Presence{
		client: redis.NewClient(&redis.Options{
			Addr:     os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       db,
		}),
		key: presenceKey,
		now: time.Now,
	}
}

// Seen marks userId as online, at most once per PresenceWriteInterval on this replica. A failed
// write is not retried before the interval is over either, so an outage costs one attempt.
func (p *Presence) Seen(userId int64) error {
	if p == nil {
		return nil
	}
	now := p.now()
	if last, ok := p.lastWrite.Load(userId); ok && now.Sub(last.(time.Time)) < PresenceWriteInterval {
		return nil
	}
	p.lastWrite.Store(userId, now)

	ctx, cancel := context.WithTimeout(context.Background(), presenceTimeout)
	defer cancel()
	pipe := p.client.Pipeline()
	pipe.ZAdd(ctx, p.key, redis.Z{Score: float64(now.Unix()), Member: userId})
	pipe.ZRemRangeByScore(ctx, p.key, "-inf", p.expiredScore(now))
	// The whole set goes once nobody has played for a while.
	pipe.Expire(ctx, p.key, PresenceTTL)
	_, err := pipe.Exec(ctx)
	return err
}

// Left takes userId offline at once: they signed out.
func (p *Presence) Left(userId int64) error {
	if p == nil {
		return nil
	}
	p.lastWrite.Delete(userId)
	ctx, cancel := context.WithTimeout(context.Background(), presenceTimeout)
	defer cancel()
	return p.client.ZRem(ctx, p.key, userId).Err()
}

// OnlineUsers returns the users seen in the last PresenceTTL.
func (p *Presence) OnlineUsers() ([]int64, error) {
	if p == nil {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), presenceTimeout)
	defer cancel()
	members, err := p.client.ZRangeByScore(ctx, p.key, &redis.ZRangeBy{Min: "(" + p.expiredScore(p.now()), Max: "+inf"}).Result()
	if err != nil {
		return nil, err
	}
	users := make([]int64, 0, len(members))
	for _, member := range members {
		if id, err := strconv.ParseInt(member, 10, 64); err == nil {
			users = append(users, id)
		}
	}
	return users, nil
}

// expiredScore is the newest score that no longer counts as online at now.
func (p *Presence) expiredScore(now time.Time) string {
	return strconv.FormatInt(now.Add(-PresenceTTL).Unix(), 10)
}

const GetTeamIdsOfOwnersStmtSql = "SELECT team_id FROM teams WHERE owner_id = ANY($1) AND owner_id <> $2 ORDER BY team_id"

// GetOnlineTeams returns the clubs whose manager is online, without the one of viewerId, who already
// knows. Only the clubs: who the manager is stays private (privacy-and-legal "Owner identity not
// exposed").
func GetOnlineTeams(dbCtx *DatabaseContext, viewerId int64) ([]int64, error) {
	teams := []int64{}
	users, err := dbCtx.Presence.OnlineUsers()
	if err != nil || len(users) == 0 {
		return teams, err
	}
	rows, err := dbCtx.Db.Query(GetTeamIdsOfOwnersStmtSql, users, viewerId)
	if err != nil {
		return teams, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return teams, err
		}
		teams = append(teams, id)
	}
	return teams, rows.Err()
}
