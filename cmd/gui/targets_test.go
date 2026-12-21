package gui

import (
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"soldier/cmd/geometry"
	"soldier/cmd/sim"
	"strings"
	"testing"
)

// The crosshair is on the enemy while the army sees it, then stays where it
// was last seen, and goes away with the enemy's death.
func TestTargetMark(t *testing.T) {
	w := emptyWorld(30)
	defer w.Stop()
	hunter := w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 2, Y: 5}, agents.Infantry)
	enemy := w.SpawnAlliedAt(agents.Coordinated, 2, geometry.Pos{X: 6, Y: 5}, agents.Tank)
	hunter.Army.Strategy, enemy.Army.Strategy = agents.S2FocusFire, agents.S0Individual
	g := testGame(w)
	if g.updateTargets(); len(g.targets) != 0 {
		t.Errorf("targets before the first turn: %+v", g.targets)
	}
	g.picked = hunter
	if card := strings.Join(g.pickLines(), "\n"); !strings.Contains(card, "Cible : aucune (exploration)") {
		t.Errorf("S2 army without a target, card:\n%s", card)
	}

	w.Turn()
	g.updateTargets()
	want := targetMark{allegiance: 1, unit: agents.Tank, pos: enemy.Position, seen: true}
	if len(g.targets) != 1 || g.targets[0] != want {
		t.Fatalf("targets %+v, want only %+v: S0 has none", g.targets, want)
	}

	if m, ok := g.targetOf(2); ok {
		t.Errorf("the S0 army is given the target of the other one: %+v", m)
	}

	last := hunter.Army.Sightings[enemy].Position
	enemy.Position = geometry.Pos{X: 29, Y: 29} // out of sight at once: Move only goes step by step
	g.updateTargets()
	if m, ok := g.targetOf(1); !ok || m.seen || m.pos != last {
		t.Errorf("target out of sight: %+v, want it lost at %v", m, last)
	}
	g.picked = hunter
	if card := strings.Join(g.pickLines(), "\n"); !strings.Contains(card, "Cible perdue : Tank vers") {
		t.Errorf("the card does not say that the target is lost:\n%s", card)
	}

	w.ResolveDamage(enemy, enemy.LifePoints)
	if g.updateTargets(); len(g.targets) != 0 {
		t.Errorf("a dead unit is still a target: %+v", g.targets)
	}
}

// Over full games, only S2 and S3 have targets, and a target in sight is
// always on an enemy.
func TestTargetsInFullGames(t *testing.T) {
	marks := make(map[agents.ArmyStrategy]int)
	lost := 0
	for seed := int64(1); seed <= 10; seed++ {
		game := config.Default()
		game.Map.Seed = seed
		game.Map.Size = 16
		game.Map.Symmetry = geometry.DoubleSymmetry
		game.Strategies = strategies // one army of each
		w := sim.NewGame(game)
		g := testGame(w)
		for !w.CheckResult().Finished {
			w.Turn()
			g.updateTargets()
			for _, m := range g.targets {
				marks[game.Strategies[m.allegiance-1]]++
				if !m.seen {
					lost++
				} else if u := w.GetUnitAt(m.pos); u == nil || u.Allegiance == m.allegiance || u.UnitType != m.unit {
					t.Errorf("seed %d, turn %d: %+v is on %v", seed, w.TurnCount, m, u)
				}
			}
		}
		w.Stop()
	}
	if marks[agents.S0Individual]+marks[agents.S1SharedIntel] > 0 {
		t.Errorf("armies without a common target have a crosshair: %v", marks)
	}
	if marks[agents.S2FocusFire] == 0 || marks[agents.S3Cohesion] == 0 || lost == 0 {
		t.Errorf("the games don't show every case: %v, %d lost", marks, lost)
	}
}
