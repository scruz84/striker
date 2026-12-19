package common

import "testing"

// worldCupTestPool is a country's fit pool, strongest first as GetPlayersByBirthCountry orders it:
// keepers keepers, then defenders, midfielders and strikers in turn up to size players. Ids start
// at 1 in pool order.
func worldCupTestPool(size int, keepers int) []*Player {
	pool := make([]*Player, 0, size)
	for i := 0; i < size; i++ {
		id := int64(i + 1)
		skill := 90 - i // later players are a little weaker
		var p *Player
		switch {
		case i < keepers:
			p = keeperPlayer(id, skill, 80, 27)
		case i%3 == 0:
			p = &Player{Id: id, GoalKeeper: 5, Defense: skill, Lateral: skill - 20, Pass: 30, Midfield: 30, Dribbling: 10, Shot: 10, Stamina: 80, Age: 27}
		case i%3 == 1:
			p = &Player{Id: id, GoalKeeper: 5, Defense: 30, Lateral: 30, Pass: skill, Midfield: skill, Dribbling: 30, Shot: 30, Stamina: 80, Age: 27}
		default:
			p = &Player{Id: id, GoalKeeper: 5, Defense: 10, Lateral: 20, Pass: 40, Midfield: 30, Dribbling: skill, Shot: skill, Stamina: 80, Age: 27}
		}
		pool = append(pool, p)
	}
	return pool
}

// world-cup "World Cup squad": a full pool gives a squad of exactly WorldCupSquadSize distinct
// players from it, with three goalkeepers, and the XI a Director would field is in it.
func TestPlanWorldCupSquad_FullPool(t *testing.T) {
	pool := worldCupTestPool(40, 5)
	squad := planWorldCupSquad(pool)
	if len(squad) != WorldCupSquadSize {
		t.Fatalf("%d players, want %d", len(squad), WorldCupSquadSize)
	}
	inPool := map[int64]bool{}
	for _, p := range pool {
		inPool[p.Id] = true
	}
	seen := map[int64]bool{}
	for _, p := range squad {
		if seen[p.Id] {
			t.Errorf("player %d called up twice", p.Id)
		}
		if !inPool[p.Id] {
			t.Errorf("player %d is not in the pool", p.Id)
		}
		seen[p.Id] = true
	}
	if got := countKeepers(squad); got != worldCupSquadKeepers {
		t.Errorf("%d goalkeepers, want %d", got, worldCupSquadKeepers)
	}
	for _, position := range planNationalCallUp(pool).positions {
		if !seen[position.PlayerId] {
			t.Errorf("first-choice starter %d left out of the squad", position.PlayerId)
		}
	}
}

// A pool with only two goalkeepers by trade fills the squad with outfield players rather than
// calling up an outfield player as a third keeper.
func TestPlanWorldCupSquad_TwoKeepersOnly(t *testing.T) {
	squad := planWorldCupSquad(worldCupTestPool(40, 2))
	if len(squad) != WorldCupSquadSize {
		t.Fatalf("%d players, want %d", len(squad), WorldCupSquadSize)
	}
	if got := countKeepers(squad); got != 2 {
		t.Errorf("%d goalkeepers, want the pool's 2", got)
	}
}

// A pool of WorldCupSquadSize or fewer is called up whole.
func TestPlanWorldCupSquad_SmallPool(t *testing.T) {
	pool := worldCupTestPool(15, 2)
	squad := planWorldCupSquad(pool)
	if len(squad) != len(pool) {
		t.Fatalf("%d players, want the whole pool of %d", len(squad), len(pool))
	}
	if len(planWorldCupSquad(nil)) != 0 {
		t.Error("an empty pool should give an empty squad")
	}
}

// The plan is deterministic: the same pool always gives the same squad.
func TestPlanWorldCupSquad_Deterministic(t *testing.T) {
	pool := worldCupTestPool(40, 4)
	first, second := planWorldCupSquad(pool), planWorldCupSquad(pool)
	for i := range first {
		if first[i].Id != second[i].Id {
			t.Fatalf("squads differ at %d: %d vs %d", i, first[i].Id, second[i].Id)
		}
	}
}

// The World Cup tab lists a squad goalkeepers first, then defenders, midfielders and forwards,
// each by surname.
func TestSortWorldCupSquadPlayers(t *testing.T) {
	players := []WorldCupSquadPlayer{
		{PlayerId: 1, LastName: "Zeta", BestPosition: STRIKER},
		{PlayerId: 2, LastName: "Alfa", BestPosition: MIDFIELD},
		{PlayerId: 3, LastName: "Beta", BestPosition: GOALKEEPER},
		{PlayerId: 4, LastName: "Alfa", BestPosition: DEFENSE},
		{PlayerId: 5, LastName: "Abad", BestPosition: STRIKER},
	}
	sortWorldCupSquadPlayers(players)
	want := []int64{3, 4, 2, 5, 1}
	for i, id := range want {
		if players[i].PlayerId != id {
			t.Fatalf("order %v, want ids %v", players, want)
		}
	}
}
