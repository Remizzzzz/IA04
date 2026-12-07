package main

import (
	"soldier/cmd/agents"
	"soldier/cmd/geometry"
	"soldier/cmd/sim"
	"soldier/cmd/world"
)

func main() {
	sizeOfMap := 10                       // grid is sizeOfMap x sizeOfMap tiles
	obstacleFrequency := 30               // percentage chance for a tile to be an obstacle
	symmetry := geometry.VerticalSymmetry //No symmetry in the map
	cfg := world.MapConfig{Size: sizeOfMap, ObstacleFrequency: obstacleFrequency, Symmetry: symmetry}
	// Previous simulation modes: disable the composition call below before restoring these lines.
	// soldiersPerArmy := 3 // includes the general
	// numberOfArmies := 2
	// random := true
	// if random {
	// 	sim.SimulateRandomWorld(cfg, 8)
	// } else {
	// 	sim.SimulateArmyWorld(numberOfArmies, soldiersPerArmy, cfg)
	// }

	composition := []agents.UnitType{agents.Tank, agents.Infantry, agents.Infantry, agents.Sniper} // composition[0] is each army's general
	strategies := []agents.ArmyStrategy{agents.S2FocusFire, agents.S2FocusFire}
	sim.SimulateArmyWorldWithComposition(cfg, 2, composition, strategies)
}
