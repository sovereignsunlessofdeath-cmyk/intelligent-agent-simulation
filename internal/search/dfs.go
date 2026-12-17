package search

import "intelligent-agent-simulation/internal/domain"

// DFS finds a valid path using depth-first traversal.
// Unlike BFS, it does not guarantee the shortest path.
func DFS(grid domain.GridObservation) ([]domain.Position, bool) {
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

	stack := []domain.Position{grid.Start}
	visited := map[domain.Position]bool{grid.Start: true}
	parent := make(map[domain.Position]domain.Position)

	for len(stack) > 0 {
		last := len(stack) - 1
		current := stack[last]
		stack = stack[:last]

		if current == grid.Goal {
			return reconstructPath(parent, grid.Start, grid.Goal), true
		}

		// Reverse insertion preserves the same direction priority as BFS.
		for i := len(directions) - 1; i >= 0; i-- {
			next := nextPosition(current, directions[i])
			if !validPosition(next, grid, blocked) || visited[next] {
				continue
			}

			visited[next] = true
			parent[next] = current
			stack = append(stack, next)
		}
	}

	return nil, false
}
