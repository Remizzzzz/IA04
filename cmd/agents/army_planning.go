package agents

import "soldier/cmd/geometry"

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

// s3StrategyPlan is basically S2's plan, held together around a tank:
//  1. If the general's not a tank, and there's a tank in the army, reassign the tank as the general
//  2. Plans like S2: common target and goal.
//  3. Pick the macro plan for the army
//     - PlanAdvance when enemy is sight or when army is regrouped
//     - PlanRegroup if army is not grouped (calculated with a distance thresholds)
func (a *Army) s3StrategyPlan() {
	if a.General.UnitType != Tank {
		var tank *Unit
		tankDist := 0
		for _, s := range a.Soldiers {
			if s.UnitType != Tank {
				continue
			}
			if d := geometry.ManhattanDistance(s.Position, a.General.Position); tank == nil || d < tankDist {
				tank, tankDist = s, d
			}
		}
		if tank != nil {
			a.General = tank
		}
	}

	a.forgetVanished()
	_, known := a.Sightings[a.Target]
	if !known {
		a.Target = a.choseTarget(ClosestToGeneral)
	}
	a.resolveGoal(a.mapSize)

	// Once regrouped, the army counts as regrouped until it strays this much
	// beyond r (the threshold): soldiers marching ahead toward the goal don't call everyone
	// back right away.
	const margin = 4

	enemyInSight := false
	for _, s := range a.Sightings {
		if s.Turn == a.clock {
			enemyInSight = true
			break
		}
	}

	r := cohesionRadius(len(a.Soldiers))
	switch {
	case enemyInSight:
		// contact: fight rather than fall back to regroup
		a.CurrentPlan = PlanAdvance
	case a.CurrentPlan == PlanRegroup && !a.isRegrouped(r):
		// still gathering: keep regrouping
	case a.CurrentPlan != PlanRegroup && !a.isRegrouped(r+margin):
		a.CurrentPlan = PlanRegroup
	default:
		a.CurrentPlan = PlanAdvance
	}
}

// Made by Claude (pure mathematics) :
// cohesionRadius is how far (Manhattan) a soldier may stray from its
// general, for an army of n soldiers: the smallest radius whose diamond
// around the general (2r²+2r+1 tiles) holds twice the army, leaving about
// one free tile per soldier for obstacles and moves, plus one since the
// general's tile and the ring around it stay free (see s3Strategy) - 3 for
// 4 soldiers, 4 for 10, 5 for 20, 11 for 100. It shrinks as the army loses
// soldiers. A pure function of the army size, recomputed where needed
// instead of being stored on the army.
func cohesionRadius(n int) int {
	r := 1
	for 2*r*r+2*r+1 < 2*n {
		r++
	}
	return r + 1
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
		a.s3StrategyPlan()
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
// starting point from: the unexplored tile that's the shortest walk from
// from, or once everything reachable has been seen, the known tile seen
// longest ago (a patrol, since enemies move around and a tile seen long ago
// may hide one now). Only tiles from can actually walk to through known
// passable ground count, at their walking distance: ground glimpsed over
// obstacles but with no known way in (and the unexplored tiles around it)
// would otherwise make a goal nobody can ever reach, freezing whoever heads
// for it. Returns false if every reachable known tile was seen on turn clock
// (the current one), leaving nothing to check. It works on any memory: an
// army's shared one (from = its general) or a single unit's own (from = the
// unit), for a unit exploring on its own. size is the width of the (square)
// battlefield.
func explorationGoal(known KnownMap, lastSeen map[geometry.Pos]int, from geometry.Pos, size, clock int) (geometry.Pos, bool) {
	walk := map[geometry.Pos]int{from: 0} // walking distance from from, over known passable ground
	geometry.BFS(size, []geometry.Pos{from},
		func(p geometry.Pos) bool { return known[p] },
		func(p, prev geometry.Pos) bool {
			walk[p] = walk[prev] + 1
			return true
		})

	var best geometry.Pos
	bestDist := 0
	found := false

	// An unexplored tile is one step beyond its closest reachable neighbour.
	// Scanning in Y then X order makes ties go to the lowest position.
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			p := geometry.Pos{X: x, Y: y}
			if _, seen := known[p]; seen {
				continue
			}
			d := -1
			for _, dir := range [...]geometry.Pos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
				if dn, reachable := walk[geometry.Pos{X: p.X + dir.X, Y: p.Y + dir.Y}]; reachable && (d < 0 || dn+1 < d) {
					d = dn + 1
				}
			}
			if d >= 0 && (!found || d < bestDist) {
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
		d, reachable := walk[p]
		if !passable || !reachable {
			continue
		}
		seen := lastSeen[p]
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
