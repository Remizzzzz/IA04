package agents

import "soldier/cmd/geometry"

// If unit can shoot, it shoots,
// If unit can't shoot, but see an enemy, it goes towards the enemy
// Else, unit chose to explore the map based on its knowledge, to
// increase its knowledge of the field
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

// If unit can shoot, it shoots,
// If unit can't shoot, but see an enemy, it goes towards the enemy
// Else, unit chose to explore the map, based on army knowledge, to
// increase its army's knowledge of the field
func (a *Army) s1Strategy(u *Unit, reachable []geometry.Pos, targets []*Unit, distance DistanceFunc) Action {
	shootingAction, canShoot := a.shootAction(u, targets)
	if canShoot {
		return shootingAction
	}
	enemyInfo, enemyExist := a.Sightings[a.nearestSighting(u.Position)]
	if enemyExist {
		return moveToward(u, reachable, enemyInfo.Position, distance)
	}

	exploringGoal, canExplore := explorationGoal(a.Known, a.lastSeen, u.Position, a.mapSize, a.clock)
	if !canExplore {
		return Action{Kind: Stay}
	}
	return moveToward(u, reachable, exploringGoal, distance)
}

// Shoot the target (or closest enemy) in range, otherwise advance
// together on the army's goal for the turn (see resolveGoal):
// 1) the target while it's in sight
// 2) its last known position once lost
// 3) unexplored ground while the army has no target.
func (a *Army) s2Strategy(u *Unit, reachable []geometry.Pos, targets []*Unit, distance DistanceFunc) Action {
	if shot, ok := a.shootAction(u, targets); ok {
		return shot
	}
	if !a.hasGoal {
		return Action{Kind: Stay} // everything known is in sight and there's no target: hold
	}
	return moveToward(u, reachable, a.goal, distance)
}
