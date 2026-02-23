package model

import "time"

type AttributionRow struct {
	TotalDecisions              uint64
	DecisionsWithAttribution    uint64
	DecisionsWithoutAttribution uint64
}

type MetricVariantRow struct {
	VariantId  string
	Value      float64
	SampleSize uint64
}

type TimelineRow struct {
	Bucket     time.Time
	VariantId  string
	Value      float64
	SampleSize uint64
}

type VariantSummaryRow struct {
	VariantId       string
	SubjectsExposed uint64
	ExposuresCount  uint64
}
