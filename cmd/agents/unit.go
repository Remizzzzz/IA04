package agents

import (
	"math/rand"
	"soldier/cmd/geometry"
	"soldier/cmd/utils"
)

// nArmies hands out a unique allegiance to every default (solo) unit, so it
// never coincidentally matches another unit's and never forms an Army.
var nArmies int

// Strategy identifies which decision policy a unit follows.
type Strategy int

const (
	Random      Strategy = iota // move to a random reachable tile each turn
	Coordinated                 // Every units from the same allegiance works together and are coordinated
)

// ActionKind identifies what a unit chose to do this turn.
type ActionKind int

const (
	Stay  ActionKind = iota // hold the current position (also the zero value)
	Move                    // move to Target
	Shoot                   // shoot whatever is on Target
)

// Action is a unit's reply to an Order: what it wants to do, and the tile
// that action applies to (a destination for Move, a target's tile for
// Shoot; unused for Stay).
type Action struct {
	Kind   ActionKind
	Target geometry.Pos
}

type UnitType int

const (
	Infantry UnitType = iota //Infantry is default unit
	Sniper
	Tank
)

// KnownMap is a memory of the terrain: every tile ever seen, mapped to
// whether it's passable (not an obstacle). Tiles never seen are absent.
type KnownMap map[geometry.Pos]bool

// DistanceFunc returns the walking distance between two positions as far as
// the unit can tell from its terrain memory (see World.knownPathLength for
// the exact rules, including the exploration fallback when no known route
// exists), or -1 if it has no way forward at all. World builds one per unit
// each turn (see Order.Distance) since computing it needs the pathfinding
// World owns; it's what lets a strategy route around obstacles and other
// units instead of only comparing straight-line distance.
type DistanceFunc func(a, b geometry.Pos) int

// Order is what World sends a unit at the start of each turn: what tiles it
// can currently see, which tiles it could move to, which other units it
// could shoot at, and a way to measure the real walking distance between any
// two tiles. Bundling everything a unit needs for the turn into one message
// (instead of separate channels) avoids having to coordinate the order
// multiple sends and receives happen in.
type Order struct {
	Vision    []geometry.Pos
	Reachable []geometry.Pos //Reachable tiles where the units can move (even if out of sight for now)
	Targets   []*Unit        // other units currently visible, in shooting range - read-only: only World may mutate a Unit's fields
	Distance  DistanceFunc
}

// Unit represents a single agent. It holds no reference to the world: World
// owns every bit of spatial logic (movement, vision, shooting) and drives
// units purely by sending Orders and reading back Actions, which keeps world
// free to hold *Unit references without agents importing world back (an
// import cycle).
type Unit struct {
	UnitType UnitType

	Speed       int
	Position    geometry.Pos
	Strategy    Strategy
	VisionRange int
	Vision      []geometry.Pos       // tiles seen as of the last Order received
	Known       KnownMap             // terrain this unit has seen itself, accumulated turn after turn
	lastSeen    map[geometry.Pos]int // turn (its army's clock) each tile of Known was last seen by this unit (used to make an unit "patrol", return on tiles it has not seen for a while)
	Allegiance  int                  // units with the same allegiance recognize each other as allies
	Army        *Army                // the army this unit belongs to, set by World on spawn
	Alive       bool                 //When it's dead, the unit should notify its army
	Orders      chan Order           // World -> Unit, sent at the start of each turn
	Actions     chan Action          // Unit -> World, the action chosen for this turn
	Rng         *rand.Rand           // generator specific to the unit, provided by World at spawn (each goroutine has its own)

	//Combat properties
	LifePoints     int
	MaxLifePoints  int // life points at creation, never changes
	ShootingRange  int
	ShootingDamage int
}

