package agents

import "intelligent-agent-simulation/internal/domain"

// Agent is the common contract implemented by all five agent architectures.
type Agent interface {
	Name() string
	Perceive(observation domain.Observation)
	Decide() domain.Action
	Learn(experience domain.Experience)
	Reset()
}
