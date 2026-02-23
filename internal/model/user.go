package model

import (
	"context"
	"time"
)

type claimsContextKey struct{}

// ContextWithClaims stores claims in ctx.
func ContextWithClaims(ctx context.Context, claims *Claims) context.Context {
	return context.WithValue(ctx, claimsContextKey{}, claims)
}

// ClaimsFromContext retrieves claims stored by ContextWithClaims.
func ClaimsFromContext(ctx context.Context) *Claims {
	c, _ := ctx.Value(claimsContextKey{}).(*Claims)
	return c
}

type Claims struct {
	Id   string
	Role Role
}
type User struct {
	Id           string
	Username     string
	PasswordHash string
	Role         Role
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Role string

const (
	ADMIN        Role = "admin"
	EXPERIMENTER Role = "experimenter"
	APPROVER     Role = "approver"
	VIEWER       Role = "viewer"
)
