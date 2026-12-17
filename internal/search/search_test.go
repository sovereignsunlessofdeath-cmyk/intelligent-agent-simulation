package search

import (
	"testing"

	"intelligent-agent-simulation/internal/domain"
)

func testGrid() domain.GridObservation {
	return domain.GridObservation{
		Width: 4, Height: 4,
		Start: domain.Position{X: 0, Y: 0},
		Goal:  domain.Position{X: 3, Y: 3},
		Obstacles: []domain.Position{
			{X: 1, Y: 0},
			{X: 1, Y: 1},
			{X: 1, Y: 2},
		},
	}
}

func TestBFSFindsShortestPath(t *testing.T) {
	grid := testGrid()
	path, found := BFS(grid)
	if !found {
		t.Fatal("expected BFS to find a path")
	}
	if path[0] != grid.Start || path[len(path)-1] != grid.Goal {
		t.Fatalf("path endpoints are incorrect: %+v", path)
	}
	if len(path)-1 != 6 {
		t.Fatalf("expected shortest path length 6, got %d", len(path)-1)
	}
}

func TestDFSFindsValidPath(t *testing.T) {
	grid := testGrid()
	path, found := DFS(grid)
	if !found {
		t.Fatal("expected DFS to find a path")
	}
	assertValidPath(t, grid, path)
}

func TestSearchReturnsNoPathWhenBlocked(t *testing.T) {
	grid := domain.GridObservation{
		Width: 3, Height: 3,
		Start: domain.Position{X: 0, Y: 0},
		Goal:  domain.Position{X: 2, Y: 2},
		Obstacles: []domain.Position{
			{X: 1, Y: 0},
			{X: 0, Y: 1},
		},
	}

	if path, found := BFS(grid); found || path != nil {
		t.Fatalf("BFS should not find a path: %+v", path)
	}
	if path, found := DFS(grid); found || path != nil {
		t.Fatalf("DFS should not find a path: %+v", path)
	}
}

func TestSearchWhenStartEqualsGoal(t *testing.T) {
	grid := domain.GridObservation{
		Width: 2, Height: 2,
		Start: domain.Position{X: 1, Y: 1},
		Goal:  domain.Position{X: 1, Y: 1},
	}

	for name, algorithm := range map[string]func(domain.GridObservation) ([]domain.Position, bool){
		"BFS": BFS, "DFS": DFS,
	} {
		path, found := algorithm(grid)
		if !found || len(path) != 1 || path[0] != grid.Start {
			t.Errorf("%s failed for identical start and goal", name)
		}
	}
}

func assertValidPath(t *testing.T, grid domain.GridObservation, path []domain.Position) {
	t.Helper()
	blocked := obstacleSet(grid)

	for i, position := range path {
		if !validPosition(position, grid, blocked) {
			t.Fatalf("path contains invalid position: %+v", position)
		}
		if i == 0 {
			continue
		}
		distance := abs(path[i].X-path[i-1].X) + abs(path[i].Y-path[i-1].Y)
		if distance != 1 {
			t.Fatalf("non-adjacent path positions: %+v and %+v", path[i-1], path[i])
		}
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
