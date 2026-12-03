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

func TestRegionalCupWildcards_FillUpToPowerOfTwo(t *testing.T) {
	all := []string{"es", "fr", "it", "pt", "de", "nl", "be", "gr", "se", "pl", "at", "tr"}
	for c := 2; c <= len(all); c++ {
		teams, candidates := wildcardField(all[:c]...)
		for seed := int64(0); seed < 30; seed++ {
			r := rand.New(rand.NewSource(seed))
			wildcards := regionalCupWildcards(teams, candidates, nil, r)
			total := len(teams) + len(wildcards)
			if smallestPowerOfTwoAtLeast(total) != total {
				t.Fatalf("%d countries seed %d: %d teams after %d wildcards, want a power of two", c, seed, total, len(wildcards))
			}
			if want := smallestPowerOfTwoAtLeast(len(teams)) - len(teams); len(wildcards) != want {
				t.Fatalf("%d countries seed %d: %d wildcards, want %d", c, seed, len(wildcards), want)
			}
			// Every 3rd place comes before any 4th, so one country never sends two more than another.
			perCountry := map[string]int{}
			deepest, thirds := 0, 0
			for _, w := range wildcards {
				perCountry[w.Country]++
				if w.FinalPosition < 3 {
					t.Fatalf("%d countries seed %d: wildcard %+v is a champion or runner-up", c, seed, w)
				}
				if w.FinalPosition > deepest {
					deepest = w.FinalPosition
				}
				if w.FinalPosition == 3 {
					thirds++
				}
			}
			if deepest > 3 && thirds != c {
				t.Fatalf("%d countries seed %d: a 4th place went through with only %d of %d 3rd places", c, seed, thirds, c)
			}
			min, max := len(wildcards), 0
			for _, country := range all[:c] {
				n := perCountry[country]
				if n < min {
					min = n
				}
				if n > max {
					max = n
				}
			}
			if max-min > 1 {
				t.Fatalf("%d countries seed %d: wildcards per country %v differ by more than one", c, seed, perCountry)
			}
		}
	}
}

// Five countries have 10 teams and need 6 wildcards: the five 3rd places and the 4th place with the
// most points.
func TestRegionalCupWildcards_RankByPositionThenPoints(t *testing.T) {
	teams, candidates := wildcardField("es", "fr", "it", "pt", "de")
	points := map[int64]int{}
	for _, c := range candidates {
		points[c.TeamId] = int(c.TeamId) % 7
	}
	points[304] = 99 // it's 4th place
	for seed := int64(0); seed < 30; seed++ {
		wildcards := regionalCupWildcards(teams, candidates, points, rand.New(rand.NewSource(seed)))
		if len(wildcards) != 6 {
			t.Fatalf("seed %d: %d wildcards, want 6", seed, len(wildcards))
		}
		got := map[int64]bool{}
		for _, w := range wildcards {
			got[w.TeamId] = true
		}
		for _, third := range []int64{103, 203, 303, 403, 503} {
			if !got[third] {
				t.Fatalf("seed %d: 3rd place %d is not a wildcard in %v", seed, third, wildcards)
			}
		}
		if !got[304] {
			t.Fatalf("seed %d: the 4th place with the most points (304) is not a wildcard in %v", seed, wildcards)
		}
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

// With fewer candidates than places it takes all of them and leaves the byes to the draw.
func TestRegionalCupWildcards_NotEnoughCandidates(t *testing.T) {
	teams, _ := wildcardField("es", "fr", "it", "pt", "de", "nl", "be", "gr", "se") // 18 teams, 14 places
	candidates := lowerPlaces("es", 100, 3)
	wildcards := regionalCupWildcards(teams, candidates, nil, rand.New(rand.NewSource(1)))
	if len(wildcards) != 3 {
		t.Fatalf("%d wildcards, want the 3 candidates", len(wildcards))
	}
	field := append(append([]common.RegionalCupEntrant(nil), teams...), wildcards...)
	pairs := regionalCupFirstRound(field, nil, rand.New(rand.NewSource(1)))
	checkDraw(t, field, pairs, 2*largestPowerOfTwoAtMost(len(field))-len(field))
}

// A team already in the field is never a wildcard too.
func TestRegionalCupWildcards_SkipsTeamsAlreadyEntered(t *testing.T) {
	teams, candidates := wildcardField("es", "fr", "it")
	candidates = append(candidates, teams...)
	for seed := int64(0); seed < 30; seed++ {
		in := map[int64]bool{}
		for _, e := range teams {
			in[e.TeamId] = true
		}
		for _, w := range regionalCupWildcards(teams, candidates, nil, rand.New(rand.NewSource(seed))) {
			if in[w.TeamId] {
				t.Fatalf("seed %d: team %d is entered and a wildcard", seed, w.TeamId)
			}
		}
	}
}

// With the wildcards in, no edition has a bye: every team plays in round 1, there are P/2 ties, no
// tie pairs one country with itself and no champion meets another champion.
func TestRegionalCupFirstRound_WildcardFieldsHaveNoByes(t *testing.T) {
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
			checkDraw(t, field, pairs, 0)
			if len(pairs) != len(field)/2 {
				t.Fatalf("%d countries seed %d: %d ties for %d teams", c, seed, len(pairs), len(field))
			}
			position := map[int64]int{}
			for _, e := range field {
				position[e.TeamId] = e.FinalPosition
			}
			for _, pair := range pairs {
				if position[pair[0]] == 1 && position[pair[1]] == 1 {
					t.Fatalf("%d countries seed %d: champions %v meet in round 1 of %v", c, seed, pair, pairs)
				}
			}
		}
	}
}
