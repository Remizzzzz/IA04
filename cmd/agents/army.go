package agents

import (
	"math"
	"soldier/cmd/geometry"
	"soldier/cmd/utils"
)

//region Constants

// ArrivalRadius is how close a soldier must get to the target's last known
// position for the army to consider it has checked that spot.
const ArrivalRadius = 1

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

// region Army Definition
// Army groups every unit sharing an allegiance under a single general. It is
// formed the moment the first unit of an allegiance is spawned (see
// World.enlist).
type Army struct {
	Allegiance  int
	Strategy    ArmyStrategy
	CurrentPlan Planning // set by the strategy with Plan()
	Soldiers    []*Unit
	General     *Unit
	Enemies     []*Unit // the enemies the army percieves. By default, the army is hunting Enemies[0], nil while it has none and is exploring
	Target      *Unit
	Known       KnownMap // terrain pooled from every Coordinated soldier's sightings

	clock                   int                  // turns elapsed, used to timestamp sightings
	lastSeen                map[geometry.Pos]int // turn each known tile was last seen by a soldier
	targetInSight           bool                 // whether any soldier sees Enemy this turn
	lastKnownTargetPosition geometry.Pos         // where Enemy was last seen
	goal                    geometry.Pos         // where the army heads this turn while advancing
	hasGoal                 bool
}

// NewArmy creates an army led by general, who is also its first soldier.
func NewArmy(general *Unit) *Army {
	soldiers := make([]*Unit, 0)
	soldiers = append(soldiers, general)
	return &Army{
		Allegiance: general.Allegiance,
		Strategy:   S0Individual, //Default strategy is S0
		Soldiers:   soldiers,
		General:    general,
		Known:      make(KnownMap),
		lastSeen:   make(map[geometry.Pos]int),
	}
}

// region Communication
// BeginTurn starts a new turn of the army's shared awareness: it advances
// the clock used to timestamp sightings and forgets whether the target was
// in sight, since that has to be confirmed again this turn. Call it before
// any Perceive of the turn.
func (a *Army) BeginTurn() {
	a.clock++
	a.targetInSight = false
}

// UpdateUnitDeathStatus update the inner list of the army, to remove
// dead units from allied list and enemies seen list
func (a *Army) UpdateUnitDeathStatus() {
	//update allied death status
	alliedDeath := make([]*Unit, 0)
	for _, u := range a.Soldiers {
		if !u.Alive {
			alliedDeath = append(alliedDeath, u)
		}
	}
	for _, u := range alliedDeath {
		utils.DeleteFromSlice(&a.Soldiers, u)
	}
	//If general is dead, take a new general
	if !a.General.Alive {
		if len(a.Soldiers) > 0 {
			a.General = a.Soldiers[0]
		} else {
			a.General = nil
		}
	}

	//update enemiesDeathStatus
	enemiesDeath := make([]*Unit, 0)
	for _, u := range a.Enemies {
		if !u.Alive {
			enemiesDeath = append(enemiesDeath, u)
		}
	}
	for _, u := range enemiesDeath {
		utils.DeleteFromSlice(&a.Enemies, u)
	}

	//If target is dead, put it to nil
	if a.Target != nil && !a.Target.Alive {
		a.Target = nil
	}
}

// IsActive reports whether the army has at least one soldier besides its
// general, i.e. whether there's actually anyone to coordinate.
func (a *Army) IsActive() bool {
	return len(a.Soldiers) >= 2
}

// Perceive lets one soldier's sightings feed the army's shared awareness:
// if the army has no target yet, the first enemy any soldier spots becomes
// it; and whenever a soldier sees the target, the army knows it's in sight
// and records where it is. Call this once per soldier per turn, after
// BeginTurn and before any soldier decides its action - that ordering is
// what makes it safe for every soldier's concurrent Decide call to read the
// army's state afterwards without a race.
func (a *Army) Perceive(targets []*Unit) {
	for _, t := range targets {
		if t.Allegiance == a.Allegiance {
			continue
		}
		if !utils.Contains(a.Enemies, t) {
			a.Enemies = append(a.Enemies, t)
			//If the new enemy is closer to general, it becomes the new target
			if nearestEnemy(a.General, a.Enemies) == t {
				a.Target = t
			}
		}
		if a.Target == nil { //If the target is dead, for example the first enemy seen is the default target
			a.Target = t
		}
		if t == a.Target {
			a.targetInSight = true
			a.lastKnownTargetPosition = t.Position
		}
	}
}

