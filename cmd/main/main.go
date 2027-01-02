package main

import (
	"fmt"
	"os"
	"soldier/cmd/sim"
)

// Run with "go run ./cmd/main --help" to see every option (see flags.go).
func main() {
	opts, err := readOptions()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("Graine : %d\n", opts.game.Map.Seed) // print it so this exact game can be replayed
	if opts.headless {
		if err := sim.SimulateHeadless(opts.game, opts.games, opts.csv); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	} else {
		sim.SimulateOnScreen(opts.game)
	}
}
