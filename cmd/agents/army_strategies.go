package agents

import "soldier/cmd/geometry"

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
