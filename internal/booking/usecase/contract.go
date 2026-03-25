package bookingusecase

import (
	"context"

	bookingmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/model"
)

type repository interface {
	FindSlotByID(ctx context.Context, slotID string) (bookingmodel.SlotSnapshot, error)
	Create(ctx context.Context, booking bookingmodel.Booking) (bookingmodel.Booking, error)
	ListAll(ctx context.Context, query bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, int, error)
	ListFutureByUser(ctx context.Context, query bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error)
	FindByID(ctx context.Context, bookingID string) (bookingmodel.Booking, error)
	Cancel(ctx context.Context, bookingID string) (bookingmodel.Booking, error)
}

type conferenceService interface {
	CreateLink(ctx context.Context, slot bookingmodel.SlotSnapshot, userID string) (string, error)
}
