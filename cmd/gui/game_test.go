package gui

import (
	"bytes"
	"image"
	"image/color"
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"soldier/cmd/geometry"
	"soldier/cmd/sim"
	"soldier/cmd/world"
	"strings"
	"testing"
)

// These tests never open a window: they check what the GUI computes from the
// world (positions, clicks, facing, texts), not the pixels it draws.

// testGame is a Game on its play screen, as startGame leaves it, without a window.
func testGame(w *world.World) *Game {
	g := &Game{w: w, screen: playScreen, speedIdx: 2, header: 6*lineHeight + 4}
	g.view = newView(minWidth, 600, 1, g.header, len(w.Grid), camera{})
	g.initFacing()
	return g
}

// emptyWorld is a size x size map without obstacles nor units.
func emptyWorld(size int) *world.World {
	return world.NewWorld(world.MapConfig{Size: size, Symmetry: geometry.NoSymmetry, Seed: 1})
}

// At the start, units on the left of the map face right and the others left.
func TestUnitsFaceTheCenter(t *testing.T) {
	for _, size := range []int{10, 11} {
		w := emptyWorld(size)
		left := w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 0, Y: 5}, agents.Infantry)
		right := w.SpawnAlliedAt(agents.Coordinated, 2, geometry.Pos{X: size - 1, Y: 5}, agents.Infantry)
		g := testGame(w)
		if g.facingLeft[left] {
			t.Errorf("size %d: the unit on the left edge faces out of the map", size)
		}
		if !g.facingLeft[right] {
			t.Errorf("size %d: the unit on the right edge faces out of the map", size)
		}
		w.Stop()
	}
}

// A unit turns the way it walks, and keeps facing the same way when it goes up or down.
func TestFacingFollowsMoves(t *testing.T) {
	w := emptyWorld(10)
	defer w.Stop()
	u := w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 2, Y: 5}, agents.Infantry)
	g := testGame(w)

	steps := []struct {
		to   geometry.Pos
		left bool
	}{
		{geometry.Pos{X: 1, Y: 5}, true},  // left
		{geometry.Pos{X: 1, Y: 4}, true},  // up: still left
		{geometry.Pos{X: 2, Y: 4}, false}, // right
		{geometry.Pos{X: 2, Y: 5}, false}, // down: still right
	}
	for _, s := range steps {
		before := g.positions()
		w.Move(u, s.to)
		g.updateFacing(before)
		if g.facingLeft[u] != s.left {
			t.Errorf("after moving from %v to %v: facing left = %v, want %v", before[u], s.to, g.facingLeft[u], s.left)
		}
	}
}

// A unit turns toward the target it shoots at.
func TestFacingFollowsShots(t *testing.T) {
	w := emptyWorld(10)
	defer w.Stop()
	shooter := w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 3, Y: 5}, agents.Infantry) // faces right at first
	target := w.SpawnAlliedAt(agents.Coordinated, 2, geometry.Pos{X: 1, Y: 5}, agents.Tank)
	g := testGame(w)

	w.LastShots = []world.Shot{{From: shooter.Position, To: target.Position, Allegiance: 1, TargetSide: 2, Hit: true}}
	g.updateFacing(g.positions())
	if !g.facingLeft[shooter] {
		t.Error("the shooter turns its back on its target")
	}
}

// tileMiddle is the point of the screen in the middle of the tile at p.
func tileMiddle(g *Game, p geometry.Pos) (int, int) {
	tile := g.view.scale * tileSize
	return int(g.view.x + (float64(p.X)+0.5)*tile), int(g.view.y + (float64(p.Y)+0.5)*tile)
}

// A click in a tile finds this tile, whatever the sizes of the map and of the window.
func TestClickFindsTile(t *testing.T) {
	windows := []struct {
		w, h int
		dpi  float64
	}{{528, 564, 1}, {1500, 900, 1}, {500, 1000, 1}, {1200, 1300, 1.5}}
	for _, size := range []int{8, 10, 20, 100} {
		for _, win := range windows {
			g := testGame(emptyWorld(size))
			g.view = newView(win.w, win.h, win.dpi, g.header, size, camera{})
			for y := range size {
				for x := range size {
					p := geometry.Pos{X: x, Y: y}
					if got, ok := g.tileAt(tileMiddle(g, p)); !ok || got != p {
						t.Errorf("size %d, window %v: click on %v gives %v (on the map: %v)", size, win, p, got, ok)
					}
				}
			}

			// Two pixels outside each edge of the map is not a tile.
			side := g.view.scale * tileSize * float64(size)
			x0, y0 := int(g.view.x), int(g.view.y)
			x1, y1 := int(g.view.x+side), int(g.view.y+side)
			for _, c := range [][2]int{{x0 - 2, y0 + 9}, {x0 + 9, y0 - 2}, {x1 + 2, y0 + 9}, {x0 + 9, y1 + 2}} {
				if p, ok := g.tileAt(c[0], c[1]); ok {
					t.Errorf("size %d, window %v: click outside the map at %v gives tile %v", size, win, c, p)
				}
			}
		}
	}
}

