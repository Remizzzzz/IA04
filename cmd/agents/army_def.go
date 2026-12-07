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
	PlanRegroup                 // gather around the general (will be used in future strategy maybe)
)

func (p Planning) String() string {
	switch p {
	case PlanDefault:
		return "Default"
	case PlanRegroup:
		return "Regroup"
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

// Made by Claude :
// bordersKnownGround reports whether p has a passable neighbor in known,
// i.e. whether whoever owns that memory could walk up to p to see what's
// there.
func bordersKnownGround(known KnownMap, p geometry.Pos) bool {
	for _, d := range [...]geometry.Pos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
		if known[geometry.Pos{X: p.X + d.X, Y: p.Y + d.Y}] {
			return true
		}
	}
	return false
}

// inSight reports whether enemy was seen by a soldier this turn.
func (a *Army) inSight(enemy *Unit) bool {
	s, known := a.Sightings[enemy]
	return known && s.Turn == a.clock
}
