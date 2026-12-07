package agents

import (
	"soldier/cmd/geometry"
)

//region Constants & types

// ArrivalRadius is how close a soldier must get to the target's last known
// position for the army to consider it has checked that spot.
const ArrivalRadius = 1

type TargetingCriteria int

const (
	ClosestToGeneral TargetingCriteria = iota
	LowestHP
	LastSeenTypeTank
	LastSeenTypeInfantry
	LastSeenTypeSniper
)

// ArmyStrategy identifies which collective policy an Army uses to pick its
// soldiers' actions (see Army.Decide). Distinct from the per-unit Strategy,
// which only decides whether a unit defers to its army at all.
type ArmyStrategy int

const (
	S0Individual ArmyStrategy = iota
	S1SharedIntel
	S2FocusFire // S2: advance together on the goal, focusing fire on the target
	S3Cohesion
)

func (s ArmyStrategy) String() string {
	switch s {
	case S0Individual:
		return "S0Individual"
	case S1SharedIntel:
		return "S1SharedIntel"
	case S2FocusFire:
		return "S2FocusFire"
	case S3Cohesion:
		return "S3Cohesion"
	default:
		return "UnknownStrategy"
	}
}

// Planning identifies what an army is currently set on doing. Each
// strategy's <name>StrategyPlan updates it once per turn (see Army.Plan),
// and its <name>Strategy reads it to pick each soldier's action.
type Planning int

const (
	PlanDefault Planning = iota // follow the strategy's usual behavior
	PlanRegroup                 // gather around the general (see regroup.go)
	PlanAdvance                 // the army heads for its goal (how, (in formation for example), is up to the strategy)
)

func (p Planning) String() string {
	switch p {
	case PlanDefault:
		return "Default"
	case PlanRegroup:
		return "Regroup"
	case PlanAdvance:
		return "Advance"
	default:
		return "Unknown"
	}
}

// Sighting is what the army knows about one enemy, as of the last time a soldier saw it.
type Sighting struct {
	Position   geometry.Pos
	Turn       int // a.clock when it was seen
	LifePoints int // copied at sighting time, used by S2 to choose a target
	UnitType   UnitType
}

// region Definitions
// Army groups every unit sharing an allegiance under a single general. It is
// formed the moment the first unit of an allegiance is spawned (see
// World.enlist).
type Army struct {
	Allegiance  int
	Strategy    ArmyStrategy
	CurrentPlan Planning // set by the strategy with Plan()
	Soldiers    []*Unit
	General     *Unit
	Sightings   map[*Unit]Sighting // what the army remembers of each enemy seen; the *Unit is only a key, never read live
	Target      *Unit              // the enemy the army hunts, always one of Sightings (nil while it has none and is exploring)
	Known       KnownMap           // terrain pooled from every Coordinated soldier's sightings

	clock    int                  // turns elapsed, used to timestamp sightings
	lastSeen map[geometry.Pos]int // turn each known tile was last seen by a soldier
	goal     geometry.Pos         // where the army heads this turn while advancing
	hasGoal  bool

	mapSize int //Size of the map, used in explorationGoal, so that unit don't want to explore outside the map
}

// NewArmy creates an army led by general, who is also its first soldier.
func NewArmy(general *Unit, mSize int) *Army {
	soldiers := make([]*Unit, 0)
	soldiers = append(soldiers, general)
	return &Army{
		Allegiance: general.Allegiance,
		Strategy:   S0Individual, //Default strategy is S0
		Soldiers:   soldiers,
		General:    general,
		Sightings:  make(map[*Unit]Sighting),
		Known:      make(KnownMap),
		lastSeen:   make(map[geometry.Pos]int),
		mapSize:    mSize,
	}
}

// region Tests
func (a *Army) SharesIntel() bool {
	return a.Strategy != S0Individual
}

func (a *Army) anySoldierWithin(p geometry.Pos, radius int) bool {
	for _, s := range a.Soldiers {
		if geometry.ManhattanDistance(s.Position, p) <= radius {
			return true
		}
	}
	return false
}

//Those 3 functions replace borderKnownGround

// Made by Claude :
// walkDistances returns the walking distance from every tile of the army's
// known terrain to p, through known passable tiles only (a BFS from p),
// ignoring units. p itself is at distance 0 even if it isn't known yet, so
// it can be an exploration goal. Tiles with no known route to p are absent.
func (a *Army) walkDistances(p geometry.Pos) map[geometry.Pos]int {
	return a.walkDistancesThrough(p, func(q geometry.Pos) bool { return a.Known[q] })
}

// Made by Claude :
// freeWalkDistances is walkDistances going around the army's own soldiers:
// only known passable tiles no soldier stands on are walked through. That's
// how a soldier actually moves (its path search avoids the units it sees),
// so a tile absent from the result has no route to p that allies leave open
// - even if its neighbour is free, the way may be blocked further on.
func (a *Army) freeWalkDistances(p geometry.Pos, occupied map[geometry.Pos]bool) map[geometry.Pos]int {
	return a.walkDistancesThrough(p, func(q geometry.Pos) bool { return a.Known[q] && !occupied[q] })
}

func (a *Army) walkDistancesThrough(p geometry.Pos, passable func(geometry.Pos) bool) map[geometry.Pos]int {
	walk := map[geometry.Pos]int{p: 0}
	geometry.BFS(a.mapSize, []geometry.Pos{p}, passable,
		func(q, from geometry.Pos) bool {
			walk[q] = walk[from] + 1
			return true
		})
	return walk
}

// Made by Claude :
// hasFreeRoute reports whether a unit standing on p has an open way to
// wherever freeWalk was computed from: a free neighbouring tile (no soldier
// on it) from which allies leave a route open. A unit with one always has a
// move that shortens its real path, so it isn't stuck.
func hasFreeRoute(p geometry.Pos, freeWalk map[geometry.Pos]int, occupied map[geometry.Pos]bool) bool {
	for _, dir := range [...]geometry.Pos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
		n := geometry.Pos{X: p.X + dir.X, Y: p.Y + dir.Y}
		if _, open := freeWalk[n]; open && !occupied[n] {
			return true
		}
	}
	return false
}

// alliedTiles returns the set of tiles the army's soldiers stand on.
func (a *Army) alliedTiles() map[geometry.Pos]bool {
	occupied := make(map[geometry.Pos]bool, len(a.Soldiers))
	for _, s := range a.Soldiers {
		occupied[s.Position] = true
	}
	return occupied
}

// inSight reports whether enemy was seen by a soldier this turn.
func (a *Army) inSight(enemy *Unit) bool {
	s, known := a.Sightings[enemy]
	return known && s.Turn == a.clock
}
