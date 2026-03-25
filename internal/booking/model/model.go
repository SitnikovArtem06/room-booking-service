package bookingmodel

import "time"

type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
)

type Booking struct {
	ID             string
	SlotID         string
	UserID         string
	Status         Status
	ConferenceLink *string
	CreatedAt      *time.Time
}

type Pagination struct {
	Page     int
	PageSize int
	Total    int
}

type CreateBookingCommand struct {
	SlotID               string
	CreateConferenceLink bool
	UserID               string
}

type ListBookingsQuery struct {
	Page     int
	PageSize int
}

type ListMyBookingsQuery struct {
	UserID string
	Now    time.Time
}

type CancelBookingCommand struct {
	BookingID string
	UserID    string
}

type SlotSnapshot struct {
	ID      string
	RoomID  string
	StartAt time.Time
	EndAt   time.Time
}
