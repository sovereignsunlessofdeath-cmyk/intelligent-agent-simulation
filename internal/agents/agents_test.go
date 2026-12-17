package agents

import (
	"testing"

	"intelligent-agent-simulation/internal/domain"
)

func testObservation() domain.Observation {
	return domain.Observation{
		Environment: domain.VacuumEnvironment,
		Vacuum: &domain.VacuumObservation{
			CurrentRoom: "A",
			RoomDirt: map[string]bool{
				"A": false,
				"B": true,
			},
			Connections: map[string]map[domain.Direction]string{
				"A": {domain.DirectionRight: "B"},
				"B": {domain.DirectionLeft: "A"},
			},
		},
	}
}

func TestAgentArchitectures(t *testing.T) {
	agentList := []Agent{
		NewSimpleReflexAgent(),
		NewModelBasedAgent(),
		NewGoalBasedAgent(),
		NewUtilityBasedAgent(),
	}

	for _, agent := range agentList {
		t.Run(agent.Name(), func(t *testing.T) {
			agent.Perceive(testObservation())
			action := agent.Decide()
			if action.Type != domain.ActionMove {
				t.Fatalf("expected move action, got %v", action.Type)
			}
		})
	}
}

func TestSimpleReflexAgentSucksWhenCurrentRoomIsDirty(t *testing.T) {
	o := testObservation()
	o.Vacuum.RoomDirt["A"] = true

	agent := NewSimpleReflexAgent()
	agent.Perceive(o)

	if got := agent.Decide().Type; got != domain.ActionSuck {
		t.Fatalf("expected suck, got %v", got)
	}
}

func TestModelBasedAgentRemembersObservedDirt(t *testing.T) {
	agent := NewModelBasedAgent()
	agent.Perceive(testObservation())

	if !agent.knownDirt["B"] {
		t.Fatal("expected agent to remember that room B is dirty")
	}
	if !agent.visited["A"] {
		t.Fatal("expected agent to remember visiting room A")
	}
}

func TestLearningAgentUpdatesQValue(t *testing.T) {
	agent := NewLearningAgent(0.1, 0.9, 0)
	action := domain.Action{Type: domain.ActionSuck}

	agent.Learn(domain.Experience{
		State:     "A|A=false",
		Action:    action,
		Reward:    10,
		NextState: "A|A=false",
		Done:      true,
	})

	if got := agent.QValue("A|A=false", action); got <= 0 {
		t.Fatalf("expected positive Q-value, got %v", got)
	}
}

func TestLearningAgentRetainsKnowledgeOnReset(t *testing.T) {
	agent := NewLearningAgent(0.1, 0.9, 0)
	action := domain.Action{Type: domain.ActionSuck}

	agent.Learn(domain.Experience{
		State:  "state",
		Action: action,
		Reward: 5,
		Done:   true,
	})
	agent.Reset()

	if agent.QTableSize() != 1 {
		t.Fatal("expected Q-table to be retained after reset")
	}
}
