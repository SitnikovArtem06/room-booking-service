package slotmodel

import "time"

type Slot struct {
	ID     string
	RoomID string
	Start  time.Time
	End    time.Time
}

type SlotInterval struct {
	Start time.Time
	End   time.Time
}

type ScheduleSnapshot struct {
	ID         string
	DaysOfWeek []int32
	StartTime  string
	EndTime    string
}

type ListSlotsQuery struct {
	RoomID string
	Date   time.Time
}
