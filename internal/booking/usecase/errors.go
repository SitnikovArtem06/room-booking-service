package bookingusecase

import "errors"

var (
	ErrInvalidRequest        = errors.New("invalid booking request")
	ErrForbidden             = errors.New("forbidden")
	ErrSlotNotFound          = errors.New("slot not found")
	ErrSlotAlreadyBooked     = errors.New("slot already booked")
	ErrBookingNotFound       = errors.New("booking not found")
	ErrConferenceUnavailable = errors.New("conference service unavailable")
)
