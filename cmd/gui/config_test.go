package gui

import (
	"math/rand"
	"slices"
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"soldier/cmd/geometry"
	"testing"
)

// Counting the units of a composition then rebuilding it gives the same army.
func TestCompositionRoundTrip(t *testing.T) {
	for _, general := range unitTypes {
		for _, n := range [][3]int{{0, 0, 0}, {1, 0, 0}, {0, 2, 1}, {3, 4, 5}} {
			comp := composition(general, n)
			if comp[0] != general {
				t.Errorf("general %v, %v: the first unit is %v", general, n, comp[0])
			}
			if got := soldiers(comp); got != n {
				t.Errorf("general %v: %v soldiers become %v", general, n, got)
			}
		}
	}
}

// Whatever the buttons clicked, the settings stay within their bounds.
func TestSettingsStayInBounds(t *testing.T) {
	game := config.Default()
	rng := rand.New(rand.NewSource(1)) // fixed seed: the same clicks every time
	for i := 0; i < 20000; i++ {
		rows := settingRows(&game)
		if len(rows) > maxRows {
			t.Fatalf("click %d: %d rows, the screen has room for %d", i, len(rows), maxRows)
		}
		row := rows[rng.Intn(len(rows))]
		delta := 2*rng.Intn(2) - 1 // -1 or +1
		// Several clicks in a row on the same button, to reach the bounds. The
		// rows are built again each time, as the screen does.
		for range 1 + rng.Intn(10) {
			row.change(delta)
		}

		m := game.Map
		if m.Size < mapSizeMin || m.Size > mapSizeMax {
			t.Fatalf("click %d (%s): map size %d", i, row.label, m.Size)
		}
		if m.ObstacleFrequency < 0 || m.ObstacleFrequency > maxObstacles {
			t.Fatalf("click %d (%s): %d%% obstacles", i, row.label, m.ObstacleFrequency)
		}
		if n := len(game.Strategies); n < 2 || n > maxArmiesFor(m.Symmetry) {
			t.Fatalf("click %d (%s): %d armies with symmetry %v", i, row.label, n, m.Symmetry)
		}
		if game.MaxTurns < turnsStep || game.MaxTurns > maxTurns {
			t.Fatalf("click %d (%s): %d turns", i, row.label, game.MaxTurns)
		}
		for _, n := range soldiers(game.Composition) {
			if n < 0 || n > maxSoldiers {
				t.Fatalf("click %d (%s): %d units of one type", i, row.label, n)
			}
		}
	}
}

// Going from a double to a vertical symmetry drops the armies that no longer fit.
func TestSymmetryLimitsArmies(t *testing.T) {
	game := config.Default()
	game.Map.Symmetry = geometry.DoubleSymmetry
	setArmies(&game, 4)
	first := slices.Clone(game.Strategies[:2])

	for _, row := range settingRows(&game) {
		for row.label == "Symetrie" && game.Map.Symmetry != geometry.VerticalSymmetry {
			row.change(+1)
		}
	}
	if !slices.Equal(game.Strategies, first) {
		t.Errorf("strategies %v, want the first two armies' %v", game.Strategies, first)
	}
}

// Every symmetry can start a game with every number of armies the settings allow.
func TestNewWorldArmies(t *testing.T) {
	for _, sym := range symmetries {
		for n := 2; n <= maxArmiesFor(sym); n++ {
			game := config.Default()
			game.Map.Size = 16
			game.Map.Symmetry = sym
			setArmies(&game, n)
			w, err := newWorld(game)
			if err != nil {
				t.Errorf("%v, %d armies: %v", sym, n, err)
				continue
			}
			if len(w.Armies) != n {
				t.Errorf("%v: %d armies on the map, want %d", sym, len(w.Armies), n)
			}
			if w.MapCfg.Seed == 0 {
				t.Errorf("%v, %d armies: no seed picked", sym, n)
			}
			w.Stop()
		}
	}
}

// Armies too big for the map give an error to show on screen, not a crash.
func TestNewWorldTooManyUnits(t *testing.T) {
	game := config.Default()
	game.Map.Size = mapSizeMin
	game.Composition = composition(agents.Tank, [3]int{0, 40, 0}) // 41 units, half the map has 32 tiles
	if w, err := newWorld(game); err == nil || w != nil {
		t.Errorf("41 units per army on a %dx%d map: error %v, want one", mapSizeMin, mapSizeMin, err)
	}
}

// Long error messages are cut into lines that fit, without losing a word.
func TestWrap(t *testing.T) {
	got := wrap("cannot spawn 52 units around here", 12)
	want := []string{"cannot spawn", "52 units", "around here"}
	if !slices.Equal(got, want) {
		t.Errorf("wrap gives %q, want %q", got, want)
	}
}
