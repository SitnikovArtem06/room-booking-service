package roomusecase

import (
	"context"
	"errors"
	"testing"

	roommodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/model"
)

type roomRepositoryStub struct {
	createFn func(ctx context.Context, command roommodel.CreateRoomCommand) (roommodel.Room, error)
	listFn   func(ctx context.Context) ([]roommodel.Room, error)
}

func (s roomRepositoryStub) Create(ctx context.Context, command roommodel.CreateRoomCommand) (roommodel.Room, error) {
	if s.createFn == nil {
		return roommodel.Room{}, nil
	}

	return s.createFn(ctx, command)
}

func (s roomRepositoryStub) List(ctx context.Context) ([]roommodel.Room, error) {
	if s.listFn == nil {
		return nil, nil
	}

	return s.listFn(ctx)
}

func TestService_Create(t *testing.T) {
	t.Run("trims description and delegates to repository", func(t *testing.T) {
		var got roommodel.CreateRoomCommand
		service := New(roomRepositoryStub{
			createFn: func(_ context.Context, command roommodel.CreateRoomCommand) (roommodel.Room, error) {
				got = command
				return roommodel.Room{Name: command.Name, Description: command.Description, Capacity: command.Capacity}, nil
			},
		})

		description := "  Focus room  "
		capacity := 5
		command := roommodel.CreateRoomCommand{
			Name:        "  Room A  ",
			Description: &description,
			Capacity:    &capacity,
		}

		room, err := service.Create(context.Background(), command)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		if got.Name != command.Name {
			t.Fatalf("expected name %q, got %q", command.Name, got.Name)
		}

		if got.Description == nil || *got.Description != "Focus room" {
			t.Fatalf("expected trimmed description, got %#v", got.Description)
		}

		if room.Name != command.Name {
			t.Fatalf("expected room name %q, got %q", command.Name, room.Name)
		}
	})

	t.Run("rejects non-positive capacity and does not call repository", func(t *testing.T) {
		capacity := 0
		var createCalls int
		service := New(roomRepositoryStub{
			createFn: func(context.Context, roommodel.CreateRoomCommand) (roommodel.Room, error) {
				createCalls++
				return roommodel.Room{}, nil
			},
		})

		if _, err := service.Create(context.Background(), roommodel.CreateRoomCommand{
			Name:     "Room A",
			Capacity: &capacity,
		}); !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("expected ErrInvalidRequest, got %v", err)
		}

		if createCalls != 0 {
			t.Fatalf("expected repository create not to be called, got %d calls", createCalls)
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		expectedErr := errors.New("repository failed")
		service := New(roomRepositoryStub{
			createFn: func(context.Context, roommodel.CreateRoomCommand) (roommodel.Room, error) {
				return roommodel.Room{}, expectedErr
			},
		})

		if _, err := service.Create(context.Background(), roommodel.CreateRoomCommand{Name: "Room A"}); !errors.Is(err, expectedErr) {
			t.Fatalf("expected %v, got %v", expectedErr, err)
		}
	})
}

func TestService_List(t *testing.T) {
	t.Run("returns rooms from repository", func(t *testing.T) {
		expected := []roommodel.Room{
			{ID: "room-1", Name: "A"},
			{ID: "room-2", Name: "B"},
		}
		service := New(roomRepositoryStub{
			listFn: func(context.Context) ([]roommodel.Room, error) {
				return expected, nil
			},
		})

		rooms, err := service.List(context.Background())
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}

		if len(rooms) != len(expected) {
			t.Fatalf("expected %d rooms, got %d", len(expected), len(rooms))
		}

		for i := range rooms {
			if rooms[i] != expected[i] {
				t.Fatalf("expected room %+v at index %d, got %+v", expected[i], i, rooms[i])
			}
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		expectedErr := errors.New("repository list failed")
		service := New(roomRepositoryStub{
			listFn: func(context.Context) ([]roommodel.Room, error) {
				return nil, expectedErr
			},
		})

		if _, err := service.List(context.Background()); !errors.Is(err, expectedErr) {
			t.Fatalf("expected %v, got %v", expectedErr, err)
		}
	})
}
