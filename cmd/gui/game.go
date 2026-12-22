// Package gui shows a simulation in an ebiten window. It only reads the
// world: every rule stays in package world.
package gui

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"soldier/cmd/agents"
	"soldier/cmd/config"
	"soldier/cmd/geometry"
	"soldier/cmd/world"
)

const (
	tileSize    = 48                 // pixels per grid tile
	spriteScale = tileSize / srcTile // a 16 px sprite is drawn 3 times bigger
	lineHeight  = 16                 // height of a DebugPrint text line
	charWidth   = 6                  // width of a DebugPrint character
	animTicks   = 30                 // ticks between two steps of the soldiers' idle bob
	bobPixels   = 2                  // how high a soldier bobs
	minWidth    = 528                // the window is never narrower, so the header text fits
)

// ticksPerTurn lists the speeds: ebiten runs 60 ticks per second, and one
// world turn is played every ticksPerTurn[speedIdx] ticks.
var ticksPerTurn = []int{120, 60, 30, 15, 6, 2}

var background = color.RGBA{24, 24, 28, 255}

type screen int

const (
	settingsScreen screen = iota // choosing the config
	playScreen                   // watching the simulation
)

// armyEntry is what the header remembers of an army from the start of the
// game, so it can still list the army once the world has removed it.
type armyEntry struct {
	allegiance int
	strategy   agents.ArmyStrategy
	units      int // units at the start
}

// Game implements ebiten.Game. Update and Draw run one after the other, never
// at the same time, so Draw can read the world without racing with the unit
// goroutines (they are idle once Turn has returned).
type Game struct {
	screen  screen
	game    config.Game // the game to play, edited by the settings screen
	sprites *sprites
	pixel   *ebiten.Image // 1x1 white image, scaled and tinted to draw rectangles
	frame   int           // ticks since the window opened, drives the animations

	// settings screen
	selected int    // index of the highlighted row
	err      string // why the last config could not be played, shown under the rows

	// play screen
	w          *world.World
	result     world.Result
	stopped    bool // w.Stop() was called: the goroutines of its units are gone
	paused     bool
	speedIdx   int
	ticks      int
	roster     []armyEntry           // every army of the game, dead ones included
	fx         effects               // animation of the last turn's shots
	targets    []targetMark          // common target of each army (see targets.go)
	facingLeft map[*agents.Unit]bool // units drawn mirrored (see facing.go)
	picked     *agents.Unit          // unit clicked on, shown in a card (see inspect.go)
	showKnown  bool                  // K: show the map the selected unit knows, not what it sees
	header     int                   // height of the text above the map, in text pixels
	view       view                  // where the map was last drawn (see view.go)
	drag       drag                  // the mouse moving the map (see camera.go)
	terrain    *ebiten.Image         // the whole map without the units, srcTile pixels per tile
	zones      *ebiten.Image         // what the selected unit sees, one pixel per tile
	headerImg  *ebiten.Image         // the texts above the map
	cardImg    *ebiten.Image         // the card of the selected unit
}

// Run opens the window on the settings screen, filled with game, and blocks
// until the window is closed.
func Run(game config.Game) error {
	s, err := loadSprites()
	if err != nil {
		return err
	}
	g := &Game{game: game, sprites: s, speedIdx: 2}
	g.pixel = ebiten.NewImage(1, 1)
	g.pixel.Fill(color.White)
	g.openSettings()

	ebiten.SetWindowTitle("Soldier - simulation")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	return ebiten.RunGame(g)
}

// openSettings ends the current game, if any, and shows the settings screen.
func (g *Game) openSettings() {
	g.stopWorld()
	g.screen = settingsScreen
	fitWindow(settingsWidth, settingsHeight)
}

