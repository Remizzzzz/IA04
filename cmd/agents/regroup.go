package agents

import "soldier/cmd/geometry"

// Regrouping toolbox: helpers a strategy can use when it puts its army in
// PlanRegroup. They decide nothing on their own - whether and when to
// regroup, and when to stop, is up to each strategy's <name>StrategyPlan.

// RegroupRadius is how close a soldier must be to the general to count as
// regrouped, whatever else surrounds it.
const RegroupRadius = 2

// isRegrouped reports whether the army has gathered around its general: every
// soldier is either within RegroupRadius of the general, or can't get any
// closer anyway - no free neighbouring tile is a shorter walk from the
// general. The walking distances come from a BFS from the general over the
// army's known terrain. Such a distance field has no dead ends of its own
// (every tile but the general has a neighbour one step closer), so a soldier
// can only be stuck because allies fill the tiles in front of it, e.g. an
// army too big for RegroupRadius to hold at once. size is the width of the
// (square) battlefield.
func (a *Army) isRegrouped(size int) bool {
	general := a.General.Position

	walk := map[geometry.Pos]int{general: 0} // walking distance to the general over known terrain
	geometry.BFS(size, []geometry.Pos{general},
		func(p geometry.Pos) bool { return a.Known[p] },
		func(p, from geometry.Pos) bool {
			walk[p] = walk[from] + 1
			return true
		})

	occupied := make(map[geometry.Pos]bool, len(a.Soldiers))
	for _, s := range a.Soldiers {
		occupied[s.Position] = true
	}

	for _, s := range a.Soldiers {
		if geometry.ManhattanDistance(s.Position, general) <= RegroupRadius {
			continue
		}
		if canGetCloser(s.Position, walk, occupied) {
			return false
		}
	}
	return true
}

// Made by Claude :
// canGetCloser reports whether a soldier standing on p has a free
// neighbouring tile that is a shorter walk to the general. A soldier whose
// tile isn't connected to the general through known terrain can't be judged
// and counts as unable to get closer, so it never holds the regroup forever.
func canGetCloser(p geometry.Pos, walk map[geometry.Pos]int, occupied map[geometry.Pos]bool) bool {
	d, connected := walk[p]
	if !connected {
		return false
	}
	for _, dir := range [...]geometry.Pos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
		n := geometry.Pos{X: p.X + dir.X, Y: p.Y + dir.Y}
		if dn, known := walk[n]; known && dn < d && !occupied[n] {
			return true
		}
	}
	return false
}

// regroupAction returns the Action u should take while its army is in
// PlanRegroup: shoot any enemy in range, otherwise swerve away from the
// nearest enemy it spots, otherwise converge on the general (who holds still
// as the rally point).
func (a *Army) regroupAction(u *Unit, reachable []geometry.Pos, targets []*Unit, distance DistanceFunc) Action {
	if shot, ok := a.shootAction(u, targets); ok {
		return shot
	}
	if enemy := nearestEnemy(u, targets); enemy != nil {
		return moveAwayFrom(u, reachable, enemy.Position, distance)
	}
	if u == a.General {
		return Action{Kind: Stay}
	}
	return moveToward(u, reachable, a.General.Position, distance)
}
