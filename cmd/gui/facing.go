package gui

import (
	"soldier/cmd/agents"
	"soldier/cmd/geometry"
)

// The sprites of the sheet face right. A unit is drawn mirrored when it faces
// left. The rule works for any number of armies and any symmetry:
//   - at the start, every unit faces the center of the map, so armies face
//     each other: left against right with a vertical symmetry, each quarter
//     toward the middle with a double symmetry;
//   - then a unit turns toward the target it shoots at, or the way it walks.
//     A shot or a step straight up or down keeps the way it faced.

// initFacing turns every unit of a new world toward the center of the map.
func (g *Game) initFacing() {
	g.facingLeft = make(map[*agents.Unit]bool)
	size := len(g.w.Grid)
	for _, u := range g.w.Units {
		g.facingLeft[u] = 2*u.Position.X+1 > size // right half of the map; the middle column faces right
	}
}

// positions records where every unit stands, before a turn is played.
func (g *Game) positions() map[*agents.Unit]geometry.Pos {
	pos := make(map[*agents.Unit]geometry.Pos, len(g.w.Units))
	for _, u := range g.w.Units {
		pos[u] = u.Position
	}
	return pos
}

// facingAt maps the tile of each unit to the way it faces, before a turn is
// played: the units killed during the turn are gone from World.Units after
// it, but their ghosts must still face the right way.
func (g *Game) facingAt() map[geometry.Pos]bool {
	at := make(map[geometry.Pos]bool, len(g.w.Units))
	for _, u := range g.w.Units {
		at[u.Position] = g.facingLeft[u]
	}
	return at
}

// updateFacing turns the units after a turn: toward the way they walked
// (before is where they stood), then toward their target for the shooters.
// A unit shoots or moves in a turn, never both, so the two never disagree.
func (g *Game) updateFacing(before map[*agents.Unit]geometry.Pos) {
	for _, u := range g.w.Units {
		if dx := u.Position.X - before[u].X; dx != 0 {
			g.facingLeft[u] = dx < 0
		}
	}
	for _, s := range g.w.LastShots {
		// Shots resolve before moves and a shooter doesn't move, so the
		// shooter still stands where it shot from, unless it was killed.
		u := g.w.GetUnitAt(s.From)
		if u == nil || u.Allegiance != s.Allegiance {
			continue
		}
		if dx := s.To.X - s.From.X; dx != 0 {
			g.facingLeft[u] = dx < 0
		}
	}
}
