package terminal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"intelligent-agent-simulation/internal/application"
	"intelligent-agent-simulation/internal/domain"
)

func Run() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println()
	fmt.Println("==============================================")
	fmt.Println(" INTELLIGENT AGENT SIMULATION SYSTEM (IASS)")
	fmt.Println("==============================================")

	for {
		fmt.Println()
		fmt.Println("1. Vacuum Cleaner Agent Simulation")
		fmt.Println("2. Destination Search (BFS)")
		fmt.Println("3. Destination Search (DFS)")
		fmt.Println("0. Exit")
		fmt.Print("Select an option: ")

		choice := readLine(reader)
		switch choice {
		case "1":
			runVacuum(reader)
		case "2":
			runSearch("bfs")
		case "3":
			runSearch("dfs")
		case "0":
			fmt.Println("Exiting IASS. Goodbye.")
			return
		default:
			fmt.Println("Invalid option. Please choose 0, 1, 2, or 3.")
		}
	}
}

func runVacuum(reader *bufio.Reader) {
	fmt.Println()
	fmt.Println("Choose an agent architecture:")
	fmt.Println("1. Simple Reflex")
	fmt.Println("2. Model-Based Reflex")
	fmt.Println("3. Goal-Based")
	fmt.Println("4. Utility-Based")
	fmt.Println("5. Learning Agent (Q-Learning)")
	fmt.Print("Agent: ")

	choices := map[string]string{
		"1": "simple",
		"2": "model",
		"3": "goal",
		"4": "utility",
		"5": "learning",
	}
	agent, exists := choices[readLine(reader)]
	if !exists {
		fmt.Println("Invalid agent selection.")
		return
	}

	request := application.VacuumRequest{
		Agent:     agent,
		StartRoom: "A",
		MaxSteps:  100,
		Dirt: map[string]bool{
			"A": true,
			"B": true,
			"C": false,
		},
		Connections: map[string]map[domain.Direction]string{
			"A": {domain.DirectionRight: "B"},
			"B": {
				domain.DirectionLeft:  "A",
				domain.DirectionRight: "C",
			},
			"C": {domain.DirectionLeft: "B"},
		},
	}

	result, err := application.RunVacuum(request)
	if err != nil {
		fmt.Println("Simulation error:", err)
		return
	}
	printResult(result)
}

func runSearch(algorithm string) {
	request := application.SearchRequest{
		Width:  5,
		Height: 5,
		Start:  domain.Position{X: 0, Y: 0},
		Goal:   domain.Position{X: 4, Y: 4},
		Obstacles: []domain.Position{
			{X: 1, Y: 0},
			{X: 1, Y: 1},
			{X: 1, Y: 2},
		},
		Algorithm: algorithm,
	}

	result, err := application.RunSearch(request)
	if err != nil {
		fmt.Println("Search error:", err)
		return
	}
	printResult(result)
}

func printResult(result any) {
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Println("Could not format result:", err)
		return
	}
	fmt.Println(string(encoded))
}

func readLine(reader *bufio.Reader) string {
	value, _ := reader.ReadString('\n')
	return strings.TrimSpace(value)
}
