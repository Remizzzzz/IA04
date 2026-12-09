// Package gui shows a simulation in an ebiten window. It only reads the
// world: every rule stays in package world.
package gui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"soldier/cmd/agents"
	"soldier/cmd/geometry"
	"soldier/cmd/world"
)

const (
	tileSize     = 48                 // pixels per grid tile
	spriteScale  = tileSize / srcTile // a 16 px sprite is drawn 3 times bigger
	headerHeight = 64                 // pixels reserved above the grid for the text
	lineHeight   = 16                 // height of a DebugPrint text line
	animTicks    = 30                 // ticks between two frames of the soldiers' idle animation
)

// ticksPerTurn lists the speeds: ebiten runs 60 ticks per second, and one
// world turn is played every ticksPerTurn[speedIdx] ticks.
var ticksPerTurn = []int{120, 60, 30, 15, 6, 2}

// Game implements ebiten.Game. Update and Draw run one after the other, never
// at the same time, so Draw can read the world without racing with the unit
// goroutines (they are idle once Turn has returned).
type Game struct {
	newWorld func() *world.World // builds a fresh world, used by start and reset
	w        *world.World
	result   world.Result
	stopped  bool // w.Stop() was called: the goroutines of its units are gone
	paused   bool
	speedIdx int
	ticks    int
	frame    int // ticks since the window opened, drives the animations
	sprites  *sprites
	maxHP    map[*agents.Unit]int // life points of each unit when first drawn, to size its health bar
	pixel    *ebiten.Image        // 1x1 white image, scaled and tinted to draw rectangles
}

// Run opens the window and blocks until it is closed. newWorld is called at
// the start and on every reset (R key).
func Run(newWorld func() *world.World) error {
	s, err := loadSprites()
	if err != nil {
		return err
	}
	g := &Game{newWorld: newWorld, speedIdx: 2, sprites: s}
	g.pixel = ebiten.NewImage(1, 1)
	g.pixel.Fill(color.White)
	g.start()

	size := len(g.w.Grid)
	ebiten.SetWindowSize(size*tileSize, headerHeight+size*tileSize)
	ebiten.SetWindowTitle("Soldier - simulation")
	return ebiten.RunGame(g)
}

func (g *Game) start() {
	g.w = g.newWorld()
	g.result = world.Result{}
	g.stopped = false
	g.ticks = 0
	g.maxHP = make(map[*agents.Unit]int)
}

func (g *Game) reset() {
	if !g.stopped {
		g.w.Stop() // end the goroutines of the old world (closing twice would panic)
	}
	g.start()
}

// Update handles the keys and plays a turn when it's time.
// Keys: Space = pause, N = one turn, Up/Down = speed, R = reset.
func (g *Game) Update() error {
	g.frame++
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.paused = !g.paused
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) && g.speedIdx < len(ticksPerTurn)-1 {
		g.speedIdx++
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) && g.speedIdx > 0 {
		g.speedIdx--
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.reset()
		return nil
	}
	if g.result.Finished {
		return nil
	}

	playTurn := inpututil.IsKeyJustPressed(ebiten.KeyN)
	if !g.paused {
		g.ticks++
		if g.ticks >= ticksPerTurn[g.speedIdx] {
			g.ticks = 0
			playTurn = true
		}
	}
	if playTurn {
		g.w.Turn()
		if r := g.w.CheckResult(); r.Finished {
			g.result = r
			g.w.Stop()
			g.stopped = true
		}
	}
	return nil
}

// Draw renders the terrain, the units and the text.
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{24, 24, 28, 255})
	size := len(g.w.Grid)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			g.drawTile(screen, geometry.Pos{X: x, Y: y})
		}
	}
	for _, u := range g.w.Units {
		g.drawUnit(screen, u)
	}
	g.drawHeader(screen)
}

// Layout fixes the logical screen size to the grid plus the header.
func (g *Game) Layout(_, _ int) (int, int) {
	size := len(g.w.Grid)
	return size * tileSize, headerHeight + size*tileSize
}

