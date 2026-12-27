package gui

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"soldier/cmd/geometry"
)

// The play screen works in real pixels. The map fills the room left under the
// header, more or less zoomed, and the texts keep the same size whatever the
// size of the map.
//
// The functions that draw on the map count in map pixels, tileSize per tile;
// the view turns them into screen pixels.

// view is where the map goes on the play screen, and how much the map and
// the texts are scaled.
type view struct {
	width, height int     // size of the screen
	dpi           float64 // scale of the monitor (1.5 for 150 % in the Windows settings)
	header, size  int     // height of the header in text pixels, side of the map in tiles
	cam           camera  // what the player looks at

	ui    float64 // scale of the texts
	top   float64 // where the header ends
	scale float64 // scale of the map
	x, y  float64 // top-left corner of the map on the screen, outside of it when zoomed
}

// newView places a map of size x size tiles under a header of the given height
// on a width x height screen. The texts only shrink when the window is too
// narrow for them. The camera is kept within its limits: it never shows less
// than the whole map, nor leaves it.
func newView(width, height int, dpi float64, header, size int, cam camera) view {
	w, h := float64(width), float64(height)
	ui := min(dpi, w/minWidth)
	top := math.Floor(float64(header) * ui)
	h = max(1, h-top)
	fit := min(w, h) / float64(size) // side of a tile when the whole map is shown

	cam.zoom = max(1, min(cam.zoom, max(1, maxTile*ui/fit)))
	tile := fit * cam.zoom
	cam.x = keepInside(cam.x, w/tile, float64(size))
	cam.y = keepInside(cam.y, h/tile, float64(size))
	return view{
		width: width, height: height, dpi: dpi, header: header, size: size, cam: cam,
		ui:    ui,
		top:   top,
		scale: tile / tileSize,
		x:     math.Floor(w/2 - cam.x*tile),
		y:     math.Floor(top + h/2 - cam.y*tile),
	}
}

// keepInside limits the middle of a screen that shows shown tiles out of size:
// in the middle of the map if all of it fits, and never past its edges.
func keepInside(middle, shown, size float64) float64 {
	if shown >= size {
		return size / 2
	}
	return max(shown/2, min(middle, size-shown/2))
}

// with is the same view with another camera.
func (v view) with(cam camera) view {
	return newView(v.width, v.height, v.dpi, v.header, v.size, cam)
}

// area is the part of the screen where the map is drawn.
func (v view) area() image.Rectangle {
	return image.Rect(0, int(v.top), v.width, v.height)
}

// toScreen turns a drawing placed in map pixels into screen pixels.
func (v view) toScreen(op *ebiten.DrawImageOptions) {
	op.GeoM.Scale(v.scale, v.scale)
	op.GeoM.Translate(v.x, v.y)
	op.Filter = filterFor(math.Abs(op.GeoM.Element(0, 0)))
}

// filterFor is how to draw an image scaled this much. Like ebiten does for the
// window, pixels stay sharp when enlarged and are smoothed when shrunk.
func filterFor(scale float64) ebiten.Filter {
	if scale < 1 {
		return ebiten.FilterLinear
	}
	return ebiten.FilterPixelated
}

// tileAt is the tile under the screen point (x, y), if it is on the map.
func (g *Game) tileAt(x, y int) (geometry.Pos, bool) {
	v := g.view
	if v.scale == 0 {
		return geometry.Pos{}, false // nothing drawn yet
	}
	if !image.Pt(x, y).In(v.area()) {
		return geometry.Pos{}, false // a zoomed map goes on under the header
	}
	tile := v.scale * tileSize
	// The middle of the pixel, and Floor: a point left of the map is at -1, not 0.
	p := geometry.Pos{
		X: int(math.Floor((float64(x) + 0.5 - v.x) / tile)),
		Y: int(math.Floor((float64(y) + 0.5 - v.y) / tile)),
	}
	return p, !g.w.OutOfRange(p)
}

// playWindow is the window size that shows the map at full size under the
// header, or smaller if needed to fit in maxW x maxH.
func playWindow(maxW, maxH float64, header, size int) (int, int) {
	full := float64(size * tileSize)
	side := min(full, maxW, maxH-float64(header))
	return max(minWidth, int(side)), header + int(side)
}

// canvas returns an empty width x height image, img itself when it already
// has this size.
func canvas(img *ebiten.Image, width, height int) *ebiten.Image {
	if img != nil {
		if b := img.Bounds(); b.Dx() == width && b.Dy() == height {
			img.Clear()
			return img
		}
		img.Deallocate()
	}
	return ebiten.NewImage(width, height)
}

// drawScaled draws img with its top-left corner at (x, y).
func drawScaled(dst, img *ebiten.Image, x, y, scale float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.Filter = filterFor(scale)
	dst.DrawImage(img, op)
}
