# Intelligent Agent Simulation System (IASS)

IASS is an educational software project that demonstrates intelligent agent architectures and search algorithms through interactive simulations.

The system demonstrates how intelligent agents perceive environments, make decisions, perform actions and, in the case of learning agents, improve their behaviour through experience.

## Features

- Simple Reflex Agent.
- Model-Based Reflex Agent.
- Goal-Based Agent.
- Utility-Based Agent.
- Learning Agent using Q-Learning.
- Vacuum Cleaner Environment.
- Destination Search Environment.
- Breadth-First Search (BFS).
- Optional Depth-First Search (DFS).
- Terminal simulation interface.
- Browser-based simulation dashboard.
- Simulation history and performance metrics.

## Technology Stack

- Go (Golang) for backend and simulation logic.
- HTML, CSS and JavaScript for the browser interface.
- HTTP and JSON for browser-to-backend communication.
- In-memory storage for the initial version.

## Project Structure

```text
cmd/                 Application entry point
internal/            Core application and simulation packages
interfaces/          Terminal and browser interfaces
tests/               Integration and scenario tests
docs/                Project documentation
```

## Requirements

- Go installed and available in PATH.
- A modern web browser for the dashboard.

## Run the Application

From the project root:

```powershell
go run ./cmd/iass
```

## Run Tests

```powershell
go test ./...
```

## Build

```powershell
go build ./...
```

## Documentation

- Product Requirements: docs/PRD.md
- Technical Requirements: docs/TRD.md
- System Architecture: docs/architecture.md

## Project Scope

The initial version focuses on educational demonstrations of intelligent agent architectures, vacuum cleaning behaviour and destination search.

The terminal and browser interfaces will share the same Go simulation engine.

## Project Status

Development is in progress. Core domain types, agent and environment contracts, and the initial vacuum environment are being implemented.

## License

Academic project.
