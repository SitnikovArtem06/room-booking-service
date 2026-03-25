package scheduleusecase

import "errors"

var (
	ErrInvalidRequest = errors.New("invalid schedule request")
	ErrRoomNotFound   = errors.New("room not found")
	ErrScheduleExists = errors.New("schedule already exists")
)
