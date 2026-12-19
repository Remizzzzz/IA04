package gui

import (
	"image"
	"image/color"
)

// Icons of the settings that no tile of the sheet illustrates, drawn here
// with one character per pixel. They are numbered like the tiles, after the
// long rifles (see sprites.tile).
const (
	firstIcon = 2000

	iconSymmetry = firstIcon + iota - 1 // two shapes mirrored around an axis
	iconArmies                          // two flags facing each other
	iconTurns                           // an hourglass
	iconSeed                            // a die
)

// iconColors gives the color of each character; '.' is transparent. The
// colors come from the sheet.
var iconColors = map[byte]color.NRGBA{
	'o': outlineColor,
	'p': barrelLight,
	'd': barrelDark,
	'w': {255, 255, 255, 255},
	'r': {232, 69, 55, 255},
	'b': {0, 152, 220, 255},
	's': {255, 200, 80, 255},
}

var iconPixels = map[int][srcTile]string{
	iconSymmetry: {
		"................",
		".......ww.......",
		"....oo.ww.oo....",
		"...oro....obo...",
		"...oro....obo...",
		"..orro.ww.obbo..",
		"..orro.ww.obbo..",
		".orrro....obbbo.",
		".orrro....obbbo.",
		"orrrro.ww.obbbbo",
		"orrrro.ww.obbbbo",
		"orrrro....obbbbo",
		"oooooo....oooooo",
		".......ww.......",
		".......ww.......",
		"................",
	},
	iconArmies: {
		"................",
		".p............p.",
		".prrr......bbbp.",
		".prrrrr..bbbbbp.",
		".prrrrr..bbbbbp.",
		".prrrrr..bbbbbp.",
		".prrrrr..bbbbbp.",
		".p..rrr..bbb..p.",
		".p............p.",
		".p............p.",
		".p............p.",
		".p............p.",
		".p............p.",
		".p............p.",
		".p............p.",
		"................",
	},
	iconTurns: {
		"................",
		"...pppppppppp...",
		"...dddddddddd...",
		"....dwwwwwwd....",
		"....dssssssd....",
		"....dssssssd....",
		".....dssssd.....",
		"......dssd......",
		"......dssd......",
		".....dwsswd.....",
		"....dwwsswwd....",
		"....dwsssswd....",
		"....dssssssd....",
		"...pppppppppp...",
		"...dddddddddd...",
		"................",
	},
	iconSeed: {
		"................",
		"..pppppppppppp..",
		".pwwwwwwwwwwwwd.",
		".pwoowwwwwwoowd.",
		".pwoowwwwwwoowd.",
		".pwwwwwwwwwwwwd.",
		".pwwwwwwwwwwwwd.",
		".pwwwwwrrwwwwwd.",
		".pwwwwwrrwwwwwd.",
		".pwwwwwwwwwwwwd.",
		".pwwwwwwwwwwwwd.",
		".pwoowwwwwwoowd.",
		".pwoowwwwwwoowd.",
		".pwwwwwwwwwwwwd.",
		"..dddddddddddd..",
		"................",
	},
}

// makeIcon turns the characters of icon i into an image.
func makeIcon(i int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, srcTile, srcTile))
	for y, row := range iconPixels[i] {
		for x := range len(row) {
			img.SetNRGBA(x, y, iconColors[row[x]]) // '.' is not in the map: transparent
		}
	}
	return img
}
