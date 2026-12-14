// Command guiapp runs a simulation in a window. It is a separate binary so
// that the headless mode (main.go) never depends on the graphics libraries.
// The game is chosen on the window's settings screen, which opens filled
// with config.Default(), the game the terminal mode plays without flags.
package main

import (
	"log"

	"soldier/cmd/config"
	"soldier/cmd/gui"
)

func main() {
	if err := gui.Run(config.Default()); err != nil {
		log.Fatal(err)
	}
}
