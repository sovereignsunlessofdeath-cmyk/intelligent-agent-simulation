package application

import (
	"fmt"
	"strings"

	"intelligent-agent-simulation/internal/agents"
	"intelligent-agent-simulation/internal/domain"
	"intelligent-agent-simulation/internal/environment"
	"intelligent-agent-simulation/internal/simulation"
	"intelligent-agent-simulation/internal/vacuum"
)

type VacuumRequest struct {
	Dirt        map[string]bool                        `json:"dirt"`
	Connections map[string]map[domain.Direction]string `json:"connections"`
	StartRoom   string                                 `json:"start_room"`
	Agent       string                                 `json:"agent"`
	MaxSteps    int                                    `json:"max_steps"`
}

type SearchRequest struct {
	Width     int               `json:"width"`
	Height    int               `json:"height"`
	Start     domain.Position   `json:"start"`
	Goal      domain.Position   `json:"goal"`
	Obstacles []domain.Position `json:"obstacles"`
	Algorithm string            `json:"algorithm"`
}

func NewAgent(name string) (agents.Agent, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "simple", "simple reflex", "simple-reflex":
		return agents.NewSimpleReflexAgent(), nil
	case "model", "model-based", "model based":
		return agents.NewModelBasedAgent(), nil
	case "goal", "goal-based", "goal based":
		return agents.NewGoalBasedAgent(), nil
	case "utility", "utility-based", "utility based":
		return agents.NewUtilityBasedAgent(), nil
	case "learning", "q-learning", "learning agent":
		return agents.NewLearningAgent(0.1, 0.9, 0.2), nil
	default:
		return nil, fmt.Errorf("unknown agent %q; choose simple, model, goal, utility, or learning", name)
	}
}

func RunVacuum(request VacuumRequest) (simulation.Result, error) {
	agent, err := NewAgent(request.Agent)
	if err != nil {
		return simulation.Result{}, err
	}

	env, err := vacuum.NewEnvironment(request.Dirt, request.Connections, request.StartRoom)
	if err != nil {
		return simulation.Result{}, err
	}

	return simulation.RunVacuum(env, agent, request.MaxSteps)
}

func RunSearch(request SearchRequest) (simulation.Result, error) {
	env, err := environment.NewGridEnvironment(
		request.Width,
		request.Height,
		request.Start,
		request.Goal,
		request.Obstacles,
	)
	if err != nil {
		return simulation.Result{}, err
	}

	switch strings.ToLower(strings.TrimSpace(request.Algorithm)) {
	case "bfs", "breadth-first":
		return simulation.RunBFS(env)
	case "dfs", "depth-first":
		return simulation.RunDFS(env)
	default:
		return simulation.Result{}, fmt.Errorf("unknown search algorithm %q; choose bfs or dfs", request.Algorithm)
	}
}
