package environment

import (
	"fmt"

	"intelligent-agent-simulation/internal/domain"
)

type GridEnvironment struct {
	width     int
	height    int
	start     domain.Position
	goal      domain.Position
	position  domain.Position
	obstacles map[domain.Position]bool
}

func NewGridEnvironment(width, height int, start, goal domain.Position, obstacles []domain.Position) (*GridEnvironment, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("grid dimensions must be positive")
	}

	env := &GridEnvironment{
		width: width, height: height,
		start: start, goal: goal, position: start,
		obstacles: make(map[domain.Position]bool),
	}

	if !env.inBounds(start) || !env.inBounds(goal) {
		return nil, fmt.Errorf("start and goal must be inside the grid")
	}

	for _, obstacle := range obstacles {
		if !env.inBounds(obstacle) {
			return nil, fmt.Errorf("obstacle at (%d,%d) is outside the grid", obstacle.X, obstacle.Y)
		}
		if obstacle == start || obstacle == goal {
			return nil, fmt.Errorf("start or goal cannot be an obstacle")
		}
		env.obstacles[obstacle] = true
	}

	return env, nil
}

func (e *GridEnvironment) inBounds(p domain.Position) bool {
	return p.X >= 0 && p.X < e.width && p.Y >= 0 && p.Y < e.height
}

func (e *GridEnvironment) blocked(p domain.Position) bool {
	return !e.inBounds(p) || e.obstacles[p]
}

func (e *GridEnvironment) Reset() (domain.Observation, error) {
	e.position = e.start
	return e.Observe(), nil
}

func (e *GridEnvironment) Observe() domain.Observation {
	obstacles := make([]domain.Position, 0, len(e.obstacles))
	for p := range e.obstacles {
		obstacles = append(obstacles, p)
	}

	return domain.Observation{
		Environment: domain.GridEnvironment,
		Grid: &domain.GridObservation{
			Width: e.width, Height: e.height,
			Position: e.position, Start: e.start,
			Goal: e.goal, Obstacles: obstacles,
		},
	}
}

func (e *GridEnvironment) Apply(action domain.Action) (domain.Observation, error) {
	if e.IsComplete() {
		return e.Observe(), fmt.Errorf("goal already reached")
	}
	if action.Type == domain.ActionStop {
		return e.Observe(), nil
	}
	if action.Type != domain.ActionMove {
		return e.Observe(), fmt.Errorf("unsupported grid action: %s", action.Type)
	}

	next := e.position
	switch action.Direction {
	case domain.DirectionUp:
		next.Y--
	case domain.DirectionDown:
		next.Y++
	case domain.DirectionLeft:
		next.X--
	case domain.DirectionRight:
		next.X++
	default:
		return e.Observe(), fmt.Errorf("invalid direction: %s", action.Direction)
	}

	if e.blocked(next) {
		return e.Observe(), fmt.Errorf("movement blocked at (%d,%d)", next.X, next.Y)
	}

	e.position = next
	return e.Observe(), nil
}

func (e *GridEnvironment) IsComplete() bool {
	return e.position == e.goal
}
