package main

import (
	"flag"
	"fmt"
	"soldier/cmd/agents"
	"strings"
	"time"
)

// options holds everything the user can set from the command line.
type options struct {
	seed       int64
	size       int
	obstacles  int
	strategies []agents.ArmyStrategy
}

// readOptions reads the command-line flags, checks them and returns them.
// Without any flag, the game is the same as before (10x10 map, 30% obstacles, S2 against S2), with a random seed.
func readOptions() (options, error) {
	seed := flag.Int64("seed", 0,
		"random seed to replay a game (0 = pick one at random)")

	size := flag.Int("size", 10,
		"the map is size x size tiles")

	obstacles := flag.Int("obstacles", 30,
		"percentage chance for a tile to be an obstacle (0 to 100)")

	strategies := flag.String("strategies", "S2,S2",
		"strategy of each army, e.g. S0,S3 (S0, S1, S2 or S3)")

	flag.Parse()

	if *seed == 0 {
		*seed = time.Now().UnixNano()
	}
	if *size <= 0 {
		return options{}, fmt.Errorf("--size must be greater than 0")
	}
	if *obstacles < 0 || *obstacles > 100 {
		return options{}, fmt.Errorf("--obstacles must be between 0 and 100")
	}
	armyStrategies, err := readStrategies(*strategies)
	if err != nil {
		return options{}, err
	}
	return options{seed: *seed, size: *size, obstacles: *obstacles, strategies: armyStrategies}, nil
}

// strategyNames maps the short names used on the command line to strategies.
var strategyNames = map[string]agents.ArmyStrategy{
	"S0": agents.S0Individual,
	"S1": agents.S1SharedIntel,
	"S2": agents.S2FocusFire,
	"S3": agents.S3Cohesion,
}

// readStrategies turns a text like "S0,S3" into the list of strategies, 1 per army. The map is symmetric, so there are exactly 2 armies.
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
	if len(strategies) != 2 {
		return nil, fmt.Errorf("--strategies needs exactly 2 strategies, one per army (e.g. S0,S3)")
	}
	return strategies, nil
}
