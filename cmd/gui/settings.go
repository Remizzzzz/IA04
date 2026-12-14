package gui

import (
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Layout of the settings screen, in logical pixels.
const (
	settingsWidth  = 480
	settingsHeight = 590
	rowTop         = 48 // y of the first row
	rowHeight      = 28
	maxRows        = 4 + maxArmies + 1 + 3 + 1 // map rows, one per army, general, unit counts, turns
	arrowWidth     = 26
	minusX         = 296 // x of the "<" button
	plusX          = 440 // x of the ">" button
	previewY       = rowTop + maxRows*rowHeight + 8
	maxErrorChars  = (settingsWidth - 24) / charWidth
)

var (
	launchButton   = image.Rect(140, previewY+36, 340, previewY+68)
	rowHighlight   = color.RGBA{48, 52, 64, 255}
	buttonColor    = color.RGBA{70, 76, 92, 255}
	buttonHover    = color.RGBA{100, 108, 130, 255}
	launchColor    = color.RGBA{60, 130, 70, 255}
	launchHover    = color.RGBA{80, 165, 90, 255}
	errorColor     = color.RGBA{120, 40, 40, 255}
	separatorColor = color.RGBA{60, 60, 70, 255}
)

func minusButton(row int) image.Rectangle {
	y := rowTop + row*rowHeight + 3
	return image.Rect(minusX, y, minusX+arrowWidth, y+rowHeight-6)
}

func plusButton(row int) image.Rectangle {
	y := rowTop + row*rowHeight + 3
	return image.Rect(plusX, y, plusX+arrowWidth, y+rowHeight-6)
}

func rowArea(row int) image.Rectangle {
	y := rowTop + row*rowHeight
	return image.Rect(0, y, settingsWidth, y+rowHeight)
}

func cursor() image.Point {
	x, y := ebiten.CursorPosition()
	return image.Pt(x, y)
}

// updateSettings: the mouse clicks the arrows and the launch button; the
// keyboard picks a row with Up/Down, changes it with Left/Right and launches
// with Enter.
func (g *Game) updateSettings() {
	rows := settingRows(&g.game)
	changed := false

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		c := cursor()
		if c.In(launchButton) {
			g.startGame()
			return
		}
		for i, r := range rows {
			switch {
			case c.In(minusButton(i)):
				r.change(-1)
				changed = true
			case c.In(plusButton(i)):
				r.change(+1)
				changed = true
			}
			if c.In(rowArea(i)) {
				g.selected = i
			}
		}
	}

	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowUp):
		g.selected = (g.selected - 1 + len(rows)) % len(rows)
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowDown):
		g.selected = (g.selected + 1) % len(rows)
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft):
		rows[g.selected].change(-1)
		changed = true
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowRight):
		rows[g.selected].change(+1)
		changed = true
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		g.startGame()
		return
	}

	if changed {
		g.err = "" // the error was about the previous config
	}
	// Fewer armies means fewer rows: keep the highlight on an existing one.
	g.selected = min(g.selected, len(settingRows(&g.game))-1)
}

func (g *Game) drawSettings(screen *ebiten.Image) {
	ebitenutil.DebugPrintAt(screen, "CONFIGURATION DE LA SIMULATION", 16, 12)
	g.fillRect(screen, 16, 32, settingsWidth-32, 1, separatorColor)

	c := cursor()
	for i, r := range settingRows(&g.game) {
		area := rowArea(i)
		if i == g.selected {
			g.fillRect(screen, area.Min.X, area.Min.Y, area.Dx(), area.Dy(), rowHighlight)
		}
		textY := area.Min.Y + (rowHeight-lineHeight)/2
		if r.icon >= 0 {
			g.drawSprite(screen, g.sprites.tile(r.icon), 16, area.Min.Y+(rowHeight-srcTile)/2, 1, 1)
		}
		ebitenutil.DebugPrintAt(screen, r.label, 44, textY)

		g.drawButton(screen, minusButton(i), "<", buttonColor, buttonHover, c)
		g.drawButton(screen, plusButton(i), ">", buttonColor, buttonHover, c)
		value := r.value()
		mid := (minusX + arrowWidth + plusX) / 2
		ebitenutil.DebugPrintAt(screen, value, mid-len(value)*charWidth/2, textY)
	}

	g.drawPreview(screen)
	g.drawButton(screen, launchButton, "LANCER LA PARTIE", launchColor, launchHover, c)

	y := launchButton.Max.Y + 12
	if g.err != "" {
		lines := wrap(g.err, maxErrorChars)
		g.fillRect(screen, 8, y-4, settingsWidth-16, len(lines)*lineHeight+8, errorColor)
		for _, l := range lines {
			ebitenutil.DebugPrintAt(screen, l, 12, y)
			y += lineHeight
		}
	}
	ebitenutil.DebugPrintAt(screen, "Souris ou clavier : Haut/Bas choisir, Gauche/Droite modifier,",
		16, settingsHeight-2*lineHeight-4)
	ebitenutil.DebugPrintAt(screen, "Entree lancer. En partie, Echap revient ici.", 16, settingsHeight-lineHeight-4)
}

// drawPreview shows the units of one army, general first with its flag.
func (g *Game) drawPreview(screen *ebiten.Image) {
	ebitenutil.DebugPrintAt(screen, "Chaque armee :", 16, previewY+4)
	comp := g.game.Composition
	const step = srcTile + 3
	x := 16 + 15*charWidth
	for i, t := range comp {
		team := teams[0]
		g.drawSprite(screen, g.sprites.tile(unitTile(team, t, g.frame/animTicks+i)), x+i*step, previewY, 1, 1)
		if i == 0 {
			g.drawSprite(screen, g.sprites.tile(team.flag), x, previewY-10, 0.6, 1)
		}
	}
}

// drawButton draws a rectangle with a centered label, lighter under the mouse.
func (g *Game) drawButton(screen *ebiten.Image, r image.Rectangle, label string, base, hover color.RGBA, mouse image.Point) {
	c := base
	if mouse.In(r) {
		c = hover
	}
	g.fillRect(screen, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), c)
	ebitenutil.DebugPrintAt(screen, label, r.Min.X+(r.Dx()-len(label)*charWidth)/2, r.Min.Y+(r.Dy()-lineHeight)/2)
}

// wrap cuts s into lines of at most n characters, between words.
func wrap(s string, n int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		if line != "" && len(line)+1+len(word) > n {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	return append(lines, line)
}
