package agents

import "intelligent-agent-simulation/internal/domain"

type SimpleReflexAgent struct {
	observation domain.Observation
}

func NewSimpleReflexAgent() *SimpleReflexAgent {
	return &SimpleReflexAgent{}
}

func (a *SimpleReflexAgent) Name() string { return "Simple Reflex Agent" }

func (a *SimpleReflexAgent) Perceive(o domain.Observation) {
	a.observation = o
}

func (a *SimpleReflexAgent) Decide() domain.Action {
	v := a.observation.Vacuum
	if v == nil || allClean(a.observation) {
		return domain.Action{Type: domain.ActionStop}
	}
	if v.RoomDirt[v.CurrentRoom] {
		return domain.Action{Type: domain.ActionSuck}
	}
	for _, direction := range directionOrder {
		if _, ok := v.Connections[v.CurrentRoom][direction]; ok {
			return domain.Action{Type: domain.ActionMove, Direction: direction}
		}
	}
	return domain.Action{Type: domain.ActionStop}
}

func (a *SimpleReflexAgent) Learn(domain.Experience) {}
func (a *SimpleReflexAgent) Reset() {
	a.observation = domain.Observation{}
}
