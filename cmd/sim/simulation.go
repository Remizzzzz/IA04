package sim

import (
	"fmt"
	"runtime"
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"soldier/cmd/world"
	"sync"
	"time"
)

// SimulateOnScreen plays game on screen, one turn per second.
// TODO: Use distinct symbols for Tank, Infantry and Sniper, keeping team colors.
// TODO: Separate army creation, display and the simulation loop; consider a
// stop channel to terminate the loop cleanly when returning from this function.
// TODO: Add an optional random composition with configurable min/max total (useful for the simulation later on)
// units and min/max counts per type. Validate that these bounds are compatible
// with each other and the available tiles; keep the fixed scenario available.
func SimulateOnScreen(game config.Game) {
	w := NewGame(game)

	done := make(chan world.Result)
	go func() {
		for {
			fmt.Print("\033[H\033[2J")
			w.PrintWorld()
			fmt.Printf("Tour %d / %d\n", w.TurnCount, w.MaxTurns)
			fmt.Println("Press Enter to end simulation.")
			w.Turn()
			if result := w.CheckResult(); result.Finished {
				w.Stop()
				done <- result
				return
			}
			time.Sleep(time.Second)
		}
	}()

	// quit permet toujours d'arrêter la simulation avec Entrée.
	quit := make(chan struct{})
	go func() {
		fmt.Scanln()
		close(quit)
	}()

	select {
	case result := <-done:
		fmt.Print("\033[H\033[2J")
		w.PrintWorld()
		printResult(summarize(w, result))
	case <-quit:
		fmt.Println("Simulation interrompue.")
	}
}

// NewGame creates the world of game with its armies, ready for the first turn.
func NewGame(game config.Game) *world.World {
	w := world.NewWorld(game.Map)
	w.MaxTurns = game.MaxTurns
	w.SpawnArmies(len(game.Strategies), game.Composition, game.Strategies)
	return w
}

// RunGame plays w to the end without display.
func RunGame(w *world.World) world.Result {
	result := w.CheckResult()
	for !result.Finished {
		w.Turn()
		result = w.CheckResult()
	}
	w.Stop()
	return result
}

// GameSummary is what headless mode keeps from one game.
type GameSummary struct {
	Seed        int64
	Winner      int // allegiance of the winning army, 0 for a draw
	Description string
	Turns       int
	Survivors   int
	Alive       []int // Alive[i]: units of army i+1 still alive at the end (0 if eliminated)
	HP          []int // HP[i]: their life points, in total
}

// PlayGames plays games games without display, with seeds seed, seed+1..., in parallel.
func PlayGames(game config.Game, games int) []GameSummary {
	summaries := make([]GameSummary, games)
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.NumCPU(), games) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				g := game
				g.Map.Seed = game.Map.Seed + int64(i)
				w := NewGame(g)
				summaries[i] = summarize(w, RunGame(w))
				summaries[i].Alive, summaries[i].HP = remaining(w, len(g.Strategies))
			}
		}()
	}
	for i := range games {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return summaries
}

// SimulateHeadless plays games without display and prints the result.
// If csvPath is not empty, it also writes one line per game to that file.
func SimulateHeadless(game config.Game, games int, csvPath string) error {
	summaries := PlayGames(game, games)
	if csvPath != "" {
		if err := WriteCSV(csvPath, game, summaries); err != nil {
			return fmt.Errorf("export CSV : %w", err)
		}
	}
	if games == 1 {
		printResult(summaries[0])
		return nil
	}

	wins := make([]int, len(game.Strategies)+1) // wins[0] counts draws
	turns := 0
	for _, s := range summaries {
		wins[s.Winner]++
		turns += s.Turns
	}
	fmt.Printf("%d parties (graines %d à %d)\n", games, summaries[0].Seed, summaries[games-1].Seed)
	for i, strategy := range game.Strategies {
		fmt.Printf("Armée %d (%s) : %d victoires\n", i+1, strategy, wins[i+1])
	}
	fmt.Printf("Matchs nuls : %d\n", wins[0])
	fmt.Printf("Tours en moyenne : %.1f\n", float64(turns)/float64(games))
	return nil
}

// remaining counts, for each of the nArmies armies, the units still alive in
// w and their life points: index i is army i+1. Dead units have left
// w.Units, so an eliminated army counts 0.
func remaining(w *world.World, nArmies int) (alive, hp []int) {
	alive, hp = make([]int, nArmies), make([]int, nArmies)
	for _, u := range w.Units {
		if a := u.Allegiance - 1; u.Alive && a >= 0 && a < nArmies {
			alive[a]++
			hp[a] += u.LifePoints
		}
	}
	return alive, hp
}

func summarize(w *world.World, result world.Result) GameSummary {
	s := GameSummary{Seed: w.MapCfg.Seed, Description: result.Description, Turns: w.TurnCount}
	if result.Winner != nil {
		s.Winner = result.Winner.Allegiance
		s.Survivors = len(result.Winner.Soldiers)
	}
	return s
}

func printResult(s GameSummary) {
	if s.Winner != 0 {
		fmt.Printf("L'armée %d gagne (%s) en %d tours, avec %d unité(s) survivante(s) !\n",
			s.Winner, s.Description, s.Turns, s.Survivors)
	} else {
		fmt.Printf("Fin de partie après %d tours : %s\n", s.Turns, s.Description)
	}
}

// SimulateRandomWorld builds a random world and a set of units, then runs the
// simulation loop until the user presses Enter.
func SimulateRandomWorld(cfg world.MapConfig, numberOfEntity int) {
	w := world.NewWorld(cfg)
	for i := 0; i < numberOfEntity; i++ {
		w.SpawnUnitRandom(agents.Random)
	}

	// Run the simulation loop in the background so the main goroutine can
	// block on fmt.Scanln() and stop everything when the user hits Enter.
	go func() {
		for {
			fmt.Print("\033[H\033[2J") //Refresh console
			w.PrintWorld()
			fmt.Println("Tap 'Enter' to end simulation")
			w.Turn() // sends vision/reachable tiles to every unit and applies their chosen moves
			time.Sleep(time.Duration(1) * time.Second)
		}
	}()

	fmt.Scanln() // block until the user presses Enter, ending the program
}

// SimulateArmyWorld builds a world from cfg with numberOfArmies armies of
// soldiersPerArmy Coordinated infantry each (the first one of each army is its
// general), spawned grouped and mirrored by the map's symmetry (see
// World.SpawnArmies), then runs the simulation loop until the user presses
// Enter - handy for watching the army strategy play out.
func SimulateArmyWorld(numberOfArmies int, soldiersPerArmy int, cfg world.MapConfig) {
	w := world.NewWorld(cfg)
	composition := make([]agents.UnitType, soldiersPerArmy)
	for i := range composition {
		composition[i] = agents.Infantry
	}
	strategies := make([]agents.ArmyStrategy, numberOfArmies)
	for i := range strategies {
		strategies[i] = agents.S2FocusFire
	}
	w.SpawnArmies(numberOfArmies, composition, strategies)

	go func() {
		for {
			fmt.Print("\033[H\033[2J") //Refresh console
			w.PrintWorld()
			for _, army := range w.Armies {
				fmt.Printf("Army (allegiance %d): %d soldiers, plan=%s, general at %v\n",
					army.Allegiance, len(army.Soldiers), army.CurrentPlan, army.General.Position)
			}
			fmt.Println("Tap 'Enter' to end simulation")
			w.Turn()
			time.Sleep(time.Duration(1) * time.Second)
		}
	}()

	fmt.Scanln()
}
