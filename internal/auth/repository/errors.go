package authrepository

import "errors"

var (
	ErrPersistDummyUser  = errors.New("failed to persist dummy user")
	ErrCreateUser        = errors.New("failed to create user")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrFindUser          = errors.New("failed to find user")
	ErrUserNotFound      = errors.New("user not found")
)
