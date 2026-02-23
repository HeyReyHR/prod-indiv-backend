package model

import "time"

type User struct {
	Id           string    `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"password_hash"`
	Role         Role      `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Role string

const (
	ADMIN        Role = "admin"
	EXPERIMENTER Role = "experimenter"
	APPROVER     Role = "approver"
	VIEWER       Role = "viewer"
)
