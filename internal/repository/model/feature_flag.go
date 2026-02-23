package model

import "time"

type FeatureFlag struct {
	Id           string        `json:"id"`
	Key          string        `json:"key"`
	Name         string        `json:"name"`
	Description  *string       `json:"description,omitempty"`
	ValueType    ValueType     `json:"value_type"`
	DefaultValue interface{}   `json:"default_value"`
	OwnerTeam    *string       `json:"owner_team,omitempty"`
	Tags         []string      `json:"tags"`
	Status       FeatureStatus `json:"status"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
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

type FeatureFilters struct {
	Page   int
	Limit  int
	Team   *string
	Tags   *string
	Status *FeatureStatus
}
