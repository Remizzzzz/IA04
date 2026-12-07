package agents

import "soldier/cmd/geometry"

// Regrouping toolbox: helpers a strategy can use when it puts its army in
// PlanRegroup. They decide nothing on their own - whether and when to
// regroup, and when to stop, is up to each strategy's <name>StrategyPlan.

// RegroupRadius is how close a soldier must be to the general to count as
// regrouped, whatever else surrounds it.
const RegroupRadius = 2

// isRegrouped reports whether the army has gathered around its general: every
// soldier is either within radius (Manhattan) of the general, or can't get
// any closer anyway - allies leave it no open route to the general (see
// freeWalkDistances and hasFreeRoute), e.g. an army too big for radius to
// hold at once, or a soldier queued behind others in a corridor. A soldier
// with an open route always has a move that brings it closer, so the check
// never waits on one that can't move. RegroupRadius is the usual radius; a
// strategy may pass its own (e.g. S3's cohesionRadius).
func (a *Army) isRegrouped(radius int) bool {
	general := a.General.Position
	occupied := a.alliedTiles()
	freeWalk := a.freeWalkDistances(general, occupied)

	for _, s := range a.Soldiers {
		if geometry.ManhattanDistance(s.Position, general) <= radius {
			continue
		}
		if hasFreeRoute(s.Position, freeWalk, occupied) {
			return false
		}
	}
	return true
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
