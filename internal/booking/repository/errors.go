package bookingrepository

import "errors"

var (
	ErrSlotNotFound      = errors.New("slot not found")
	ErrBookingNotFound   = errors.New("booking not found")
	ErrSlotAlreadyBooked = errors.New("slot already booked")
	ErrCreateBooking     = errors.New("failed to create booking")
	ErrListBookings      = errors.New("failed to list bookings")
	ErrCancelBooking     = errors.New("failed to cancel booking")
)
