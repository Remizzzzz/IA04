package agents

import (
	"math"
	"soldier/cmd/geometry"
)

// S0 makes no macro plan for the army, each unit act individually
func (a *Army) s0StrategyPlan() {
	if a.Target != nil {
		a.Target = nil
	}
}

// S1 makes no macro plan for the army, each unit act individually,
// but with shared vision, so we must forget the enemies the army
// does not see anymore
func (a *Army) s1StrategyPlan() {
	a.forgetVanished()
	a.Target = nil
}

// s2StrategyPlan :
// forgets enemies that vanished from where they were last seen,
// keeps hunting its target while it still remembers it (otherwise picks the
// remembered enemy closest to the general)
// then works out where the army heads this turn.
// It never leaves PlanDefault - armies spawn already
// grouped, so it has no use for a regroup.
func (a *Army) s2StrategyPlan() {
	a.forgetVanished()
	_, known := a.Sightings[a.Target]
	if !known {
		a.Target = a.choseTarget(ClosestToGeneral)
	}
	a.resolveGoal(a.mapSize)
}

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
		a.s1StrategyPlan()
	case S2FocusFire:
		a.s2StrategyPlan()
	case S3Cohesion:
		a.s2StrategyPlan() //TO-DO : s3StrategyPlan
	default:
		panic("Unknown strategy")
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
