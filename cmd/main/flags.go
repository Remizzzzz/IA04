package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"soldier/cmd/geometry"
	"strings"
)

const maxObstacles = 80
const minSize = 8

// options holds what the command line asks for
type options struct {
	game     config.Game
	headless bool
	games    int    // number of games to play in headless mode
	csv      string // file to write one line per game in, with --headless (empty = none)
}

// readOptions reads the command-line flags, checks them and returns them
// Without any flag, the game is config.Default() with a random seed
func readOptions() (options, error) {
	game := config.Default()

	seed := flag.Int64("seed", 0,
		"random seed to replay a game (0 = pick one at random)")

	size := flag.Int("size", game.Map.Size,
		fmt.Sprintf("the map is size x size tiles (at least %d)", minSize))

	obstacles := flag.Int("obstacles", game.Map.ObstacleFrequency,
		fmt.Sprintf("percentage chance for a tile to be an obstacle (0 to %d, above ~40 the map becomes narrow corridors)", maxObstacles))

	symmetry := flag.String("symmetry", "vertical",
		"map symmetry: vertical or horizontal (2 armies), double or nosymmetry (2 to 4 armies)")

	strategies := flag.String("strategies", "S2,S2",
		"strategy of each army, 2 to 4 armies, e.g. S0,S3 (S0, S1, S2 or S3)")

	headless := flag.Bool("headless", false,
		"play without display and only print the result")

	games := flag.Int("games", 1,
		"number of games to play with --headless, with seeds seed, seed+1...")

	csvPath := flag.String("csv", "",
		"with --headless, write one line per game to this CSV file")

	flag.Parse()

	if *seed == 0 {
		*seed = rand.Int64N(1_000_000) + 1 // max chosen arbitrarily
	}
	if *size < minSize {
		return options{}, fmt.Errorf("--size must be at least %d", minSize)
	}
	if *obstacles < 0 || *obstacles > maxObstacles {
		return options{}, fmt.Errorf("--obstacles must be between 0 and %d", maxObstacles)
	}
	name := strings.ToLower(strings.TrimSpace(*symmetry))
	sym, ok := symmetryNames[name]
	if !ok {
		return options{}, fmt.Errorf("unknown symmetry %q (use vertical, horizontal, double or nosymmetry)", *symmetry)
	}
	armyStrategies, err := readStrategies(*strategies)
	if err != nil {
		return options{}, err
	}
	if len(armyStrategies) > maxArmies[sym] {
		return options{}, fmt.Errorf("--symmetry %s allows only %d armies (use --symmetry double or nosymmetry for 3 or 4)",
			name, maxArmies[sym])
	}
	if *games < 1 {
		return options{}, fmt.Errorf("--games must be at least 1")
	}
	if *games > 1 && !*headless {
		return options{}, fmt.Errorf("--games needs --headless")
	}
	if *csvPath != "" && !*headless {
		return options{}, fmt.Errorf("--csv needs --headless")
	}

	game.Map.Seed = *seed
	game.Map.Size = *size
	game.Map.ObstacleFrequency = *obstacles
	game.Map.Symmetry = sym
	game.Strategies = armyStrategies
	return options{game: game, headless: *headless, games: *games, csv: *csvPath}, nil
}

var symmetryNames = map[string]geometry.Symmetry{
	"nosymmetry": geometry.NoSymmetry,
	"vertical":   geometry.VerticalSymmetry,
	"horizontal": geometry.HorizontalSymmetry,
	"double":     geometry.DoubleSymmetry,
}

var maxArmies = map[geometry.Symmetry]int{
	geometry.NoSymmetry:         4,
	geometry.VerticalSymmetry:   2,
	geometry.HorizontalSymmetry: 2,
	geometry.DoubleSymmetry:     4,
}

// strategyNames maps the short names used on the command line to strategies.
var strategyNames = map[string]agents.ArmyStrategy{
	"S0": agents.S0Individual,
	"S1": agents.S1SharedIntel,
	"S2": agents.S2FocusFire,
	"S3": agents.S3Cohesion,
}

// readStrategies turns a text like "S0,S3" into the list of strategies, 1 per army
func readStrategies(s string) ([]agents.ArmyStrategy, error) {
	var strategies []agents.ArmyStrategy
	for _, name := range strings.Split(s, ",") {
		name = strings.ToUpper(strings.TrimSpace(name))
		strategy, ok := strategyNames[name]
		if !ok {
			return nil, fmt.Errorf("unknown strategy %q (use S0, S1, S2 or S3)", name)
		}
		strategies = append(strategies, strategy)
	}
	if len(strategies) < 2 || len(strategies) > 4 {
		return nil, fmt.Errorf("--strategies: give 1 strategy per army")
	}
	return strategies, nil
}
