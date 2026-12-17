package search

import "intelligent-agent-simulation/internal/domain"

var directions = []domain.Direction{
	domain.DirectionRight,
	domain.DirectionDown,
	domain.DirectionLeft,
	domain.DirectionUp,
}

func validPosition(p domain.Position, grid domain.GridObservation, blocked map[domain.Position]bool) bool {
	return p.X >= 0 && p.X < grid.Width &&
		p.Y >= 0 && p.Y < grid.Height &&
		!blocked[p]
}

func nextPosition(p domain.Position, direction domain.Direction) domain.Position {
	switch direction {
	case domain.DirectionUp:
		p.Y--
	case domain.DirectionDown:
		p.Y++
	case domain.DirectionLeft:
		p.X--
	case domain.DirectionRight:
		p.X++
	}
	return p
}

func obstacleSet(grid domain.GridObservation) map[domain.Position]bool {
	blocked := make(map[domain.Position]bool, len(grid.Obstacles))
	for _, p := range grid.Obstacles {
		blocked[p] = true
	}
	return blocked
}

func reconstructPath(parent map[domain.Position]domain.Position, start, goal domain.Position) []domain.Position {
	path := []domain.Position{goal}
	for current := goal; current != start; {
		previous, ok := parent[current]
		if !ok {
			return nil
		}
		path = append(path, previous)
		current = previous
	}

	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}
	return path
}