// region Tests
func (a *Army) SharesIntel() bool {
	return a.Strategy != S0Individual
}

// region Goal

// Plan lets the army's strategy update CurrentPlan (and anything else it
// plans at army level) for this turn, by calling the matching
// <name>StrategyPlan. World calls it once per army per turn, after every
// Perceive and before any soldier decides: it runs sequentially in World's
// goroutine, so the soldiers' concurrent Decide calls can read the plan
// safely.
// For example, if an army decide its time to regroup, it's an army level action,
// So the army goes into regrouping, and it changes the decision made by the strategy
// -> Instead of going toward a goal, it regroups
func (a *Army) Plan(size int) {
	switch a.Strategy {
	case S0Individual:
		//TO-DO : Planning
		break
	case S1SharedIntel:
		//TO-DO : Planning
		break
	case S2FocusFire:
		//TO-DO : Planning
		break
	case S3Cohesion:
		//TO-DO : Planning
		break
	default:
		a.defaultStrategyPlan(size)
	}
}

// resolveGoal decides where the army heads this turn: the target itself
// while it's in sight, otherwise the spot where it was last seen. If a
// soldier reaches that spot and the target still isn't in sight, the army
// gives up on it and explores until it spots a new one. size is the width of
// the battlefield, needed to know where unexplored ground can be.
func (a *Army) resolveGoal(size int) {
	if a.Target != nil && !a.targetInSight && a.anySoldierWithin(a.lastKnownTargetPosition, ArrivalRadius) {
		a.Target = nil // reached where it was last seen and it's gone: lost track of it
	}
	if a.Target != nil {
		a.goal, a.hasGoal = a.lastKnownTargetPosition, true
		return
	}
	a.goal, a.hasGoal = a.explorationGoal(size)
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
// explorationGoal picks where to look for a new target: the unexplored tile
// bordering known ground that's closest to the general, or once everything
// reachable has been seen, the known tile seen longest ago (a patrol, since
// enemies move around and a tile seen long ago may hide one now). Returns
// false if every known tile is in sight right now, leaving nothing to check.
func (a *Army) explorationGoal(size int) (geometry.Pos, bool) {
	from := a.General.Position
	var best geometry.Pos
	bestDist := 0
	found := false

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			p := geometry.Pos{X: x, Y: y}
			if _, seen := a.Known[p]; seen || !a.bordersKnownGround(p) {
				continue
			}
			if d := geometry.ManhattanDistance(from, p); !found || d < bestDist {
				best, bestDist, found = p, d, true
			}
		}
	}
	if found {
		return best, true
	}

	oldest := 0
	for p, passable := range a.Known {
		if !passable {
			continue
		}
		seen, d := a.lastSeen[p], geometry.ManhattanDistance(from, p)
		if !found || seen < oldest || (seen == oldest && d < bestDist) {
			best, bestDist, oldest, found = p, d, seen, true
		}
	}
	if !found || oldest == a.clock {
		return geometry.Pos{}, false
	}
	return best, true
}

// Made by Claude :
// bordersKnownGround reports whether p has a known passable neighbor, i.e.
// whether the army could walk up to it to see what's there.
func (a *Army) bordersKnownGround(p geometry.Pos) bool {
	for _, d := range [...]geometry.Pos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
		if a.Known[geometry.Pos{X: p.X + d.X, Y: p.Y + d.Y}] {
			return true
		}
	}
	return false
}

// region Strategy

// defaultStrategyPlan is the Default strategy's per-turn planning: it only
// works out where the army heads this turn. It never leaves PlanDefault -
// armies spawn already grouped, so it has no use for a regroup.
func (a *Army) defaultStrategyPlan(size int) {
	a.resolveGoal(size)
}

