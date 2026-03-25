package schedulemodel

type Schedule struct {
	ID         string
	RoomID     string
	DaysOfWeek []int
	StartTime  string
	EndTime    string
}

type CreateScheduleCommand struct {
	RoomID     string
	DaysOfWeek []int
	StartTime  string
	EndTime    string
}

type SlotSeed struct {
	RoomID  string
	StartAt string
	EndAt   string
}
