package common

import (
	"errors"
	"os"
	"regexp"
	"slices"
	"testing"
)

func TestValidateCrest(t *testing.T) {
	good := Crest{Shape: "round", Pattern: "stripes", Primary: "red", Secondary: "white"}
	if err := ValidateCrest(good); err != nil {
		t.Fatalf("a crest of listed keys = %v", err)
	}
	for name, change := range map[string]func(*Crest){
		"unknown shape":     func(c *Crest) { c.Shape = "star" },
		"unknown pattern":   func(c *Crest) { c.Pattern = "" },
		"hex colour":        func(c *Crest) { c.Primary = "#ff0000" },
		"unknown secondary": func(c *Crest) { c.Secondary = "gold" },
		"same colour twice": func(c *Crest) { c.Secondary = c.Primary },
	} {
		bad := good
		change(&bad)
		if err := ValidateCrest(bad); !errors.Is(err, ErrInvalidCrest) {
			t.Errorf("%s: %v, want ErrInvalidCrest", name, err)
		}
	}
}

// The keys are drawn by the frontend, so both lists must match.
func TestCrestKeys_MatchTheFrontend(t *testing.T) {
	source, err := os.ReadFile("../../frontend/src/utils/crest.ts")
	if err != nil {
		t.Skipf("frontend sources not available: %s", err)
	}
	for constant, want := range map[string][]string{"CREST_SHAPES": CrestShapes, "CREST_PATTERNS": CrestPatterns, "CREST_COLOR_KEYS": CrestColors} {
		list := regexp.MustCompile(`(?s)export const ` + constant + ` = \[(.*?)\]`).FindSubmatch(source)
		if list == nil {
			t.Errorf("%s not found in crest.ts", constant)
			continue
		}
		var got []string
		for _, key := range regexp.MustCompile(`'(\w+)'`).FindAllSubmatch(list[1], -1) {
			got = append(got, string(key[1]))
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", constant, got, want)
		}
	}
}
