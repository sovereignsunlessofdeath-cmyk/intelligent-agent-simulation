package environment

import "intelligent-agent-simulation/internal/domain"

// Environment defines the operations shared by simulation environments.
type Environment interface {
	Reset() (domain.Observation, error)
	Observe() domain.Observation
	Apply(action domain.Action) (domain.Observation, error)
	IsComplete() bool
}
