package authmodel

import "time"

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

type User struct {
	ID           string
	Email        string
	Role         Role
	PasswordHash string
	CreatedAt    *time.Time
}

type DummyLoginCommand struct {
	Role Role
}

type RegisterCommand struct {
	Email    string
	Password string
	Role     Role
}

type LoginCommand struct {
	Email    string
	Password string
}

type Token struct {
	Token string
}
