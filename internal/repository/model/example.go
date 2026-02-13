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

// TODO: define repository models that map to database tables
