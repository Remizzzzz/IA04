package gui

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"

	"soldier/cmd/agents"
	"soldier/cmd/config"
	"soldier/cmd/geometry"
	"soldier/cmd/sim"
	"soldier/cmd/world"
)

// maxArmies is the number of army colors in the tile sheet, and the most
// armies World.SpawnArmies can place with a double symmetry.
const maxArmies = 4

// Bounds of the settings, the same as the command line's (cmd/main/flags.go).
const (
	mapSizeMin   = 8
	mapSizeMax   = 300
	maxObstacles = 80
	maxSoldiers  = 50 // most units of one type next to the general
	turnsStep    = 50
	maxTurns     = 1000
	maxSeed      = 999_999_999 // nine digits, the longest seed that can be typed
)

// unitTypes lists the unit types in the order the settings screen shows them.
var unitTypes = []agents.UnitType{agents.Tank, agents.Infantry, agents.Sniper}

var strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S1SharedIntel, agents.S2FocusFire, agents.S3Cohesion}

var symmetries = []geometry.Symmetry{geometry.NoSymmetry, geometry.VerticalSymmetry, geometry.HorizontalSymmetry, geometry.DoubleSymmetry}

// maxArmiesFor is the number of armies a symmetry can spawn (see
// World.SpawnArmies): a mirror has two sides, a double symmetry four quarters.
func maxArmiesFor(s geometry.Symmetry) int {
	switch s {
	case geometry.VerticalSymmetry, geometry.HorizontalSymmetry:
		return 2
	default:
		return maxArmies
	}
}

// newWorld builds the world of game with sim.NewGame, the same function the
// terminal and headless modes use. Like with --seed, the seed 0 picks one at
// random, and any other replays the same game. The world package panics when it cannot place the armies
// (map too small, too many obstacles...): the panic is turned into an error
// so the settings screen can show it.
func newWorld(game config.Game) (w *world.World, err error) {
	defer func() {
		if r := recover(); r != nil {
			w, err = nil, errors.New(spawnError(fmt.Sprint(r)))
		}
	}()
	if game.Map.Seed == 0 {
		game.Map.Seed = rand.Int64N(1_000_000) + 1 // same range as the command line
	}
	return sim.NewGame(game), nil
}

// spawnError says in French why the world package refused a game, and what to
// change. The numbers are read from its message. No accents: DebugPrint can't
// draw them.
func spawnError(message string) string {
	const advice = "Agrandir la carte, ou mettre moins d'obstacles ou d'unites."
	var units, x, y, free int
	if n, _ := fmt.Sscanf(message, "cannot spawn %d units around (%d, %d): only %d reachable", &units, &x, &y, &free); n == 4 {
		return fmt.Sprintf("pas assez de place pour une armee de %d unites (%d cases libres). %s", units, free, advice)
	}
	if n, _ := fmt.Sscanf(message, "cannot spawn an army of %d units", &units); n == 1 {
		return fmt.Sprintf("pas assez de place pour toutes les armees de %d unites. %s", units, advice)
	}
	if strings.HasPrefix(message, "cannot generate map") || strings.HasPrefix(message, "Map has no free tiles") {
		return "la carte n'a aucune case libre. Mettre moins d'obstacles."
	}
	return "erreur inattendue (" + message + ")"
}

// soldiers counts the units of each of unitTypes in a composition, the
// general (composition[0]) excluded.
func soldiers(composition []agents.UnitType) [3]int {
	var n [3]int
	for _, t := range composition[1:] {
		for i, ut := range unitTypes {
			if t == ut {
				n[i]++
			}
		}
	}
	return n
}

// composition is the opposite of soldiers: the general first, as
// World.SpawnArmies expects, then the other units by type.
func composition(general agents.UnitType, n [3]int) []agents.UnitType {
	comp := []agents.UnitType{general}
	for i, t := range unitTypes {
		for range n[i] {
			comp = append(comp, t)
		}
	}
	return comp
}

// setArmies changes the number of armies: strategies are dropped from the
// end, or added alternating S2FocusFire and S0Individual.
func setArmies(game *config.Game, n int) {
	for len(game.Strategies) < n {
		game.Strategies = append(game.Strategies, []agents.ArmyStrategy{agents.S2FocusFire, agents.S0Individual}[len(game.Strategies)%2])
	}
	game.Strategies = game.Strategies[:n]
}

