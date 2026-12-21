package common

import (
	"fmt"
	"strings"
	"testing"
)

// openspec/specs/country-catalog "Unique generated club names", against a real Postgres (needs
// STRIKER_TEST_DB_DSN).
func TestUniqueTeamName_WithEveryPlainNameTaken(t *testing.T) {
	db, _ := openTransfersTestDB(t)
	const country = "ztun"
	cleanup := func() {
		for _, stmt := range []string{`DELETE FROM teams WHERE country = $1`, `DELETE FROM leagues WHERE country = $1`} {
			if _, err := db.Exec(stmt, country); err != nil {
				t.Errorf("%s: %s", stmt, err)
			}
		}
	}
	cleanup()
	t.Cleanup(cleanup)
	seedTransfersCountry(t, db, country)

	places, patterns := teamNamingData(country)
	var lastId int64
	var lastName string
	for _, pattern := range patterns {
		for _, place := range places {
			lastName = fmt.Sprintf(pattern, place)
			lastId = seedTransfersTeam(t, db, lastName, country)
		}
	}

	// A new club: no plain name is left, so it is named after two places.
	name, err := UniqueTeamName(db, country, 0)
	if err != nil || !strings.Contains(name, "-") {
		t.Errorf("new club's name = %q (%v), want one with two places", name, err)
	}
	// A club being claimed: its own name is the only plain one it can take.
	name, err = UniqueTeamName(db, country, lastId)
	if err != nil || name != lastName {
		t.Errorf("claimed club's name = %q (%v), want its own %q", name, err, lastName)
	}
}
