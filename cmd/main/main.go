package main

import (
	"fmt"
	"os"
	"soldier/cmd/agents"
	"soldier/cmd/geometry"
	"soldier/cmd/sim"
	"soldier/cmd/world"
)

// Run with "go run ./cmd/main --help" to see every option (see flags.go).
func main() {
	opts, err := readOptions()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	cfg := world.MapConfig{
		Size:              opts.size,
		ObstacleFrequency: opts.obstacles,
		Symmetry:          geometry.VerticalSymmetry, // mirrored map, so both armies get the same start
		Seed:              opts.seed,
	}
	fmt.Printf("Graine : %d\n", opts.seed) // print it so this exact game can be replayed

	composition := []agents.UnitType{agents.Tank, agents.Infantry, agents.Infantry, agents.Sniper} // composition[0] is each army's general
	sim.SimulateArmyWorldWithComposition(cfg, len(opts.strategies), composition, opts.strategies)
}
