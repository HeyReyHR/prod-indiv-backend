package model

import "time"

type GuardrailStatus struct {
	ExperimentId     string
	ExperimentStatus ExperimentStatus
	DslExpression    string
	Status           string // "passing" | "breached"
	LastCheckAt      *time.Time
	NextCheckAt      *time.Time
	BreachedAt       *time.Time
	ActionTaken      *string
	Checks           []GuardrailCheck
}

type GuardrailCheck struct {
	MetricKey    string
	CurrentValue float64
	Status       string // "passing" | "breached"
}

type GuardrailBreachItem struct {
	BreachId       string
	ExperimentId   string
	ExperimentName string
	DslExpression  string
	ActualValues   map[string]float64
	Action         string
	TriggeredAt    time.Time
}

type GuardrailBreachHistory struct {
	TotalBreaches int
	Breaches      []*GuardrailBreachItem
}
