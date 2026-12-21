package common

import (
	"fmt"
	"strings"
	"testing"
)

func TestRandomTeamName_UsesCountrySpecificPlaceName(t *testing.T) {
	for _, country := range []string{"es", "en", "de", "fr"} {
		name := RandomTeamName(country)
		if name == "" {
			t.Fatalf("expected a non-empty name for country %q", country)
		}
		found := false
		for _, place := range placeNamesByCountry[country] {
			if strings.Contains(name, place) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected name %q to contain one of %v", name, placeNamesByCountry[country])
		}
	}
}

func TestRandomTeamName_UnknownCountryFallsBackToEnglish(t *testing.T) {
	name := RandomTeamName("zz")
	if name == "" {
		t.Fatal("expected a non-empty fallback name")
	}
}

// A full pyramid has far more clubs (310) than most countries have plain names; every one of them
// still gets its own, and the plain ones go first (to the top tiers, which are created first).
func TestPickFreeTeamName_NeverRepeatsInAFullPyramid(t *testing.T) {
	for _, country := range KnownCountries {
		places, patterns := teamNamingData(country.Code)
		plain := make(map[string]bool)
		for _, place := range places {
			for _, pattern := range patterns {
				plain[strings.ToLower(fmt.Sprintf(pattern, place))] = true
			}
		}
		taken := make(map[string]bool)
		for i := 0; i < 310; i++ {
			name := strings.ToLower(pickFreeTeamName(country.Code, taken))
			if taken[name] {
				t.Fatalf("%s: club %d got the taken name %q", country.Code, i, name)
			}
			if i < len(plain) && !plain[name] {
				t.Fatalf("%s: club %d is called %q while plain names are free", country.Code, i, name)
			}
			taken[name] = true
		}
	}
}

func TestPickFreeTeamName_NumbersTheNameWhenEverythingIsTaken(t *testing.T) {
	places, patterns := teamNamingData("es")
	taken := make(map[string]bool)
	for _, pattern := range patterns {
		for _, a := range places {
			taken[strings.ToLower(fmt.Sprintf(pattern, a))] = true
			for _, b := range places {
				taken[strings.ToLower(fmt.Sprintf(pattern, a+"-"+b))] = true
			}
		}
	}
	if name := pickFreeTeamName("es", taken); !strings.HasSuffix(name, " 2") || taken[strings.ToLower(name)] {
		t.Errorf("got %q, want a free name ending in 2", name)
	}
}
