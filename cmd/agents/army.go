package agents

import (
	"math"
	"soldier/cmd/geometry"
	"soldier/cmd/utils"
)

//region Constants & type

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

// Sighting is what the army knows about one enemy, as of the last time a soldier saw it.
type Sighting struct {
	Position   geometry.Pos
	Turn       int // a.clock when it was seen
	LifePoints int // copied at sighting time, used by S2 to choose a target
	UnitType   UnitType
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

// region Communication
// BeginTurn starts a new turn of the army's shared awareness: it advances
// the clock used to timestamp sightings, so a Sighting stamped with the new
// clock means "seen this turn". Call it before any Perceive of the turn.
func (a *Army) BeginTurn() {
	a.clock++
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

	//forget dead enemies (a shortcut: a dead unit leaves the map, so its death
	//is treated as known even when no soldier saw it happen)
	for enemy := range a.Sightings {
		if !enemy.Alive {
			delete(a.Sightings, enemy)
		}
	}

	//If target is dead, put it to nil
	if a.Target != nil && !a.Target.Alive {
		a.Target = nil
	}
}

// Perceive lets one soldier's sightings feed the army's shared memory of the
// enemy: every enemy in targets gets its Sighting updated with where it is
// now, its life points and type, stamped with this turn. It records only -
// choosing a target is up to each strategy's plan. Armies that don't share
// intel (S0) record nothing. Call this once per soldier per turn, after
// BeginTurn and before any soldier decides its action - that ordering is
// what makes it safe for every soldier's concurrent Decide call to read the
// army's state afterwards without a race.
func (a *Army) Perceive(targets []*Unit) {
	if !a.SharesIntel() {
		return
	}
	for _, t := range targets {
		if t.Allegiance == a.Allegiance {
			continue
		}
		a.Sightings[t] = Sighting{
			Position:   t.Position,
			Turn:       a.clock,
			LifePoints: t.LifePoints,
			UnitType:   t.UnitType,
		}
	}
}

// forgetVanished drops every sighting whose spot a soldier has reached
// (within ArrivalRadius) without the enemy being seen this turn: it's no
// longer there, and the army has no idea where it went.
func (a *Army) forgetVanished() {
	for enemy, s := range a.Sightings {
		if s.Turn < a.clock && a.anySoldierWithin(s.Position, ArrivalRadius) {
			delete(a.Sightings, enemy)
		}
	}
}

// inSight reports whether enemy was seen by a soldier this turn.
func (a *Army) inSight(enemy *Unit) bool {
	s, known := a.Sightings[enemy]
	return known && s.Turn == a.clock
}

// nearestSighting returns the remembered enemy whose last known position is
// closest to from, or nil if the army remembers none. Ties go to the most
// recent sighting, then to the lowest position (Y, then X): map iteration
// order is random in Go, and the choice has to be reproducible.
func (a *Army) nearestSighting(from geometry.Pos) *Unit {
	var nearest *Unit
	var best Sighting
	bestDist := 0
	for enemy, s := range a.Sightings {
		d := geometry.ManhattanDistance(from, s.Position)
		if nearest == nil || d < bestDist ||
			(d == bestDist && (s.Turn > best.Turn ||
				(s.Turn == best.Turn && (s.Position.Y < best.Position.Y ||
					(s.Position.Y == best.Position.Y && s.Position.X < best.Position.X))))) {
			nearest, best, bestDist = enemy, s, d
		}
	}
	return nearest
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
		a.s0StrategyPlan()
	case S1SharedIntel:
		a.defaultStrategyPlan(size) //TO-DO : s1StrategyPlan
	case S2FocusFire:
		a.defaultStrategyPlan(size) //TO-DO : s2StrategyPlan
	case S3Cohesion:
		a.defaultStrategyPlan(size) //TO-DO : s3StrategyPlan
	default:
		a.defaultStrategyPlan(size)
	}
}

