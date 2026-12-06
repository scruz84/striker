package common

import (
	"reflect"
	"testing"
)

func TestBuildLeagueForm_ResultsFromEachTeamsPointOfView(t *testing.T) {
	matches := []leagueFormMatch{
		{homeTeamId: 1, awayTeamId: 2, homeGoals: 3, awayGoals: 1},
		{homeTeamId: 2, awayTeamId: 1, homeGoals: 0, awayGoals: 0},
		{homeTeamId: 1, awayTeamId: 3, homeGoals: 0, awayGoals: 2},
	}

	form := buildLeagueForm(matches, 5)

	want := map[int64][]string{
		1: {FormWin, FormDraw, FormLoss},
		2: {FormLoss, FormDraw},
		3: {FormWin},
	}
	if !reflect.DeepEqual(form, want) {
		t.Fatalf("expected %v, got %v", want, form)
	}
}

func TestBuildLeagueForm_KeepsOnlyTheLatestResultsOldestFirst(t *testing.T) {
	// Team 1 wins its first four matches then loses the last two: only the last 3 are kept.
	var matches []leagueFormMatch
	for i := 0; i < 4; i++ {
		matches = append(matches, leagueFormMatch{homeTeamId: 1, awayTeamId: 2, homeGoals: 1, awayGoals: 0})
	}
	matches = append(matches,
		leagueFormMatch{homeTeamId: 1, awayTeamId: 2, homeGoals: 0, awayGoals: 1},
		leagueFormMatch{homeTeamId: 1, awayTeamId: 2, homeGoals: 0, awayGoals: 1},
	)

	form := buildLeagueForm(matches, 3)

	if want := []string{FormWin, FormLoss, FormLoss}; !reflect.DeepEqual(form[1], want) {
		t.Fatalf("expected %v, got %v", want, form[1])
	}
}

func TestBuildLeagueForm_NoMatchesNoForm(t *testing.T) {
	if form := buildLeagueForm(nil, 5); len(form) != 0 {
		t.Fatalf("expected no form, got %v", form)
	}
}