// NewUnit creates a unit with the given strategy and allegiance. Several
// units can share an allegiance so they end up in the same Army together
// (see World.SpawnAllied). It still needs to be placed in a World before it
// can take part in a simulation.
func NewUnit(strategy Strategy, allegiance int, unitType UnitType) *Unit {
	var speed int
	var visionRange int
	var shootingRange int
	var LP int
	var shootingDamage int
	switch unitType {
	case Infantry:
		speed = 1
		visionRange = 5
		shootingRange = 3
		LP = 3
		shootingDamage = 1
	case Tank:
		speed = 1
		visionRange = 6
		shootingRange = 4
		LP = 6
		shootingDamage = 2
	case Sniper:
		speed = 1
		visionRange = 9
		shootingRange = 7
		LP = 2
		shootingDamage = 2
	default: //Basic unit that can't shoot
		speed = 1
		visionRange = 3
		shootingRange = 0
		LP = 4
		shootingDamage = 0
	}
	return &Unit{
		UnitType:       unitType,
		Speed:          speed,
		Strategy:       strategy,
		VisionRange:    visionRange,
		ShootingRange:  shootingRange,
		ShootingDamage: shootingDamage,
		LifePoints:     LP,
		MaxLifePoints:  LP,
		Known:          make(KnownMap),
		lastSeen:       make(map[geometry.Pos]int),
		Allegiance:     allegiance,
		Alive:          true,
		Orders:         make(chan Order),
		Actions:        make(chan Action),
	}
}

// Made by Claude :
// Remember records that tile p was seen and whether it's passable, in the
// unit's own memory (stamped with its army's clock, so a unit exploring on
// its own can tell which tiles it saw longest ago) and, for a Coordinated
// unit whose army shares intel, in its army's shared memory too - pooled
// intel is part of what coordinating buys. World calls this sequentially
// before any unit decides, so it never races with the reads done while
// deciding.
func (u *Unit) Remember(p geometry.Pos, passable bool) {
	u.Known[p] = passable
	if u.Army != nil {
		u.lastSeen[p] = u.Army.clock
	}
	if u.Strategy == Coordinated && u.Army != nil && u.Army.SharesIntel() {
		u.Army.Known[p] = passable
		u.Army.lastSeen[p] = u.Army.clock
	}
}

// Made by Claude :
// Knowledge returns the terrain memory this unit plans its routes with: its
// army's shared memory if it coordinates with one, its own otherwise.
func (u *Unit) Knowledge() KnownMap {
	if u.Strategy == Coordinated && u.Army != nil && u.Army.SharesIntel() {
		return u.Army.Known
	}
	return u.Known
}

// NewUnitDefault creates a solo unit with a guaranteed-unique allegiance, so
// it never joins or forms an active Army. It still needs to be placed in a
// World (see World.SpawnUnit) before it can take part in a simulation.
func NewUnitDefault(strategy Strategy) *Unit {
	nArmies++
	return NewUnit(strategy, nArmies, Infantry)
}

// region strategy

// UseStrategy picks this turn's Action out of the reachable tiles and
// targets carried by the last Order, according to the unit's Strategy.
func (u *Unit) UseStrategy(order Order) Action {
	switch u.Strategy {
	case Random:
		return u.strategyRandom(order)
	case Coordinated:
		return u.strategyCoordinated(order)
	}
	return Action{Kind: Stay}
}

// strategyRandom picks a random tile among the reachable ones, excluding the
// unit's own position, and moves there; it stays put if there is nowhere to go.
func (u *Unit) strategyRandom(order Order) Action {
	reachable := order.Reachable
	for _, target := range order.Targets { //If enemy in sight, shoot the first one seen.
		if target.Allegiance != u.Allegiance {
			if geometry.EuclidianDistance(target.Position, u.Position) <= u.ShootingRange {
				return Action{Kind: Shoot, Target: target.Position}
			}
		}
	}
	//If the unit couldn't shoot, then it moves again, randomly
	others := make([]geometry.Pos, 0, len(reachable))
	for _, p := range reachable {
		if p != u.Position {
			others = append(others, p)
		}
	}
	if len(others) == 0 {
		return Action{Kind: Stay}
	}
	return Action{Kind: Move, Target: others[utils.RandInt(u.Rng, 0, len(others))]}
}

// strategyCoordinated asks the unit's Army what to do when it actually has
// soldiers to coordinate and a living general to issue the plan; otherwise
// it falls back to deciding on its own.
func (u *Unit) strategyCoordinated(order Order) Action {
	reachable := order.Reachable
	targets := order.Targets
	distance := order.Distance
	if u.Army != nil && u.Army.General != nil {
		return u.Army.Decide(u, reachable, targets, distance)
	}
	return u.strategyRandom(order)
}

// region simulation

// Simulate starts the unit's event loop in its own goroutine: for every Order
// received it records its current vision and replies on Actions with the
// Action it chose. World reads Actions and resolves them, since it alone
// owns the grid (and, eventually, combat state).
func (u *Unit) Simulate() {
	go func() {
		for order := range u.Orders {
			u.Vision = order.Vision
			u.Actions <- u.UseStrategy(order)
		}
	}()
}
