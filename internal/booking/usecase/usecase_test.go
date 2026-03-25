package bookingusecase

import (
	"context"
	"errors"
	"testing"
	"time"

	bookingmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/model"
	bookingrepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/repository"
)

type bookingRepositoryStub struct {
	findSlotByIDFn     func(ctx context.Context, slotID string) (bookingmodel.SlotSnapshot, error)
	createFn           func(ctx context.Context, booking bookingmodel.Booking) (bookingmodel.Booking, error)
	listAllFn          func(ctx context.Context, query bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, int, error)
	listFutureByUserFn func(ctx context.Context, query bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error)
	findByIDFn         func(ctx context.Context, bookingID string) (bookingmodel.Booking, error)
	cancelFn           func(ctx context.Context, bookingID string) (bookingmodel.Booking, error)
}

type bookingConferenceStub struct {
	createLinkFn func(ctx context.Context, slot bookingmodel.SlotSnapshot, userID string) (string, error)
}

func (s bookingConferenceStub) CreateLink(ctx context.Context, slot bookingmodel.SlotSnapshot, userID string) (string, error) {
	return s.createLinkFn(ctx, slot, userID)
}

func (s bookingRepositoryStub) FindSlotByID(ctx context.Context, slotID string) (bookingmodel.SlotSnapshot, error) {
	return s.findSlotByIDFn(ctx, slotID)
}

func (s bookingRepositoryStub) Create(ctx context.Context, booking bookingmodel.Booking) (bookingmodel.Booking, error) {
	return s.createFn(ctx, booking)
}

func (s bookingRepositoryStub) ListAll(ctx context.Context, query bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, int, error) {
	return s.listAllFn(ctx, query)
}

func (s bookingRepositoryStub) ListFutureByUser(ctx context.Context, query bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error) {
	return s.listFutureByUserFn(ctx, query)
}

func (s bookingRepositoryStub) FindByID(ctx context.Context, bookingID string) (bookingmodel.Booking, error) {
	return s.findByIDFn(ctx, bookingID)
}

func (s bookingRepositoryStub) Cancel(ctx context.Context, bookingID string) (bookingmodel.Booking, error) {
	return s.cancelFn(ctx, bookingID)
}

func newBookingRepositoryStub() bookingRepositoryStub {
	return bookingRepositoryStub{
		findSlotByIDFn: func(context.Context, string) (bookingmodel.SlotSnapshot, error) {
			return bookingmodel.SlotSnapshot{
				ID:      "00000000-0000-0000-0000-000000000030",
				StartAt: time.Date(2026, 3, 24, 10, 0, 0, 0, time.UTC),
				EndAt:   time.Date(2026, 3, 24, 10, 30, 0, 0, time.UTC),
			}, nil
		},
		createFn: func(_ context.Context, booking bookingmodel.Booking) (bookingmodel.Booking, error) {
			createdAt := time.Date(2026, 3, 24, 9, 0, 0, 0, time.UTC)
			booking.ID = "00000000-0000-0000-0000-000000000040"
			booking.CreatedAt = &createdAt
			return booking, nil
		},
		listAllFn: func(context.Context, bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, int, error) {
			return []bookingmodel.Booking{}, 0, nil
		},
		listFutureByUserFn: func(context.Context, bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error) {
			return []bookingmodel.Booking{}, nil
		},
		findByIDFn: func(context.Context, string) (bookingmodel.Booking, error) {
			return bookingmodel.Booking{
				ID:     "00000000-0000-0000-0000-000000000040",
				UserID: "00000000-0000-0000-0000-000000000002",
			}, nil
		},
		cancelFn: func(context.Context, string) (bookingmodel.Booking, error) {
			return bookingmodel.Booking{
				ID:     "00000000-0000-0000-0000-000000000040",
				Status: bookingmodel.StatusCancelled,
			}, nil
		},
	}
}

