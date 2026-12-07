package sim

import (
	"fmt"
	"soldier/cmd/agents"
	"soldier/cmd/geometry"
	"soldier/cmd/world"
	"testing"
)

// fingerprint plays a full game without display and sums it up in one
// string: number of turns, winner, and position/HP of each survivor.
// Two identical games give exactly the same fingerprint.
func fingerprint(seed int64, strategies []agents.ArmyStrategy) string {
	cfg := world.MapConfig{Size: 10, ObstacleFrequency: 30, Symmetry: geometry.VerticalSymmetry, Seed: seed}
	w := world.NewWorld(cfg)
	composition := []agents.UnitType{agents.Tank, agents.Infantry, agents.Infantry, agents.Sniper}
	w.SpawnArmies(2, composition, strategies)
	result := w.CheckResult()
	for !result.Finished {
		w.Turn()
		result = w.CheckResult()
	}
	w.Stop()

	s := fmt.Sprintf("turns=%d ", w.TurnCount)
	if result.Winner != nil {
		s += fmt.Sprintf("winner=%d ", result.Winner.Allegiance)
	} else {
		s += "draw "
	}
	for _, u := range w.Units {
		s += fmt.Sprintf("%v:%d ", u.Position, u.LifePoints)
	}
	return s
}

// Same seed => same game, for each strategy.
func TestSameSeedSameGame(t *testing.T) {
	for _, strat := range []agents.ArmyStrategy{agents.S0Individual, agents.S1SharedIntel, agents.S2FocusFire, agents.S3Cohesion} {
		strategies := []agents.ArmyStrategy{strat, agents.S2FocusFire}
		for seed := int64(1); seed <= 5; seed++ {
			a, b := fingerprint(seed, strategies), fingerprint(seed, strategies)
			if a != b {
				t.Errorf("%v, seed %d: two different games\n%s\n%s", strat, seed, a, b)
			}
		}
	}
}

// Random units (which pick at random inside their goroutine) can still be replayed, because each unit has its own generator.
func TestRandomUnitsReplayable(t *testing.T) {
	positions := func(seed int64) string {
		w := world.NewWorld(world.MapConfig{Size: 10, ObstacleFrequency: 30, Symmetry: geometry.VerticalSymmetry, Seed: seed})
		for i := 0; i < 6; i++ {
			w.SpawnUnitRandom(agents.Random)
		}
		for i := 0; i < 20; i++ {
			w.Turn()
		}
		w.Stop()
		s := ""
		for _, u := range w.Units {
			s += fmt.Sprintf("%v ", u.Position)
		}
		return s
	}
	if a, b := positions(42), positions(42); a != b {
		t.Errorf("seed 42: different positions\n%s\n%s", a, b)
	}
}

// Different seeds (usually) give different games.
func TestDifferentSeeds(t *testing.T) {
	strategies := []agents.ArmyStrategy{agents.S2FocusFire, agents.S2FocusFire}
	if fingerprint(1, strategies) == fingerprint(2, strategies) && fingerprint(3, strategies) == fingerprint(4, strategies) {
		t.Error("seeds do not seem to change the game")
	}
}
