package bookingusecase

import (
	"context"
	"errors"
	"time"

	bookingmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/model"
	bookingrepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/repository"
)

type Service struct {
	repository        repository
	conferenceService conferenceService
	now               func() time.Time
}

func New(repository repository, conferenceServices ...conferenceService) *Service {
	service := &Service{
		repository: repository,
		now: func() time.Time {
			return time.Now().UTC()
		},
	}

	if len(conferenceServices) > 0 && conferenceServices[0] != nil {
		service.conferenceService = conferenceServices[0]
	}

	return service
}

func (s *Service) Create(ctx context.Context, command bookingmodel.CreateBookingCommand) (bookingmodel.Booking, error) {
	slot, err := s.repository.FindSlotByID(ctx, command.SlotID)
	if err != nil {
		if errors.Is(err, bookingrepository.ErrSlotNotFound) {
			return bookingmodel.Booking{}, ErrSlotNotFound
		}

		return bookingmodel.Booking{}, err
	}

	if slot.StartAt.Before(s.now()) {
		return bookingmodel.Booking{}, ErrInvalidRequest
	}

	bookingToCreate := bookingmodel.Booking{
		SlotID: command.SlotID,
		UserID: command.UserID,
		Status: bookingmodel.StatusActive,
	}

	if command.CreateConferenceLink {
		if s.conferenceService == nil {
			return bookingmodel.Booking{}, ErrConferenceUnavailable
		}

		link, linkErr := s.conferenceService.CreateLink(ctx, slot, command.UserID)
		if linkErr != nil {
			return bookingmodel.Booking{}, ErrConferenceUnavailable
		}

		bookingToCreate.ConferenceLink = &link
	}

	booking, err := s.repository.Create(ctx, bookingToCreate)
	if err != nil {
		if errors.Is(err, bookingrepository.ErrSlotAlreadyBooked) {
			return bookingmodel.Booking{}, ErrSlotAlreadyBooked
		}

		return bookingmodel.Booking{}, err
	}

	return booking, nil
}

func (s *Service) ListAll(ctx context.Context, query bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, bookingmodel.Pagination, error) {
	if query.Page <= 0 || query.PageSize <= 0 || query.PageSize > 100 {
		return nil, bookingmodel.Pagination{}, ErrInvalidRequest
	}

	bookings, total, err := s.repository.ListAll(ctx, query)
	if err != nil {
		return nil, bookingmodel.Pagination{}, err
	}

	return bookings, bookingmodel.Pagination{
		Page:     query.Page,
		PageSize: query.PageSize,
		Total:    total,
	}, nil
}

func (s *Service) ListMy(ctx context.Context, query bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error) {
	bookings, err := s.repository.ListFutureByUser(ctx, query)
	if err != nil {
		return nil, err
	}

	return bookings, nil
}

func (s *Service) Cancel(ctx context.Context, command bookingmodel.CancelBookingCommand) (bookingmodel.Booking, error) {
	booking, err := s.repository.FindByID(ctx, command.BookingID)
	if err != nil {
		if errors.Is(err, bookingrepository.ErrBookingNotFound) {
			return bookingmodel.Booking{}, ErrBookingNotFound
		}

		return bookingmodel.Booking{}, err
	}

	if booking.UserID != command.UserID {
		return bookingmodel.Booking{}, ErrForbidden
	}

	cancelled, err := s.repository.Cancel(ctx, command.BookingID)
	if err != nil {
		if errors.Is(err, bookingrepository.ErrBookingNotFound) {
			return bookingmodel.Booking{}, ErrBookingNotFound
		}

		return bookingmodel.Booking{}, err
	}

	return cancelled, nil
}
