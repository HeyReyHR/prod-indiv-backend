package model

import "time"

type ClickhouseEvent struct {
	EventId          string
	EventName        string
	Category         string
	RequiresExposure uint8
	SubjectId        string
	DecisionId       string
	ExperimentId     string
	VariantId        string
	OccurredAt       time.Time
	ReceivedAt       time.Time
	Properties       map[string]string
}

type RejectedEvent struct {
	EventName    string
	ExperimentId string
	Reason       string
	ReceivedAt   time.Time
}