// settingRow is one line of the settings screen: a label, the current value
// and how the arrows change it.
type settingRow struct {
	label  string
	icon   int  // tile drawn before the label, -1 for none
	repeat bool // a number: holding the arrow keeps changing it
	value  func() string
	change func(delta int) // nil for a row without arrows: the seed, which is typed
}

// settingRows lists the settings of game: one strategy row per army, so the
// list changes with the number of armies.
func settingRows(game *config.Game) []settingRow {
	m := &game.Map
	rows := []settingRow{
		{"Taille de la carte", tileGrassTufts, true,
			func() string { return fmt.Sprintf("%d x %d", m.Size, m.Size) },
			func(d int) { m.Size = clamp(m.Size+d, mapSizeMin, mapSizeMax) }},
		{"Obstacles", tileTree, true,
			func() string { return fmt.Sprintf("%d %%", m.ObstacleFrequency) },
			func(d int) { m.ObstacleFrequency = clamp(m.ObstacleFrequency+5*d, 0, maxObstacles) }},
		{"Symetrie", iconSymmetry, false,
			func() string { return symmetryName(m.Symmetry) },
			func(d int) {
				m.Symmetry = cycle(symmetries, m.Symmetry, d)
				setArmies(game, min(len(game.Strategies), maxArmiesFor(m.Symmetry)))
			}},
		{"Nombre d'armees", iconArmies, false,
			func() string { return fmt.Sprint(len(game.Strategies)) },
			func(d int) { setArmies(game, clamp(len(game.Strategies)+d, 2, maxArmiesFor(m.Symmetry))) }},
	}
	for i := range game.Strategies {
		rows = append(rows, settingRow{fmt.Sprintf("Strategie armee %d", i+1), teams[i].flag, false,
			func() string { return game.Strategies[i].String() },
			func(d int) { game.Strategies[i] = cycle(strategies, game.Strategies[i], d) }})
	}
	rows = append(rows, settingRow{"General", teams[0].flag, false,
		func() string { return unitName(game.Composition[0]) },
		func(d int) { game.Composition[0] = cycle(unitTypes, game.Composition[0], d) }})
	for i, t := range unitTypes {
		rows = append(rows, settingRow{"+ " + unitName(t), unitTile(teams[0], t), true,
			func() string { return fmt.Sprint(soldiers(game.Composition)[i]) },
			func(d int) {
				n := soldiers(game.Composition)
				n[i] = clamp(n[i]+d, 0, maxSoldiers)
				game.Composition = composition(game.Composition[0], n)
			}})
	}
	rows = append(rows, settingRow{"Tours maximum", iconTurns, true,
		func() string { return fmt.Sprint(game.MaxTurns) },
		func(d int) { game.MaxTurns = clamp(game.MaxTurns+turnsStep*d, turnsStep, maxTurns) }})
	rows = append(rows, settingRow{seedLabel, iconSeed, false,
		func() string {
			if m.Seed == 0 {
				return "" // none chosen: newWorld picks one
			}
			return fmt.Sprint(m.Seed)
		}, nil})
	return rows
}

// seedLabel names the row of the seed, a field to type in.
const seedLabel = "Graine"

// typeDigit adds a digit at the end of the seed, unless it gets too long.
func typeDigit(seed int64, digit int) int64 {
	if next := seed*10 + int64(digit); next <= maxSeed {
		return next
	}
	return seed
}

func clamp(v, lo, hi int) int {
	return max(lo, min(v, hi))
}

// cycle returns the element d steps after cur in list, wrapping around.
func cycle[T comparable](list []T, cur T, d int) T {
	for i, v := range list {
		if v == cur {
			return list[((i+d)%len(list)+len(list))%len(list)]
		}
	}
	return list[0]
}

func symmetryName(s geometry.Symmetry) string {
	switch s {
	case geometry.VerticalSymmetry:
		return "Verticale"
	case geometry.HorizontalSymmetry:
		return "Horizontale"
	case geometry.DoubleSymmetry:
		return "Double"
	default:
		return "Aucune"
	}
}

func unitName(t agents.UnitType) string {
	switch t {
	case agents.Tank:
		return "Tank"
	case agents.Sniper:
		return "Sniper"
	default:
		return "Infanterie"
	}
}