// drawTile draws grass, plus a tree or a mound on obstacles. The variant
// depends only on the position, so the map doesn't flicker from one frame to
// the next and two symmetric maps don't look identical.
func (g *Game) drawTile(screen *ebiten.Image, p geometry.Pos) {
	x, y := p.X*tileSize, headerHeight+p.Y*tileSize
	h := tileHash(p)
	grass := tileGrassPlain
	switch {
	case h%10 >= 9:
		grass = tileGrassFlowers
	case h%10 >= 6:
		grass = tileGrassTufts
	}
	g.drawSprite(screen, g.sprites.tile(grass), x, y, spriteScale, 1)

	// The world's tile constants are private, so an obstacle is recognised as
	// "not free, and no unit stands on it".
	if !g.w.IsFree(p) && g.w.GetUnitAt(p) == nil {
		decor := []int{tileTree, tileTrees, tileMound}[(h/10)%3]
		g.drawSprite(screen, g.sprites.tile(decor), x, y, spriteScale, 1)
	}
}

// drawUnit draws the sprite of the unit in its army's color, with a reticle
// behind snipers, a flag on the general and a health bar.
func (g *Game) drawUnit(screen *ebiten.Image, u *agents.Unit) {
	x := u.Position.X * tileSize
	y := headerHeight + u.Position.Y*tileSize
	team := teamOf(u.Allegiance)

	var body int
	switch u.UnitType {
	case agents.Tank:
		body = team.tank
	case agents.Sniper:
		g.drawSprite(screen, g.sprites.tile(tileReticle), x, y, spriteScale, 0.6)
		fallthrough
	default:
		// Units don't all blink at once: each one starts at a different frame.
		body = team.soldier[(g.frame/animTicks+u.Position.X+u.Position.Y)%2]
	}
	g.drawSprite(screen, g.sprites.tile(body), x, y, spriteScale, 1)

	if u.Army != nil && u.Army.General == u {
		g.drawSprite(screen, g.sprites.tile(team.flag), x+tileSize-srcTile, y, 1, 1)
	}
	g.drawHealthBar(screen, u, x, y)
}

// drawHealthBar draws a bar under the unit: its length is the share of
// life points left, its color goes from green to red.
func (g *Game) drawHealthBar(screen *ebiten.Image, u *agents.Unit, x, y int) {
	if _, ok := g.maxHP[u]; !ok {
		g.maxHP[u] = u.LifePoints
	}
	max := g.maxHP[u]
	if max <= 0 {
		return
	}
	const width, height, margin = tileSize - 8, 5, 4
	bx, by := x+margin, y+tileSize-height-1
	g.fillRect(screen, bx-1, by-1, width+2, height+2, color.RGBA{40, 30, 40, 255})
	ratio := float64(u.LifePoints) / float64(max)
	c := color.RGBA{90, 200, 80, 255}
	switch {
	case ratio <= 0.34:
		c = color.RGBA{220, 60, 50, 255}
	case ratio <= 0.67:
		c = color.RGBA{240, 170, 40, 255}
	}
	g.fillRect(screen, bx, by, int(float64(width)*ratio), height, c)
}

func (g *Game) drawHeader(screen *ebiten.Image) {
	state := "en cours"
	if g.paused {
		state = "PAUSE"
	}
	// DebugPrint only draws ASCII: no accents until a real font is loaded.
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Tour %d / %d  |  %s  |  vitesse %d/%d",
		g.w.TurnCount, world.MaxTurns, state, g.speedIdx+1, len(ticksPerTurn)), 4, 0)

	line := 1
	for _, a := range g.w.Armies {
		y := line * lineHeight
		g.drawSprite(screen, g.sprites.tile(teamOf(a.Allegiance).flag), 4, y, 1, 1)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Armee %d: %d unites (%s)",
			a.Allegiance, len(a.Soldiers), a.Strategy), 4+srcTile+4, y)
		line++
	}
	if g.result.Finished {
		text := "FIN : match nul"
		if g.result.Winner != nil {
			text = fmt.Sprintf("FIN : l'armee %d gagne !  (R pour rejouer)", g.result.Winner.Allegiance)
		}
		ebitenutil.DebugPrintAt(screen, text, 4, line*lineHeight)
	}
}

// drawSprite draws img with its top-left corner at (x, y), scaled and with
// the given opacity.
func (g *Game) drawSprite(dst, img *ebiten.Image, x, y int, scale float64, alpha float32) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(img, op)
}

// fillRect draws a plain rectangle by scaling and tinting the 1x1 white pixel.
func (g *Game) fillRect(dst *ebiten.Image, x, y, w, h int, c color.Color) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(h))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	dst.DrawImage(g.pixel, op)
}

// tileHash mixes the coordinates into a stable pseudo-random number.
func tileHash(p geometry.Pos) int {
	h := uint32(p.X)*73856093 ^ uint32(p.Y)*19349663
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	return int(h & 0x7fffffff)
}
