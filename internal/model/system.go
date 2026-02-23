package model

import "time"

type SystemStats struct {
	FeaturesCount     int
	ExperimentsTotal  int
	ExperimentsActive int
	Events24h         int
}

type AuditEntry struct {
	Timestamp    time.Time
	ExperimentId string
	Action       string
	UserId       string
}
