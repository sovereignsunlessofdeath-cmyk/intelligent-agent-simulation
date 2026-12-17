package agents

import "intelligent-agent-simulation/internal/domain"

type GoalBasedAgent struct {
	observation domain.Observation
}

func NewGoalBasedAgent() *GoalBasedAgent {
	return &GoalBasedAgent{}
}

func (a *GoalBasedAgent) Name() string { return "Goal-Based Agent" }

func (a *GoalBasedAgent) Perceive(o domain.Observation) {
	a.observation = o
}

func (a *GoalBasedAgent) Decide() domain.Action {
	o := a.observation
	if o.Vacuum == nil || allClean(o) {
		return domain.Action{Type: domain.ActionStop}
	}
	if o.Vacuum.RoomDirt[o.Vacuum.CurrentRoom] {
		return domain.Action{Type: domain.ActionSuck}
	}
	target, found := nearestDirtyRoom(o)
	if !found {
		return domain.Action{Type: domain.ActionStop}
	}
	action, ok := firstMoveTo(o, target)
	if !ok {
		return domain.Action{Type: domain.ActionStop}
	}
	return action
}

func (a *GoalBasedAgent) Learn(domain.Experience) {}
func (a *GoalBasedAgent) Reset() {
	a.observation = domain.Observation{}
}
