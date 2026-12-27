package gui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"soldier/cmd/agents"
	"soldier/cmd/geometry"
)

// Clicking a unit selects it: the map shows what it sees and where it can
// shoot, a line leads to its army's target, an S3 army shows its formation
// (see formation.go), and a card lists its stats. Clicking a tile without a
// unit closes the card. K shows instead the map the unit knows (its army's
// shared one, or its own in S0), and back.

var (
	pickColor    = color.NRGBA{255, 230, 90, 255} // frame around the selected unit
	fogColor     = color.NRGBA{0, 0, 0, 110}      // over the tiles it doesn't see
	rangeColor   = color.NRGBA{255, 40, 40, 75}   // over the tiles it could shoot at
	unknownColor = color.NRGBA{0, 0, 0, 170}      // with K, over the tiles its map doesn't know
	cardColor    = color.NRGBA{20, 20, 26, 225}
)

// pick selects the unit under the screen point at.
func (g *Game) pick(at image.Point) {
	p, ok := g.tileAt(at.X, at.Y)
	if !ok {
		return // next to the map: keeps the selection
	}
	g.picked = g.w.GetUnitAt(p) // nil on an empty tile: closes the card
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
	size := len(g.w.Grid)
	g.zones = canvas(g.zones, size, size)
	g.zones.WritePixels(g.pickZones())

	// One pixel per tile, enlarged: much faster than a rectangle per tile.
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(tileSize, tileSize)
	g.view.toScreen(op)
	op.Filter = ebiten.FilterNearest
	screen.DrawImage(g.zones, op)
}

// pickZones gives the color to lay over each tile for the selected unit, as
// the pixels of a size x size image: what it sees and reaches, or with K the
// tiles its map knows.
func (g *Game) pickZones() []byte {
	u, size := g.picked, len(g.w.Grid)
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	if g.showKnown {
		draw.Draw(img, img.Bounds(), image.NewUniform(unknownColor), image.Point{}, draw.Src)
		for p := range u.Knowledge() {
			img.Set(p.X, p.Y, color.Transparent)
		}
		return img.Pix
	}
	draw.Draw(img, img.Bounds(), image.NewUniform(fogColor), image.Point{}, draw.Src)
	for _, p := range g.w.GetVisibleTiles(u.Position, u.VisionRange) {
		// The same test as the world's: a target must be seen and within
		// ShootingRange (distance rounded down).
		if p != u.Position && u.ShootingRange > 0 && geometry.EuclidianDistance(u.Position, p) <= u.ShootingRange {
			img.Set(p.X, p.Y, rangeColor)
		} else {
			img.Set(p.X, p.Y, color.Transparent)
		}
	}
	return img.Pix
}

// drawPickMarks frames the selected unit and links it to its army's target.
// Drawn over the units.
func (g *Game) drawPickMarks(screen *ebiten.Image) {
	if !g.pickedAlive() {
		return
	}
	u := g.picked
	if m, ok := g.targetOf(u.Allegiance); ok {
		tx, ty := g.tileCenter(m.pos)
		ux, uy := g.tileCenter(u.Position)
		vector.StrokeLine(screen, ux, uy, tx, ty, max(1, g.effectScale()), withAlpha(armyColor(u.Allegiance), 120), true)
	}
	// Around the tile, but never too small to be found on a big map.
	cx, cy := g.tileCenter(u.Position)
	side := int(math.Round(max(tileSize*g.view.scale, 14*g.view.ui)))
	g.drawCorners(screen, int(cx)-side/2, int(cy)-side/2, side, side, side/4, max(1, side/16), pickColor)
}

// drawCorners draws four corner brackets around a w x h rectangle at (x, y).
func (g *Game) drawCorners(screen *ebiten.Image, x, y, w, h, arm, thick int, c color.Color) {
	for _, corner := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		cx, cy := x+corner[0]*(w-arm), y+corner[1]*(h-thick)
		g.fillRect(screen, cx, cy, arm, thick, c) // horizontal arm
		cx, cy = x+corner[0]*(w-thick), y+corner[1]*(h-arm)
		g.fillRect(screen, cx, cy, thick, arm, c) // vertical arm
	}
}

// drawPickCard writes the selected unit's stats in a card, in the corner of
// the visible map farthest from the unit so it doesn't hide it. The card is drawn on
// its own image, scaled like the header: it stays readable on a big map.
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

	g.cardImg = canvas(g.cardImg, w, h)
	team := teamOf(g.picked.Allegiance)
	g.fillRect(g.cardImg, 0, 0, w, h, cardColor)
	g.drawCorners(g.cardImg, 0, 0, w, h, 12, 3, pickColor)
	alpha := float32(1)
	if !g.pickedAlive() {
		alpha = 0.4
	}
	g.drawSprite(g.cardImg, g.sprites.tile(unitTile(team, g.picked.UnitType)), pad, pad, 1, alpha)
	for i, l := range lines {
		ebitenutil.DebugPrintAt(g.cardImg, l, pad+srcTile+pad, pad+i*lineHeight)
	}

	v := g.view
	side := v.scale * float64(v.size*tileSize)
	left, right := max(0, v.x), min(float64(v.width), v.x+side)
	top, bottom := max(v.top, v.y), min(float64(v.height), v.y+side)
	x, y := left+pad*v.ui, top+pad*v.ui
	ux, uy := g.tileCenter(g.picked.Position)
	if float64(ux) < (left+right)/2 {
		x = right - float64(w+pad)*v.ui
	}
	if float64(uy) < (top+bottom)/2 {
		y = bottom - float64(h+pad)*v.ui
	}
	drawScaled(screen, g.cardImg, math.Floor(x), math.Floor(y), v.ui)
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
		if !huntsTogether(a.Strategy) {
			target = "Cible : pas de cible commune" // each soldier picks its own
		}
		if m, ok := g.targetOf(u.Allegiance); ok {
			format := "Cible : %s en (%d, %d)"
			if !m.seen {
				format = "Cible perdue : %s vers (%d, %d)"
			}
			target = fmt.Sprintf(format, unitName(m.unit), m.pos.X, m.pos.Y)
		}
		lines = append(lines, target)
		if f, ok := g.pickedFormation(); ok {
			lines = append(lines, formationLine(f))
		}
	}
	size := len(g.w.Grid)
	whose, never := "unite seule", "Sombre : jamais vue par l'unite"
	if sharesMap(u) {
		whose, never = fmt.Sprintf("armee %d", u.Allegiance), "Sombre : jamais vue par l'armee"
	}
	lines = append(lines, fmt.Sprintf("Carte connue (%s) : %d / %d cases", whose, len(u.Knowledge()), size*size))
	if g.showKnown {
		return append(lines, never, "K : revoir la vision")
	}
	return append(lines, "Sombre : cachee | normal : vue | rouge : a portee", "K : voir la carte connue")
}

// huntsTogether reports whether the army picks one enemy for all its soldiers
// (S2, S3). In S0 and S1 each soldier chooses its own, so an army without a
// target isn't necessarily exploring.
func huntsTogether(s agents.ArmyStrategy) bool {
	return s == agents.S2FocusFire || s == agents.S3Cohesion
}

// sharesMap reports whether u plans with its army's shared map (S1, S2, S3)
// rather than its own (S0): the same test as Unit.Knowledge.
func sharesMap(u *agents.Unit) bool {
	return u.Strategy == agents.Coordinated && u.Army != nil && u.Army.SharesIntel()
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