// defaultStrategy returns the Action u should take under the Default army
// strategy: shoot the target (or any enemy) in range, otherwise advance
// together on the army's goal for the turn (see resolveGoal): the target
// while it's in sight, its last known position once lost, or unexplored
// ground while the army has no target.
func (a *Army) defaultStrategy(u *Unit, reachable []geometry.Pos, targets []*Unit, distance DistanceFunc) Action {
	if shot, ok := a.shootAction(u, targets); ok {
		return shot
	}
	if !a.hasGoal {
		return Action{Kind: Stay} // everything known is in sight and there's no target: hold
	}
	return moveToward(u, reachable, a.goal, distance)
}

// Decide returns the Action u should take this turn, delegating to the
// policy selected by a.Strategy (which reads CurrentPlan, set by Plan).
func (a *Army) Decide(u *Unit, reachable []geometry.Pos, targets []*Unit, distance DistanceFunc) Action {
	switch a.Strategy {
	default:
		return a.defaultStrategy(u, reachable, targets, distance)
	}
}

// shootAction orders u to shoot the army's Target when it is visible and in
// shooting range (focus fire). Falls back to any visible enemy in range so a
// unit never stands idle while being shot at.
func (a *Army) shootAction(u *Unit, targets []*Unit) (Action, bool) {
	if u.ShootingRange <= 0 || u.ShootingDamage <= 0 {
		return Action{}, false
	}
	var fallback *Unit
	for _, t := range targets {
		if t.Allegiance == u.Allegiance || !t.Alive ||
			geometry.EuclidianDistance(u.Position, t.Position) > u.ShootingRange {
			continue
		}
		if t == a.Target {
			return Action{Kind: Shoot, Target: t.Position}, true
		}
		if fallback == nil {
			fallback = t
		}
	}
	if fallback != nil {
		return Action{Kind: Shoot, Target: fallback.Position}, true
	}
	return Action{}, false
}

// Made by Claude :
// nearestEnemy returns the closest of targets that isn't u's own allegiance,
// or nil if none of them are. This is just picking which visible enemy to
// react to, not plotting a route, so plain straight-line distance is enough.
func nearestEnemy(u *Unit, targets []*Unit) *Unit {
	var nearest *Unit
	best := 0
	for _, t := range targets {
		if t.Allegiance == u.Allegiance {
			continue
		}
		if d := geometry.ManhattanDistance(u.Position, t.Position); nearest == nil || d < best {
			nearest, best = t, d
		}
	}
	return nearest
}

// Made by Claude :
// effectiveDistance treats an unreachable path (-1, no route exists at all)
// as farther than any real path on the grid: worse than any finite distance
// when trying to approach a target, and the safest possible outcome when
// trying to flee one.
func effectiveDistance(d int) int {
	if d < 0 {
		return math.MaxInt
	}
	return d
}

// Made by Claude :
// moveToward picks the reachable tile with the shortest walking distance to
// target as far as the unit knows, using distance (an A* search over its
// terrain memory, see World.knownPathLength) rather than straight-line
// distance - that's what lets it route around an obstacle or another unit
// even when the first step of that route doesn't itself get any closer.
func moveToward(u *Unit, reachable []geometry.Pos, target geometry.Pos, distance DistanceFunc) Action {
	best, bestDist := u.Position, effectiveDistance(distance(u.Position, target))
	for _, p := range reachable {
		if d := effectiveDistance(distance(p, target)); d < bestDist {
			best, bestDist = p, d
		}
	}
	if best == u.Position {
		return Action{Kind: Stay}
	}
	return Action{Kind: Move, Target: best}
}

// Made by Claude :
// moveAwayFrom picks the reachable tile with the longest true walking
// distance from threat, using the same A* distance oracle as moveToward but
// maximizing instead of minimizing.
func moveAwayFrom(u *Unit, reachable []geometry.Pos, threat geometry.Pos, distance DistanceFunc) Action {
	best, bestDist := u.Position, effectiveDistance(distance(u.Position, threat))
	for _, p := range reachable {
		if d := effectiveDistance(distance(p, threat)); d > bestDist {
			best, bestDist = p, d
		}
	}
	if best == u.Position {
		return Action{Kind: Stay}
	}
	return Action{Kind: Move, Target: best}
}
