package engine

import (
	"testing"
	"time"

	"github.com/scruz84/striker/common"
)

// A World Cup started late in a UTC day opens its group stage at the next UTC midnight.
func TestWorldCupFirstMatchdayIsTheNextUTCMidnight(t *testing.T) {
	now := time.Date(2026, 12, 17, 23, 30, 0, 0, time.FixedZone("UTC-5", -5*3600))
	got := worldCupFirstMatchday(now)
	want := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("worldCupFirstMatchday(%v) = %v, want %v", now, got, want)
	}
}

// A group of nearby countries plays one matchday a day, every match at 21:00 in the home side's
// local time - also across a daylight-saving change (Europe moves its clocks on 2027-03-28).
func TestWorldCupGroupPlaysOneMatchdayADay(t *testing.T) {
	countries := []string{"es", "fr", "de", "it"}
	first := time.Date(2027, 3, 26, 0, 0, 0, 0, time.UTC)
	rounds := common.BuildRoundRobinRounds(len(countries))
	kickoffs := scheduleWorldCupGroupKickoffs(countries, rounds, first)

	if len(kickoffs) != 3 {
		t.Fatalf("got %d matchdays, want 3", len(kickoffs))
	}
	for r, pairs := range rounds {
		for i, pair := range pairs {
			local := kickoffs[r][i].In(common.CountryLocation(countries[pair[0]]))
			if local.Month() != time.March || local.Day() != 26+r {
				t.Errorf("matchday %d match %d kicks off on %v, want March %d", r+1, i, local, 26+r)
			}
			if local.Hour() != common.NationalTeamFriendlyKickoffHour || local.Minute() != common.NationalTeamFriendlyKickoffMinute {
				t.Errorf("matchday %d match %d kicks off at %02d:%02d local, want 21:00", r+1, i, local.Hour(), local.Minute())
			}
		}
	}
}

// Every match is in the future, and a team always gets worldCupGroupMinRest between two of its
// group matches - even in a group that mixes the game's westernmost and easternmost countries.
func TestWorldCupGroupKickoffsLeaveEveryTeamRested(t *testing.T) {
	groups := [][]string{
		{"as", "ws", "to", "nz"},
		{"as", "to", "mx", "jp", "ws"},
		{"es", "ws", "as", "br"},
	}
	for _, first := range []time.Time{
		time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC),
		time.Date(2027, 7, 15, 0, 0, 0, 0, time.UTC),
	} {
		for _, countries := range groups {
			rounds := common.BuildRoundRobinRounds(len(countries))
			kickoffs := scheduleWorldCupGroupKickoffs(countries, rounds, first)
			last := make([]time.Time, len(countries))
			for r, pairs := range rounds {
				for i, pair := range pairs {
					kickoff := kickoffs[r][i]
					if kickoff.Before(first) {
						t.Errorf("%v from %v: matchday %d kicks off at %v, before the group stage starts", countries, first, r+1, kickoff)
					}
					for _, team := range pair {
						if !last[team].IsZero() && kickoff.Sub(last[team]) < worldCupGroupMinRest {
							t.Errorf("%v from %v: %s plays at %v and again at %v, want at least %v apart",
								countries, first, countries[team], last[team], kickoff, worldCupGroupMinRest)
						}
						last[team] = kickoff
					}
				}
			}
		}
	}
}
