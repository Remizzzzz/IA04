package agents

import (
	"slices"
	"soldier/cmd/geometry"
)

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

// I tried to do a strategy where units moves when they can,
// but it was alterning between advance and regroup, and therefore not moving
// So i conceptualize a formation with the general inside a ring made by its army
// General moves towards goal, and then army reforms the rings
// The army is slower, but it keeps its formation
// The math to do that was very hard, so after a few tries, I let Claude do it...
//
//   - Made by Claude :
//
// s3Strategy moves the army in a donut formation around its general, in
// every plan, and shoots first whenever it can (focus fire, like S2):
//   - the general takes one step (see s3GeneralStep): toward the goal in
//     PlanAdvance, toward the middle of its soldiers in PlanRegroup;
//   - each soldier places itself around the tile the general is about to
//     step on - not the one it stands on now, as everyone decides at once -
//     never next to it: that ring stays free, so the general always has
//     room to step. Within the band between the ring and cohesionRadius, a
//     soldier stays in the band and, in PlanAdvance, takes the tile with the
//     shortest walk to the goal: the front of the formation moves on first
//     and makes room for those behind. In PlanRegroup (or with no goal) it
//     takes the shortest walk to the general's next tile instead. A
//     straggler beyond cohesionRadius heads back by the shortest walk to the
//     general's next tile, with no distance cap, so it can go around an
//     obstacle even if that briefly takes it farther as the crow flies.
func (a *Army) s3Strategy(u *Unit, reachable []geometry.Pos, targets []*Unit, _ DistanceFunc) Action {
	if shot, ok := a.shootAction(u, targets); ok {
		return shot
	}
	next := a.s3GeneralStep() //Basically move one tile towards the goal but the math are somewhat complicated

	if u == a.General {
		if next == u.Position || !slices.Contains(reachable, next) {
			return Action{Kind: Stay}
		}
		return Action{Kind: Move, Target: next}
	}

	r := cohesionRadius(len(a.Soldiers))
	d := geometry.ManhattanDistance(u.Position, next)
	inBand := d <= r
	aim := next
	if inBand && a.CurrentPlan != PlanRegroup && a.hasGoal {
		aim = a.goal
	}
	// Walking distances over the army's known terrain, ignoring units: with
	// allies counted as walls (World's A*), a soldier's way through the
	// formation would open and close from one turn to the next, and it would
	// step forward then back forever. Here an ally in the way just makes it
	// wait for the tile to clear.
	walk := a.walkDistances(aim)
	walkTo := func(p geometry.Pos) int {
		if d, ok := walk[p]; ok {
			return d
		}
		return -1
	}
	// staying put is an option only outside the free ring
	best, bestDist, found := u.Position, walkTo(u.Position), d >= 2
	for _, p := range reachable {
		dp := geometry.ManhattanDistance(p, next)
		if dp < 2 || (inBand && dp > r) {
			continue
		}
		dist := walkTo(p)
		if dist == -1 {
			continue // no route from p at all
		}
		if !found || bestDist == -1 || dist < bestDist {
			best, bestDist, found = p, dist, true
		}
	}
	if best == u.Position {
		return Action{Kind: Stay}
	}
	return Action{Kind: Move, Target: best}
}

// Made by Claude :
// s3GeneralStep returns the tile S3's general moves to this turn (its own
// tile if it holds): in PlanRegroup, toward the middle of its soldiers
// (their rounded mean position, so it comes back for stragglers rather than
// waiting in a corner); otherwise toward the army's goal. It's a single step
// to the neighbouring tile with the shortest walk to the destination over
// the army's known terrain (ties go to the first of +X, -X, +Y, -Y), never
// onto an ally or an enemy in sight. It only reads what the whole army
// shares, so every soldier works out the same tile in its own Decide, and
// they can all take their place around where the general will be.
func (a *Army) s3GeneralStep() geometry.Pos {
	g := a.General.Position
	var dest geometry.Pos
	switch {
	case a.CurrentPlan == PlanRegroup:
		var sum geometry.Pos
		n := 0
		for _, s := range a.Soldiers {
			if s != a.General {
				sum.X, sum.Y, n = sum.X+s.Position.X, sum.Y+s.Position.Y, n+1
			}
		}
		if n == 0 {
			return g
		}
		dest = geometry.Pos{X: (sum.X + n/2) / n, Y: (sum.Y + n/2) / n}
	case a.hasGoal:
		dest = a.goal
	default:
		return g // nothing to head for: hold
	}

	walk := a.walkDistances(dest)
	bestDist, connected := walk[g]
	if !connected {
		return g
	}
	occupied := a.alliedTiles()
	for _, s := range a.Sightings {
		if s.Turn == a.clock {
			occupied[s.Position] = true
		}
	}
	best := g
	for _, dir := range [...]geometry.Pos{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
		n := geometry.Pos{X: g.X + dir.X, Y: g.Y + dir.Y}
		if d, ok := walk[n]; ok && d < bestDist && !occupied[n] {
			best, bestDist = n, d
		}
	}
	return best
}