// startGame builds a world from the config and shows it. If the world cannot
// be built, it stays on (or goes back to) the settings screen with the error.
func (g *Game) startGame() {
	g.stopWorld()
	w, err := newWorld(g.game)
	if err != nil {
		g.err = "Partie impossible : " + err.Error()
		g.openSettings()
		return
	}
	// Printed in the terminal too, where it can be copied to replay the map
	// with "go run ./cmd/main --seed <graine>".
	fmt.Printf("Graine : %d\n", w.MapCfg.Seed)
	g.err = ""
	g.w = w
	g.result = world.Result{}
	g.stopped = false
	g.paused = false
	g.ticks = 0
	g.fx = effects{}
	g.initFacing()
	g.updateTargets()
	g.picked = nil
	g.showKnown = false
	g.roster = g.roster[:0]
	for _, a := range w.Armies {
		g.roster = append(g.roster, armyEntry{a.Allegiance, a.Strategy, len(a.Soldiers)})
	}
	// Lines: the turn, one per army, the result and two of keys.
	g.header = (len(g.roster)+4)*lineHeight + 4
	g.screen = playScreen
	g.view = view{} // the whole map; a click counts only once it is on the screen
	g.drag = drag{}
	g.drawTerrain()
	mw, mh := ebiten.Monitor().Size()
	ebiten.SetWindowSize(playWindow(0.9*float64(mw), 0.85*float64(mh), g.header, len(w.Grid)))
}

// stopWorld ends the goroutines of the current world (closing them twice
// would panic).
func (g *Game) stopWorld() {
	if g.w != nil && !g.stopped {
		g.w.Stop()
		g.stopped = true
	}
}

// fitWindow sizes the window to the logical screen, shrunk if needed so it
// fits the monitor. The window stays resizable.
func fitWindow(w, h int) {
	mw, mh := ebiten.Monitor().Size()
	scale := min(1, 0.9*float64(mw)/float64(w), 0.85*float64(mh)/float64(h))
	ebiten.SetWindowSize(int(float64(w)*scale), int(float64(h)*scale))
}

func (g *Game) Update() error {
	g.frame++
	if g.screen == settingsScreen {
		g.updateSettings()
		return nil
	}
	g.updatePlay()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(background)
	if g.screen == settingsScreen {
		g.drawSettings(screen)
		return
	}
	g.drawPlay(screen)
}

// Layout fixes the logical screen size. The settings screen has its own, which
// ebiten scales to the window; the play screen has one pixel per pixel of the
// monitor, and places its content itself (see view.go).
func (g *Game) Layout(width, height int) (int, int) {
	if g.screen == settingsScreen {
		return settingsWidth, settingsHeight
	}
	dpi := ebiten.Monitor().DeviceScaleFactor()
	return int(math.Ceil(float64(width) * dpi)), int(math.Ceil(float64(height) * dpi))
}

// updatePlay handles the keys and plays a turn when it's time. Keys: Space =
// pause, N = one turn, Up/Down = speed, R = new game, Escape = settings. A
// click on a unit selects it, K switches what its card shows on the map, and
// the camera has its own keys (see camera.go). Once the game is over, only R,
// Escape, the click, K and the camera still work.
func (g *Game) updatePlay() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.openSettings()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.startGame()
		return
	}
	if g.updateCamera() {
		g.pick(cursor())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyK) {
		g.showKnown = !g.showKnown
	}
	if g.result.Finished {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.paused = !g.paused
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) && g.speedIdx < len(ticksPerTurn)-1 {
		g.speedIdx++
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) && g.speedIdx > 0 {
		g.speedIdx--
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
		before, facing := g.positions(), g.facingAt()
		g.w.Turn()
		g.updateFacing(before)
		g.updateTargets()
		g.startEffects(facing)
		if r := g.w.CheckResult(); r.Finished {
			g.result = r
			g.stopWorld()
		}
	}
}

// drawPlay places the map, the header and the card of the selected unit on
// the screen.
func (g *Game) drawPlay(screen *ebiten.Image) {
	b := screen.Bounds()
	// The same camera, in a window that may have been resized.
	g.view = newView(b.Dx(), b.Dy(), ebiten.Monitor().DeviceScaleFactor(), g.header, len(g.w.Grid), g.view.cam)

	// Drawing on a part of the screen cuts what goes out of it.
	g.drawMap(screen.SubImage(g.view.area()).(*ebiten.Image))

	g.headerImg = canvas(g.headerImg, minWidth, g.header)
	g.drawHeader(g.headerImg)
	drawScaled(screen, g.headerImg, 0, 0, g.view.ui)

	g.drawPickCard(screen)
}

// drawMap renders the terrain, the units, and what the selected unit sees.
func (g *Game) drawMap(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(spriteScale, spriteScale)
	g.view.toScreen(op)
	screen.DrawImage(g.terrain, op)
	g.drawPickZones(screen)
	g.drawFormation(screen)
	for _, u := range g.w.Units {
		g.drawUnit(screen, u)
	}
	g.drawEffects(screen)
	g.drawTargets(screen)
	g.drawPickMarks(screen)
}

