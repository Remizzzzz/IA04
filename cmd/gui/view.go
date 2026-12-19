package gui

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"soldier/cmd/geometry"
)

// The play screen works in real pixels. The map is drawn at its full size on
// an image of its own, then scaled to the room left under the header: the
// text keeps the same size whatever the size of the map.

// view is where the map goes on the play screen, and how much the map and
// the texts are scaled.
type view struct {
	width, height int     // size of the screen
	ui            float64 // scale of the texts
	scale         float64 // scale of the map
	x, y          float64 // top-left corner of the map on the screen
}

// newView fits a map of size x size tiles under a header of the given height
// on a width x height screen. dpi is the scale of the monitor (1.5 for 150 %
// in the Windows settings). The texts only shrink when the window is too
// narrow for them.
func newView(width, height int, dpi float64, header, size int) view {
	w, h := float64(width), float64(height)
	ui := min(dpi, w/minWidth)
	top := float64(header) * ui
	side := max(1, min(w, h-top)) // the map is a square
	return view{
		width:  width,
		height: height,
		ui:     ui,
		scale:  side / float64(size*tileSize),
		x:      math.Floor((w - side) / 2),
		y:      math.Floor(top),
	}
}

// tileAt is the tile under the screen point (x, y), if it is on the map.
func (g *Game) tileAt(x, y int) (geometry.Pos, bool) {
	v := g.view
	if v.scale == 0 {
		return geometry.Pos{}, false // nothing drawn yet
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

// drawScaled draws img with its top-left corner at (x, y). Like ebiten does
// for the window, pixels stay sharp when enlarged and are smoothed when shrunk.
func drawScaled(dst, img *ebiten.Image, x, y, scale float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterPixelated
	if scale < 1 {
		op.Filter = ebiten.FilterLinear
	}
	dst.DrawImage(img, op)
}
