package gui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"soldier/cmd/agents"
	"soldier/cmd/geometry"
	"soldier/cmd/world"
)

const (
	effectTicks = 36   // length of the shot animation, shortened at high speeds so it ends before the next turn
	travelShare = 0.45 // share of the animation the projectile spends flying; the impact takes the rest
)

// tracerColors is indexed by allegiance-1, like teams: the tracer of a shot
// has the color of the shooter's army, and so has the crosshair on its target.
var tracerColors = []color.NRGBA{
	{240, 80, 60, 255},   // red
	{80, 150, 245, 255},  // blue
	{100, 210, 100, 255}, // green
	{250, 170, 60, 255},  // orange
}

func armyColor(allegiance int) color.NRGBA {
	return tracerColors[(allegiance-1+len(tracerColors))%len(tracerColors)]
}

// effects animates the shots of the last turn. World.Turn has already
// applied them, so the killed units are gone from World.Units: they are drawn
// here as ghosts that fade out once the projectile reaches them.
type effects struct {
	shots  []world.Shot
	facing map[geometry.Pos]bool // which way each unit faced before the turn, for the ghosts
	start  int                   // g.frame when the turn was played
	ticks  int                   // length of the animation
}

// startEffects starts the animation of the turn just played. facing is
// which way the units faced before it (see facingAt).
func (g *Game) startEffects(facing map[geometry.Pos]bool) {
	ticks := effectTicks
	if !g.paused {
		ticks = min(ticks, ticksPerTurn[g.speedIdx])
	}
	g.fx = effects{shots: g.w.LastShots, facing: facing, start: g.frame, ticks: ticks}
}

// drawEffects draws the projectiles, then the impacts, and the ghosts of the
// units the shots killed.
func (g *Game) drawEffects(screen *ebiten.Image) {
	if g.fx.ticks == 0 {
		return
	}
	t := float32(g.frame-g.fx.start) / float32(g.fx.ticks) // 0 when the turn is played, 1 at the end
	if t >= 1 {
		return
	}
	for _, s := range g.fx.shots {
		if s.Killed {
			g.drawGhost(screen, s, t)
		}
	}
	k := g.effectScale()
	for _, s := range g.fx.shots {
		x0, y0 := g.tileCenter(s.From)
		x1, y1 := g.tileCenter(s.To)
		if t < travelShare {
			drawProjectile(screen, s, x0, y0, x1, y1, t/travelShare, k)
		} else {
			drawImpact(screen, s, x1, y1, (t-travelShare)/(1-travelShare), k)
		}
	}
}

// drawProjectile draws a tracer flying from (x0, y0) to (x1, y1): p is how
// far it got, from 0 to 1, and k the scale of the drawing. Snipers fire thin fast tracers, tanks big shells.
func drawProjectile(screen *ebiten.Image, s world.Shot, x0, y0, x1, y1, p, k float32) {
	c := armyColor(s.Allegiance)
	width, tail := float32(3), float32(0.35)
	switch s.Shooter {
	case agents.Sniper:
		width, tail = 2, 0.8
	case agents.Tank:
		width, tail = 5, 0.25
	}
	width *= k
	from := max(0, p-tail)
	hx, hy := lerp(x0, x1, p), lerp(y0, y1, p)
	vector.StrokeLine(screen, lerp(x0, x1, from), lerp(y0, y1, from), hx, hy, width, withAlpha(c, 160), true)
	vector.FillCircle(screen, hx, hy, width, c, true)
	vector.FillCircle(screen, hx, hy, width/2, color.NRGBA{255, 255, 230, 255}, true)
}

// drawImpact draws the hit at (x, y): q goes from 0 (the projectile arrives)
// to 1 (the effect is gone), and k is the scale of the drawing. A kill makes a bigger burst than a hit, and a
// shot at a unit already killed this turn only raises some dust.
func drawImpact(screen *ebiten.Image, s world.Shot, x, y, q, k float32) {
	a := uint8(255 * (1 - q*q)) // stays bright, then fades quickly at the end
	switch {
	case s.Killed:
		vector.FillCircle(screen, x, y, (8+16*q)*k, color.NRGBA{230, 70, 30, a}, true)
		vector.FillCircle(screen, x, y, (5+9*q)*k, color.NRGBA{255, 200, 60, a}, true)
		vector.StrokeCircle(screen, x, y, (10+22*q)*k, 3*k, color.NRGBA{255, 255, 255, a}, true)
	case s.Hit:
		vector.FillCircle(screen, x, y, (4+8*q)*k, color.NRGBA{255, 210, 80, a}, true)
		vector.StrokeCircle(screen, x, y, (6+12*q)*k, 2*k, color.NRGBA{255, 255, 255, a}, true)
	default:
		vector.FillCircle(screen, x, y, (3+7*q)*k, color.NRGBA{200, 190, 170, a / 2}, true)
	}
}

// drawGhost draws a unit killed this turn where it stood: whole while the
// projectile flies, then reddening and fading out.
func (g *Game) drawGhost(screen *ebiten.Image, s world.Shot, t float32) {
	fade := float32(1)
	if t >= travelShare {
		fade = 1 - (t-travelShare)/(1-travelShare)
	}
	x, y := tilePos(s.To)
	img := g.sprites.tile(unitTile(teamOf(s.TargetSide), s.Target))
	op := &ebiten.DrawImageOptions{}
	unitGeoM(op, x, y, g.fx.facing[s.To])
	g.view.toScreen(op)
	op.ColorScale.Scale(1, 0.4+0.6*fade, 0.4+0.6*fade, 1) // redder as it fades
	op.ColorScale.ScaleAlpha(fade)
	screen.DrawImage(img, op)
}

// tileCenter is the center of the tile at p on the screen.
func (g *Game) tileCenter(p geometry.Pos) (float32, float32) {
	x, y := tilePos(p)
	v := g.view
	return float32(v.x + float64(x+tileSize/2)*v.scale), float32(v.y + float64(y+tileSize/2)*v.scale)
}

// effectScale is the scale of the shots and of the target: the map's, but
// never so small that they disappear on a big map.
func (g *Game) effectScale() float32 {
	return float32(max(g.view.scale, 0.25*g.view.ui))
}

func lerp(a, b, t float32) float32 {
	return a + (b-a)*t
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}
