package model

import "time"

type FeatureFlag struct {
	Id           string
	Key          string
	Name         string
	Description  *string
	ValueType    ValueType
	DefaultValue interface{}
	OwnerTeam    *string
	Tags         []string
	Status       FeatureStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type ValueType string

const (
	ValueTypeString  ValueType = "string"
	ValueTypeNumber  ValueType = "number"
	ValueTypeBoolean ValueType = "boolean"
	ValueTypeJSON    ValueType = "json"
)

type FeatureStatus string

const (
	FeatureStatusActive   FeatureStatus = "active"
	FeatureStatusArchived FeatureStatus = "archived"
)
