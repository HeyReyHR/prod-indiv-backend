package model

import "time"

type ExperimentReport struct {
	ExperimentId      string
	ExperimentName    string
	Status            ExperimentStatus
	ReportPeriodStart time.Time
	ReportPeriodEnd   time.Time
	VariantsSummary   []*VariantSummary
	PrimaryMetrics    []*MetricResult
	SecondaryMetrics  []*MetricResult
}

type VariantSummary struct {
	VariantId       string
	VariantName     string
	IsControl       bool
	SubjectsExposed int
	ExposuresCount  int
}

type MetricResult struct {
	MetricKey  string
	MetricName string
	MetricType MetricType
	Results    []*MetricVariantResult
}

type MetricVariantResult struct {
	VariantId     string
	Value         float64
	SampleSize    int
	LiftVsControl float64
	IsSignificant bool
}

type TimelineData struct {
	MetricKey    string
	ExperimentId string
	Granularity  string
	DataPoints   []*TimelineDataPoint
}

type TimelineDataPoint struct {
	Timestamp  time.Time
	VariantId  string
	Value      float64
	SampleSize int
}

type AttributionResult struct {
	TotalDecisions              int
	DecisionsWithAttribution    int
	DecisionsWithoutAttribution int
}
