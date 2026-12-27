package gui

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"soldier/cmd/agents"
	"soldier/cmd/geometry"
	"testing"
)

// testViews are the play screens the camera is tested on: small and big maps,
// in square, wide and narrow windows, with and without a monitor scale.
func testViews() []view {
	var views []view
	for _, size := range []int{mapSizeMin, 10, 40, mapSizeMax} {
		views = append(views,
			newView(528, 600, 1, 100, size, camera{}),
			newView(1900, 1000, 1.5, 100, size, camera{}),
			newView(300, 1000, 1, 100, size, camera{}))
	}
	return views
}

// checkInside fails if the map leaves the screen: on each axis, either all of
// it is visible, or it covers the whole room.
func checkInside(t *testing.T, v view) {
	t.Helper()
	side := v.scale * tileSize * float64(v.size)
	check := func(axis string, start, from, to float64) {
		if math.IsNaN(start) || math.IsNaN(side) {
			t.Fatalf("%s: not a number: %+v", axis, v)
		}
		whole := start >= from-1 && start+side <= to+1
		covers := start <= from+1 && start+side >= to-1
		if !whole && !covers {
			t.Fatalf("%s: the map goes from %.1f to %.1f on a screen from %.1f to %.1f: %+v",
				axis, start, start+side, from, to, v)
		}
	}
	check("x", v.x, 0, float64(v.width))
	check("y", v.y, v.top, float64(v.height))
}

// Whatever the player does, the zoom stays within its limits and the map on
// the screen. C then shows the whole map again.
func TestCameraStaysOnTheMap(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for _, start := range testViews() {
		v := start
		for range 5000 {
			if rng.Intn(2) == 0 {
				v = v.zoomAt(rng.Float64()*float64(v.width), v.top+rng.Float64()*(float64(v.height)-v.top),
					math.Pow(zoomStep, rng.Float64()*8-4))
			} else {
				v = v.move(rng.Intn(2001)-1000, rng.Intn(2001)-1000)
			}
			checkInside(t, v)
			if v.cam.zoom < 1 || v.scale*tileSize > max(start.scale*tileSize, maxTile*v.ui)+0.01 {
				t.Fatalf("zoom out of its limits: %+v", v)
			}
		}
		if back := v.with(camera{}); back != start {
			t.Errorf("the whole map is shown at %+v, then at %+v", start, back)
		}
	}
}

// Zooming in keeps the tile under the mouse there, as long as the edges of
// the map don't prevent it.
func TestZoomFollowsTheMouse(t *testing.T) {
	const size = 40
	start := newView(800, 900, 1, 100, size, camera{}) // the map fills the 800 x 800 under the header
	for _, at := range [][2]float64{{400, 500}, {100, 200}, {790, 890}, {3, 103}} {
		v := start
		px, py := (at[0]-v.x)/(v.scale*tileSize), (at[1]-v.y)/(v.scale*tileSize)
		for range 20 {
			v = v.zoomAt(at[0], at[1], zoomStep)
			tile := v.scale * tileSize
			x, y := v.x+px*tile, v.y+py*tile
			if math.Abs(x-at[0]) > 2 || math.Abs(y-at[1]) > 2 {
				t.Fatalf("zoom %.1f at %v: the point moved to (%.1f, %.1f)", v.cam.zoom, at, x, y)
			}
		}
		if v.scale*tileSize != maxTile {
			t.Errorf("after 20 notches, a tile has %.1f pixels, want %d", v.scale*tileSize, maxTile)
		}
	}
}

// A drag moves the map by as much as the mouse and is not a click; a press
// that barely moves is one; nothing starts from the header.
func TestDrag(t *testing.T) {
	start := newView(800, 900, 1, 100, 40, camera{}).zoomAt(400, 500, 4)
	play := func(points ...image.Point) (view, bool) {
		v, d, click := start, drag{}, false
		for i, p := range points {
			v, click = d.follow(v, i < len(points)-1, i == 0, p)
			if click && i < len(points)-1 {
				t.Errorf("click before the release, at %v", p)
			}
		}
		return v, click
	}

	v, click := play(image.Pt(400, 500), image.Pt(430, 480), image.Pt(450, 470), image.Pt(450, 470))
	if click {
		t.Error("a drag is taken for a click")
	}
	if dx, dy := v.x-start.x, v.y-start.y; math.Abs(dx-50) > 1 || math.Abs(dy+30) > 1 {
		t.Errorf("the mouse moves by (50, -30), the map by (%.0f, %.0f)", dx, dy)
	}
	if v, click = play(image.Pt(400, 500), image.Pt(402, 501), image.Pt(402, 501)); !click || v != start {
		t.Errorf("a press that moves by 2 pixels: click = %v, map moved = %v", click, v != start)
	}
	// Back where it began, but the map has moved meanwhile: still not a click.
	if _, click = play(image.Pt(400, 500), image.Pt(440, 500), image.Pt(400, 500)); click {
		t.Error("a drag that comes back is taken for a click")
	}
	if v, click = play(image.Pt(400, 50), image.Pt(400, 400), image.Pt(400, 400)); click || v != start {
		t.Error("a drag from the header acts on the map")
	}
	// The button released after a press made on another screen.
	if v, click := new(drag).follow(start, false, false, image.Pt(400, 500)); click || v != start {
		t.Error("a release without a press acts on the map")
	}
}

