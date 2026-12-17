package simulation

import (
	"testing"

	"intelligent-agent-simulation/internal/domain"
	"intelligent-agent-simulation/internal/environment"
)

func TestRunBFSReachesDestination(t *testing.T) {
	env, err := environment.NewGridEnvironment(
		4, 4,
		domain.Position{X: 0, Y: 0},
		domain.Position{X: 3, Y: 3},
		[]domain.Position{
			{X: 1, Y: 0},
			{X: 1, Y: 1},
			{X: 1, Y: 2},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := RunBFS(env)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Successful {
		t.Fatalf("expected BFS to reach destination; result: %+v", result)
	}
	if len(result.Steps) != 6 {
		t.Fatalf("expected 6 movement steps, got %d", len(result.Steps))
	}
	if result.TotalReward != 95 {
		t.Fatalf("expected total reward 95, got %v", result.TotalReward)
	}
}

func TestRunDFSReachesDestination(t *testing.T) {
	env, err := environment.NewGridEnvironment(
		3, 3,
		domain.Position{X: 0, Y: 0},
		domain.Position{X: 2, Y: 2},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := RunDFS(env)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Successful {
		t.Fatalf("expected DFS to reach destination; result: %+v", result)
	}
	if len(result.Steps) == 0 {
		t.Fatal("expected DFS to execute at least one movement")
	}
}

func TestGridSearchRejectsWrongEnvironment(t *testing.T) {
	_, err := RunBFS(nil)
	if err == nil {
		t.Fatal("expected an error for a nil environment")
	}
}
