package gui

import (
	"bytes"
	_ "embed" // needed for the go:embed directive below
	"image"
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

// teamSprites lists the sprites of one army color.
type teamSprites struct {
	soldier [2]int // two idle frames (Infantry and Sniper)
	tank    int
	flag    int // marks the general
}

// teams is indexed by allegiance-1: 1 red, 2 blue, 3 green, 4 orange.
var teams = []teamSprites{
	{soldier: [2]int{160, 161}, tank: 152, flag: 70}, // red
	{soldier: [2]int{142, 143}, tank: 134, flag: 52}, // blue
	{soldier: [2]int{124, 125}, tank: 116, flag: 34}, // green
	{soldier: [2]int{178, 179}, tank: 170, flag: 88}, // orange
}

func teamOf(allegiance int) teamSprites {
	return teams[(allegiance-1+len(teams))%len(teams)]
}

// sprites cuts single tiles out of the sheet.
type sprites struct {
	sheet *ebiten.Image
	cache map[int]*ebiten.Image
}

func loadSprites() (*sprites, error) {
	img, _, err := image.Decode(bytes.NewReader(tilemapPNG))
	if err != nil {
		return nil, err
	}
	return &sprites{sheet: ebiten.NewImageFromImage(img), cache: make(map[int]*ebiten.Image)}, nil
}

// tile returns tile number i of the sheet.
func (s *sprites) tile(i int) *ebiten.Image {
	if img, ok := s.cache[i]; ok {
		return img
	}
	x, y := (i%sheetCols)*srcStep, (i/sheetCols)*srcStep
	img := s.sheet.SubImage(image.Rect(x, y, x+srcTile, y+srcTile)).(*ebiten.Image)
	s.cache[i] = img
	return img
}
