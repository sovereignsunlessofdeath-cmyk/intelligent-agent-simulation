package domain

type EnvironmentType string

const (
	VacuumEnvironment EnvironmentType = "vacuum"
	GridEnvironment   EnvironmentType = "grid"
)

type ActionType string

const (
	ActionSuck ActionType = "suck"
	ActionMove ActionType = "move"
	ActionStop ActionType = "stop"
)

type Direction string

const (
	DirectionUp    Direction = "up"
	DirectionDown  Direction = "down"
	DirectionLeft  Direction = "left"
	DirectionRight Direction = "right"
)

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Action struct {
	Type      ActionType `json:"type"`
	Direction Direction  `json:"direction,omitempty"`
}

type VacuumObservation struct {
	CurrentRoom string                          `json:"currentRoom"`
	RoomDirt    map[string]bool                 `json:"roomDirt"`
	Connections map[string]map[Direction]string `json:"connections"`
}

type GridObservation struct {
	Width     int        `json:"width"`
	Height    int        `json:"height"`
	Position  Position   `json:"position"`
	Start     Position   `json:"start"`
	Goal      Position   `json:"goal"`
	Obstacles []Position `json:"obstacles"`
}

type Observation struct {
	Environment EnvironmentType    `json:"environment"`
	Vacuum      *VacuumObservation `json:"vacuum,omitempty"`
	Grid        *GridObservation   `json:"grid,omitempty"`
}

type Experience struct {
	State     string
	Action    Action
	Reward    float64
	NextState string
	Done      bool
}
