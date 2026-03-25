package slothandler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	slotmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/model"
	slotusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/usecase"
)

type slotServiceStub struct {
	listFn func(ctx context.Context, query slotmodel.ListSlotsQuery) ([]slotmodel.Slot, error)
}

func (s slotServiceStub) List(ctx context.Context, query slotmodel.ListSlotsQuery) ([]slotmodel.Slot, error) {
	return s.listFn(ctx, query)
}

func TestHandlerListSlotsRejectsInvalidRoomID(t *testing.T) {
	t.Parallel()

	called := false
	handler := New(slotServiceStub{
		listFn: func(context.Context, slotmodel.ListSlotsQuery) ([]slotmodel.Slot, error) {
			called = true
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/rooms/bad-id/slots/list?date=2026-03-24", nil)
	req.SetPathValue("roomId", "bad-id")
	rec := httptest.NewRecorder()
	handler.ListSlots(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	if called {
		t.Fatal("expected service.List not to be called")
	}

	assertErrorCode(t, rec.Body.Bytes(), "INVALID_REQUEST")
}

func TestHandlerListSlotsRequiresDate(t *testing.T) {
	t.Parallel()

	called := false
	handler := New(slotServiceStub{
		listFn: func(context.Context, slotmodel.ListSlotsQuery) ([]slotmodel.Slot, error) {
			called = true
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/rooms/00000000-0000-0000-0000-000000000010/slots/list", nil)
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.ListSlots(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	if called {
		t.Fatal("expected service.List not to be called")
	}

	assertErrorCode(t, rec.Body.Bytes(), "INVALID_REQUEST")
}

func TestHandlerListSlotsRejectsInvalidDate(t *testing.T) {
	t.Parallel()

	called := false
	handler := New(slotServiceStub{
		listFn: func(context.Context, slotmodel.ListSlotsQuery) ([]slotmodel.Slot, error) {
			called = true
			return nil, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/rooms/00000000-0000-0000-0000-000000000010/slots/list?date=24-03-2026", nil)
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.ListSlots(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	if called {
		t.Fatal("expected service.List not to be called")
	}

	assertErrorCode(t, rec.Body.Bytes(), "INVALID_REQUEST")
}

func TestHandlerListSlotsMapsInvalidRequest(t *testing.T) {
	t.Parallel()

	handler := New(slotServiceStub{
		listFn: func(context.Context, slotmodel.ListSlotsQuery) ([]slotmodel.Slot, error) {
			return nil, slotusecase.ErrInvalidRequest
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/rooms/00000000-0000-0000-0000-000000000010/slots/list?date=2026-03-24", nil)
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.ListSlots(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	assertErrorCode(t, rec.Body.Bytes(), "INVALID_REQUEST")
}

func TestHandlerListSlotsMapsRoomNotFound(t *testing.T) {
	t.Parallel()

	handler := New(slotServiceStub{
		listFn: func(context.Context, slotmodel.ListSlotsQuery) ([]slotmodel.Slot, error) {
			return nil, slotusecase.ErrRoomNotFound
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/rooms/00000000-0000-0000-0000-000000000010/slots/list?date=2026-03-24", nil)
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.ListSlots(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}

	assertErrorCode(t, rec.Body.Bytes(), "ROOM_NOT_FOUND")
}

func TestHandlerListSlotsMapsInternalError(t *testing.T) {
	t.Parallel()

	handler := New(slotServiceStub{
		listFn: func(context.Context, slotmodel.ListSlotsQuery) ([]slotmodel.Slot, error) {
			return nil, errors.New("db timeout")
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/rooms/00000000-0000-0000-0000-000000000010/slots/list?date=2026-03-24", nil)
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.ListSlots(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}

	assertErrorCode(t, rec.Body.Bytes(), "INTERNAL_ERROR")
}

func TestHandlerListSlotsReturnsOK(t *testing.T) {
	t.Parallel()

	var got slotmodel.ListSlotsQuery
	handler := New(slotServiceStub{
		listFn: func(_ context.Context, query slotmodel.ListSlotsQuery) ([]slotmodel.Slot, error) {
			got = query
			return []slotmodel.Slot{
				{
					ID:     "00000000-0000-0000-0000-000000000030",
					RoomID: "00000000-0000-0000-0000-000000000010",
					Start:  time.Date(2026, 3, 24, 9, 0, 0, 0, time.UTC),
					End:    time.Date(2026, 3, 24, 9, 30, 0, 0, time.UTC),
				},
			}, nil
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/rooms/00000000-0000-0000-0000-000000000010/slots/list?date=2026-03-24", nil)
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.ListSlots(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	if got.RoomID != "00000000-0000-0000-0000-000000000010" {
		t.Fatalf("unexpected room id %q", got.RoomID)
	}

	expectedDate := time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC)
	if !got.Date.Equal(expectedDate) {
		t.Fatalf("expected date %v, got %v", expectedDate, got.Date)
	}

	var response struct {
		Slots []struct {
			ID     string `json:"id"`
			RoomID string `json:"roomId"`
			Start  string `json:"start"`
			End    string `json:"end"`
		} `json:"slots"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if len(response.Slots) != 1 {
		t.Fatalf("expected 1 slot, got %d", len(response.Slots))
	}

	if response.Slots[0].Start != "2026-03-24T09:00:00Z" || response.Slots[0].End != "2026-03-24T09:30:00Z" {
		t.Fatalf("unexpected slot timestamps: %+v", response.Slots[0])
	}
}

func assertErrorCode(t *testing.T, body []byte, expectedCode string) {
	t.Helper()

	var response struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}

	if response.Error.Code != expectedCode {
		t.Fatalf("expected error code %q, got %q", expectedCode, response.Error.Code)
	}
}
