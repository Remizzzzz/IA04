// Command guiapp runs a simulation in a window. It is a separate binary so
// that the headless mode (main.go) never depends on the graphics libraries.
package main

import (
	"log"

	"soldier/cmd/agents"
	"soldier/cmd/geometry"
	"soldier/cmd/gui"
	"soldier/cmd/world"
)

func main() {
	cfg := world.MapConfig{Size: 10, ObstacleFrequency: 30, Symmetry: geometry.VerticalSymmetry}
	composition := []agents.UnitType{agents.Tank, agents.Infantry, agents.Infantry, agents.Sniper} // composition[0] is each army's general
	strategies := []agents.ArmyStrategy{agents.S2FocusFire, agents.S0Individual}

	newWorld := func() *world.World {
		w := world.NewWorld(cfg)
		w.SpawnArmies(2, composition, strategies)
		return w
	}
	if err := gui.Run(newWorld); err != nil {
		log.Fatal(err)
	}
}
