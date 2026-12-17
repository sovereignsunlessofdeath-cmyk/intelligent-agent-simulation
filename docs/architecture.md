# System Architecture
## Intelligent Agent Simulation System (IASS)

Version: 1.0

## 1. Overview

IASS uses a modular layered architecture. The system separates user interfaces, application coordination, agent decision-making, environments and simulation execution.

The terminal and browser interfaces share one Go simulation engine.

## 2. Architecture Layers

### 2.1 Presentation Layer
Contains:
- Terminal interface.
- Browser dashboard.

Responsible for displaying simulation information and accepting user commands.

### 2.2 API Layer
Provides HTTP endpoints for browser communication. It receives requests, validates input and returns JSON responses.

### 2.3 Application Layer
Coordinates the creation, execution, pausing, resuming and resetting of simulations.

### 2.4 Agent Layer
Contains:
- Simple Reflex Agent.
- Model-Based Reflex Agent.
- Goal-Based Agent.
- Utility-Based Agent.
- Learning Agent.

Each agent follows the common Agent contract.

### 2.5 Environment Layer
Contains the environments in which agents operate:
- Vacuum environment.
- Destination grid environment.

Environments expose observations and apply agent actions.

### 2.6 Simulation Layer
Coordinates the interaction between an agent and its environment. It manages simulation state, execution steps and action history.

### 2.7 Evaluation Layer
Calculates metrics such as actions taken, completion status, execution time and learning progress.

## 3. Interaction Flow

1. A user selects an agent and environment.
2. The presentation layer sends the request to the application layer.
3. The application creates the simulation.
4. The agent receives an observation from the environment.
5. The agent decides which action to perform.
6. The simulation engine applies the action to the environment.
7. The environment returns an updated observation.
8. The engine records the result and updates metrics.
9. The interface displays the updated simulation state.

## 4. Interface Communication

### Terminal
The terminal interface calls the application layer directly.

### Browser
The browser sends HTTP requests to the Go API. The API calls the application layer and returns JSON responses.

JavaScript handles presentation and user interaction only. It does not implement agent intelligence.

## 5. Data Management

The initial version uses in-memory storage for simulations and their state.

Persistent database storage is outside the initial implementation scope.

## 6. Design Principles

- Separation of concerns.
- Reusable agent contracts.
- Reusable environment contracts.
- Shared simulation logic.
- Testable components.
- Clear interfaces between layers.
- Minimal external dependencies.

## 7. Future Extensions

The architecture may later support:
- Additional environment types.
- More search algorithms.
- Persistent simulation history.
- Additional learning algorithms.
- More advanced dashboard visualisations.