func TestCreateRejectsPastSlot(t *testing.T) {
	t.Parallel()

	repo := newBookingRepositoryStub()
	repo.findSlotByIDFn = func(context.Context, string) (bookingmodel.SlotSnapshot, error) {
		return bookingmodel.SlotSnapshot{
			ID:      "00000000-0000-0000-0000-000000000030",
			StartAt: time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC),
			EndAt:   time.Date(2026, 3, 23, 9, 30, 0, 0, time.UTC),
		}, nil
	}
	repo.createFn = func(context.Context, bookingmodel.Booking) (bookingmodel.Booking, error) {
		t.Fatal("Create repository method must not be called for past slots")
		return bookingmodel.Booking{}, nil
	}

	service := New(repo)
	service.now = func() time.Time {
		return time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC)
	}

	_, err := service.Create(context.Background(), bookingmodel.CreateBookingCommand{
		SlotID: "00000000-0000-0000-0000-000000000030",
		UserID: "00000000-0000-0000-0000-000000000002",
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestCreateMapsFindSlotErrors(t *testing.T) {
	t.Parallel()

	t.Run("slot not found", func(t *testing.T) {
		t.Parallel()

		repo := newBookingRepositoryStub()
		repo.findSlotByIDFn = func(context.Context, string) (bookingmodel.SlotSnapshot, error) {
			return bookingmodel.SlotSnapshot{}, bookingrepository.ErrSlotNotFound
		}

		_, err := New(repo).Create(context.Background(), bookingmodel.CreateBookingCommand{
			SlotID: "00000000-0000-0000-0000-000000000030",
			UserID: "00000000-0000-0000-0000-000000000002",
		})
		if !errors.Is(err, ErrSlotNotFound) {
			t.Fatalf("expected ErrSlotNotFound, got %v", err)
		}
	})

	t.Run("internal repository error", func(t *testing.T) {
		t.Parallel()

		expected := errors.New("db fail")
		repo := newBookingRepositoryStub()
		repo.findSlotByIDFn = func(context.Context, string) (bookingmodel.SlotSnapshot, error) {
			return bookingmodel.SlotSnapshot{}, expected
		}

		_, err := New(repo).Create(context.Background(), bookingmodel.CreateBookingCommand{
			SlotID: "00000000-0000-0000-0000-000000000030",
			UserID: "00000000-0000-0000-0000-000000000002",
		})
		if !errors.Is(err, expected) {
			t.Fatalf("expected original error, got %v", err)
		}
	})
}

func TestCreateConferenceLinkUnavailable(t *testing.T) {
	t.Parallel()

	service := New(newBookingRepositoryStub())
	service.now = func() time.Time {
		return time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC)
	}

	_, err := service.Create(context.Background(), bookingmodel.CreateBookingCommand{
		SlotID:               "00000000-0000-0000-0000-000000000030",
		UserID:               "00000000-0000-0000-0000-000000000002",
		CreateConferenceLink: true,
	})
	if !errors.Is(err, ErrConferenceUnavailable) {
		t.Fatalf("expected ErrConferenceUnavailable, got %v", err)
	}
}

func TestCreateConferenceLinkCreationFailure(t *testing.T) {
	t.Parallel()

	repo := newBookingRepositoryStub()
	service := New(repo, bookingConferenceStub{
		createLinkFn: func(context.Context, bookingmodel.SlotSnapshot, string) (string, error) {
			return "", errors.New("conference down")
		},
	})
	service.now = func() time.Time {
		return time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC)
	}

	_, err := service.Create(context.Background(), bookingmodel.CreateBookingCommand{
		SlotID:               "00000000-0000-0000-0000-000000000030",
		UserID:               "00000000-0000-0000-0000-000000000002",
		CreateConferenceLink: true,
	})
	if !errors.Is(err, ErrConferenceUnavailable) {
		t.Fatalf("expected ErrConferenceUnavailable, got %v", err)
	}
}

func TestCreateMapsRepositoryCreateErrors(t *testing.T) {
	t.Parallel()

	t.Run("slot already booked", func(t *testing.T) {
		t.Parallel()

		repo := newBookingRepositoryStub()
		repo.createFn = func(context.Context, bookingmodel.Booking) (bookingmodel.Booking, error) {
			return bookingmodel.Booking{}, bookingrepository.ErrSlotAlreadyBooked
		}

		service := New(repo)
		service.now = func() time.Time {
			return time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC)
		}

		_, err := service.Create(context.Background(), bookingmodel.CreateBookingCommand{
			SlotID: "00000000-0000-0000-0000-000000000030",
			UserID: "00000000-0000-0000-0000-000000000002",
		})
		if !errors.Is(err, ErrSlotAlreadyBooked) {
			t.Fatalf("expected ErrSlotAlreadyBooked, got %v", err)
		}
	})

	t.Run("internal create error", func(t *testing.T) {
		t.Parallel()

		expected := errors.New("insert failed")
		repo := newBookingRepositoryStub()
		repo.createFn = func(context.Context, bookingmodel.Booking) (bookingmodel.Booking, error) {
			return bookingmodel.Booking{}, expected
		}

		service := New(repo)
		service.now = func() time.Time {
			return time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC)
		}

		_, err := service.Create(context.Background(), bookingmodel.CreateBookingCommand{
			SlotID: "00000000-0000-0000-0000-000000000030",
			UserID: "00000000-0000-0000-0000-000000000002",
		})
		if !errors.Is(err, expected) {
			t.Fatalf("expected original error, got %v", err)
		}
	})
}

