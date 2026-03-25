package bookinghandler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	bookingmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/model"
	bookingusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/usecase"
)

type bookingServiceStub struct {
	createFn  func(ctx context.Context, command bookingmodel.CreateBookingCommand) (bookingmodel.Booking, error)
	listAllFn func(ctx context.Context, query bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, bookingmodel.Pagination, error)
	listMyFn  func(ctx context.Context, query bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error)
	cancelFn  func(ctx context.Context, command bookingmodel.CancelBookingCommand) (bookingmodel.Booking, error)
}

func (s bookingServiceStub) Create(ctx context.Context, command bookingmodel.CreateBookingCommand) (bookingmodel.Booking, error) {
	return s.createFn(ctx, command)
}

func (s bookingServiceStub) ListAll(ctx context.Context, query bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, bookingmodel.Pagination, error) {
	return s.listAllFn(ctx, query)
}

func (s bookingServiceStub) ListMy(ctx context.Context, query bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error) {
	return s.listMyFn(ctx, query)
}

func (s bookingServiceStub) Cancel(ctx context.Context, command bookingmodel.CancelBookingCommand) (bookingmodel.Booking, error) {
	return s.cancelFn(ctx, command)
}

func newBookingHandlerStub() bookingServiceStub {
	return bookingServiceStub{
		createFn: func(context.Context, bookingmodel.CreateBookingCommand) (bookingmodel.Booking, error) {
			return bookingmodel.Booking{}, nil
		},
		listAllFn: func(context.Context, bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, bookingmodel.Pagination, error) {
			return nil, bookingmodel.Pagination{}, nil
		},
		listMyFn: func(context.Context, bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error) {
			return nil, nil
		},
		cancelFn: func(context.Context, bookingmodel.CancelBookingCommand) (bookingmodel.Booking, error) {
			return bookingmodel.Booking{}, nil
		},
	}
}

func TestCreateBookingRejectsInvalidBody(t *testing.T) {
	t.Parallel()

	stub := newBookingHandlerStub()
	stub.createFn = func(context.Context, bookingmodel.CreateBookingCommand) (bookingmodel.Booking, error) {
		t.Fatal("Create must not be called for invalid body")
		return bookingmodel.Booking{}, nil
	}

	req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()
	New(stub).CreateBooking(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCreateBookingRejectsInvalidSlotID(t *testing.T) {
	t.Parallel()

	stub := newBookingHandlerStub()
	stub.createFn = func(context.Context, bookingmodel.CreateBookingCommand) (bookingmodel.Booking, error) {
		t.Fatal("Create must not be called for invalid slot id")
		return bookingmodel.Booking{}, nil
	}

	req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBufferString(`{"slotId":"invalid"}`))
	rec := httptest.NewRecorder()
	New(stub).CreateBooking(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCreateBookingMapsServiceErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		statusCode int
	}{
		{name: "invalid request", err: bookingusecase.ErrInvalidRequest, statusCode: http.StatusBadRequest},
		{name: "slot not found", err: bookingusecase.ErrSlotNotFound, statusCode: http.StatusNotFound},
		{name: "slot already booked", err: bookingusecase.ErrSlotAlreadyBooked, statusCode: http.StatusConflict},
		{name: "internal", err: errors.New("boom"), statusCode: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stub := newBookingHandlerStub()
			stub.createFn = func(context.Context, bookingmodel.CreateBookingCommand) (bookingmodel.Booking, error) {
				return bookingmodel.Booking{}, tc.err
			}

			req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBufferString(`{"slotId":"00000000-0000-0000-0000-000000000001"}`))
			rec := httptest.NewRecorder()
			New(stub).CreateBooking(rec, req)

			if rec.Code != tc.statusCode {
				t.Fatalf("expected %d, got %d", tc.statusCode, rec.Code)
			}
		})
	}
}

