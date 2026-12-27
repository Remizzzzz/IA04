package gui

import (
	"bytes"
	_ "embed" // needed for the go:embed directive below
	"image"
	"image/color"
	_ "image/png" // registers the PNG decoder used by image.Decode

	"github.com/hajimehoshi/ebiten/v2"
)

// tilemap.png is the "Tiny Battle" sheet by Kenney (kenney.nl, CC0, see
// assets/LICENSE-kenney.txt): 18 columns x 11 rows of 16x16 tiles, 1 px
// apart, numbered row by row from 0. The file is embedded in the binary, so
// the game doesn't need an assets folder next to it.
//
//go:embed assets/tilemap.png
var tilemapPNG []byte

const (
	sheetCols = 18
	srcTile   = 16 // size of a tile in the sheet, in pixels
	srcStep   = 17 // distance between two tiles (tile + 1 px gap)
)

// Tile numbers in tilemap.png.
const (
	tileGrassPlain   = 0
	tileGrassTufts   = 1
	tileGrassFlowers = 2
	tileMound        = 5
	tileReticle      = 61 // corner brackets, drawn behind snipers
	tileTree         = 94
	tileTrees        = 112
)

// longRifle + i is the number of a tile made at load time, not in the sheet:
// soldier i with a longer rifle (see makeLongRifle). The sheet has 198
// tiles, so these numbers never meet real ones.
const longRifle = 1000

// teamSprites lists the sprites of one army color.
type teamSprites struct {
	soldier int // soldier holding a rifle: infantry as is, snipers with a longer barrel
	tank    int
	flag    int // marks the general
}

// teams is indexed by allegiance-1: 1 red, 2 blue, 3 green, 4 orange.
var teams = []teamSprites{
	{soldier: 160, tank: 152, flag: 70}, // red
	{soldier: 142, tank: 134, flag: 52}, // blue
	{soldier: 124, tank: 116, flag: 34}, // green
	{soldier: 178, tank: 170, flag: 88}, // orange
}

func teamOf(allegiance int) teamSprites {
	return teams[(allegiance-1+len(teams))%len(teams)]
}

// sprites cuts single tiles out of the sheet.
type sprites struct {
	src   image.Image   // the decoded sheet, read pixel by pixel to make new tiles
	sheet *ebiten.Image // the same sheet on the GPU, cut with SubImage
	cache map[int]*ebiten.Image
}

func loadSprites() (*sprites, error) {
	img, _, err := image.Decode(bytes.NewReader(tilemapPNG))
	if err != nil {
		return nil, err
	}
	return &sprites{src: img, sheet: ebiten.NewImageFromImage(img), cache: make(map[int]*ebiten.Image)}, nil
}

// tile returns tile number i: from the sheet, or made the first time it is
// used for the long rifles and the icons.
func (s *sprites) tile(i int) *ebiten.Image {
	if img, ok := s.cache[i]; ok {
		return img
	}
	var img *ebiten.Image
	switch {
	case i >= firstIcon:
		img = ebiten.NewImageFromImage(makeIcon(i))
	case i >= longRifle:
		img = ebiten.NewImageFromImage(makeLongRifle(s.src, tileRect(i-longRifle)))
	default:
		img = s.sheet.SubImage(tileRect(i)).(*ebiten.Image)
	}
	s.cache[i] = img
	return img
}

// tileRect is where tile i lies in the sheet.
func tileRect(i int) image.Rectangle {
	x, y := (i%sheetCols)*srcStep, (i/sheetCols)*srcStep
	return image.Rect(x, y, x+srcTile, y+srcTile)
}

// Where the rifle of the soldier sprites lies, and how the sniper's is made
// longer. The rifle is the same gray in every team's color, outlined in the
// sheet's dark outline color.
const (
	rifleShift  = 2  // the sniper is drawn this many pixels to the left, to make room for the barrel
	barrelRow   = 9  // row of the barrel's top line in the soldier sprite
	muzzleCol   = 13 // first column after the original barrel
	barrelExtra = 4  // added barrel length: muzzleCol-rifleShift+barrelExtra = 15, so it ends at the tile's edge
)

var (
	outlineColor = color.NRGBA{63, 38, 49, 255}
	barrelLight  = color.NRGBA{192, 203, 220, 255}
	barrelDark   = color.NRGBA{139, 155, 180, 255}
)

// makeLongRifle copies the soldier sprite at r, moved rifleShift pixels to
// the left, and extends its rifle with a thin barrel up to the tile's right
// edge: a sniper rifle that does not spill over the next tile.
func makeLongRifle(sheet image.Image, r image.Rectangle) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, srcTile, srcTile))
	for y := 0; y < srcTile; y++ {
		for x := rifleShift; x < srcTile; x++ {
			img.Set(x-rifleShift, y, sheet.At(r.Min.X+x, r.Min.Y+y))
		}
	}
	end := muzzleCol - rifleShift + barrelExtra // column of the muzzle's outline
	for x := muzzleCol - rifleShift; x < end; x++ {
		img.Set(x, barrelRow-1, outlineColor)
		img.Set(x, barrelRow, barrelLight)
		img.Set(x, barrelRow+1, outlineColor)
	}
	img.Set(end-1, barrelRow, barrelDark) // the muzzle
	img.Set(end, barrelRow, outlineColor)
	return img
}
