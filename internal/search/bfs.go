package search

import "intelligent-agent-simulation/internal/domain"

// BFS finds a shortest path in an unweighted grid.
// The returned path includes both the start and goal positions.
func BFS(grid domain.GridObservation) ([]domain.Position, bool) {
	if grid.Width <= 0 || grid.Height <= 0 {
		return nil, false
	}

	blocked := obstacleSet(grid)
	if !validPosition(grid.Start, grid, blocked) ||
		!validPosition(grid.Goal, grid, blocked) {
		return nil, false
	}
	if grid.Start == grid.Goal {
		return []domain.Position{grid.Start}, true
	}

	queue := []domain.Position{grid.Start}
	visited := map[domain.Position]bool{grid.Start: true}
	parent := make(map[domain.Position]domain.Position)

	for head := 0; head < len(queue); head++ {
		current := queue[head]

		for _, direction := range directions {
			next := nextPosition(current, direction)
			if !validPosition(next, grid, blocked) || visited[next] {
				continue
			}

			visited[next] = true
			parent[next] = current

			if next == grid.Goal {
				return reconstructPath(parent, grid.Start, grid.Goal), true
			}
			queue = append(queue, next)
		}
	}

	return nil, false
}
