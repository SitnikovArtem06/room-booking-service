package bookinghandler

import (
	"context"

	bookingmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/model"
)

type service interface {
	Create(ctx context.Context, command bookingmodel.CreateBookingCommand) (bookingmodel.Booking, error)
	ListAll(ctx context.Context, query bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, bookingmodel.Pagination, error)
	ListMy(ctx context.Context, query bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error)
	Cancel(ctx context.Context, command bookingmodel.CancelBookingCommand) (bookingmodel.Booking, error)
}
