package vacuum

import (
	"testing"

	"intelligent-agent-simulation/internal/domain"
)

func newTestEnvironment(t *testing.T) *Environment {
	t.Helper()

	env, err := NewEnvironment(
		map[string]bool{
			"A": true,
			"B": true,
		},
		map[string]map[domain.Direction]string{
			"A": {domain.DirectionRight: "B"},
			"B": {domain.DirectionLeft: "A"},
		},
		"A",
	)
	if err != nil {
		t.Fatalf("NewEnvironment() error = %v", err)
	}

	return env
}

func TestVacuumEnvironmentCleaning(t *testing.T) {
	env := newTestEnvironment(t)

	_, err := env.Apply(domain.Action{Type: domain.ActionSuck})
	if err != nil {
		t.Fatalf("Apply(suck) error = %v", err)
	}

	observation := env.Observe()

	if observation.Vacuum.RoomDirt["A"] {
		t.Fatal("room A should be clean")
	}

	if !observation.Vacuum.RoomDirt["B"] {
		t.Fatal("room B should remain dirty")
	}
}

func TestVacuumEnvironmentMovement(t *testing.T) {
	env := newTestEnvironment(t)

	observation, err := env.Apply(domain.Action{
		Type:      domain.ActionMove,
		Direction: domain.DirectionRight,
	})
	if err != nil {
		t.Fatalf("Apply(move) error = %v", err)
	}

	if observation.Vacuum.CurrentRoom != "B" {
		t.Fatalf("current room = %q, want B", observation.Vacuum.CurrentRoom)
	}
}

func TestVacuumEnvironmentCompletion(t *testing.T) {
	env := newTestEnvironment(t)

	if env.IsComplete() {
		t.Fatal("environment should not be complete while rooms are dirty")
	}

	_, _ = env.Apply(domain.Action{Type: domain.ActionSuck})
	_, err := env.Apply(domain.Action{
		Type:      domain.ActionMove,
		Direction: domain.DirectionRight,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = env.Apply(domain.Action{Type: domain.ActionSuck})
	if err != nil {
		t.Fatal(err)
	}

	if !env.IsComplete() {
		t.Fatal("environment should be complete after all rooms are clean")
	}
}

func TestVacuumEnvironmentReset(t *testing.T) {
	env := newTestEnvironment(t)

	_, _ = env.Apply(domain.Action{Type: domain.ActionSuck})
	_, _ = env.Apply(domain.Action{
		Type:      domain.ActionMove,
		Direction: domain.DirectionRight,
	})

	observation, err := env.Reset()
	if err != nil {
		t.Fatalf("Reset() error = %v", err)
	}

	if observation.Vacuum.CurrentRoom != "A" {
		t.Fatalf("current room after reset = %q, want A", observation.Vacuum.CurrentRoom)
	}

	if !observation.Vacuum.RoomDirt["A"] || !observation.Vacuum.RoomDirt["B"] {
		t.Fatal("both rooms should be dirty after reset")
	}
}

func TestVacuumEnvironmentRejectsInvalidMovement(t *testing.T) {
	env := newTestEnvironment(t)

	_, err := env.Apply(domain.Action{
		Type:      domain.ActionMove,
		Direction: domain.DirectionUp,
	})

	if err == nil {
		t.Fatal("expected error when moving in an unavailable direction")
	}
}
