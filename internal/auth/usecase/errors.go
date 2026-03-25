package authusecase

import "errors"

var (
	ErrInvalidRole        = errors.New("invalid role")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrIssueToken         = errors.New("failed to issue token")
	ErrHashPassword       = errors.New("failed to hash password")
)
