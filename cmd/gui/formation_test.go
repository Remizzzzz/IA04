package gui

import (
	"strings"
	"testing"

	"soldier/cmd/agents"
	"soldier/cmd/geometry"
)

// The GUI's radius is the engine's: an S3 army on its own regroups only once
// a soldier is more than radius + 4 away from the general (the engine's
// margin), never before.
func TestCohesionRadiusMatchesEngine(t *testing.T) {
	for _, n := range []int{4, 10} {
		r := cohesionRadius(n)
		for _, far := range []int{r + 4, r + 5} {
			w := emptyWorld(40)
			general := w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 20, Y: 20}, agents.Tank)
			for i := 1; i < n-1; i++ {
				w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 20 + i%3 - 1, Y: 16 + i/3}, agents.Infantry)
			}
			w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 20 + far, Y: 20}, agents.Infantry)
			general.Army.Strategy = agents.S3Cohesion
			if len(general.Army.Soldiers) != n || general.Army.General != general {
				t.Fatalf("army of %d soldiers, general %v", len(general.Army.Soldiers), general.Army.General)
			}
			w.Turn()
			if regroup := general.Army.CurrentPlan == agents.PlanRegroup; regroup != (far > r+4) {
				t.Errorf("%d soldiers, one %d away: regroup = %v, with a radius of %d", n, far, regroup, r)
			}
			w.Stop()
		}
	}
	for n, want := range map[int]int{4: 3, 10: 4, 20: 5, 100: 11} {
		if got := cohesionRadius(n); got != want {
			t.Errorf("radius for %d soldiers: %d, want %d", n, got, want)
		}
	}
}

// The outline goes around the diamond, between tiles inside and outside it,
// and stops at the edge of the map.
func TestDiamondEdges(t *testing.T) {
	const size = 20
	for _, c := range []struct {
		center geometry.Pos
		radius int
	}{{geometry.Pos{X: 10, Y: 10}, 0}, {geometry.Pos{X: 10, Y: 10}, 3}, {geometry.Pos{X: 1, Y: 2}, 4}, {geometry.Pos{X: 19, Y: 0}, 5}} {
		in := func(x, y int) bool {
			return geometry.ManhattanDistance(c.center, geometry.Pos{X: x, Y: y}) <= c.radius
		}
		edges := diamondEdges(c.center, c.radius, size)
		seen := make(map[edge]bool)
		for _, e := range edges {
			if seen[e] {
				t.Errorf("%+v: side %+v twice", c, e)
			}
			seen[e] = true
			// The two tiles on each side of the edge.
			ax, ay, bx, by := e.x0-1, e.y0, e.x0, e.y0 // vertical side
			if e.y0 == e.y1 {
				ax, ay, bx, by = e.x0, e.y0-1, e.x0, e.y0 // horizontal side
			}
			for _, p := range [][2]int{{ax, ay}, {bx, by}} {
				if p[0] < 0 || p[1] < 0 || p[0] >= size || p[1] >= size {
					t.Errorf("%+v: side %+v on the edge of the map", c, e)
				}
			}
			if in(ax, ay) == in(bx, by) {
				t.Errorf("%+v: side %+v is not between inside and outside", c, e)
			}
		}
		// Far from the edges, a diamond of radius r has 8r + 4 sides.
		if c.center == (geometry.Pos{X: 10, Y: 10}) && len(edges) != 8*c.radius+4 {
			t.Errorf("%+v: %d sides, want %d", c, len(edges), 8*c.radius+4)
		}
	}
}

// Only a unit of an S3 army shows a formation, and the card counts the
// soldiers outside it.
func TestPickedFormation(t *testing.T) {
	w := emptyWorld(30)
	defer w.Stop()
	general := w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 10, Y: 10}, agents.Tank)
	near := w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 13, Y: 10}, agents.Infantry) // just on the edge: inside
	far := w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 20, Y: 10}, agents.Infantry)
	general.Army.Strategy = agents.S3Cohesion
	g := testGame(w)

	g.picked = near
	f, ok := g.pickedFormation()
	if want := (formation{center: general.Position, radius: cohesionRadius(3), outside: 1}); !ok || f != want {
		t.Errorf("formation %+v, %v, want %+v", f, ok, want)
	}
	if card := strings.Join(g.pickLines(), "\n"); !strings.Contains(card, "Formation : rayon 3, 1 soldat dehors") {
		t.Errorf("card:\n%s", card)
	}

	far.Position = geometry.Pos{X: 11, Y: 11}
	if card := strings.Join(g.pickLines(), "\n"); !strings.Contains(card, "Formation : rayon 3, tous dedans") {
		t.Errorf("card with everyone inside:\n%s", card)
	}

	for _, s := range []agents.ArmyStrategy{agents.S0Individual, agents.S1SharedIntel, agents.S2FocusFire} {
		general.Army.Strategy = s
		if _, ok := g.pickedFormation(); ok {
			t.Errorf("%v shows a formation", s)
		}
		if strings.Contains(strings.Join(g.pickLines(), "\n"), "Formation") {
			t.Errorf("the card of %v talks about a formation", s)
		}
	}
	general.Army.Strategy = agents.S3Cohesion
	w.ResolveDamage(near, near.LifePoints)
	if _, ok := g.pickedFormation(); ok {
		t.Error("a dead unit shows a formation")
	}
}
