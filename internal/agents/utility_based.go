package agents

import "intelligent-agent-simulation/internal/domain"

type UtilityBasedAgent struct {
	observation domain.Observation
}

func NewUtilityBasedAgent() *UtilityBasedAgent {
	return &UtilityBasedAgent{}
}

func (a *UtilityBasedAgent) Name() string { return "Utility-Based Agent" }

func (a *UtilityBasedAgent) Perceive(o domain.Observation) {
	a.observation = o
}

func (a *UtilityBasedAgent) Decide() domain.Action {
	o := a.observation
	if o.Vacuum == nil || allClean(o) {
		return domain.Action{Type: domain.ActionStop}
	}

	v := o.Vacuum
	if v.RoomDirt[v.CurrentRoom] {
		return domain.Action{Type: domain.ActionSuck}
	}

	// Evaluate available moves by how close they bring the agent
	// to a dirty room. Prefer a move directly into a dirty room.
	bestUtility := -1.0
	var bestAction domain.Action

	for _, direction := range directionOrder {
		nextRoom, exists := v.Connections[v.CurrentRoom][direction]
		if !exists {
			continue
		}

		utility := 0.0
		if v.RoomDirt[nextRoom] {
			utility = 100.0
		} else {
			nextObservation := o
			nextVacuum := *v
			nextVacuum.CurrentRoom = nextRoom
			nextObservation.Vacuum = &nextVacuum

			if _, found := nearestDirtyRoom(nextObservation); found {
				utility = 10.0
			}
		}

		if utility > bestUtility {
			bestUtility = utility
			bestAction = domain.Action{
				Type:      domain.ActionMove,
				Direction: direction,
			}
		}
	}

	if bestUtility < 0 {
		return domain.Action{Type: domain.ActionStop}
	}
	return bestAction
}

func (a *UtilityBasedAgent) Learn(domain.Experience) {}
func (a *UtilityBasedAgent) Reset() {
	a.observation = domain.Observation{}
}
