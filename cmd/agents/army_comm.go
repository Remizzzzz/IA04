package agents

import (
	"soldier/cmd/geometry"
	"soldier/cmd/utils"
)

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

// endregion Communication
