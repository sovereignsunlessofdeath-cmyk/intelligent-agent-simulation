package agents

import (
	"sort"

	"intelligent-agent-simulation/internal/domain"
)

var directionOrder = []domain.Direction{
	domain.DirectionRight,
	domain.DirectionDown,
	domain.DirectionLeft,
	domain.DirectionUp,
}

func sortedRooms(dirt map[string]bool) []string {
	rooms := make([]string, 0, len(dirt))
	for room := range dirt {
		rooms = append(rooms, room)
	}
	sort.Strings(rooms)
	return rooms
}

func allClean(observation domain.Observation) bool {
	if observation.Vacuum == nil {
		return true
	}
	for _, dirty := range observation.Vacuum.RoomDirt {
		if dirty {
			return false
		}
	}
	return true
}

func firstMoveTo(observation domain.Observation, target string) (domain.Action, bool) {
	if observation.Vacuum == nil {
		return domain.Action{}, false
	}

	current := observation.Vacuum.CurrentRoom
	if current == target {
		return domain.Action{Type: domain.ActionSuck}, true
	}

	type node struct {
		room      string
		firstMove domain.Direction
	}

	visited := map[string]bool{current: true}
	queue := []node{{room: current}}

	for len(queue) > 0 {
		currentNode := queue[0]
		queue = queue[1:]

		for _, direction := range directionOrder {
			destination, exists := observation.Vacuum.Connections[currentNode.room][direction]
			if !exists || visited[destination] {
				continue
			}

			first := currentNode.firstMove
			if first == "" {
				first = direction
			}

			if destination == target {
				return domain.Action{Type: domain.ActionMove, Direction: first}, true
			}

			visited[destination] = true
			queue = append(queue, node{
				room:      destination,
				firstMove: first,
			})
		}
	}

	return domain.Action{}, false
}

func nearestDirtyRoom(observation domain.Observation) (string, bool) {
	if observation.Vacuum == nil {
		return "", false
	}

	current := observation.Vacuum.CurrentRoom
	type candidate struct {
		room     string
		distance int
	}

	queue := []candidate{{room: current}}
	visited := map[string]bool{current: true}

	for len(queue) > 0 {
		item := queue[0]
		queue = queue[1:]

		if observation.Vacuum.RoomDirt[item.room] {
			return item.room, true
		}

		for _, direction := range directionOrder {
			next, exists := observation.Vacuum.Connections[item.room][direction]
			if !exists || visited[next] {
				continue
			}
			visited[next] = true
			queue = append(queue, candidate{
				room:     next,
				distance: item.distance + 1,
			})
		}
	}

	return "", false
}
