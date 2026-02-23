package model

import "time"

type EventLibraryItem struct {
	Id               string
	Name             string
	Description      string
	Category         EventCategory
	RequiresExposure bool
	Status           EventStatus
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type EventProperty struct {
	Id        string
	EventId   string
	Name      string
	Type      PropertyType
	CreatedAt time.Time
}

type PropertyType string

const (
	PropertyTypeString  PropertyType = "string"
	PropertyTypeNumber  PropertyType = "number"
	PropertyTypeBoolean PropertyType = "boolean"
)

type EventStatus string

var (
	EventStatusActive   EventStatus = "active"
	EventStatusArchived EventStatus = "archived"
)

type EventCategory string

var (
	EventCategoryExposure   EventCategory = "exposure"
	EventCategoryConversion EventCategory = "conversion"
	EventCategoryDiagnostic EventCategory = "diagnostic"
)
