package model

import "time"

type IncomingEvent struct {
	EventName      string
	SubjectId      string
	DecisionId     string
	ExperimentId   string
	VariantId      string
	OccurredAt     time.Time
	Properties     map[string]interface{}
	IdempotencyKey string
}

type EventAccepted struct {
	EventId string
}

type BatchEventResult struct {
	BatchId  string
	Accepted int
	Rejected int
}
