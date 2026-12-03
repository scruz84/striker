package engine

import (
	"math/rand"
	"testing"

	"github.com/scruz84/striker/common"
)

// lowerPlaces builds a country's teams that finished 3rd..(2+n)th (team ids base+3, base+4...).
func lowerPlaces(country string, base int64, n int) []common.RegionalCupEntrant {
	places := make([]common.RegionalCupEntrant, 0, n)
	for i := 0; i < n; i++ {
		places = append(places, common.RegionalCupEntrant{Country: country, Season: 1, TeamId: base + int64(i) + 3, FinalPosition: i + 3})
	}
	return places
}

// wildcardField returns the guaranteed entrants (champion and runner-up) of the given countries and
// the 3rd..10th place teams of each as wildcard candidates.
func wildcardField(countries ...string) (teams, candidates []common.RegionalCupEntrant) {
	teams = drawEntrants(countries...)
	for i, country := range countries {
		candidates = append(candidates, lowerPlaces(country, int64(i+1)*100, 8)...)
	}
	return teams, candidates
}

// byesFor is how many byes a field of n teams still gets in round 1.
func byesFor(n int) int {
	if p := largestPowerOfTwoAtMost(n); p != n {
		return 2*p - n
	}
	return 0
}

// Only 3rd places are wildcards, one per country, as many as the field needs and the countries can
// supply: min(places up to the next power of two, countries).
func TestRegionalCupWildcards_OnlyThirdPlacesOnePerCountry(t *testing.T) {
	all := []string{"es", "fr", "it", "pt", "de", "nl", "be", "gr", "se", "pl", "at", "tr"}
	for c := 2; c <= len(all); c++ {
		teams, candidates := wildcardField(all[:c]...)
		want := smallestPowerOfTwoAtLeast(len(teams)) - len(teams)
		if want > c {
			want = c
		}
		for seed := int64(0); seed < 30; seed++ {
			wildcards := regionalCupWildcards(teams, candidates, nil, rand.New(rand.NewSource(seed)))
			if len(wildcards) != want {
				t.Fatalf("%d countries seed %d: %d wildcards, want %d", c, seed, len(wildcards), want)
			}
			countries := map[string]bool{}
			for _, w := range wildcards {
				if w.FinalPosition != common.RegionalCupWildcardPosition {
					t.Fatalf("%d countries seed %d: wildcard %+v is not a 3rd place", c, seed, w)
				}
				if countries[w.Country] {
					t.Fatalf("%d countries seed %d: %s sends two wildcards", c, seed, w.Country)
				}
				countries[w.Country] = true
			}
		}
	}
}

// Six countries have 12 teams and need 4 wildcards out of 6 third places: the four with the most
// points.
func TestRegionalCupWildcards_ThirdsRankedByPoints(t *testing.T) {
	teams, candidates := wildcardField("es", "fr", "it", "pt", "de", "nl")
	points := map[int64]int{103: 1, 203: 20, 303: 5, 403: 17, 503: 3, 603: 11, 104: 99, 204: 99}
	for seed := int64(0); seed < 30; seed++ {
		wildcards := regionalCupWildcards(teams, candidates, points, rand.New(rand.NewSource(seed)))
		got := map[int64]bool{}
		for _, w := range wildcards {
			got[w.TeamId] = true
		}
		if len(wildcards) != 4 || !got[203] || !got[403] || !got[603] || !got[303] {
			t.Fatalf("seed %d: wildcards %v, want the 3rd places 203, 403, 603 and 303", seed, wildcards)
		}
	}
}

// 4th places and lower never qualify, even when the field needs more wildcards than 3rd places.
func TestRegionalCupWildcards_IgnoreFourthPlaceAndLower(t *testing.T) {
	teams, _ := wildcardField("es", "fr", "it", "pt", "de") // 10 teams, 6 places
	candidates := append(lowerPlaces("es", 100, 8), lowerPlaces("fr", 200, 8)...)
	wildcards := regionalCupWildcards(teams, candidates, nil, rand.New(rand.NewSource(1)))
	if len(wildcards) != 2 {
		t.Fatalf("%d wildcards, want the es and fr 3rd places only: %v", len(wildcards), wildcards)
	}
}