func TestCreateAddsConferenceLink(t *testing.T) {
	t.Parallel()

	service := New(
		newBookingRepositoryStub(),
		bookingConferenceStub{
			createLinkFn: func(context.Context, bookingmodel.SlotSnapshot, string) (string, error) {
				return "https://conference.mock.local/meetings/room/slot", nil
			},
		},
	)
	service.now = func() time.Time {
		return time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC)
	}

	booking, err := service.Create(context.Background(), bookingmodel.CreateBookingCommand{
		SlotID:               "00000000-0000-0000-0000-000000000030",
		UserID:               "00000000-0000-0000-0000-000000000002",
		CreateConferenceLink: true,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if booking.ConferenceLink == nil || *booking.ConferenceLink == "" {
		t.Fatal("expected conference link in created booking")
	}
}

func TestCreateSuccessWithoutConference(t *testing.T) {
	t.Parallel()

	repo := newBookingRepositoryStub()
	service := New(repo)
	service.now = func() time.Time {
		return time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC)
	}

	booking, err := service.Create(context.Background(), bookingmodel.CreateBookingCommand{
		SlotID: "00000000-0000-0000-0000-000000000030",
		UserID: "00000000-0000-0000-0000-000000000002",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if booking.ID == "" {
		t.Fatal("expected booking id in response")
	}
}

func TestListAllPaths(t *testing.T) {
	t.Parallel()

	t.Run("invalid pagination", func(t *testing.T) {
		t.Parallel()

		invalidQueries := []bookingmodel.ListBookingsQuery{
			{Page: 0, PageSize: 20},
			{Page: 1, PageSize: 0},
			{Page: 1, PageSize: 101},
		}

		for _, query := range invalidQueries {
			_, _, err := New(newBookingRepositoryStub()).ListAll(context.Background(), query)
			if !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("expected ErrInvalidRequest for query %+v, got %v", query, err)
			}
		}
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		expected := errors.New("list failed")
		repo := newBookingRepositoryStub()
		repo.listAllFn = func(context.Context, bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, int, error) {
			return nil, 0, expected
		}

		_, _, err := New(repo).ListAll(context.Background(), bookingmodel.ListBookingsQuery{
			Page:     1,
			PageSize: 20,
		})
		if !errors.Is(err, expected) {
			t.Fatalf("expected original error, got %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := newBookingRepositoryStub()
		repo.listAllFn = func(context.Context, bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, int, error) {
			return []bookingmodel.Booking{{ID: "b1"}}, 7, nil
		}

		bookings, pagination, err := New(repo).ListAll(context.Background(), bookingmodel.ListBookingsQuery{
			Page:     2,
			PageSize: 10,
		})
		if err != nil {
			t.Fatalf("ListAll() error = %v", err)
		}
		if len(bookings) != 1 || pagination.Total != 7 || pagination.Page != 2 || pagination.PageSize != 10 {
			t.Fatalf("unexpected result: bookings=%d pagination=%+v", len(bookings), pagination)
		}
	})
}

func TestListMyPaths(t *testing.T) {
	t.Parallel()

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		expected := errors.New("list my failed")
		repo := newBookingRepositoryStub()
		repo.listFutureByUserFn = func(context.Context, bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error) {
			return nil, expected
		}

		_, err := New(repo).ListMy(context.Background(), bookingmodel.ListMyBookingsQuery{
			UserID: "00000000-0000-0000-0000-000000000002",
			Now:    time.Now().UTC(),
		})
		if !errors.Is(err, expected) {
			t.Fatalf("expected original error, got %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := newBookingRepositoryStub()
		repo.listFutureByUserFn = func(context.Context, bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error) {
			return []bookingmodel.Booking{{ID: "b1"}, {ID: "b2"}}, nil
		}

		bookings, err := New(repo).ListMy(context.Background(), bookingmodel.ListMyBookingsQuery{
			UserID: "00000000-0000-0000-0000-000000000002",
			Now:    time.Now().UTC(),
		})
		if err != nil {
			t.Fatalf("ListMy() error = %v", err)
		}
		if len(bookings) != 2 {
			t.Fatalf("expected 2 bookings, got %d", len(bookings))
		}
	})
}

func TestCancelPaths(t *testing.T) {
	t.Parallel()

	t.Run("find not found", func(t *testing.T) {
		t.Parallel()

		repo := newBookingRepositoryStub()
		repo.findByIDFn = func(context.Context, string) (bookingmodel.Booking, error) {
			return bookingmodel.Booking{}, bookingrepository.ErrBookingNotFound
		}

		_, err := New(repo).Cancel(context.Background(), bookingmodel.CancelBookingCommand{
			BookingID: "00000000-0000-0000-0000-000000000040",
			UserID:    "00000000-0000-0000-0000-000000000002",
		})
		if !errors.Is(err, ErrBookingNotFound) {
			t.Fatalf("expected ErrBookingNotFound, got %v", err)
		}
	})

	t.Run("find internal error", func(t *testing.T) {
		t.Parallel()

		expected := errors.New("find failed")
		repo := newBookingRepositoryStub()
		repo.findByIDFn = func(context.Context, string) (bookingmodel.Booking, error) {
			return bookingmodel.Booking{}, expected
		}

		_, err := New(repo).Cancel(context.Background(), bookingmodel.CancelBookingCommand{
			BookingID: "00000000-0000-0000-0000-000000000040",
			UserID:    "00000000-0000-0000-0000-000000000002",
		})
		if !errors.Is(err, expected) {
			t.Fatalf("expected original error, got %v", err)
		}
	})

	t.Run("forbidden", func(t *testing.T) {
		t.Parallel()

		repo := newBookingRepositoryStub()
		repo.findByIDFn = func(context.Context, string) (bookingmodel.Booking, error) {
			return bookingmodel.Booking{
				ID:     "00000000-0000-0000-0000-000000000040",
				UserID: "00000000-0000-0000-0000-000000000111",
			}, nil
		}
		repo.cancelFn = func(context.Context, string) (bookingmodel.Booking, error) {
			t.Fatal("Cancel repository method must not be called for foreign bookings")
			return bookingmodel.Booking{}, nil
		}

		_, err := New(repo).Cancel(context.Background(), bookingmodel.CancelBookingCommand{
			BookingID: "00000000-0000-0000-0000-000000000040",
			UserID:    "00000000-0000-0000-0000-000000000002",
		})
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("expected ErrForbidden, got %v", err)
		}
	})

	t.Run("cancel not found", func(t *testing.T) {
		t.Parallel()

		repo := newBookingRepositoryStub()
		repo.cancelFn = func(context.Context, string) (bookingmodel.Booking, error) {
			return bookingmodel.Booking{}, bookingrepository.ErrBookingNotFound
		}

		_, err := New(repo).Cancel(context.Background(), bookingmodel.CancelBookingCommand{
			BookingID: "00000000-0000-0000-0000-000000000040",
			UserID:    "00000000-0000-0000-0000-000000000002",
		})
		if !errors.Is(err, ErrBookingNotFound) {
			t.Fatalf("expected ErrBookingNotFound, got %v", err)
		}
	})

	t.Run("cancel internal error", func(t *testing.T) {
		t.Parallel()

		expected := errors.New("cancel failed")
		repo := newBookingRepositoryStub()
		repo.cancelFn = func(context.Context, string) (bookingmodel.Booking, error) {
			return bookingmodel.Booking{}, expected
		}

		_, err := New(repo).Cancel(context.Background(), bookingmodel.CancelBookingCommand{
			BookingID: "00000000-0000-0000-0000-000000000040",
			UserID:    "00000000-0000-0000-0000-000000000002",
		})
		if !errors.Is(err, expected) {
			t.Fatalf("expected original error, got %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		cancelled, err := New(newBookingRepositoryStub()).Cancel(context.Background(), bookingmodel.CancelBookingCommand{
			BookingID: "00000000-0000-0000-0000-000000000040",
			UserID:    "00000000-0000-0000-0000-000000000002",
		})
		if err != nil {
			t.Fatalf("Cancel() error = %v", err)
		}
		if cancelled.Status != bookingmodel.StatusCancelled {
			t.Fatalf("expected cancelled status, got %s", cancelled.Status)
		}
	})
}
