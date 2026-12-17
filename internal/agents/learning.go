package agents

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	"intelligent-agent-simulation/internal/domain"
)

// LearningAgent uses tabular Q-Learning to improve action selection.
type LearningAgent struct {
	observation domain.Observation
	qTable      map[string]map[string]float64
	alpha       float64
	gamma       float64
	epsilon     float64
	random      *rand.Rand
}

func NewLearningAgent(alpha, gamma, epsilon float64) *LearningAgent {
	if alpha <= 0 || alpha > 1 {
		alpha = 0.1
	}
	if gamma < 0 || gamma > 1 {
		gamma = 0.9
	}
	if epsilon < 0 || epsilon > 1 {
		epsilon = 0.2
	}

	return &LearningAgent{
		qTable:  make(map[string]map[string]float64),
		alpha:   alpha,
		gamma:   gamma,
		epsilon: epsilon,
		random:  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (a *LearningAgent) Name() string {
	return "Learning Agent (Q-Learning)"
}

func (a *LearningAgent) Perceive(observation domain.Observation) {
	a.observation = observation
}

func (a *LearningAgent) Decide() domain.Action {
	if a.observation.Vacuum == nil || allClean(a.observation) {
		return domain.Action{Type: domain.ActionStop}
	}

	actions := a.availableActions()
	if len(actions) == 0 {
		return domain.Action{Type: domain.ActionStop}
	}

	if a.random.Float64() < a.epsilon {
		return actions[a.random.Intn(len(actions))]
	}

	state := StateKey(a.observation)
	bestAction := actions[0]
	bestValue := a.QValue(state, bestAction)

	for _, action := range actions[1:] {
		value := a.QValue(state, action)
		if value > bestValue {
			bestValue = value
			bestAction = action
		}
	}

	return bestAction
}

func (a *LearningAgent) Learn(experience domain.Experience) {
	if a.qTable[experience.State] == nil {
		a.qTable[experience.State] = make(map[string]float64)
	}

	actionKey := ActionKey(experience.Action)
	oldValue := a.qTable[experience.State][actionKey]

	bestNextValue := 0.0
	if !experience.Done {
		for _, value := range a.qTable[experience.NextState] {
			if value > bestNextValue {
				bestNextValue = value
			}
		}
	}

	target := experience.Reward
	if !experience.Done {
		target += a.gamma * bestNextValue
	}

	a.qTable[experience.State][actionKey] =
		oldValue + a.alpha*(target-oldValue)
}

func (a *LearningAgent) Reset() {
	a.observation = domain.Observation{}
}

func (a *LearningAgent) availableActions() []domain.Action {
	vacuum := a.observation.Vacuum
	if vacuum == nil {
		return nil
	}

	actions := make([]domain.Action, 0, 5)

	if vacuum.RoomDirt[vacuum.CurrentRoom] {
		actions = append(actions, domain.Action{Type: domain.ActionSuck})
	}

	for _, direction := range directionOrder {
		if _, exists := vacuum.Connections[vacuum.CurrentRoom][direction]; exists {
			actions = append(actions, domain.Action{
				Type:      domain.ActionMove,
				Direction: direction,
			})
		}
	}

	actions = append(actions, domain.Action{Type: domain.ActionStop})
	return actions
}

func (a *LearningAgent) QValue(state string, action domain.Action) float64 {
	return a.qTable[state][ActionKey(action)]
}

func (a *LearningAgent) SetExplorationRate(epsilon float64) {
	if epsilon >= 0 && epsilon <= 1 {
		a.epsilon = epsilon
	}
}

func (a *LearningAgent) QTableSize() int {
	return len(a.qTable)
}

func ActionKey(action domain.Action) string {
	return fmt.Sprintf("%s:%s", action.Type, action.Direction)
}

// StateKey creates a stable representation of the vacuum state.
func StateKey(observation domain.Observation) string {
	if observation.Vacuum == nil {
		return "invalid"
	}

	rooms := make([]string, 0, len(observation.Vacuum.RoomDirt))
	for room := range observation.Vacuum.RoomDirt {
		rooms = append(rooms, room)
	}
	sort.Strings(rooms)

	var builder strings.Builder
	builder.WriteString(observation.Vacuum.CurrentRoom)

	for _, room := range rooms {
		fmt.Fprintf(&builder, "|%s=%t", room, observation.Vacuum.RoomDirt[room])
	}

	return builder.String()
}
