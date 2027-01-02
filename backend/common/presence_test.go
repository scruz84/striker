package common

import (
	"context"
	"slices"
	"testing"
	"time"
)

// openspec user-accounts "Online managers".

// testPresence uses a key of its own, so a server sharing this Redis does not interfere.
func testPresence(t *testing.T) (*Presence, *time.Time) {
	t.Helper()
	p := NewPresence()
	p.key = "presence:test:" + t.Name()
	if err := p.client.Ping(context.Background()).Err(); err != nil {
		t.Skipf("redis not reachable, skipping: %s", err)
	}
	t.Cleanup(func() { p.client.Del(context.Background(), p.key) })
	now := time.Now()
	p.now = func() time.Time { return now }
	return p, &now
}

func expectOnline(t *testing.T, p *Presence, want ...int64) {
	t.Helper()
	got, err := p.OnlineUsers()
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("online = %v, want %v", got, want)
	}
}

func seen(t *testing.T, p *Presence, userId int64) {
	t.Helper()
	if err := p.Seen(userId); err != nil {
		t.Fatal(err)
	}
}

func TestPresence_OnlineWhileRequestsArrive(t *testing.T) {
	p, now := testPresence(t)
	expectOnline(t, p)
	seen(t, p, 1)
	seen(t, p, 2)
	expectOnline(t, p, 1, 2)

	*now = now.Add(PresenceTTL - time.Second)
	expectOnline(t, p, 1, 2)
	seen(t, p, 2)
	*now = now.Add(time.Second)
	expectOnline(t, p, 2)
}

func TestPresence_SignedOutIsOfflineAtOnce(t *testing.T) {
	p, _ := testPresence(t)
	seen(t, p, 1)
	if err := p.Left(1); err != nil {
		t.Fatal(err)
	}
	expectOnline(t, p)
	// Signing in again right away is not held back by the write throttle.
	seen(t, p, 1)
	expectOnline(t, p, 1)
}

func TestPresence_ThrottlesWrites(t *testing.T) {
	p, now := testPresence(t)
	score := func() float64 { return p.client.ZScore(context.Background(), p.key, "1").Val() }
	seen(t, p, 1)
	first := score()
	*now = now.Add(PresenceWriteInterval - time.Second)
	seen(t, p, 1)
	if score() != first {
		t.Error("a request inside the interval must not write again")
	}
	*now = now.Add(time.Second)
	seen(t, p, 1)
	if score() == first {
		t.Error("a request after the interval must write")
	}
}

func TestPresence_NilKnowsNobody(t *testing.T) {
	var p *Presence
	if p.Seen(1) != nil || p.Left(1) != nil {
		t.Error("a nil presence must do nothing")
	}
	expectOnline(t, p)
}
