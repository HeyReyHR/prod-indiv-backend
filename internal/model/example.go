package model

import (
	"time"
)

type Example struct {
	ID        string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TODO: define service layer models
// These models represent business logic entities