func TestRegionalCupWildcards_NoneWhenFieldIsFullOrNoCandidates(t *testing.T) {
	teams, candidates := wildcardField("es", "fr", "it", "pt")
	if w := regionalCupWildcards(teams, candidates, nil, rand.New(rand.NewSource(1))); len(w) != 0 {
		t.Errorf("a field of 8 got wildcards %v", w)
	}
	teams, _ = wildcardField("es", "fr", "it")
	if w := regionalCupWildcards(teams, nil, nil, rand.New(rand.NewSource(1))); len(w) != 0 {
		t.Errorf("no candidates still gave wildcards %v", w)
	}
}

// Five countries: 10 teams plus their five 3rd places make 15, so one bye is left for the draw.
func TestRegionalCupWildcards_LeaveByesWhenThirdsRunOut(t *testing.T) {
	teams, candidates := wildcardField("es", "fr", "it", "pt", "de")
	for seed := int64(0); seed < 30; seed++ {
		r := rand.New(rand.NewSource(seed))
		field := append(append([]common.RegionalCupEntrant(nil), teams...), regionalCupWildcards(teams, candidates, nil, r)...)
		if len(field) != 15 {
			t.Fatalf("seed %d: field of %d, want 15", seed, len(field))
		}
		checkDraw(t, field, regionalCupFirstRound(field, nil, r), 1)
	}
}

// A team already in the field is never a wildcard too.
func TestRegionalCupWildcards_SkipsTeamsAlreadyEntered(t *testing.T) {
	teams, candidates := wildcardField("es", "fr", "it")
	candidates = append(candidates, teams...)
	in := map[int64]bool{}
	for _, e := range teams {
		in[e.TeamId] = true
	}
	for seed := int64(0); seed < 30; seed++ {
		for _, w := range regionalCupWildcards(teams, candidates, nil, rand.New(rand.NewSource(seed))) {
			if in[w.TeamId] {
				t.Fatalf("seed %d: team %d is entered and a wildcard", seed, w.TeamId)
			}
		}
	}
}

// With the wildcards in, the draw has only the byes the field still needs, no tie pairs one
// country with itself and no champion meets another champion.
func TestRegionalCupFirstRound_WildcardFields(t *testing.T) {
	all := []string{"es", "fr", "it", "pt", "de", "nl", "be", "gr", "se", "pl", "at", "tr"}
	for c := 2; c <= len(all); c++ {
		teams, candidates := wildcardField(all[:c]...)
		for seed := int64(0); seed < 30; seed++ {
			r := rand.New(rand.NewSource(seed))
			points := map[int64]int{}
			for _, e := range append(append([]common.RegionalCupEntrant(nil), teams...), candidates...) {
				points[e.TeamId] = r.Intn(30)
			}
			field := append(append([]common.RegionalCupEntrant(nil), teams...), regionalCupWildcards(teams, candidates, points, r)...)
			pairs := regionalCupFirstRound(field, points, r)
			checkDraw(t, field, pairs, byesFor(len(field)))
			position := map[int64]int{}
			for _, e := range field {
				position[e.TeamId] = e.FinalPosition
			}
			for _, pair := range pairs {
				if pair[1] != ByeTeamId && position[pair[0]] == 1 && position[pair[1]] == 1 {
					t.Fatalf("%d countries seed %d: champions %v meet in round 1 of %v", c, seed, pair, pairs)
				}
			}
		}
	}
}

func TestRegionalCupEntryMessage(t *testing.T) {
	cases := []struct {
		wildcard bool
		opponent string
		key      string
	}{
		{false, "Rivals FC", "notifications.messages.regionalCupQualified"},
		{false, "", "notifications.messages.regionalCupQualifiedBye"},
		{true, "Rivals FC", "notifications.messages.regionalCupWildcard"},
		{true, "", "notifications.messages.regionalCupWildcardBye"},
	}
	for _, c := range cases {
		msg := regionalCupEntryMessage("Home FC", 3, c.wildcard, c.opponent)
		if msg.Key != c.key {
			t.Errorf("wildcard=%v opponent=%q: key %q, want %q", c.wildcard, c.opponent, msg.Key, c.key)
		}
		if msg.Params["team"] != "Home FC" || msg.Params["edition"] != 3 {
			t.Errorf("params %v, want team and edition", msg.Params)
		}
		if _, has := msg.Params["opponent"]; has != (c.opponent != "") {
			t.Errorf("wildcard=%v opponent=%q: params %v", c.wildcard, c.opponent, msg.Params)
		}
		if msg.Text == "" {
			t.Errorf("wildcard=%v opponent=%q: no fallback text", c.wildcard, c.opponent)
		}
	}
}
