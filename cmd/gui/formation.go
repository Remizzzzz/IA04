package gui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"soldier/cmd/agents"
	"soldier/cmd/geometry"
)

// Clicking a unit of an S3 army shows its formation: a diamond around the
// general, as far as a soldier may stray before the army counts as scattered.
// It is drawn under the units, in the army's color.

// formation describes the formation of the selected unit's army.
type formation struct {
	center  geometry.Pos // the general's tile
	radius  int          // Manhattan distance from center a soldier may stray
	outside int          // soldiers farther than radius
}

// pickedFormation gives the formation of the selected unit's army, if it is
// alive and in an S3 army.
func (g *Game) pickedFormation() (formation, bool) {
	if !g.pickedAlive() {
		return formation{}, false
	}
	a := g.picked.Army
	if a == nil || a.Strategy != agents.S3Cohesion || a.General == nil {
		return formation{}, false
	}
	f := formation{center: a.General.Position, radius: cohesionRadius(len(a.Soldiers))}
	for _, s := range a.Soldiers {
		if geometry.ManhattanDistance(s.Position, f.center) > f.radius {
			f.outside++
		}
	}
	return f, true
}

// cohesionRadius is the engine's formula (agents.cohesionRadius, which the
// GUI can't call): the smallest radius whose diamond holds twice the army,
// plus one for the free ring around the general. 3 for 4 soldiers, 4 for 10,
// 5 for 20, 11 for 100.
func cohesionRadius(n int) int {
	r := 1
	for 2*r*r+2*r+1 < 2*n {
		r++
	}
	return r + 1
}

// edge is one side of a tile, from (x0, y0) to (x1, y1), in tiles.
type edge struct{ x0, y0, x1, y1 int }

// diamondEdges gives the outline of the tiles at most radius from center
// (Manhattan) on a size x size map: every side between a tile inside and one
// outside. Sides on the edge of the map are left out.
func diamondEdges(center geometry.Pos, radius, size int) []edge {
	inside := func(x, y int) bool {
		return x >= 0 && y >= 0 && x < size && y < size &&
			geometry.ManhattanDistance(center, geometry.Pos{X: x, Y: y}) <= radius
	}
	onMap := func(x, y int) bool { return x >= 0 && y >= 0 && x < size && y < size }
	var edges []edge
	for y := center.Y - radius; y <= center.Y+radius; y++ {
		for x := center.X - radius; x <= center.X+radius; x++ {
			if !inside(x, y) {
				continue
			}
			if onMap(x-1, y) && !inside(x-1, y) {
				edges = append(edges, edge{x, y, x, y + 1})
			}
			if onMap(x+1, y) && !inside(x+1, y) {
				edges = append(edges, edge{x + 1, y, x + 1, y + 1})
			}
			if onMap(x, y-1) && !inside(x, y-1) {
				edges = append(edges, edge{x, y, x + 1, y})
			}
			if onMap(x, y+1) && !inside(x, y+1) {
				edges = append(edges, edge{x, y + 1, x + 1, y + 1})
			}
		}
	}
	return edges
}

// drawFormation draws the outline of the formation of the selected unit's
// army, with a dark line under it to stand out on any ground.
func (g *Game) drawFormation(screen *ebiten.Image) {
	f, ok := g.pickedFormation()
	if !ok {
		return
	}
	v, k := g.view, g.effectScale()
	side := float32(tileSize * v.scale)
	dark := color.NRGBA{20, 20, 26, 200}
	c := withAlpha(armyColor(g.picked.Allegiance), 230)
	edges := diamondEdges(f.center, f.radius, len(g.w.Grid))
	for _, pass := range []struct {
		width float32
		c     color.NRGBA
	}{{3 * k, dark}, {1.5 * k, c}} {
		for _, e := range edges {
			vector.StrokeLine(screen,
				float32(v.x)+float32(e.x0)*side, float32(v.y)+float32(e.y0)*side,
				float32(v.x)+float32(e.x1)*side, float32(v.y)+float32(e.y1)*side,
				pass.width, pass.c, true)
		}
	}
}

// formationLine is the card's line about the formation.
func formationLine(f formation) string {
	switch f.outside {
	case 0:
		return fmt.Sprintf("Formation : rayon %d, tous dedans", f.radius)
	case 1:
		return fmt.Sprintf("Formation : rayon %d, 1 soldat dehors", f.radius)
	default:
		return fmt.Sprintf("Formation : rayon %d, %d soldats dehors", f.radius, f.outside)
	}
}
