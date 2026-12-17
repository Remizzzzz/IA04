package gui

import (
	"fmt"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"soldier/cmd/agents"
	"soldier/cmd/geometry"
)

// Clicking a unit selects it: the map shows what it sees and where it can
// shoot, the army's target is marked, and a card lists its stats. Clicking
// a tile without a unit closes the card.

var (
	pickColor   = color.NRGBA{255, 230, 90, 255} // frame around the selected unit
	fogColor    = color.NRGBA{0, 0, 0, 110}      // over the tiles it doesn't see
	rangeColor  = color.NRGBA{255, 40, 40, 75}   // over the tiles it could shoot at
	targetColor = color.NRGBA{255, 70, 60, 255}  // the army's target
	cardColor   = color.NRGBA{20, 20, 26, 225}
)

// updatePick selects the unit under a left click on the map.
func (g *Game) updatePick() {
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	p, ok := g.tileAt(ebiten.CursorPosition())
	if !ok {
		return // a click on the header keeps the selection
	}
	g.picked = g.w.GetUnitAt(p) // nil on an empty tile: closes the card
}

// tileAt is the tile under the screen point (x, y), if it is on the map.
func (g *Game) tileAt(x, y int) (geometry.Pos, bool) {
	ox, oy := g.tilePos(geometry.Pos{})
	if x < ox || y < oy {
		return geometry.Pos{}, false
	}
	p := geometry.Pos{X: (x - ox) / tileSize, Y: (y - oy) / tileSize}
	return p, !g.w.OutOfRange(p)
}

// pickedAlive reports whether the selected unit is still on the map: the
// world removes a unit from Units when it dies.
func (g *Game) pickedAlive() bool {
	return g.picked != nil && slices.Contains(g.w.Units, g.picked)
}

// drawPickZones darkens the tiles the selected unit doesn't see and tints
// red the ones it could shoot at. Drawn over the terrain, under the units,
// so the units stay easy to read.
func (g *Game) drawPickZones(screen *ebiten.Image) {
	if !g.pickedAlive() {
		return
	}
	u := g.picked
	seen := make(map[geometry.Pos]bool)
	for _, p := range g.w.GetVisibleTiles(u.Position, u.VisionRange) {
		seen[p] = true
	}
	size := len(g.w.Grid)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			p := geometry.Pos{X: x, Y: y}
			sx, sy := g.tilePos(p)
			switch {
			case !seen[p]:
				g.fillRect(screen, sx, sy, tileSize, tileSize, fogColor)
			// The same test as the world's: a target must be seen and within
			// ShootingRange (distance rounded down).
			case p != u.Position && u.ShootingRange > 0 &&
				geometry.EuclidianDistance(u.Position, p) <= u.ShootingRange:
				g.fillRect(screen, sx, sy, tileSize, tileSize, rangeColor)
			}
		}
	}
}

// drawPickMarks frames the selected unit and marks its army's target where
// the army last saw it. Drawn over the units.
func (g *Game) drawPickMarks(screen *ebiten.Image) {
	if !g.pickedAlive() {
		return
	}
	u := g.picked
	if s, ok := g.armyTarget(u); ok {
		cx, cy := g.tileCenter(s.Position)
		ux, uy := g.tileCenter(u.Position)
		vector.StrokeLine(screen, ux, uy, cx, cy, 1, withAlpha(targetColor, 120), true)
		vector.StrokeCircle(screen, cx, cy, tileSize/2-2, 2, targetColor, true)
		vector.StrokeLine(screen, cx-8, cy, cx+8, cy, 2, targetColor, true)
		vector.StrokeLine(screen, cx, cy-8, cx, cy+8, 2, targetColor, true)
	}
	x, y := g.tilePos(u.Position)
	g.drawCorners(screen, x, y, tileSize, pickColor)
}

