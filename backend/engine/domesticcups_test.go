package engine

import (
	"math/rand"
	"testing"
	"time"
)

func TestCupRoundsFor(t *testing.T) {
	cases := map[int]int{0: 0, 1: 0, 2: 1, 3: 2, 4: 2, 10: 4, 16: 4, 30: 5, 32: 5, 70: 7, 150: 8, 310: 9}
	for n, want := range cases {
		if got := cupRoundsFor(n); got != want {
			t.Errorf("cupRoundsFor(%d) = %d, want %d", n, got, want)
		}
	}
}

// dailyMatchdays returns n matchdays at 14:00 Madrid time, one a day from first.
func dailyMatchdays(first time.Time, n int) []time.Time {
	days := make([]time.Time, n)
	for i := range days {
		days[i] = first.AddDate(0, 0, i)
	}
	return days
}

func TestPlanCupRoundKickoffs(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	// Season of 18 daily matchdays from Saturday 14 Nov 2026, 14:00 Madrid.
	first := time.Date(2026, 11, 14, 14, 0, 0, 0, madrid)
	matchdays := dailyMatchdays(first, 18)
	last := matchdays[17]

	t.Run("every third matchday before the last one", func(t *testing.T) {
		// Created the evening before matchday 1: its 17:00 is 22 hours away.
		now := time.Date(2026, 11, 13, 19, 0, 0, 0, madrid)
		got := planCupRoundKickoffs(madrid, matchdays, last, now, 3)
		// Cup days are matchdays 1-17 (the 18th is the last league matchday): 1, 4, 7, 10, 13, 16.
		if len(got) != 6 {
			t.Fatalf("got %d rounds %v, want 6", len(got), got)
		}
		for i, kickoff := range got {
			want := time.Date(2026, 11, 14+3*i, 17, 0, 0, 0, madrid)
			if !kickoff.Equal(want) {
				t.Errorf("round %d at %v, want %v", i+1, kickoff, want)
			}
		}
	})

	t.Run("first matchday too close", func(t *testing.T) {
		// Matchday 1's 17:00 is only 7 hours away: the cup starts on matchday 2.
		now := time.Date(2026, 11, 14, 10, 0, 0, 0, madrid)
		got := planCupRoundKickoffs(madrid, matchdays, last, now, 3)
		if len(got) != 6 || !got[0].Equal(time.Date(2026, 11, 15, 17, 0, 0, 0, madrid)) || !got[5].Equal(time.Date(2026, 11, 30, 17, 0, 0, 0, madrid)) {
			t.Fatalf("got %v, want 6 rounds from 15 Nov to 30 Nov", got)
		}
	})

	t.Run("a round every matchday", func(t *testing.T) {
		now := time.Date(2026, 11, 13, 19, 0, 0, 0, madrid)
		if got := planCupRoundKickoffs(madrid, matchdays, last, now, 1); len(got) != 17 {
			t.Fatalf("got %d rounds, want 17", len(got))
		}
	})

	t.Run("an earlier deadline cuts the plan", func(t *testing.T) {
		now := time.Date(2026, 11, 13, 19, 0, 0, 0, madrid)
		// Another league's last matchday is the 7th day: cup days 1-6 only.
		got := planCupRoundKickoffs(madrid, matchdays, matchdays[6], now, 3)
		if len(got) != 2 {
			t.Fatalf("got %v, want rounds on days 1 and 4", got)
		}
	})

	t.Run("weekly league across a daylight-saving change", func(t *testing.T) {
		weekly := make([]time.Time, 6)
		for i := range weekly {
			weekly[i] = time.Date(2026, 10, 11+7*i, 14, 0, 0, 0, madrid)
		}
		now := time.Date(2026, 10, 10, 12, 0, 0, 0, madrid)
		got := planCupRoundKickoffs(madrid, weekly, weekly[5], now, 1)
		if len(got) != 5 {
			t.Fatalf("got %d rounds, want 5", len(got))
		}
		for _, kickoff := range got {
			if local := kickoff.In(madrid); local.Hour() != 17 || local.Minute() != 0 {
				t.Errorf("kickoff %v is not 17:00 Madrid", local)
			}
		}
	})

	t.Run("no calendar", func(t *testing.T) {
		if got := planCupRoundKickoffs(madrid, nil, time.Time{}, first, 3); len(got) != 0 {
			t.Fatalf("got %v, want none", got)
		}
	})
}

func TestNationalCupTierCount(t *testing.T) {
	pyramid := []int{10, 20, 40, 80, 160}
	cases := []struct {
		rounds int
		want   int
	}{
		{6, 2},  // 64 places: I and II (30); III would make 70
		{7, 3},  // 128: I-III (70)
		{8, 4},  // 256: I-IV (150)
		{9, 5},  // 512: all 310
		{17, 5}, // more rounds than needed
		{3, 1},  // 8 places: tier I still enters
		{0, 1},  // no planned round at all: tier I still enters
	}
	for _, c := range cases {
		if got := nationalCupTierCount(pyramid, c.rounds); got != c.want {
			t.Errorf("%d rounds: %d tiers, want %d", c.rounds, got, c.want)
		}
	}
}

func TestNationalCupByesGoByTierThenPoints(t *testing.T) {
	// 6 tier-1 teams (ids 1-6) and 6 tier-2 teams (ids 11-16): 12 entrants, so 4 byes. A tier-2
	// side with more points than any tier-1 one still ranks below every tier-1 one.
	tiers := map[int64]int{}
	points := map[int64]int{}
	teamIds := []int64{}
	for i := int64(1); i <= 6; i++ {
		tiers[i], points[i] = 1, int(i)
		tiers[i+10], points[i+10] = 2, 50+int(i)
		teamIds = append(teamIds, i, i+10)
	}
	seeds := nationalCupSeedPoints(points, tiers, 2)
	pairs := BuildFirstRoundPairings(teamIds, rand.New(rand.NewSource(1)), seeds)
	byes := map[int64]bool{}
	for _, pair := range pairs {
		if pair[1] == ByeTeamId {
			byes[pair[0]] = true
		}
	}
	for _, id := range []int64{3, 4, 5, 6} {
		if !byes[id] {
			t.Errorf("tier-1 team %d (%d pts) should have a bye, byes: %v", id, points[id], byes)
		}
	}
	if len(byes) != 4 {
		t.Errorf("got %d byes, want 4", len(byes))
	}
}

func TestOrientCupPairs(t *testing.T) {
	tiers := map[int64]int{1: 1, 2: 2, 3: 3, 4: 3, 5: 1}
	pairs := [][2]int64{{1, 2}, {3, 5}, {3, 4}, {5, ByeTeamId}}
	orientCupPairs(pairs, tiers)
	want := [][2]int64{{2, 1}, {3, 5}, {3, 4}, {5, ByeTeamId}}
	for i := range want {
		if pairs[i] != want[i] {
			t.Errorf("pair %d = %v, want %v", i, pairs[i], want[i])
		}
	}
}
