package vacuum

import (
	"fmt"

	"intelligent-agent-simulation/internal/domain"
)

type Environment struct {
	initialDirt map[string]bool
	dirt        map[string]bool
	connections map[string]map[domain.Direction]string
	startRoom   string
	currentRoom string
	stopped     bool
}

func NewEnvironment(
	dirt map[string]bool,
	connections map[string]map[domain.Direction]string,
	startRoom string,
) (*Environment, error) {
	if len(dirt) == 0 {
		return nil, fmt.Errorf("vacuum environment requires at least one room")
	}

	if _, exists := dirt[startRoom]; !exists {
		return nil, fmt.Errorf("start room %q does not exist", startRoom)
	}

	initial := copyDirt(dirt)
	rooms := make(map[string]bool, len(dirt))

	for room := range dirt {
		rooms[room] = true
	}

	links := make(map[string]map[domain.Direction]string)

	for room, directions := range connections {
		if !rooms[room] {
			return nil, fmt.Errorf("connection references unknown room %q", room)
		}

		links[room] = make(map[domain.Direction]string)

		for direction, destination := range directions {
			if direction != domain.DirectionLeft &&
				direction != domain.DirectionRight &&
				direction != domain.DirectionUp &&
				direction != domain.DirectionDown {
				return nil, fmt.Errorf("invalid direction %q", direction)
			}

			if !rooms[destination] {
				return nil, fmt.Errorf("room %q connects to unknown room %q", room, destination)
			}

			links[room][direction] = destination
		}
	}

	return &Environment{
		initialDirt: initial,
		dirt:        copyDirt(initial),
		connections: links,
		startRoom:   startRoom,
		currentRoom: startRoom,
	}, nil
}

func (e *Environment) Reset() (domain.Observation, error) {
	e.dirt = copyDirt(e.initialDirt)
	e.currentRoom = e.startRoom
	e.stopped = false

	return e.Observe(), nil
}

func (e *Environment) Observe() domain.Observation {
	return domain.Observation{
		Environment: domain.VacuumEnvironment,
		Vacuum: &domain.VacuumObservation{
			CurrentRoom: e.currentRoom,
			RoomDirt:    copyDirt(e.dirt),
			Connections: copyConnections(e.connections),
		},
	}
}

func (e *Environment) Apply(action domain.Action) (domain.Observation, error) {
	if e.stopped {
		return e.Observe(), fmt.Errorf("vacuum environment has stopped")
	}

	switch action.Type {
	case domain.ActionSuck:
		e.dirt[e.currentRoom] = false

	case domain.ActionMove:
		destination, exists := e.connections[e.currentRoom][action.Direction]
		if !exists {
			return e.Observe(), fmt.Errorf(
				"no room connected %s from room %q",
				action.Direction,
				e.currentRoom,
			)
		}
		e.currentRoom = destination

	case domain.ActionStop:
		e.stopped = true

	default:
		return e.Observe(), fmt.Errorf("unsupported vacuum action %q", action.Type)
	}

	return e.Observe(), nil
}

func (e *Environment) IsComplete() bool {
	if e.stopped {
		return true
	}

	for _, dirty := range e.dirt {
		if dirty {
			return false
		}
	}

	return true
}

func copyDirt(source map[string]bool) map[string]bool {
	result := make(map[string]bool, len(source))

	for room, dirty := range source {
		result[room] = dirty
	}

	return result
}

func copyConnections(source map[string]map[domain.Direction]string) map[string]map[domain.Direction]string {
	result := make(map[string]map[domain.Direction]string, len(source))
	for room, directions := range source {
		result[room] = make(map[domain.Direction]string, len(directions))
		for direction, destination := range directions {
			result[room][direction] = destination
		}
	}
	return result
}
