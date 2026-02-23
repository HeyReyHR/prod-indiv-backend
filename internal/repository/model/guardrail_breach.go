package model

import "time"

type GuardrailBreach struct {
	BreachId        string
	ExperimentId    string
	GuardrailId     string
	DslExpression   string
	InvolvedMetrics []string
	WindowMinutes   int
	Action          string
	ActualValues    map[string]float64
	TriggeredAt     time.Time
	ReceivedAt      time.Time
}
