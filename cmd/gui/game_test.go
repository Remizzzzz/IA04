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
	"testing"
)

// These tests never open a window: they check what the GUI computes from the
// world (positions, clicks, facing, texts), not the pixels it draws.

// testGame is a Game on its play screen, as startGame leaves it, without a window.
func testGame(w *world.World) *Game {
	g := &Game{w: w, screen: playScreen, speedIdx: 2, header: 5*lineHeight + 4}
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

// A click anywhere on a tile finds this tile, on small maps (centered in the window) and big ones.
func TestClickFindsTile(t *testing.T) {
	for _, size := range []int{8, 10, 20} {
		g := testGame(emptyWorld(size))
		for y := range size {
			for x := range size {
				p := geometry.Pos{X: x, Y: y}
				sx, sy := g.tilePos(p)
				for _, d := range []int{0, tileSize / 2, tileSize - 1} { // first, middle and last pixel
					if got, ok := g.tileAt(sx+d, sy+d); !ok || got != p {
						t.Errorf("size %d: click on %v gives %v (on the map: %v)", size, p, got, ok)
					}
				}
			}
		}

		// One pixel outside each edge of the map is not a tile.
		x0, y0 := g.tilePos(geometry.Pos{})
		x1, y1 := g.tilePos(geometry.Pos{X: size, Y: size})
		for _, c := range [][2]int{{x0 - 1, y0}, {x0, y0 - 1}, {x1, y0}, {x0, y1}} {
			if p, ok := g.tileAt(c[0], c[1]); ok {
				t.Errorf("size %d: click outside the map at %v gives tile %v", size, c, p)
			}
		}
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
					if p, ok := g.tileAt(g.tilePos(u.Position)); !ok || w.GetUnitAt(p) != u {
						t.Errorf("%v, seed %d, turn %d: clicking the unit at %v misses it", sym, seed, w.TurnCount, u.Position)
					}
				}
			}
			w.Stop()
		}
	}
}