// resolveGoal decides where the army heads this turn: the target's last
// known position (where it is now if it's in sight), or unexplored ground
// while the army has no target. Losing track of a target is handled before,
// by forgetVanished. size is the width of the battlefield, needed to know
// where unexplored ground can be.
func (a *Army) resolveGoal(size int) {
	if a.Target != nil {
		a.goal, a.hasGoal = a.Sightings[a.Target].Position, true
		return
	}
	a.goal, a.hasGoal = explorationGoal(a.Known, a.lastSeen, a.General.Position, size, a.clock)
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
// explorationGoal picks where to look for a new target, from a terrain
// memory (known, and lastSeen: the turn each known tile was last seen) and a
// starting point from: the unexplored tile bordering known ground that's
// closest to from, or once everything reachable has been seen, the known
// tile seen longest ago (a patrol, since enemies move around and a tile seen
// long ago may hide one now). Returns false if every known tile was seen on
// turn clock (the current one), leaving nothing to check. It works on any
// memory: an army's shared one (from = its general) or a single unit's own
// (from = the unit), for a unit exploring on its own. size is the width of
// the (square) battlefield.
func explorationGoal(known KnownMap, lastSeen map[geometry.Pos]int, from geometry.Pos, size, clock int) (geometry.Pos, bool) {
	var best geometry.Pos
	bestDist := 0
	found := false

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			p := geometry.Pos{X: x, Y: y}
			if _, seen := known[p]; seen || !bordersKnownGround(known, p) {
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

	// Ties on age and distance go to the lowest position (Y, then X): map
	// iteration order is random in Go, and the choice has to be reproducible.
	oldest := 0
	for p, passable := range known {
		if !passable {
			continue
		}
		seen, d := lastSeen[p], geometry.ManhattanDistance(from, p)
		if !found || seen < oldest ||
			(seen == oldest && (d < bestDist ||
				(d == bestDist && (p.Y < best.Y || (p.Y == best.Y && p.X < best.X))))) {
			best, bestDist, oldest, found = p, d, seen, true
		}
	}
	if !found || oldest == clock {
		return geometry.Pos{}, false
	}
	return best, true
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

// region Strategy

// defaultStrategyPlan is the Default strategy's per-turn planning: it
// forgets enemies that vanished from where they were last seen, keeps
// hunting its target while it still remembers it (otherwise picks the
// remembered enemy closest to the general), then works out where the army
// heads this turn. It never leaves PlanDefault - armies spawn already
// grouped, so it has no use for a regroup.
func (a *Army) defaultStrategyPlan(size int) {
	a.forgetVanished()
	_, known := a.Sightings[a.Target]
	if !known {
		a.Target = a.nearestSighting(a.General.Position)
	}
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

// S0 makes no macro plan for the army, each unit act individually
func (a *Army) s0StrategyPlan() {
	if a.Target != nil {
		a.Target = nil
	}
}

// If unit can shoot, it shoots,
// If unit can't shoot, but see an enemy, it goes towards the enemy
// Else, unit chose to explore the map, to increase its knowledge of the field
func (a *Army) s0Strategy(u *Unit, reachable []geometry.Pos, targets []*Unit, distance DistanceFunc) Action {
	shootingAction, canShoot := a.shootAction(u, targets)
	if canShoot {
		return shootingAction
	}
	enemy := nearestEnemy(u, targets)
	if enemy != nil {
		return moveToward(u, reachable, enemy.Position, distance)
	}
	exploringGoal, canExplore := explorationGoal(u.Known, u.lastSeen, u.Position, a.mapSize, a.clock)
	if !canExplore {
		return Action{Kind: Stay}
	}
	return moveToward(u, reachable, exploringGoal, distance)
}

//region Actions

// Decide returns the Action u should take this turn, delegating to the
// policy selected by a.Strategy (which reads CurrentPlan, set by Plan).
func (a *Army) Decide(u *Unit, reachable []geometry.Pos, targets []*Unit, distance DistanceFunc) Action {
	switch a.Strategy {
	case S0Individual:
		return a.s0Strategy(u, reachable, targets, distance)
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
		} else {
			if geometry.EuclidianDistance(u.Position, t.Position) < geometry.EuclidianDistance(u.Position, fallback.Position) {
				fallback = t
			}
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
