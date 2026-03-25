package schedulehandler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	schedulemodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/model"
	scheduleusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/usecase"
)

type scheduleServiceStub struct {
	createFn func(ctx context.Context, command schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error)
}

func (s scheduleServiceStub) Create(ctx context.Context, command schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
	return s.createFn(ctx, command)
}

func TestCreateScheduleMapsConflict(t *testing.T) {
	t.Parallel()

	handler := New(scheduleServiceStub{
		createFn: func(context.Context, schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
			return schedulemodel.Schedule{}, scheduleusecase.ErrScheduleExists
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/rooms/00000000-0000-0000-0000-000000000010/schedule/create", bytes.NewBufferString(`{"daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`))
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.CreateSchedule(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}
}

func TestCreateScheduleRejectsInvalidRoomID(t *testing.T) {
	t.Parallel()

	called := false
	handler := New(scheduleServiceStub{
		createFn: func(context.Context, schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
			called = true
			return schedulemodel.Schedule{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/rooms/not-a-uuid/schedule/create", bytes.NewBufferString(`{"daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`))
	req.SetPathValue("roomId", "not-a-uuid")
	rec := httptest.NewRecorder()
	handler.CreateSchedule(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	if called {
		t.Fatal("expected service.Create not to be called")
	}
}

func TestCreateScheduleRejectsInvalidBody(t *testing.T) {
	t.Parallel()

	called := false
	handler := New(scheduleServiceStub{
		createFn: func(context.Context, schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
			called = true
			return schedulemodel.Schedule{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/rooms/00000000-0000-0000-0000-000000000010/schedule/create", bytes.NewBufferString(`{"daysOfWeek":[1],`))
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.CreateSchedule(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	if called {
		t.Fatal("expected service.Create not to be called")
	}
}

func TestCreateScheduleMapsInvalidRequest(t *testing.T) {
	t.Parallel()

	handler := New(scheduleServiceStub{
		createFn: func(context.Context, schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
			return schedulemodel.Schedule{}, scheduleusecase.ErrInvalidRequest
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/rooms/00000000-0000-0000-0000-000000000010/schedule/create", bytes.NewBufferString(`{"daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`))
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.CreateSchedule(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCreateScheduleMapsRoomNotFound(t *testing.T) {
	t.Parallel()

	handler := New(scheduleServiceStub{
		createFn: func(context.Context, schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
			return schedulemodel.Schedule{}, scheduleusecase.ErrRoomNotFound
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/rooms/00000000-0000-0000-0000-000000000010/schedule/create", bytes.NewBufferString(`{"daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`))
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.CreateSchedule(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestCreateScheduleMapsInternalError(t *testing.T) {
	t.Parallel()

	handler := New(scheduleServiceStub{
		createFn: func(context.Context, schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
			return schedulemodel.Schedule{}, errors.New("database down")
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/rooms/00000000-0000-0000-0000-000000000010/schedule/create", bytes.NewBufferString(`{"daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`))
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.CreateSchedule(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestCreateScheduleSuccess(t *testing.T) {
	t.Parallel()

	var got schedulemodel.CreateScheduleCommand
	handler := New(scheduleServiceStub{
		createFn: func(_ context.Context, command schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
			got = command
			return schedulemodel.Schedule{
				ID:         "00000000-0000-0000-0000-000000000111",
				RoomID:     command.RoomID,
				DaysOfWeek: command.DaysOfWeek,
				StartTime:  command.StartTime,
				EndTime:    command.EndTime,
			}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/rooms/00000000-0000-0000-0000-000000000010/schedule/create", bytes.NewBufferString(`{"daysOfWeek":[1,3],"startTime":"09:00","endTime":"10:00"}`))
	req.SetPathValue("roomId", "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()
	handler.CreateSchedule(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	if got.RoomID != "00000000-0000-0000-0000-000000000010" {
		t.Fatalf("unexpected room id in command: %s", got.RoomID)
	}

	if len(got.DaysOfWeek) != 2 || got.DaysOfWeek[0] != 1 || got.DaysOfWeek[1] != 3 {
		t.Fatalf("unexpected days in command: %v", got.DaysOfWeek)
	}

	var response createScheduleResponse
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Schedule.ID != "00000000-0000-0000-0000-000000000111" {
		t.Fatalf("unexpected response schedule id: %s", response.Schedule.ID)
	}
}
