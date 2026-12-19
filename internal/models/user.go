package models

import "time"

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	FullName     string
	Grade        string
	Role         string
	IsVerified   bool
	CreatedAt    time.Time
}

type RegisterInput struct {
	Email    string
	Password string
	FullName string
	Grade    string
}

type LoginInput struct {
	Email    string
	Password string
}
