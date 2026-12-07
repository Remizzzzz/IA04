package agents

import "soldier/cmd/geometry"

// choseTarget picks which remembered enemy the army should focus on,
// according to criteria. Every criterion reads only the army's Sightings
// (what soldiers saw, and when), never the enemy units themselves. Returns
// nil if the army remembers no enemy.
//   - ClosestToGeneral: the enemy last seen closest to the general.
//   - LowestHP: the enemy with the fewest life points when last seen (the
//     quickest to kill), the closest to the general among equals.
//   - LastSeenTypeTank/Infantry/Sniper: among enemies of that type, the one
//     seen most recently, the closest to the general among equals; if the
//     army remembers none of that type, falls back to ClosestToGeneral.
func (a *Army) choseTarget(criteria TargetingCriteria) *Unit {
	general := a.General.Position
	closer := func(x, y Sighting) bool {
		return geometry.ManhattanDistance(general, x.Position) < geometry.ManhattanDistance(general, y.Position)
	}
	sameDistance := func(x, y Sighting) bool {
		return geometry.ManhattanDistance(general, x.Position) == geometry.ManhattanDistance(general, y.Position)
	}
	anyEnemy := func(Sighting) bool { return true }

	switch criteria {
	case ClosestToGeneral:
		return a.nearestSighting(general)
	case LowestHP:
		return a.bestSighting(anyEnemy, func(x, y Sighting) bool {
			if x.LifePoints != y.LifePoints {
				return x.LifePoints < y.LifePoints
			}
			if !sameDistance(x, y) {
				return closer(x, y)
			}
			return x.Turn > y.Turn // same HP, same distance: the fresher sighting
		})
	case LastSeenTypeTank:
		return a.latestOfType(Tank, closer)
	case LastSeenTypeInfantry:
		return a.latestOfType(Infantry, closer)
	case LastSeenTypeSniper:
		return a.latestOfType(Sniper, closer)
	default:
		panic("Unknown targeting criteria")
	}
}

// latestOfType returns, among the remembered enemies of type unitType, the
// one seen most recently (the closest one according to closer among those
// seen on the same turn), or the enemy last seen closest to the general if
// the army remembers none of that type.
func (a *Army) latestOfType(unitType UnitType, closer func(x, y Sighting) bool) *Unit {
	target := a.bestSighting(
		func(s Sighting) bool { return s.UnitType == unitType },
		func(x, y Sighting) bool {
			if x.Turn != y.Turn {
				return x.Turn > y.Turn
			}
			return closer(x, y)
		})
	if target == nil {
		return a.nearestSighting(a.General.Position)
	}
	return target
}

// Made by Claude :
// bestSighting returns the remembered enemy that beats every other one
// according to better, among those keep accepts, or nil if keep accepts
// none. better(x, y) must say whether x is strictly preferable to y. When
// neither of two sightings is better than the other, the lowest position
// (Y, then X) wins: map iteration order is random in Go, and the choice has
// to be reproducible.
func (a *Army) bestSighting(keep func(Sighting) bool, better func(x, y Sighting) bool) *Unit {
	var best *Unit
	var bestInfo Sighting
	for t, info := range a.Sightings {
		if !keep(info) {
			continue
		}
		if best == nil || better(info, bestInfo) ||
			(!better(bestInfo, info) && (info.Position.Y < bestInfo.Position.Y ||
				(info.Position.Y == bestInfo.Position.Y && info.Position.X < bestInfo.Position.X))) {
			best, bestInfo = t, info // keep bestInfo in step with best, so every enemy is compared to the best so far
		}
	}
	return best
}
