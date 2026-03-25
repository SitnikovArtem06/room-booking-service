package scheduleusecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	schedulemodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/model"
	schedulerepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/repository"
)

type scheduleRepositoryStub struct {
	ensureRoomExistsFn func(ctx context.Context, roomID string) error
	createScheduleFn   func(ctx context.Context, command schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error)
}

func (s scheduleRepositoryStub) EnsureRoomExists(ctx context.Context, roomID string) error {
	if s.ensureRoomExistsFn == nil {
		return nil
	}

	return s.ensureRoomExistsFn(ctx, roomID)
}

func (s scheduleRepositoryStub) CreateSchedule(ctx context.Context, command schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
	if s.createScheduleFn == nil {
		return schedulemodel.Schedule{}, nil
	}

	return s.createScheduleFn(ctx, command)
}

func TestCreateRejectsInvalidDays(t *testing.T) {
	t.Parallel()

	service := New(scheduleRepositoryStub{})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{0, 1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestCreateRejectsEmptyDays(t *testing.T) {
	t.Parallel()

	service := New(scheduleRepositoryStub{})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestCreateRejectsInvalidStartTime(t *testing.T) {
	t.Parallel()

	service := New(scheduleRepositoryStub{})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1},
		StartTime:  "09-00",
		EndTime:    "10:00",
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestCreateRejectsInvalidEndTime(t *testing.T) {
	t.Parallel()

	service := New(scheduleRepositoryStub{})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10-00",
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestCreateRejectsNotIncreasingTimeRange(t *testing.T) {
	t.Parallel()

	service := New(scheduleRepositoryStub{})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1},
		StartTime:  "10:00",
		EndTime:    "09:00",
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestCreateRejectsInvalidDuration(t *testing.T) {
	t.Parallel()

	service := New(scheduleRepositoryStub{})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "09:15",
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestCreateRejectsDurationNotMultipleOfSlot(t *testing.T) {
	t.Parallel()

	service := New(scheduleRepositoryStub{})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "09:45",
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest, got %v", err)
	}
}

func TestCreateMapsRoomNotFound(t *testing.T) {
	t.Parallel()

	service := New(scheduleRepositoryStub{
		ensureRoomExistsFn: func(context.Context, string) error {
			return schedulerepository.ErrRoomNotFound
		},
	})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestCreatePropagatesEnsureRoomExistsError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("db unavailable")
	service := New(scheduleRepositoryStub{
		ensureRoomExistsFn: func(context.Context, string) error {
			return expectedErr
		},
	})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected propagated ensure-room error, got %v", err)
	}
}

func TestCreateMapsScheduleExists(t *testing.T) {
	t.Parallel()

	service := New(scheduleRepositoryStub{
		createScheduleFn: func(context.Context, schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
			return schedulemodel.Schedule{}, schedulerepository.ErrScheduleExists
		},
	})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if !errors.Is(err, ErrScheduleExists) {
		t.Fatalf("expected ErrScheduleExists, got %v", err)
	}
}

func TestCreatePropagatesCreateScheduleError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("create failed")
	service := New(scheduleRepositoryStub{
		createScheduleFn: func(context.Context, schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
			return schedulemodel.Schedule{}, expectedErr
		},
	})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected propagated create-schedule error, got %v", err)
	}
}

func TestCreateNormalizesDays(t *testing.T) {
	t.Parallel()

	var got schedulemodel.CreateScheduleCommand
	service := New(scheduleRepositoryStub{
		createScheduleFn: func(_ context.Context, command schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
			got = command
			return schedulemodel.Schedule{RoomID: command.RoomID, DaysOfWeek: command.DaysOfWeek, StartTime: command.StartTime, EndTime: command.EndTime}, nil
		},
	})

	_, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{5, 1, 5, 3},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	expected := []int{1, 3, 5}
	if len(got.DaysOfWeek) != len(expected) {
		t.Fatalf("unexpected normalized days length: %v", got.DaysOfWeek)
	}

	for i := range expected {
		if got.DaysOfWeek[i] != expected[i] {
			t.Fatalf("expected normalized days %v, got %v", expected, got.DaysOfWeek)
		}
	}
}

func TestCreateSuccessReturnsSchedule(t *testing.T) {
	t.Parallel()

	expected := schedulemodel.Schedule{
		ID:         "00000000-0000-0000-0000-000000000111",
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1, 3},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}

	service := New(scheduleRepositoryStub{
		createScheduleFn: func(context.Context, schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
			return expected, nil
		},
	})

	got, err := service.Create(context.Background(), schedulemodel.CreateScheduleCommand{
		RoomID:     expected.RoomID,
		DaysOfWeek: []int{3, 1},
		StartTime:  expected.StartTime,
		EndTime:    expected.EndTime,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}