// tilePos is the position of the tile at p, in map pixels.
func tilePos(p geometry.Pos) (int, int) {
	return p.X * tileSize, p.Y * tileSize
}

// drawTerrain draws the ground and the obstacles once per game, as they never
// change: drawing every tile of a big map at each frame would be slow.
func (g *Game) drawTerrain() {
	size := len(g.w.Grid)
	g.terrain = canvas(g.terrain, size*srcTile, size*srcTile)
	for y := range size {
		for x := range size {
			g.drawTile(g.terrain, geometry.Pos{X: x, Y: y})
		}
	}
}

// drawTile draws grass, plus a tree or a mound on obstacles. The variant
// depends only on the position, so the map doesn't flicker from one frame to
// the next and two symmetric maps don't look identical.
func (g *Game) drawTile(terrain *ebiten.Image, p geometry.Pos) {
	x, y := p.X*srcTile, p.Y*srcTile
	h := tileHash(p)
	grass := tileGrassPlain
	switch {
	case h%10 >= 9:
		grass = tileGrassFlowers
	case h%10 >= 6:
		grass = tileGrassTufts
	}
	g.drawSprite(terrain, g.sprites.tile(grass), x, y, 1, 1)

	if g.w.IsObstacle(p) {
		decor := []int{tileTree, tileTrees, tileMound}[(h/10)%3]
		g.drawSprite(terrain, g.sprites.tile(decor), x, y, 1, 1)
	}
}

// drawUnit draws the sprite of the unit in its army's color, with a reticle
// behind snipers, a flag on the general and a health bar.
func (g *Game) drawUnit(screen *ebiten.Image, u *agents.Unit) {
	x, y := tilePos(u.Position)
	team := teamOf(u.Allegiance)

	if u.UnitType == agents.Sniper {
		g.drawUnitSprite(screen, g.sprites.tile(tileReticle), x, y, false, 0.6)
	}
	// Soldiers bob up and down, not all at once: each starts at a different
	// step. Tanks stay still.
	bob := 0
	if u.UnitType != agents.Tank && (g.frame/animTicks+u.Position.X+u.Position.Y)%2 == 1 {
		bob = bobPixels
	}
	g.drawUnitSprite(screen, g.sprites.tile(unitTile(team, u.UnitType)), x, y-bob, g.facingLeft[u], 1)

	if u.Army != nil && u.Army.General == u {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(x+tileSize-srcTile), float64(y))
		g.view.toScreen(op)
		screen.DrawImage(g.sprites.tile(team.flag), op)
	}
	g.drawHealthBar(screen, u, x, y)
}

// unitTile is the sprite of a unit type in a team's color: infantry and
// snipers are the same rifleman, the sniper with a longer barrel.
func unitTile(team teamSprites, t agents.UnitType) int {
	switch t {
	case agents.Tank:
		return team.tank
	case agents.Sniper:
		return longRifle + team.soldier
	default:
		return team.soldier
	}
}

// drawHealthBar draws a bar under the unit: its length is the share of
// life points left, its color goes from green to red.
func (g *Game) drawHealthBar(screen *ebiten.Image, u *agents.Unit, x, y int) {
	if u.MaxLifePoints <= 0 {
		return
	}
	const width, height, margin = tileSize - 8, 5, 4
	bx, by := x+margin, y+tileSize-height-1
	g.fillMapRect(screen, bx-1, by-1, width+2, height+2, color.RGBA{40, 30, 40, 255})
	// Clamped: a unit is removed as soon as its life points reach 0, but a
	// negative ratio would draw the bar backwards.
	ratio := min(1, max(0, float64(u.LifePoints)/float64(u.MaxLifePoints)))
	c := color.RGBA{90, 200, 80, 255}
	switch {
	case ratio <= 0.34:
		c = color.RGBA{220, 60, 50, 255}
	case ratio <= 0.67:
		c = color.RGBA{240, 170, 40, 255}
	}
	g.fillMapRect(screen, bx, by, int(float64(width)*ratio), height, c)
}

// liveArmy returns the army with this allegiance, or nil once the world has
// removed it.
func (g *Game) liveArmy(allegiance int) *agents.Army {
	for _, a := range g.w.Armies {
		if a.Allegiance == allegiance {
			return a
		}
	}
	return nil
}

// cameraKeys is the second line of keys.
const cameraKeys = "E/A ou molette zoom | ZQSD ou glisser deplacer | C carte entiere"

