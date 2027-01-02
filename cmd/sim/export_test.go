package sim

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"soldier/cmd/agents"
	"soldier/cmd/config"
	"testing"
)

// Made by Claude :
// readCSV writes summaries with WriteCSV and reads the file back.
func readCSV(t *testing.T, game config.Game, summaries []GameSummary) [][]string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "out.csv")
	if err := WriteCSV(path, game, summaries); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

// Made by Claude :
// TestWriteCSV checks the header and the lines written for a win and a draw.
func TestWriteCSV(t *testing.T) {
	game := config.Default()
	game.Map.Size = 12
	game.Map.ObstacleFrequency = 25
	game.Strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S2FocusFire}
	// Different numbers for each army, so a swap of armies 1 and 2 shows.
	summaries := []GameSummary{
		{Seed: 1, Winner: 2, Turns: 40, Survivors: 3, Description: "victoire par élimination",
			Alive: []int{0, 3}, HP: []int{0, 7}},
		{Seed: 2, Winner: 0, Turns: 300, Survivors: 0, Description: "match nul : limite de tours atteinte",
			Alive: []int{4, 1}, HP: []int{11, 2}},
	}
	want := [][]string{
		{"seed", "strategy1", "strategy2", "winner", "turns", "reason",
			"alive1", "alive2", "hp1", "hp2", "size", "obstacles"},
		{"1", "S0Individual", "S2FocusFire", "2", "40", "victoire par élimination",
			"0", "3", "0", "7", "12", "25"},
		{"2", "S0Individual", "S2FocusFire", "0", "300", "match nul : limite de tours atteinte",
			"4", "1", "11", "2", "12", "25"},
	}
	if lines := readCSV(t, game, summaries); !reflect.DeepEqual(lines, want) {
		t.Errorf("got\n%v\nwant\n%v", lines, want)
	}
}

// Made by Claude :
// With 3 armies, strategy, alive and hp get a third column.
func TestWriteCSVThreeArmies(t *testing.T) {
	game := config.Default()
	game.Strategies = []agents.ArmyStrategy{agents.S0Individual, agents.S1SharedIntel, agents.S2FocusFire}
	summaries := []GameSummary{{Seed: 1, Alive: []int{0, 0, 2}, HP: []int{0, 0, 5}}}
	lines := readCSV(t, game, summaries)
	header, line := lines[0], lines[1]
	if len(header) != 1+3+3+2*3+2 || len(line) != len(header) {
		t.Fatalf("%d columns in the header, %d in the line", len(header), len(line))
	}
	for name, value := range map[string]string{"strategy3": "S2FocusFire", "alive3": "2", "hp3": "5"} {
		i := slices.Index(header, name)
		if i < 0 {
			t.Errorf("no %s column in %v", name, header)
		} else if line[i] != value {
			t.Errorf("%s = %s, want %s", name, line[i], value)
		}
	}
}
