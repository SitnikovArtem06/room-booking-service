package schedulerepository

import "errors"

var (
	ErrRoomNotFound   = errors.New("room not found")
	ErrScheduleExists = errors.New("schedule already exists")
	ErrCreateSchedule = errors.New("failed to create schedule")
)