// headerTexts is the first and the last but one line of the header: the state of the
// game and the keys that work. The speed and its keys mean nothing once the
// game is over.
func (g *Game) headerTexts() (status, keys string) {
	turn := fmt.Sprintf("Tour %d / %d", g.w.TurnCount, g.w.MaxTurns)
	seed := fmt.Sprintf("graine %d", g.w.MapCfg.Seed)
	if g.result.Finished {
		return turn + "  |  terminee  |  " + seed, "Clic unite | R rejouer | Echap config"
	}
	state := "en cours"
	if g.paused {
		state = "PAUSE"
	}
	return fmt.Sprintf("%s  |  %s  |  vitesse %d/%d  |  %s", turn, state, g.speedIdx+1, len(ticksPerTurn), seed),
		"Clic unite | Espace pause | N tour | Haut/Bas vitesse | R rejouer | Echap config"
}

// drawHeader writes the turn, one line per army (eliminated ones stay
// listed, faded), the result and the keys.
func (g *Game) drawHeader(screen *ebiten.Image) {
	status, keys := g.headerTexts()
	// DebugPrint only draws ASCII: no accents until a real font is loaded.
	ebitenutil.DebugPrintAt(screen, status, 4, 0)

	line := 1
	for _, e := range g.roster {
		y := line * lineHeight
		text := fmt.Sprintf("Armee %d : eliminee  (%s)", e.allegiance, e.strategy)
		alpha := float32(0.3)
		if a := g.liveArmy(e.allegiance); a != nil {
			text = fmt.Sprintf("Armee %d : %d/%d unites  (%s)", e.allegiance, len(a.Soldiers), e.units, e.strategy)
			alpha = 1
		}
		g.drawSprite(screen, g.sprites.tile(teamOf(e.allegiance).flag), 4, y, 1, alpha)
		ebitenutil.DebugPrintAt(screen, text, 4+srcTile+4, y)
		line++
	}
	if g.result.Finished {
		text := "FIN : match nul"
		if g.result.Winner != nil {
			text = fmt.Sprintf("FIN : l'armee %d gagne !", g.result.Winner.Allegiance)
		}
		ebitenutil.DebugPrintAt(screen, text, 4, line*lineHeight)
	}
	line++
	ebitenutil.DebugPrintAt(screen, keys, 4, line*lineHeight)
	ebitenutil.DebugPrintAt(screen, cameraKeys, 4, (line+1)*lineHeight)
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

// drawUnitSprite draws a unit's sprite on the tile at (x, y), mirrored when
// the unit faces left, with the given opacity.
func (g *Game) drawUnitSprite(dst, img *ebiten.Image, x, y int, left bool, alpha float32) {
	op := &ebiten.DrawImageOptions{}
	unitGeoM(op, x, y, left)
	g.view.toScreen(op)
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(img, op)
}

// unitGeoM scales a 16 px sprite to a tile at (x, y), mirrored around the
// tile's vertical axis when left is set.
func unitGeoM(op *ebiten.DrawImageOptions, x, y int, left bool) {
	if left {
		op.GeoM.Scale(-spriteScale, spriteScale)
		op.GeoM.Translate(float64(x+tileSize), float64(y)) // the flip puts the sprite left of x: move it back
		return
	}
	op.GeoM.Scale(spriteScale, spriteScale)
	op.GeoM.Translate(float64(x), float64(y))
}

// fillRect draws a plain rectangle by scaling and tinting the 1x1 white pixel.
func (g *Game) fillRect(dst *ebiten.Image, x, y, w, h int, c color.Color) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(w), float64(h))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	dst.DrawImage(g.pixel, op)
}

// fillMapRect is fillRect in map pixels.
func (g *Game) fillMapRect(screen *ebiten.Image, x, y, w, h int, c color.Color) {
	v := g.view
	x0, y0 := math.Round(v.x+float64(x)*v.scale), math.Round(v.y+float64(y)*v.scale)
	x1, y1 := math.Round(v.x+float64(x+w)*v.scale), math.Round(v.y+float64(y+h)*v.scale)
	g.fillRect(screen, int(x0), int(y0), int(x1-x0), int(y1-y0), c)
}

// tileHash mixes the coordinates into a stable pseudo-random number.
func tileHash(p geometry.Pos) int {
	h := uint32(p.X)*73856093 ^ uint32(p.Y)*19349663
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	return int(h & 0x7fffffff)
}