// armyTarget is what the unit's army knows of the enemy it hunts.
func (g *Game) armyTarget(u *agents.Unit) (agents.Sighting, bool) {
	if u.Army == nil || u.Army.Target == nil {
		return agents.Sighting{}, false
	}
	s, ok := u.Army.Sightings[u.Army.Target]
	return s, ok
}

// drawCorners draws four corner brackets around a size x size square at (x, y).
func (g *Game) drawCorners(screen *ebiten.Image, x, y, size int, c color.Color) {
	const arm, thick = 12, 3
	for _, corner := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		cx, cy := x+corner[0]*(size-arm), y+corner[1]*(size-thick)
		g.fillRect(screen, cx, cy, arm, thick, c) // horizontal arm
		cx, cy = x+corner[0]*(size-thick), y+corner[1]*(size-arm)
		g.fillRect(screen, cx, cy, thick, arm, c) // vertical arm
	}
}

// drawPickCard writes the selected unit's stats in a card, in the corner of
// the map farthest from the unit so it doesn't hide it.
func (g *Game) drawPickCard(screen *ebiten.Image) {
	if g.picked == nil {
		return
	}
	lines := g.pickLines()
	width := 0
	for _, l := range lines {
		width = max(width, len(l)*charWidth)
	}
	const pad = 8
	w, h := width+2*pad+srcTile+pad, len(lines)*lineHeight+2*pad

	size := len(g.w.Grid)
	ox, oy := g.tilePos(geometry.Pos{})
	x, y := ox+pad, oy+pad
	if g.picked.Position.X < size/2 {
		x = ox + size*tileSize - w - pad
	}
	if g.picked.Position.Y < size/2 {
		y = oy + size*tileSize - h - pad
	}

	team := teamOf(g.picked.Allegiance)
	g.fillRect(screen, x, y, w, h, cardColor)
	g.drawCorners(screen, x, y, min(w, h), pickColor)
	alpha := float32(1)
	if !g.pickedAlive() {
		alpha = 0.4
	}
	g.drawSprite(screen, g.sprites.tile(unitTile(team, g.picked.UnitType)), x+pad, y+pad, 1, alpha)
	for i, l := range lines {
		ebitenutil.DebugPrintAt(screen, l, x+pad+srcTile+pad, y+pad+i*lineHeight)
	}
}

// pickLines is the text of the card. DebugPrint only draws ASCII, hence no
// accents.
func (g *Game) pickLines() []string {
	u := g.picked
	title := fmt.Sprintf("%s - armee %d", unitName(u.UnitType), u.Allegiance)
	if u.Army != nil && u.Army.General == u {
		title += " (general)"
	}
	if !g.pickedAlive() {
		return []string{title, "Eliminee", "Clic sur une case vide : fermer"}
	}
	lines := []string{
		title,
		fmt.Sprintf("PV %d/%d  |  degats %d", u.LifePoints, u.MaxLifePoints, u.ShootingDamage),
		fmt.Sprintf("Portee de tir %d  |  vision %d", u.ShootingRange, u.VisionRange),
		fmt.Sprintf("Case (%d, %d)", u.Position.X, u.Position.Y),
	}
	if a := u.Army; a != nil {
		lines = append(lines, fmt.Sprintf("%s, %s", a.Strategy, planName(a.CurrentPlan)))
		target := "Cible : aucune (exploration)"
		if s, ok := g.armyTarget(u); ok {
			target = fmt.Sprintf("Cible : %s en (%d, %d)", unitName(s.UnitType), s.Position.X, s.Position.Y)
		}
		lines = append(lines, target)
	}
	size := len(g.w.Grid)
	lines = append(lines,
		fmt.Sprintf("Carte connue : %d / %d cases", len(u.Knowledge()), size*size),
		"Sombre : hors de vue | rouge : a portee")
	return lines
}

// planName translates what the army is set on doing.
func planName(p agents.Planning) string {
	switch p {
	case agents.PlanRegroup:
		return "regroupement"
	case agents.PlanAdvance:
		return "avance"
	default:
		return "plan normal"
	}
}
