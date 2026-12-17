# IASS — SYSTEM ARCHITECTURE

**Project:** Intelligent Agent Simulation System  
**Version:** 1.0

## 1. Architectural Overview

IASS uses a modular, layered architecture built with Golang.

The architecture separates presentation, application coordination, agent decision-making, environmental interactions and simulation evaluation.

The terminal interface and browser dashboard share the same simulation engine.

## 2. Architectural Layers

### 2.1 Presentation Layer
Responsible for user interaction.

Components:
- Terminal interface.
- Browser dashboard.
- Simulation visualisation.
- User controls.

### 2.2 Application Layer
Coordinates system operations.

Responsibilities:
- Simulation initialisation.
- Agent selection.
- Environment configuration.
- Simulation control.
- Result delivery.

### 2.3 Agent Layer
Implements the five intelligent agent architectures:

- Simple Reflex Agent.
- Model-Based Reflex Agent.
- Goal-Based Agent.
- Utility-Based Agent.
- Learning Agent.

### 2.4 Environment Layer
Manages simulated environments.

Components:
- Vacuum cleaner environment.
- Grid-based environment.
- Room states.
- Agent positions.
- Obstacles and movement rules.

### 2.5 Simulation Layer
Coordinates the interaction between agents and environments.

Responsibilities:
- Perception.
- Decision-making coordination.
- Action execution.
- State updates.
- Simulation lifecycle management.

### 2.6 Evaluation Layer
Measures agent performance.

Metrics include:
- Actions performed.
- Movements.
- Cleaning operations.
- Nodes explored.
- Path length.
- Rewards.
- Completion status.

## 3. System Interaction

The general interaction flow is:

1. User selects a simulation.
2. Application validates the configuration.
3. Simulation engine initialises the environment.
4. Selected agent receives an observation.
5. Agent evaluates the observation.
6. Agent selects an action.
7. Environment executes the action.
8. Simulation state is updated.
9. Evaluation engine records the outcome.
10. Process repeats until termination.

## 4. Architectural Principles

- Separation of concerns.
- Modular implementation.
- Reusable interfaces.
- Single authoritative simulation state.
- Independent agent implementations.
- Testable components.
- Clear error handling.
- Extensible architecture.

## 5. Communication

The terminal interface communicates with the application layer directly.

The browser interface communicates with the Go backend through HTTP and JSON APIs.

Both interfaces use the same simulation engine.

## 6. State Management

Simulation state is maintained in memory during the initial release.

Each simulation maintains its own:
- Environment state.
- Agent state.
- Execution status.
- Action history.
- Performance metrics.

Shared state must be protected against concurrent access.

## 7. Future Extensions

The architecture may accommodate:
- Persistent database storage.
- Additional search algorithms.
- Multiple interacting agents.
- Advanced reinforcement learning.
- Real-time browser communication.
- More complex environments.