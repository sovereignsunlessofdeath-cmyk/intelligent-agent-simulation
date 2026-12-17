package simulation

import (
	"fmt"

	"intelligent-agent-simulation/internal/agents"
	"intelligent-agent-simulation/internal/domain"
	"intelligent-agent-simulation/internal/environment"
	"intelligent-agent-simulation/internal/search"
)

type StepResult struct {
	Number      int                `json:"number"`
	Action      domain.Action      `json:"action"`
	Observation domain.Observation `json:"observation"`
	Reward      float64            `json:"reward"`
}

type Result struct {
	AgentName   string       `json:"agent_name"`
	Environment string       `json:"environment"`
	Algorithm   string       `json:"algorithm,omitempty"`
	Steps       []StepResult `json:"steps"`
	TotalReward float64      `json:"total_reward"`
	Completed   bool         `json:"completed"`
	Successful  bool         `json:"successful"`
	Message     string       `json:"message,omitempty"`
}

func RunVacuum(env environment.Environment, agent agents.Agent, maxSteps int) (Result, error) {
	if env == nil || agent == nil {
		return Result{}, fmt.Errorf("environment and agent are required")
	}
	if maxSteps <= 0 {
		maxSteps = 100
	}

	result := Result{
		AgentName:   agent.Name(),
		Environment: string(domain.VacuumEnvironment),
		Steps:       make([]StepResult, 0),
	}

	agent.Reset()
	observation, err := env.Reset()
	if err != nil {
		return result, fmt.Errorf("reset vacuum environment: %w", err)
	}
	if observation.Vacuum == nil {
		return result, fmt.Errorf("provided environment is not a vacuum environment")
	}

	for step := 1; step <= maxSteps && !env.IsComplete(); step++ {
		agent.Perceive(observation)
		state := agents.StateKey(observation)
		action := agent.Decide()

		beforeDirty := observation.Vacuum.RoomDirt[observation.Vacuum.CurrentRoom]
		next, applyErr := env.Apply(action)
		if applyErr != nil {
			return result, fmt.Errorf("apply action at step %d: %w", step, applyErr)
		}

		reward := vacuumReward(action, beforeDirty, next)
		done := env.IsComplete()
		experience := domain.Experience{
			State:     state,
			Action:    action,
			Reward:    reward,
			NextState: agents.StateKey(next),
			Done:      done,
		}
		agent.Learn(experience)

		result.Steps = append(result.Steps, StepResult{
			Number:      step,
			Action:      action,
			Observation: next,
			Reward:      reward,
		})
		result.TotalReward += reward
		observation = next

		if action.Type == domain.ActionStop {
			result.Message = "Agent chose to stop."
			break
		}
	}

	result.Completed = env.IsComplete()
	result.Successful = result.Completed && vacuumIsClean(observation)
	if result.Successful {
		result.Message = "All rooms are clean."
	} else if result.Message == "" && len(result.Steps) >= maxSteps {
		result.Message = "Maximum step limit reached."
	} else if !result.Completed {
		result.Message = "Simulation ended before all rooms were cleaned."
	}
	return result, nil
}

func vacuumReward(action domain.Action, wasDirty bool, next domain.Observation) float64 {
	switch action.Type {
	case domain.ActionSuck:
		if wasDirty {
			return 10
		}
		return -2
	case domain.ActionMove:
		return -1
	case domain.ActionStop:
		if vacuumIsClean(next) {
			return 20
		}
		return -10
	default:
		return -1
	}
}

func vacuumIsClean(observation domain.Observation) bool {
	if observation.Vacuum == nil {
		return false
	}
	for _, dirty := range observation.Vacuum.RoomDirt {
		if dirty {
			return false
		}
	}
	return true
}

func RunBFS(env environment.Environment) (Result, error) {
	return runGridSearch(env, "BFS", search.BFS)
}

func RunDFS(env environment.Environment) (Result, error) {
	return runGridSearch(env, "DFS", search.DFS)
}

type pathFinder func(domain.GridObservation) ([]domain.Position, bool)

func runGridSearch(env environment.Environment, algorithm string, findPath pathFinder) (Result, error) {
	if env == nil {
		return Result{}, fmt.Errorf("environment is required")
	}

	result := Result{
		AgentName:   algorithm + " Search",
		Environment: string(domain.GridEnvironment),
		Algorithm:   algorithm,
		Steps:       make([]StepResult, 0),
	}

	observation, err := env.Reset()
	if err != nil {
		return result, fmt.Errorf("reset grid environment: %w", err)
	}
	if observation.Grid == nil {
		return result, fmt.Errorf("provided environment is not a grid environment")
	}

	path, found := findPath(*observation.Grid)
	if !found {
		result.Message = "No path to the destination was found."
		return result, nil
	}
	if len(path) == 0 {
		result.Message = "Search returned an empty path."
		return result, nil
	}

	for i := 1; i < len(path); i++ {
		action, directionErr := movementBetween(path[i-1], path[i])
		if directionErr != nil {
			return result, directionErr
		}

		next, applyErr := env.Apply(action)
		if applyErr != nil {
			return result, fmt.Errorf("execute search path at step %d: %w", i, applyErr)
		}

		reward := -1.0
		if env.IsComplete() {
			reward = 100
		}
		result.Steps = append(result.Steps, StepResult{
			Number:      i,
			Action:      action,
			Observation: next,
			Reward:      reward,
		})
		result.TotalReward += reward
		observation = next
	}

	result.Completed = env.IsComplete()
	result.Successful = result.Completed
	if result.Successful {
		result.Message = "Destination reached."
	} else {
		result.Message = "Search path execution did not reach the destination."
	}
	return result, nil
}

func movementBetween(from, to domain.Position) (domain.Action, error) {
	switch {
	case to.X == from.X && to.Y == from.Y-1:
		return domain.Action{Type: domain.ActionMove, Direction: domain.DirectionUp}, nil
	case to.X == from.X && to.Y == from.Y+1:
		return domain.Action{Type: domain.ActionMove, Direction: domain.DirectionDown}, nil
	case to.X == from.X-1 && to.Y == from.Y:
		return domain.Action{Type: domain.ActionMove, Direction: domain.DirectionLeft}, nil
	case to.X == from.X+1 && to.Y == from.Y:
		return domain.Action{Type: domain.ActionMove, Direction: domain.DirectionRight}, nil
	default:
		return domain.Action{}, fmt.Errorf(
			"search path contains non-adjacent positions: (%d,%d) to (%d,%d)",
			from.X, from.Y, to.X, to.Y,
		)
	}
}
