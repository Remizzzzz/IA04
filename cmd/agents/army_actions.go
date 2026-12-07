package agents

import "soldier/cmd/geometry"

// Decide returns the Action u should take this turn, delegating to the
// policy selected by a.Strategy (which reads CurrentPlan, set by Plan).
func (a *Army) Decide(u *Unit, reachable []geometry.Pos, targets []*Unit, distance DistanceFunc) Action {
	switch a.Strategy {
	case S0Individual:
		return a.s0Strategy(u, reachable, targets, distance)
	case S1SharedIntel:
		return a.s1Strategy(u, reachable, targets, distance)
	case S2FocusFire:
		return a.s2Strategy(u, reachable, targets, distance)
	case S3Cohesion:
		return a.s3Strategy(u, reachable, targets, distance) //Here the distance func used is walkDistances, not distance
	default:
		panic("Unknown strategy")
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
// moveToward picks the reachable tile with the shortest walking distance to
// target as far as the unit knows, using distance (an A* search over its
// terrain memory, see World.knownPathLength) rather than straight-line
// distance - that's what lets it route around an obstacle or another unit
// even when the first step of that route doesn't itself get any closer.
func moveToward(u *Unit, reachable []geometry.Pos, target geometry.Pos, distance DistanceFunc) Action {
	best, bestDist := u.Position, distance(u.Position, target)
	for _, p := range reachable {
		d := distance(p, target)
		if d == -1 {
			continue // no route from p at all
		}
		if bestDist == -1 || d < bestDist {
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
	best, bestDist := u.Position, distance(u.Position, threat)
	if bestDist == -1 {
		return Action{Kind: Stay} // the threat has no route to u: already as safe as it gets
	}
	for _, p := range reachable {
		d := distance(p, threat)
		if d == -1 {
			return Action{Kind: Move, Target: p} // the threat has no route to p: safest possible
		}
		if d > bestDist {
			best, bestDist = p, d
		}
	}
	if best == u.Position {
		return Action{Kind: Stay}
	}
	return Action{Kind: Move, Target: best}
}