// The texts have the same size on every map, and the map never covers the
// header nor leaves the window.
func TestHeaderKeepsItsSize(t *testing.T) {
	const header = 8*lineHeight + 4 // four armies
	for _, dpi := range []float64{1, 1.25, 1.5, 2} {
		for _, size := range []int{mapSizeMin, 10, 30, 100, mapSizeMax} {
			w, h := playWindow(1700, 900, header, size)
			if float64(w) > 1700 || h > 900 {
				t.Errorf("size %d: the window is %d x %d", size, w, h)
			}
			v := newView(int(float64(w)*dpi), int(float64(h)*dpi), dpi, header, size, camera{})
			if v.ui != dpi {
				t.Errorf("size %d, monitor scale %v: texts scaled by %v", size, dpi, v.ui)
			}
			side := v.scale * float64(size*tileSize)
			if v.y+1 < header*dpi || v.x < 0 || v.x+side > float64(v.width)+1 || v.y+side > float64(v.height)+1 {
				t.Errorf("size %d, monitor scale %v: the map is out of its place: %+v", size, dpi, v)
			}
		}
	}
	// In a window too narrow for the texts, they shrink instead of being cut.
	if v := newView(minWidth/2, 600, 1, header, 10, camera{}); v.ui != 0.5 {
		t.Errorf("narrow window: texts scaled by %v", v.ui)
	}
}

// The card of the selected unit only uses characters DebugPrint can draw,
// and says so when the unit is dead.
func TestPickCard(t *testing.T) {
	w := emptyWorld(10)
	defer w.Stop()
	u := w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 3, Y: 5}, agents.Sniper)
	g := testGame(w)
	g.picked = u

	if !g.pickedAlive() {
		t.Error("a living unit is shown as dead")
	}
	lines := g.pickLines()
	w.ResolveDamage(u, u.LifePoints)
	if g.pickedAlive() {
		t.Error("a dead unit is shown as alive")
	}
	dead := g.pickLines()
	if len(dead) < 2 || dead[1] != "Eliminee" {
		t.Errorf("card of a dead unit: %q", dead)
	}
	for _, l := range append(lines, dead...) {
		for _, c := range l {
			if c < ' ' || c > '~' {
				t.Errorf("%q contains %q, which DebugPrint can't draw", l, c)
			}
		}
	}
}

// The sniper's sprite is the soldier's, moved to the left, with a barrel that
// reaches the right edge of the tile. Other units keep the sprites of the sheet.
func TestSniperSprite(t *testing.T) {
	sheet, _, err := image.Decode(bytes.NewReader(tilemapPNG))
	if err != nil {
		t.Fatal(err)
	}
	for i, team := range teams {
		if got := unitTile(team, agents.Sniper); got != longRifle+team.soldier {
			t.Errorf("team %d: the sniper uses tile %d", i+1, got)
		}
		if unitTile(team, agents.Infantry) != team.soldier || unitTile(team, agents.Tank) != team.tank {
			t.Errorf("team %d: wrong infantry or tank sprite", i+1)
		}

		r := tileRect(team.soldier)
		img := makeLongRifle(sheet, r)
		if got := img.NRGBAAt(srcTile-1, barrelRow); got != outlineColor {
			t.Errorf("team %d: the barrel doesn't reach the edge of the tile (%v)", i+1, got)
		}
		for y := range srcTile {
			for x := range muzzleCol - rifleShift { // left of the added barrel
				want := color.NRGBAModel.Convert(sheet.At(r.Min.X+x+rifleShift, r.Min.Y+y))
				if got := img.NRGBAAt(x, y); got != want {
					t.Fatalf("team %d: pixel (%d, %d) is %v, want the soldier's %v", i+1, x, y, got, want)
				}
			}
		}
	}
}

