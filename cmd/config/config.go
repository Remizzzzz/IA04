package config

import (
	"soldier/cmd/agents"
	"soldier/cmd/geometry"
	"soldier/cmd/world"
)

// Game holds every setting of one game
type Game struct {
	Map         world.MapConfig
	Strategies  []agents.ArmyStrategy // 1 per army
	Composition []agents.UnitType     // Composition[0] is the general
	MaxTurns    int
}

func Default() Game {
	return Game{
		Map: world.MapConfig{
			Size:              10,
			ObstacleFrequency: 30,
			Symmetry:          geometry.VerticalSymmetry,
		},
		Strategies:  []agents.ArmyStrategy{agents.S2FocusFire, agents.S2FocusFire},
		Composition: []agents.UnitType{agents.Tank, agents.Infantry, agents.Infantry, agents.Sniper},
		MaxTurns:    200,
	}
}
