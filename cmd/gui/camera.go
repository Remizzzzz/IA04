package gui

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// With a mouse: the wheel zooms on the point under it, and dragging with the
// left button moves the map. With the keyboard, easier on a laptop: E and A
// zoom in and out of the middle of the screen, ZQSD move, as long as they are
// held. C shows the whole map.

const (
	zoomStep  = 1.25 // one notch of the wheel
	zoomHeld  = 1.02 // each tick a zoom key is held: twice bigger in 0.6 s
	moveHeld  = 12   // text pixels the map moves each tick a key is held
	maxTile   = 96   // largest tile, in text pixels: twice the size of a small map's
	dragStart = 4    // text pixels the mouse moves before a click becomes a drag
)

// camera is the part of the map the player looks at.
type camera struct {
	zoom float64 // 1 shows the whole map
	x, y float64 // point of the map in the middle of the screen, in tiles
}

// drag follows the left button, from its press to its release.
type drag struct {
	pressed bool // the button went down on the map
	moved   bool // far enough to move the map: the release is not a click
	last    image.Point
}

// zoomAt zooms by factor, keeping the point of the map under the screen point
// (x, y) where it is.
func (v view) zoomAt(x, y, factor float64) view {
	// How far (x, y) is from the middle of the screen. The camera is exact,
	// unlike v.x and v.y, rounded to a pixel: the errors would add up.
	dx, dy := x-float64(v.width)/2, y-(v.top+float64(v.height))/2
	before := v.scale * tileSize
	cam := v.cam
	cam.zoom *= factor
	after := v.with(cam).scale * tileSize // the zoom may have been limited
	cam.x += dx/before - dx/after
	cam.y += dy/before - dy/after
	return v.with(cam)
}

// move slides the map by (dx, dy) screen pixels.
func (v view) move(dx, dy int) view {
	cam := v.cam
	tile := v.scale * tileSize
	cam.x -= float64(dx) / tile
	cam.y -= float64(dy) / tile
	return v.with(cam)
}

// steer moves the camera for one tick of the keyboard: zoom is 1 to zoom in
// and -1 to zoom out, dx and dy the direction to look in, 0 to stay.
func (v view) steer(zoom, dx, dy int) view {
	if zoom != 0 {
		v = v.zoomAt(float64(v.width)/2, (v.top+float64(v.height))/2, math.Pow(zoomHeld, float64(zoom)))
	}
	if dx != 0 || dy != 0 {
		step := int(math.Round(moveHeld * v.ui))
		v = v.move(-dx*step, -dy*step) // looking right slides the map to the left
	}
	return v
}

// held is 1 while the key is down, 0 otherwise.
func held(key ebiten.Key) int {
	if ebiten.IsKeyPressed(key) {
		return 1
	}
	return 0
}

// follow updates the drag with the state of the button and the position of the
// mouse, and returns the view it moves. click is true when the button is
// released without having moved the map.
func (d *drag) follow(v view, down, justPressed bool, mouse image.Point) (moved view, click bool) {
	if justPressed {
		*d = drag{pressed: float64(mouse.Y) >= v.top, last: mouse}
	}
	if !d.pressed {
		return v, false
	}
	if by := mouse.Sub(d.last); d.moved || math.Hypot(float64(by.X), float64(by.Y)) >= dragStart*v.ui {
		d.moved = true
		d.last = mouse
		v = v.move(by.X, by.Y)
	}
	if !down {
		d.pressed = false
		return v, !d.moved
	}
	return v, false
}

// updateCamera moves and zooms the map, and reports whether the mouse clicked
// on it.
func (g *Game) updateCamera() (click bool) {
	if g.view.scale == 0 {
		return false // the map is not on the screen yet
	}
	mouse := cursor()
	if _, wheel := ebiten.Wheel(); wheel != 0 && float64(mouse.Y) >= g.view.top {
		g.view = g.view.zoomAt(float64(mouse.X), float64(mouse.Y), math.Pow(zoomStep, wheel))
	}
	// ebiten names the keys by their place on an American keyboard: these are
	// E, A and ZQSD on a French one.
	g.view = g.view.steer(
		held(ebiten.KeyE)-held(ebiten.KeyQ),
		held(ebiten.KeyD)-held(ebiten.KeyA),
		held(ebiten.KeyS)-held(ebiten.KeyW))
	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		g.view = g.view.with(camera{})
	}
	g.view, click = g.drag.follow(g.view, ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft), mouse)
	return click
}
