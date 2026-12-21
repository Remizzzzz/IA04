package gui

import (
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"soldier/cmd/agents"
	"soldier/cmd/geometry"
)

// Each army that hunts a common target (S2 and S3) has a crosshair of its
// color on it. The armies whose soldiers each pick their own enemy (S0 and
// S1) have none.

// targetMark is the common target of an army, after the last turn.
type targetMark struct {
	allegiance int // of the army that hunts
	unit       agents.UnitType
	pos        geometry.Pos // where it is if a soldier sees it, else where the army last saw it
	seen       bool
}

// updateTargets finds the target of every army. Called once per turn, not at
// each frame: checking what the soldiers see takes time.
func (g *Game) updateTargets() {
	g.targets = g.targets[:0]
	for _, a := range g.w.Armies {
		if a.Target == nil || !a.Target.Alive {
			continue
		}
		s, known := a.Sightings[a.Target]
		if !known {
			continue
		}
		m := targetMark{allegiance: a.Allegiance, unit: s.UnitType, pos: s.Position}
		// The sighting dates from the start of the turn, before the moves.
		if g.armySees(a, a.Target) {
			m.pos, m.seen = a.Target.Position, true
		}
		g.targets = append(g.targets, m)
	}
}

// armySees reports whether a soldier of the army sees the enemy right now.
func (g *Game) armySees(a *agents.Army, enemy *agents.Unit) bool {
	return slices.ContainsFunc(a.Soldiers, func(u *agents.Unit) bool {
		return slices.Contains(g.w.GetVisibleTiles(u.Position, u.VisionRange), enemy.Position)
	})
}

// targetOf is the target of the army with this allegiance, if it has one.
func (g *Game) targetOf(allegiance int) (targetMark, bool) {
	i := slices.IndexFunc(g.targets, func(m targetMark) bool { return m.allegiance == allegiance })
	if i < 0 {
		return targetMark{}, false
	}
	return g.targets[i], true
}

// drawTargets draws the crosshair of every army, faded and dashed when the
// army has lost sight of its target.
func (g *Game) drawTargets(screen *ebiten.Image) {
	k := g.effectScale()
	for _, m := range g.targets {
		alpha := uint8(255)
		if !m.seen {
			alpha = 160
		}
		x, y := g.tileCenter(m.pos)
		// One size per army, so those that hunt the same enemy all show.
		r := (tileSize/2 - 2 - 2.5*float32(m.allegiance-1)) * k
		// A dark line under the colored one, to stand out on any background.
		drawCrosshair(screen, x, y, r, 4*k, k, !m.seen, withAlpha(color.NRGBA{20, 20, 26, 255}, alpha))
		drawCrosshair(screen, x, y, r, 2*k, k, !m.seen, withAlpha(armyColor(m.allegiance), alpha))
	}
}

// drawCrosshair draws a circle of radius r with four marks across it. The
// middle stays empty, to see the unit. A dashed circle means the target was
// lost from sight.
func drawCrosshair(screen *ebiten.Image, x, y, r, width, k float32, dashed bool, c color.NRGBA) {
	if dashed {
		drawDashedCircle(screen, x, y, r, width, c)
	} else {
		vector.StrokeCircle(screen, x, y, r, width, c, true)
	}
	in, out := r-5*k, r+2*k
	vector.StrokeLine(screen, x-out, y, x-in, y, width, c, true)
	vector.StrokeLine(screen, x+in, y, x+out, y, width, c, true)
	vector.StrokeLine(screen, x, y-out, x, y-in, width, c, true)
	vector.StrokeLine(screen, x, y+in, x, y+out, width, c, true)
}

// dashCount is the number of dashes of a dashed circle.
const dashCount = 12

// drawDashedCircle draws a circle made of dashCount arcs, each followed by a
// gap of the same length. The dashes are centered on the four marks of the
// crosshair, so the marks stay joined to the circle.
func drawDashedCircle(screen *ebiten.Image, x, y, r, width float32, c color.NRGBA) {
	var path vector.Path
	step := float32(2 * math.Pi / dashCount)
	for i := range dashCount {
		start := float32(i)*step - step/4
		end := start + step/2
		path.MoveTo(x+r*float32(math.Cos(float64(start))), y+r*float32(math.Sin(float64(start))))
		path.Arc(x, y, r, start, end, vector.Clockwise)
	}
	stroke := &vector.StrokeOptions{Width: width}
	draw := &vector.DrawPathOptions{AntiAlias: true}
	draw.ColorScale.ScaleWithColor(c)
	vector.StrokePath(screen, &path, stroke, draw)
}