// Over full games, what the GUI remembers of each turn matches the world:
// every killed unit has a ghost to draw, and every unit can be clicked.
func TestFullGames(t *testing.T) {
	for _, sym := range symmetries {
		for seed := int64(1); seed <= 5; seed++ {
			game := config.Default()
			game.Map.Seed = seed
			game.Map.Symmetry = sym
			setArmies(&game, maxArmiesFor(sym))
			w := sim.NewGame(game)
			g := testGame(w)

			for !w.CheckResult().Finished {
				units := len(w.Units)
				before, facing := g.positions(), g.facingAt()
				w.Turn()
				g.updateFacing(before)
				g.startEffects(facing)

				killed := 0
				for _, s := range g.fx.shots {
					if !s.Killed {
						continue
					}
					killed++
					if _, ok := g.fx.facing[s.To]; !ok {
						t.Errorf("%v, seed %d, turn %d: no facing for the unit killed at %v", sym, seed, w.TurnCount, s.To)
					}
				}
				if gone := units - len(w.Units); killed != gone {
					t.Errorf("%v, seed %d, turn %d: %d ghosts for %d dead units", sym, seed, w.TurnCount, killed, gone)
				}
				for _, u := range w.Units {
					if p, ok := g.tileAt(tileMiddle(g, u.Position)); !ok || w.GetUnitAt(p) != u {
						t.Errorf("%v, seed %d, turn %d: clicking the unit at %v misses it", sym, seed, w.TurnCount, u.Position)
					}
				}
			}
			w.Stop()
		}
	}
}

// The header fits in its width, and stops offering the pause and the next
// turn once the game is over.
func TestHeaderTexts(t *testing.T) {
	w := emptyWorld(10)
	defer w.Stop()
	w.MapCfg.Seed, w.TurnCount, w.MaxTurns = maxSeed, maxTurns, maxTurns
	g := testGame(w)
	for _, finished := range []bool{false, true} {
		g.result.Finished = finished
		status, keys := g.headerTexts()
		for _, text := range []string{status, keys, cameraKeys} {
			if n := 4 + len(text)*charWidth; n > minWidth {
				t.Errorf("%q takes %d pixels out of %d", text, n, minWidth)
			}
		}
		if offered := strings.Contains(keys, "pause") || strings.Contains(keys, "N tour"); offered == finished {
			t.Errorf("finished = %v, but the keys are %q", finished, keys)
		}
	}
}

// With K, the map shows the tiles the selected unit knows: its army's shared
// map in S1 (tiles seen by a soldier far away included), its own in S0. The
// card says whose map it is.
func TestKnownMap(t *testing.T) {
	const size = 20
	w := emptyWorld(size)
	defer w.Stop()
	near := w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 2, Y: 2}, agents.Infantry)
	far := w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 17, Y: 2}, agents.Infantry)
	alone := w.SpawnAlliedAt(agents.Coordinated, 2, geometry.Pos{X: 10, Y: 17}, agents.Infantry)
	near.Army.Strategy, alone.Army.Strategy = agents.S1SharedIntel, agents.S0Individual
	w.Turn()
	g := testGame(w)
	g.showKnown = true

	for _, c := range []struct {
		u      *agents.Unit
		whose  string
		shared bool
	}{{near, "armee 1", true}, {alone, "unite seule", false}} {
		g.picked = c.u
		known := c.u.Knowledge()
		if c.shared != (len(known) == len(c.u.Army.Known) && len(known) > len(c.u.Known)) {
			t.Errorf("%s: %d tiles known, %d by the army, %d by the unit", c.whose, len(known), len(c.u.Army.Known), len(c.u.Known))
		}
		if _, ok := known[far.Position]; ok != c.shared {
			t.Errorf("%s: knows the tile of the far soldier = %v", c.whose, ok)
		}
		img := &image.RGBA{Pix: g.pickZones(), Stride: 4 * size, Rect: image.Rect(0, 0, size, size)}
		for y := range size {
			for x := range size {
				var want color.Color = unknownColor
				if _, ok := known[geometry.Pos{X: x, Y: y}]; ok {
					want = color.Transparent
				}
				if got := img.RGBAAt(x, y); got != color.RGBAModel.Convert(want) {
					t.Fatalf("%s, tile (%d, %d): %v, want %v", c.whose, x, y, got, want)
				}
			}
		}
		card := strings.Join(g.pickLines(), "\n")
		if !strings.Contains(card, "Carte connue ("+c.whose+")") || !strings.Contains(card, "K : revoir la vision") ||
			!strings.Contains(card, "Cible : pas de cible commune") {
			t.Errorf("card of the %s map:\n%s", c.whose, card)
		}
	}

	g.showKnown = false
	if card := strings.Join(g.pickLines(), "\n"); !strings.Contains(card, "normal : vue") || !strings.Contains(card, "K : voir la carte connue") {
		t.Errorf("card without K:\n%s", card)
	}

	// Without a target, only the armies that hunt together are exploring.
	g.picked = near
	for strategy, want := range map[agents.ArmyStrategy]string{
		agents.S0Individual:  "pas de cible commune",
		agents.S1SharedIntel: "pas de cible commune",
		agents.S2FocusFire:   "aucune (exploration)",
		agents.S3Cohesion:    "aucune (exploration)",
	} {
		near.Army.Strategy = strategy
		if card := strings.Join(g.pickLines(), "\n"); !strings.Contains(card, "Cible : "+want) {
			t.Errorf("%v without a target, card:\n%s", strategy, card)
		}
	}
}
