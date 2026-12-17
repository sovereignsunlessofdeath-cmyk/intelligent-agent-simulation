package environment

import (
	"testing"

	"intelligent-agent-simulation/internal/domain"
)

func TestGridEnvironmentMovement(t *testing.T) {
	env, err := NewGridEnvironment(4, 4,
		domain.Position{X: 0, Y: 0},
		domain.Position{X: 3, Y: 3},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	observation, err := env.Apply(domain.Action{
		Type: domain.ActionMove, Direction: domain.DirectionRight,
	})
	if err != nil {
		t.Fatal(err)
	}
	if observation.Grid.Position != (domain.Position{X: 1, Y: 0}) {
		t.Fatalf("unexpected position: %+v", observation.Grid.Position)
	}
}

func TestGridEnvironmentRejectsObstacle(t *testing.T) {
	env, err := NewGridEnvironment(3, 3,
		domain.Position{X: 0, Y: 0},
		domain.Position{X: 2, Y: 2},
		[]domain.Position{{X: 1, Y: 0}},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = env.Apply(domain.Action{
		Type: domain.ActionMove, Direction: domain.DirectionRight,
	})
	if err == nil {
		t.Fatal("expected movement into obstacle to fail")
	}
}

func TestGridEnvironmentReset(t *testing.T) {
	start := domain.Position{X: 0, Y: 0}
	env, err := NewGridEnvironment(3, 3, start,
		domain.Position{X: 2, Y: 2}, nil)
	if err != nil {
		t.Fatal(err)
	}

	_, err = env.Apply(domain.Action{Type: domain.ActionMove, Direction: domain.DirectionRight})
	if err != nil {
		t.Fatal(err)
	}

	observation, err := env.Reset()
	if err != nil {
		t.Fatal(err)
	}
	if observation.Grid.Position != start {
		t.Fatalf("reset position = %+v, want %+v", observation.Grid.Position, start)
	}
}

func TestGridEnvironmentValidation(t *testing.T) {
	_, err := NewGridEnvironment(0, 3,
		domain.Position{}, domain.Position{X: 0, Y: 2}, nil)
	if err == nil {
		t.Fatal("expected invalid grid dimensions to fail")
	}
}
