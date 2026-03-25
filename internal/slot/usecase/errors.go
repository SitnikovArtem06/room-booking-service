package slotusecase

import "errors"

var (
	ErrInvalidRequest = errors.New("invalid slot request")
	ErrRoomNotFound   = errors.New("room not found")
)
