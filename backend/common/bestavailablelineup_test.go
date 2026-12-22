package common

import "testing"

func TestBestAvailableLineup_LeavesOutWhoCannotPlay(t *testing.T) {
	squad := make([]*Player, 0, 13)
	for i := int64(1); i <= 13; i++ {
		squad = append(squad, &Player{Id: i, GoalKeeper: 20, Defense: 50, Lateral: 50, Pass: 50, Midfield: 50, Dribbling: 50, Shot: 50, Stamina: 99})
	}
	squad[4].GoalKeeper = 80 // player 5, injured
	squad[9].GoalKeeper = 60 // player 10

	positions := BestAvailableLineup(squad, map[int64]bool{5: true}, FormationBalanced)

	if len(positions) != 11 {
		t.Fatalf("%d positions, want 11", len(positions))
	}
	if positions[0] != (LineupPosition{PlayerId: 10, Position: GOALKEEPER}) {
		t.Errorf("first position %+v, want the best available keeper, 10, in goal", positions[0])
	}
	for _, p := range positions {
		if p.PlayerId == 5 {
			t.Errorf("the injured player 5 is fielded at %d", p.Position)
		}
	}
}

func TestSlotValues(t *testing.T) {
	keeper := Player{GoalKeeper: 58, Defense: 33, Lateral: 32, Pass: 32, Midfield: 40, Dribbling: 42, Shot: 56, Stamina: 58}
	values := SlotValues(keeper)
	if len(values) != len(SlotWeights) {
		t.Errorf("%d slots, want %d", len(values), len(SlotWeights))
	}
	if values[GOALKEEPER] != 58 {
		t.Errorf("keeper's value in goal = %d, want his Goalkeeper, 58", values[GOALKEEPER])
	}
	for position, value := range values {
		if want := CpuSlotValue(position, keeper); value != want {
			t.Errorf("value at %d = %d, want %d", position, value, want)
		}
	}
}