// On a zoomed and moved map, a click still finds the tile drawn there, and
// the part of the map hidden by the header can't be clicked.
func TestClickOnZoomedMap(t *testing.T) {
	const size = 40
	g := testGame(emptyWorld(size))
	defer g.w.Stop()
	rng := rand.New(rand.NewSource(2))
	for range 300 {
		g.view = newView(900, 800, 1.25, g.header, size, camera{zoom: 1 + 6*rng.Float64(), x: size * rng.Float64(), y: size * rng.Float64()})
		for range 50 {
			p := geometry.Pos{X: rng.Intn(size), Y: rng.Intn(size)}
			x, y := tileMiddle(g, p)
			got, ok := g.tileAt(x, y)
			if visible := image.Pt(x, y).In(g.view.area()); ok != visible || ok && got != p {
				t.Fatalf("tile %v, visible = %v: the click finds %v, %v (%+v)", p, visible, got, ok, g.view)
			}
		}
	}
}

// The colors laid over the map match what the selected unit sees and reaches.
func TestPickZones(t *testing.T) {
	const size = 20
	w := emptyWorld(size)
	defer w.Stop()
	g := testGame(w)
	g.picked = w.SpawnAlliedAt(agents.Coordinated, 1, geometry.Pos{X: 3, Y: 8}, agents.Infantry)
	img := &image.RGBA{Pix: g.pickZones(), Stride: 4 * size, Rect: image.Rect(0, 0, size, size)}

	seen := make(map[geometry.Pos]bool)
	for _, p := range w.GetVisibleTiles(g.picked.Position, g.picked.VisionRange) {
		seen[p] = true
	}
	for y := range size {
		for x := range size {
			p := geometry.Pos{X: x, Y: y}
			var want color.Color = fogColor
			switch {
			case p == g.picked.Position:
				want = color.Transparent
			case seen[p] && geometry.EuclidianDistance(g.picked.Position, p) <= g.picked.ShootingRange:
				want = rangeColor
			case seen[p]:
				want = color.Transparent
			}
			if got := img.RGBAAt(x, y); got != color.RGBAModel.Convert(want) {
				t.Errorf("tile %v has color %v, want %v", p, got, want)
			}
		}
	}
}

// The keys look in their own direction, A undoes E, and nothing moves when no
// key is held.
func TestKeyboardCamera(t *testing.T) {
	start := newView(800, 900, 1, 100, 40, camera{}).zoomAt(400, 500, 3)
	if v := start.steer(0, 0, 0); v != start {
		t.Error("the map moves without a key")
	}
	if v := start.steer(0, 1, 0); v.cam.x <= start.cam.x || v.cam.y != start.cam.y {
		t.Errorf("D looks from %+v to %+v", start.cam, v.cam)
	}
	if v := start.steer(0, 0, -1); v.cam.y >= start.cam.y || v.cam.x != start.cam.x {
		t.Errorf("Z looks from %+v to %+v", start.cam, v.cam)
	}

	v := start
	for range 20 {
		v = v.steer(1, 0, 0)
	}
	if v.cam.zoom <= start.cam.zoom || math.Abs(v.cam.x-start.cam.x) > 0.01 {
		t.Errorf("E goes from %+v to %+v", start.cam, v.cam)
	}
	for range 20 {
		v = v.steer(-1, 0, 0)
	}
	if math.Abs(v.cam.zoom-start.cam.zoom) > 0.01 {
		t.Errorf("A does not undo E: zoom %v, then %v", start.cam.zoom, v.cam.zoom)
	}
}