func TestCreateBookingSuccess(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	stub := newBookingHandlerStub()
	stub.createFn = func(context.Context, bookingmodel.CreateBookingCommand) (bookingmodel.Booking, error) {
		return bookingmodel.Booking{
			ID:        "00000000-0000-0000-0000-000000000010",
			SlotID:    "00000000-0000-0000-0000-000000000001",
			UserID:    "00000000-0000-0000-0000-000000000002",
			Status:    bookingmodel.StatusActive,
			CreatedAt: &createdAt,
		}, nil
	}

	req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBufferString(`{"slotId":"00000000-0000-0000-0000-000000000001"}`))
	rec := httptest.NewRecorder()
	New(stub).CreateBooking(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	var response createBookingResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Booking.ID == "" {
		t.Fatal("expected booking id in response")
	}
	if response.Booking.CreatedAt == nil {
		t.Fatal("expected createdAt in response")
	}
}

func TestListBookingsRejectsInvalidPage(t *testing.T) {
	t.Parallel()

	stub := newBookingHandlerStub()
	stub.listAllFn = func(context.Context, bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, bookingmodel.Pagination, error) {
		t.Fatal("ListAll must not be called for invalid page")
		return nil, bookingmodel.Pagination{}, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=abc", nil)
	rec := httptest.NewRecorder()
	New(stub).ListBookings(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestListBookingsRejectsInvalidPageSize(t *testing.T) {
	t.Parallel()

	stub := newBookingHandlerStub()
	stub.listAllFn = func(context.Context, bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, bookingmodel.Pagination, error) {
		t.Fatal("ListAll must not be called for invalid pageSize")
		return nil, bookingmodel.Pagination{}, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=1&pageSize=abc", nil)
	rec := httptest.NewRecorder()
	New(stub).ListBookings(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestListBookingsMapsServiceErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		statusCode int
	}{
		{name: "invalid request", err: bookingusecase.ErrInvalidRequest, statusCode: http.StatusBadRequest},
		{name: "internal", err: errors.New("boom"), statusCode: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stub := newBookingHandlerStub()
			stub.listAllFn = func(context.Context, bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, bookingmodel.Pagination, error) {
				return nil, bookingmodel.Pagination{}, tc.err
			}

			req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=1&pageSize=10", nil)
			rec := httptest.NewRecorder()
			New(stub).ListBookings(rec, req)

			if rec.Code != tc.statusCode {
				t.Fatalf("expected %d, got %d", tc.statusCode, rec.Code)
			}
		})
	}
}

func TestListBookingsSuccessWithDefaults(t *testing.T) {
	t.Parallel()

	stub := newBookingHandlerStub()
	stub.listAllFn = func(_ context.Context, query bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, bookingmodel.Pagination, error) {
		if query.Page != 1 || query.PageSize != 20 {
			t.Fatalf("unexpected query: %+v", query)
		}

		return []bookingmodel.Booking{
				{
					ID:     "00000000-0000-0000-0000-000000000010",
					SlotID: "00000000-0000-0000-0000-000000000001",
					UserID: "00000000-0000-0000-0000-000000000002",
					Status: bookingmodel.StatusActive,
				},
			},
			bookingmodel.Pagination{Page: 1, PageSize: 20, Total: 1},
			nil
	}

	req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
	rec := httptest.NewRecorder()
	New(stub).ListBookings(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestListMyBookingsMapsServiceErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		statusCode int
	}{
		{name: "invalid request", err: bookingusecase.ErrInvalidRequest, statusCode: http.StatusBadRequest},
		{name: "internal", err: errors.New("boom"), statusCode: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stub := newBookingHandlerStub()
			stub.listMyFn = func(context.Context, bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error) {
				return nil, tc.err
			}

			req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
			rec := httptest.NewRecorder()
			New(stub).ListMyBookings(rec, req)

			if rec.Code != tc.statusCode {
				t.Fatalf("expected %d, got %d", tc.statusCode, rec.Code)
			}
		})
	}
}

func TestListMyBookingsSuccess(t *testing.T) {
	t.Parallel()

	stub := newBookingHandlerStub()
	stub.listMyFn = func(context.Context, bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error) {
		return []bookingmodel.Booking{
			{
				ID:     "00000000-0000-0000-0000-000000000020",
				SlotID: "00000000-0000-0000-0000-000000000001",
				UserID: "00000000-0000-0000-0000-000000000002",
				Status: bookingmodel.StatusCancelled,
			},
		}, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	rec := httptest.NewRecorder()
	New(stub).ListMyBookings(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestCancelBookingRejectsInvalidPath(t *testing.T) {
	t.Parallel()

	stub := newBookingHandlerStub()
	stub.cancelFn = func(context.Context, bookingmodel.CancelBookingCommand) (bookingmodel.Booking, error) {
		t.Fatal("Cancel must not be called for invalid path")
		return bookingmodel.Booking{}, nil
	}

	req := httptest.NewRequest(http.MethodPost, "/bookings/00000000-0000-0000-0000-000000000001", bytes.NewBuffer(nil))
	rec := httptest.NewRecorder()
	New(stub).CancelBooking(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCancelBookingRejectsInvalidBookingID(t *testing.T) {
	t.Parallel()

	stub := newBookingHandlerStub()
	stub.cancelFn = func(context.Context, bookingmodel.CancelBookingCommand) (bookingmodel.Booking, error) {
		t.Fatal("Cancel must not be called for invalid booking id")
		return bookingmodel.Booking{}, nil
	}

	req := httptest.NewRequest(http.MethodPost, "/bookings/not-a-uuid/cancel", bytes.NewBuffer(nil))
	req.SetPathValue("bookingId", "not-a-uuid")
	rec := httptest.NewRecorder()
	New(stub).CancelBooking(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCancelBookingMapsErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		statusCode int
	}{
		{name: "invalid request", err: bookingusecase.ErrInvalidRequest, statusCode: http.StatusBadRequest},
		{name: "forbidden", err: bookingusecase.ErrForbidden, statusCode: http.StatusForbidden},
		{name: "not found", err: bookingusecase.ErrBookingNotFound, statusCode: http.StatusNotFound},
		{name: "internal", err: errors.New("boom"), statusCode: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stub := newBookingHandlerStub()
			stub.cancelFn = func(context.Context, bookingmodel.CancelBookingCommand) (bookingmodel.Booking, error) {
				return bookingmodel.Booking{}, tc.err
			}

			req := httptest.NewRequest(http.MethodPost, "/bookings/00000000-0000-0000-0000-000000000001/cancel", bytes.NewBuffer(nil))
			req.SetPathValue("bookingId", "00000000-0000-0000-0000-000000000001")
			rec := httptest.NewRecorder()
			New(stub).CancelBooking(rec, req)

			if rec.Code != tc.statusCode {
				t.Fatalf("expected %d, got %d", tc.statusCode, rec.Code)
			}
		})
	}
}

func TestCancelBookingSuccess(t *testing.T) {
	t.Parallel()

	stub := newBookingHandlerStub()
	stub.cancelFn = func(context.Context, bookingmodel.CancelBookingCommand) (bookingmodel.Booking, error) {
		return bookingmodel.Booking{
			ID:     "00000000-0000-0000-0000-000000000001",
			SlotID: "00000000-0000-0000-0000-000000000002",
			UserID: "00000000-0000-0000-0000-000000000003",
			Status: bookingmodel.StatusCancelled,
		}, nil
	}

	req := httptest.NewRequest(http.MethodPost, "/bookings/00000000-0000-0000-0000-000000000001/cancel", bytes.NewBuffer(nil))
	req.SetPathValue("bookingId", "00000000-0000-0000-0000-000000000001")
	rec := httptest.NewRecorder()
	New(stub).CancelBooking(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestParseIntQuery(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=7&pageSize=bad", nil)

	page, err := parseIntQuery(req, "page", 1)
	if err != nil || page != 7 {
		t.Fatalf("expected page=7 and nil error, got page=%d err=%v", page, err)
	}

	fallback, err := parseIntQuery(req, "missing", 42)
	if err != nil || fallback != 42 {
		t.Fatalf("expected fallback=42 and nil error, got value=%d err=%v", fallback, err)
	}

	if _, err := parseIntQuery(req, "pageSize", 20); err == nil {
		t.Fatal("expected parse error for invalid integer")
	}
}
