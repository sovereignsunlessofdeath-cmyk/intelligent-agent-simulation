package agents

import "intelligent-agent-simulation/internal/domain"

type ModelBasedAgent struct {
	observation domain.Observation
	knownDirt   map[string]bool
	visited     map[string]bool
}

func NewModelBasedAgent() *ModelBasedAgent {
	return &ModelBasedAgent{
		knownDirt: make(map[string]bool),
		visited:   make(map[string]bool),
	}
}

func (a *ModelBasedAgent) Name() string { return "Model-Based Reflex Agent" }

func (a *ModelBasedAgent) Perceive(o domain.Observation) {
	a.observation = o
	if o.Vacuum == nil {
		return
	}
	for room, dirty := range o.Vacuum.RoomDirt {
		a.knownDirt[room] = dirty
	}
	a.visited[o.Vacuum.CurrentRoom] = true
}

func (a *ModelBasedAgent) modelObservation() domain.Observation {
	o := a.observation
	if o.Vacuum == nil {
		return o
	}
	v := *o.Vacuum
	v.RoomDirt = make(map[string]bool, len(a.knownDirt))
	for room, dirty := range a.knownDirt {
		v.RoomDirt[room] = dirty
	}
	o.Vacuum = &v
	return o
}

func (a *ModelBasedAgent) Decide() domain.Action {
	o := a.modelObservation()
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

func (a *ModelBasedAgent) Learn(domain.Experience) {}

func (a *ModelBasedAgent) Reset() {
	a.observation = domain.Observation{}
	a.knownDirt = make(map[string]bool)
	a.visited = make(map[string]bool)
}
