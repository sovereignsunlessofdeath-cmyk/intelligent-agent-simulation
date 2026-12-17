# Technical Requirements Document (TRD)
## Intelligent Agent Simulation System (IASS)
Version: 1.0

## 1. Technology Stack

| Component | Technology |
|---|---|
| Backend | Go (Golang) |
| Frontend | HTML, CSS and JavaScript |
| Communication | HTTP and JSON |
| Search algorithm | Breadth-First Search (BFS) |
| Optional search comparison | Depth-First Search (DFS) |
| Learning algorithm | Tabular Q-Learning |
| Data storage | In-memory |

No external database is required for the initial implementation.

## 2. System Architecture

The system uses a modular, layered architecture.

- Presentation layer: terminal interface and browser dashboard.
- API layer: HTTP endpoints used by the browser.
- Application layer: coordinates simulation operations.
- Agent layer: contains the five intelligent agent architectures.
- Environment layer: contains vacuum and grid environments.
- Simulation layer: manages execution, steps and results.
- Evaluation layer: calculates performance metrics.

Both interfaces must use the same Go simulation engine. Agent decision-making must not be duplicated in JavaScript.

## 3. Project Structure

```text
intelligent-agent-simulation/
+-- cmd/
¦   +-- iass/
¦       +-- main.go
+-- internal/
¦   +-- agents/
¦   +-- api/
¦   +-- application/
¦   +-- config/
¦   +-- domain/
¦   +-- environment/
¦   +-- learning/
¦   +-- search/
¦   +-- simulation/
¦   +-- vacuum/
+-- interfaces/
¦   +-- terminal/
¦   +-- web/
¦       +-- static/
¦       ¦   +-- css/
¦       ¦   +-- js/
¦       +-- templates/
+-- tests/
¦   +-- integration/
¦   +-- scenarios/
+-- docs/
+-- go.mod
+-- README.md
```

## 4. Agent Architecture Requirements

All agents implement a shared Agent interface.

The interface provides:
- Name(): identifies the agent.
- Perceive(): receives environmental observations.
- Decide(): selects an action.
- Learn(): processes experience where applicable.
- Reset(): restores the agent's initial state.

### 4.1 Simple Reflex Agent
Uses the current observation and condition-action rules. It does not maintain an internal world model.

### 4.2 Model-Based Reflex Agent
Maintains an internal representation of previously observed environmental conditions. It uses current observations and its internal model to choose actions.

### 4.3 Goal-Based Agent
Selects actions based on whether they move the environment towards a defined goal.

### 4.4 Utility-Based Agent
Evaluates available actions using a utility score and selects an action with the best expected outcome.

### 4.5 Learning Agent
Uses tabular Q-Learning to improve its decisions through experience.

Q-Learning update:

Q(s,a) = Q(s,a) + alpha * [r + gamma * max Q(s',a') - Q(s,a)]

Where:
- s: current state.
- a: selected action.
- r: reward received.
- s': next state.
- alpha: learning rate.
- gamma: discount factor.

An exploration strategy such as epsilon-greedy will balance exploration and exploitation.

## 5. Environment Requirements

### 5.1 Vacuum Environment

The vacuum environment models rooms with clean or dirty states.

Each environment must track:
- Available rooms.
- Dirt status of each room.
- Agent's current room.
- Valid room connections.
- Whether the environment is complete or stopped.

Supported actions:
- Observe.
- Suck (clean current room).
- Move.
- Stop.

The initial demonstration will use rooms A and B. The implementation should support additional connected rooms.

### 5.2 Destination Search Environment

The destination environment uses a two-dimensional grid.

It must represent:
- Grid width and height.
- Starting position.
- Destination position.
- Obstacles.
- Current agent position.
- Valid movements.

BFS will find the shortest path in an unweighted grid. DFS may be included for comparison.

The system must detect unreachable destinations and prevent movement into obstacles or outside the grid.

## 6. Simulation Engine

The simulation engine coordinates agents and environments.

It must support:
- Creating a simulation.
- Selecting an agent and environment.
- Resetting a simulation.
- Starting and pausing execution.
- Executing one step at a time.
- Resuming execution.
- Stopping completed simulations.
- Recording actions and observations.
- Calculating performance metrics.

## 7. API Requirements

The browser dashboard communicates with the Go backend through HTTP and JSON.

Initial endpoints:

| Method | Endpoint | Purpose |
|---|---|---|
| GET | /api/health | Check server health |
| GET | /api/agents | List available agents |
| GET | /api/simulations | List simulations |
| POST | /api/simulations | Create a simulation |
| GET | /api/simulations/{id} | Get simulation details |
| POST | /api/simulations/{id}/start | Start simulation |
| POST | /api/simulations/{id}/pause | Pause simulation |
| POST | /api/simulations/{id}/resume | Resume simulation |
| POST | /api/simulations/{id}/step | Execute one step |
| POST | /api/simulations/{id}/reset | Reset simulation |
| GET | /api/simulations/{id}/history | Get action history |
| GET | /api/simulations/{id}/metrics | Get performance metrics |

## 8. Performance Metrics

The system should record:
- Number of actions.
- Number of successful cleaning actions.
- Number of movements.
- Number of steps to reach a goal.
- Whether the goal was reached.
- Execution duration.
- Learning progress for the learning agent.

## 9. Testing Requirements

Testing must cover:

- Unit tests for each agent.
- Unit tests for vacuum environment operations.
- Unit tests for grid movement and obstacle handling.
- BFS shortest-path correctness.
- DFS traversal correctness if implemented.
- Q-Learning updates.
- Simulation lifecycle operations.
- API endpoint behaviour.
- Integration between the agent and environment.

## 10. Security and Reliability

- Validate incoming API requests.
- Return appropriate HTTP status codes.
- Handle invalid actions without crashing.
- Protect shared simulation state from unsafe concurrent access.
- Keep the browser interface separate from agent decision logic.
- Use clear error messages.

## 11. Implementation Phases

1. Project setup and documentation.
2. Shared domain types and interfaces.
3. Vacuum environment.
4. Five agent architectures.
5. Destination grid environment.
6. BFS and optional DFS.
7. Q-Learning implementation.
8. Simulation engine and metrics.
9. Terminal interface.
10. HTTP API.
11. Browser dashboard.
12. Integration testing and documentation.

## 12. Acceptance Criteria

The implementation is accepted when:
- All five agent architectures work.
- The vacuum agent can inspect and clean rooms.
- The destination agent can find a valid shortest path using BFS.
- Unreachable destinations are detected.
- The learning agent updates and uses Q-values.
- The terminal interface can run simulations.
- The browser dashboard can control simulations through the API.
- Both interfaces use the same backend engine.
- Tests and builds complete successfully.
