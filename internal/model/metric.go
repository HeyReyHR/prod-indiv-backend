package model

import "time"

type Metric struct {
	Id          string
	Key         string
	Name        string
	Description *string
	MetricType  MetricType
	EventName   string
	Property    EventProperty
	ValueField  string
	Direction   MetricDirection
	Status      MetricStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type MetricStatus string

var (
	MetricStatusActive   MetricStatus = "active"
	MetricStatusArchived MetricStatus = "archived"
)

type MetricType string

const (
	MetricTypeConversionRate MetricType = "conversion_rate"
	MetricTypeCount          MetricType = "count"
	MetricTypeAvgValue       MetricType = "avg_value"
	MetricTypeSumValue       MetricType = "sum_value"
	MetricTypeErrorRate      MetricType = "error_rate"
	MetricTypeP95Value       MetricType = "p95_value"
)

type MetricDirection string

const (
	MetricDirectionIncrease MetricDirection = "increase"
	MetricDirectionDecrease MetricDirection = "decrease"
)
