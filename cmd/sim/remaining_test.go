package sim

import (
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"testing"
)

// Made by Claude :
// In real games, an eliminated army has 0 units and 0 HP left, the winner
// has its survivors, and no army has more HP than at the start.
func TestRemainingAfterRealGames(t *testing.T) {
	game := config.Default()
	game.Map.Seed = 1
	game.Strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S2FocusFire}
	startHP := 0
	for _, u := range game.Composition {
		startHP += agents.NewUnit(agents.Coordinated, 1, u).LifePoints
	}
	eliminated := 0
	for _, s := range PlayGames(game, 40) {
		if len(s.Alive) != 2 || len(s.HP) != 2 {
			t.Fatalf("seed %d: %d alive and %d hp values, want 2", s.Seed, len(s.Alive), len(s.HP))
		}
		for i := range 2 {
			lost := s.Winner != 0 && s.Winner != i+1 ||
				s.Winner == 0 && s.Description == "match nul : toutes les armées sont éliminées"
			if lost {
				eliminated++
				if s.Alive[i] != 0 || s.HP[i] != 0 {
					t.Errorf("seed %d: eliminated army %d has alive %d, hp %d, want 0", s.Seed, i+1, s.Alive[i], s.HP[i])
				}
			}
			if s.HP[i] < 0 || s.HP[i] > startHP || (s.Alive[i] == 0) != (s.HP[i] == 0) {
				t.Errorf("seed %d, army %d: alive %d, hp %d (%d at start)", s.Seed, i+1, s.Alive[i], s.HP[i], startHP)
			}
		}
		if s.Winner != 0 && s.Alive[s.Winner-1] != s.Survivors {
			t.Errorf("seed %d: army %d won with %d survivors, but alive%d = %d",
				s.Seed, s.Winner, s.Survivors, s.Winner, s.Alive[s.Winner-1])
		}
	}
	if eliminated == 0 {
		t.Error("no army was eliminated: the games don't test it")
	}
}

// Made by Claude :
// Armies 1 and 2 are not swapped: the same games, counted here by
// allegiance, give the same numbers, and some games give the two armies
// different numbers, so a swap would show.
func TestRemainingNotSwapped(t *testing.T) {
	game := config.Default()
	game.Strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S2FocusFire}
	game.Map.Seed = 1
	summaries := PlayGames(game, 20)
	differ := 0
	for i, s := range summaries {
		g := game
		g.Map.Seed = game.Map.Seed + int64(i)
		w := NewGame(g)
		RunGame(w)
		alive, hp := map[int]int{}, map[int]int{}
		for _, u := range w.Units {
			alive[u.Allegiance]++
			hp[u.Allegiance] += u.LifePoints
		}
		for k := range 2 {
			if s.Alive[k] != alive[k+1] || s.HP[k] != hp[k+1] {
				t.Errorf("seed %d, column %d: alive %d, hp %d; army %d: %d, %d",
					s.Seed, k+1, s.Alive[k], s.HP[k], k+1, alive[k+1], hp[k+1])
			}
		}
		if alive[1] != alive[2] {
			differ++
		}
	}
	if differ == 0 {
		t.Error("both armies always ended with as many units: the test can't see a swap")
	}
}
