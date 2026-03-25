package roomhandler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	roommodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/model"
	roomusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/usecase"
)

type roomServiceStub struct {
	createFn func(ctx context.Context, command roommodel.CreateRoomCommand) (roommodel.Room, error)
	listFn   func(ctx context.Context) ([]roommodel.Room, error)
}

func (s roomServiceStub) Create(ctx context.Context, command roommodel.CreateRoomCommand) (roommodel.Room, error) {
	if s.createFn == nil {
		return roommodel.Room{}, nil
	}

	return s.createFn(ctx, command)
}

func (s roomServiceStub) List(ctx context.Context) ([]roommodel.Room, error) {
	if s.listFn == nil {
		return nil, nil
	}

	return s.listFn(ctx)
}

func TestHandler_ListRooms(t *testing.T) {
	t.Run("returns internal error when service fails", func(t *testing.T) {
		expectedErr := errors.New("list failed")
		handler := New(roomServiceStub{
			listFn: func(context.Context) ([]roommodel.Room, error) {
				return nil, expectedErr
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/rooms/list", http.NoBody)
		rec := httptest.NewRecorder()
		handler.ListRooms(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}
	})

	t.Run("returns empty rooms list", func(t *testing.T) {
		handler := New(roomServiceStub{
			listFn: func(context.Context) ([]roommodel.Room, error) {
				return nil, nil
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/rooms/list", http.NoBody)
		rec := httptest.NewRecorder()
		handler.ListRooms(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}

		if !strings.Contains(rec.Body.String(), `"rooms":[]`) {
			t.Fatalf("expected empty rooms array, got body: %s", rec.Body.String())
		}
	})

	t.Run("returns mapped rooms and formatted createdAt", func(t *testing.T) {
		description := "Focus room"
		capacity := 8
		createdAt := time.Date(2026, time.March, 1, 10, 30, 0, 0, time.FixedZone("UTC+3", 3*60*60))
		handler := New(roomServiceStub{
			listFn: func(context.Context) ([]roommodel.Room, error) {
				return []roommodel.Room{
					{
						ID:          "room-1",
						Name:        "No CreatedAt",
						Description: &description,
						Capacity:    &capacity,
					},
					{
						ID:        "room-2",
						Name:      "Has CreatedAt",
						CreatedAt: &createdAt,
					},
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/rooms/list", http.NoBody)
		rec := httptest.NewRecorder()
		handler.ListRooms(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}

		var response listRoomsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if len(response.Rooms) != 2 {
			t.Fatalf("expected 2 rooms, got %d", len(response.Rooms))
		}

		if response.Rooms[0].CreatedAt != nil {
			t.Fatalf("expected first room createdAt to be nil, got %v", *response.Rooms[0].CreatedAt)
		}

		expectedCreatedAt := createdAt.UTC().Format("2006-01-02T15:04:05Z")
		if response.Rooms[1].CreatedAt == nil || *response.Rooms[1].CreatedAt != expectedCreatedAt {
			t.Fatalf("expected second room createdAt %q, got %#v", expectedCreatedAt, response.Rooms[1].CreatedAt)
		}
	})
}

func TestHandler_CreateRoom(t *testing.T) {
	t.Run("returns bad request on invalid body", func(t *testing.T) {
		handler := New(roomServiceStub{})

		req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString("{"))
		rec := httptest.NewRecorder()
		handler.CreateRoom(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("returns bad request on empty name and does not call service", func(t *testing.T) {
		var createCalls int
		handler := New(roomServiceStub{
			createFn: func(context.Context, roommodel.CreateRoomCommand) (roommodel.Room, error) {
				createCalls++
				return roommodel.Room{}, nil
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString(`{"name":"   "}`))
		rec := httptest.NewRecorder()
		handler.CreateRoom(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}

		if createCalls != 0 {
			t.Fatalf("expected service create not to be called, got %d calls", createCalls)
		}
	})

	t.Run("maps wrapped validation error to bad request", func(t *testing.T) {
		handler := New(roomServiceStub{
			createFn: func(context.Context, roommodel.CreateRoomCommand) (roommodel.Room, error) {
				return roommodel.Room{}, fmt.Errorf("wrapped: %w", roomusecase.ErrInvalidRequest)
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString(`{"name":"Room A","capacity":0}`))
		rec := httptest.NewRecorder()
		handler.CreateRoom(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("returns internal error on unexpected service error", func(t *testing.T) {
		handler := New(roomServiceStub{
			createFn: func(context.Context, roommodel.CreateRoomCommand) (roommodel.Room, error) {
				return roommodel.Room{}, errors.New("database unavailable")
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString(`{"name":"Room A"}`))
		rec := httptest.NewRecorder()
		handler.CreateRoom(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}
	})

	t.Run("trims only name and returns created room", func(t *testing.T) {
		var got roommodel.CreateRoomCommand
		createdAt := time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)
		handler := New(roomServiceStub{
			createFn: func(_ context.Context, command roommodel.CreateRoomCommand) (roommodel.Room, error) {
				got = command
				return roommodel.Room{
					ID:          "room-id",
					Name:        command.Name,
					Description: command.Description,
					Capacity:    command.Capacity,
					CreatedAt:   &createdAt,
				}, nil
			},
		})

		req := httptest.NewRequest(
			http.MethodPost,
			"/rooms/create",
			bytes.NewBufferString(`{"name":"  Room A  ","description":"  Focus room  ","capacity":5}`),
		)
		rec := httptest.NewRecorder()
		handler.CreateRoom(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d", rec.Code)
		}

		if got.Name != "Room A" {
			t.Fatalf("expected trimmed name, got %q", got.Name)
		}

		if got.Description == nil || *got.Description != "  Focus room  " {
			t.Fatalf("expected description unchanged in handler, got %#v", got.Description)
		}

		var response createRoomResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		expectedCreatedAt := createdAt.Format("2006-01-02T15:04:05Z")
		if response.Room.CreatedAt == nil || *response.Room.CreatedAt != expectedCreatedAt {
			t.Fatalf("expected createdAt %q, got %#v", expectedCreatedAt, response.Room.CreatedAt)
		}
	})
}
