package gui

import (
	"fmt"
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
	settingsHeight = 618
	rowTop         = 48 // y of the first row
	rowHeight      = 28
	maxRows        = 4 + maxArmies + 1 + 3 + 2 // map rows, one per army, general, unit counts, turns and seed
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

// seedField is the field of the seed, where the other rows have their arrows.
func seedField(row int) image.Rectangle {
	return minusButton(row).Union(plusButton(row))
}

func rowArea(row int) image.Rectangle {
	y := rowTop + row*rowHeight
	return image.Rect(0, y, settingsWidth, y+rowHeight)
}

func cursor() image.Point {
	x, y := ebiten.CursorPosition()
	return image.Pt(x, y)
}

// heldStep reports whether a key or button held for this many ticks (1 when it
// has just been pressed, 0 when it is up) changes the value again: once at
// first, then 15 times per second, then 60 to cross the large ranges.
func heldStep(held int) bool {
	const delay, fast, every = 24, 84, 4
	switch {
	case held >= fast:
		return true
	case held >= delay:
		return (held-delay)%every == 0
	default:
		return held == 1
	}
}

// updateSettings: the mouse clicks the arrows and the launch button; the
// keyboard picks a row with Up/Down, changes it with Left/Right and launches
// with Enter. Holding an arrow, on the screen or the keyboard, keeps changing a
// number.
func (g *Game) updateSettings() {
	rows := settingRows(&g.game)
	changed := false
	// change applies the arrow of a row, held for this many ticks.
	change := func(r settingRow, delta, held int) {
		if r.change == nil {
			return
		}
		if held == 1 || r.repeat && heldStep(held) {
			r.change(delta)
			changed = true
		}
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		c := cursor()
		if c.In(launchButton) {
			g.startGame()
			return
		}
		for i := range rows {
			if c.In(rowArea(i)) {
				g.selected = i
			}
		}
	}
	// Only on the row the click selected, so dragging the mouse over the other
	// rows doesn't change them.
	if held := inpututil.MouseButtonPressDuration(ebiten.MouseButtonLeft); held > 0 {
		switch c := cursor(); {
		case c.In(minusButton(g.selected)):
			change(rows[g.selected], -1, held)
		case c.In(plusButton(g.selected)):
			change(rows[g.selected], +1, held)
		}
	}

	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowUp):
		g.selected = (g.selected - 1 + len(rows)) % len(rows)
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowDown):
		g.selected = (g.selected + 1) % len(rows)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		g.startGame()
		return
	case ebiten.IsKeyPressed(ebiten.KeyArrowLeft):
		change(rows[g.selected], -1, inpututil.KeyPressDuration(ebiten.KeyArrowLeft))
	case ebiten.IsKeyPressed(ebiten.KeyArrowRight):
		change(rows[g.selected], +1, inpututil.KeyPressDuration(ebiten.KeyArrowRight))
	}

	if g.typeSeed() {
		changed = true
	}

	if changed {
		g.err = "" // the error was about the previous config
	}
	// Fewer armies means fewer rows: keep the highlight on an existing one.
	g.selected = min(g.selected, len(settingRows(&g.game))-1)
}

// typeSeed edits the seed with the digit keys and Backspace, and reports
// whether it changed. Digits have no other use here, so typing one on any row
// goes to the seed's. It reads the keys, not the characters: on a French
// keyboard the digits then work without Shift.
func (g *Game) typeSeed() bool {
	rows := settingRows(&g.game)
	seed := g.game.Map.Seed
	for d := range 10 {
		if inpututil.IsKeyJustPressed(ebiten.KeyDigit0+ebiten.Key(d)) ||
			inpututil.IsKeyJustPressed(ebiten.KeyNumpad0+ebiten.Key(d)) {
			seed = typeDigit(seed, d)
			g.selected = len(rows) - 1 // the seed is the last row
		}
	}
	if rows[g.selected].label == seedLabel && inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		seed /= 10
	}
	changed := seed != g.game.Map.Seed
	g.game.Map.Seed = seed
	return changed
}

// settingsHelp is the two lines at the bottom of the screen.
func (g *Game) settingsHelp() [2]string {
	if settingRows(&g.game)[g.selected].label != seedLabel {
		return [2]string{
			"Haut/Bas choisir, Gauche/Droite modifier, chiffres : graine.",
			"Entree lancer. En partie, Echap revient ici.",
		}
	}
	help := [2]string{"Taper la graine d'une partie pour la rejouer. Vide : nouvelle carte."}
	if g.w != nil {
		help[1] = fmt.Sprintf("Derniere partie : graine %d", g.w.MapCfg.Seed)
	}
	return help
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

		value := r.value()
		if r.change == nil {
			g.drawField(screen, seedField(i), value, i == g.selected)
			continue
		}
		g.drawButton(screen, minusButton(i), "<", buttonColor, buttonHover, c)
		g.drawButton(screen, plusButton(i), ">", buttonColor, buttonHover, c)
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
	help := g.settingsHelp()
	ebitenutil.DebugPrintAt(screen, help[0], 16, settingsHeight-2*lineHeight-4)
	ebitenutil.DebugPrintAt(screen, help[1], 16, settingsHeight-lineHeight-4)
}

// drawPreview sums up the units of one army: the general with its flag, then
// how many units of each type follow it.
func (g *Game) drawPreview(screen *ebiten.Image) {
	const y = previewY + 4
	team := teams[0]
	ebitenutil.DebugPrintAt(screen, "Chaque armee :", 16, y)
	x := 16 + 15*charWidth
	g.drawSprite(screen, g.sprites.tile(unitTile(team, g.game.Composition[0])), x, y, 1, 1)
	g.drawSprite(screen, g.sprites.tile(team.flag), x, y-10, 0.6, 1)
	x += srcTile + 4
	ebitenutil.DebugPrintAt(screen, "general", x, y)
	x += 7*charWidth + 16
	for i, n := range soldiers(g.game.Composition) {
		if n == 0 {
			continue
		}
		g.drawSprite(screen, g.sprites.tile(unitTile(team, unitTypes[i])), x, y, 1, 1)
		x += srcTile + 4
		text := fmt.Sprintf("x%d", n)
		ebitenutil.DebugPrintAt(screen, text, x, y)
		x += len(text)*charWidth + 16
	}
}

// drawField draws a text field, with a blinking cursor when it is selected.
func (g *Game) drawField(screen *ebiten.Image, r image.Rectangle, text string, selected bool) {
	border := buttonColor
	if selected {
		border = buttonHover
	}
	g.fillRect(screen, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), border)
	in := r.Inset(1)
	g.fillRect(screen, in.Min.X, in.Min.Y, in.Dx(), in.Dy(), background)
	x, y := r.Min.X+8, r.Min.Y+(r.Dy()-lineHeight)/2
	ebitenutil.DebugPrintAt(screen, text, x, y)
	if selected && g.frame/animTicks%2 == 0 {
		g.fillRect(screen, x+len(text)*charWidth+1, y+2, 1, lineHeight-4, color.White)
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
