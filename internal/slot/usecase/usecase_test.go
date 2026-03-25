package slotusecase

import (
	"context"
	"errors"
	"testing"
	"time"

	slotmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/model"
	slotrepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/repository"
)

type slotRepositoryStub struct {
	roomExistsFn       func(ctx context.Context, roomID string) (bool, error)
	findScheduleFn     func(ctx context.Context, roomID string) (slotmodel.ScheduleSnapshot, bool, error)
	ensureSlotsForDate func(ctx context.Context, roomID string, scheduleID string, intervals []slotmodel.SlotInterval) error
	listAvailableFn    func(ctx context.Context, roomID string, dateStart time.Time, dateEnd time.Time) ([]slotmodel.Slot, error)
}

func (s slotRepositoryStub) RoomExists(ctx context.Context, roomID string) (bool, error) {
	return s.roomExistsFn(ctx, roomID)
}

func (s slotRepositoryStub) FindScheduleByRoomID(ctx context.Context, roomID string) (slotmodel.ScheduleSnapshot, bool, error) {
	return s.findScheduleFn(ctx, roomID)
}

func (s slotRepositoryStub) EnsureSlotsForDate(ctx context.Context, roomID string, scheduleID string, intervals []slotmodel.SlotInterval) error {
	return s.ensureSlotsForDate(ctx, roomID, scheduleID, intervals)
}

func (s slotRepositoryStub) ListAvailableForDate(ctx context.Context, roomID string, dateStart time.Time, dateEnd time.Time) ([]slotmodel.Slot, error) {
	return s.listAvailableFn(ctx, roomID, dateStart, dateEnd)
}

type txManagerStub struct {
	withinTxFn func(parent context.Context, fn func(ctx context.Context) error) error
}

func (s txManagerStub) WithinTx(parent context.Context, fn func(ctx context.Context) error) error {
	return s.withinTxFn(parent, fn)
}

func TestServiceListReturnsTxManagerError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("tx failed")
	service := New(slotRepositoryStub{}, txManagerStub{
		withinTxFn: func(context.Context, func(ctx context.Context) error) error {
			return expectedErr
		},
	})

	_, err := service.List(context.Background(), slotmodel.ListSlotsQuery{
		RoomID: "00000000-0000-0000-0000-000000000010",
		Date:   time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected tx error %v, got %v", expectedErr, err)
	}
}

func TestServiceListReturnsRoomExistsError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("room lookup failed")
	service := New(slotRepositoryStub{
		roomExistsFn: func(context.Context, string) (bool, error) {
			return false, expectedErr
		},
		findScheduleFn: func(context.Context, string) (slotmodel.ScheduleSnapshot, bool, error) {
			t.Fatal("findSchedule must not be called")

			return slotmodel.ScheduleSnapshot{}, false, nil
		},
		ensureSlotsForDate: func(context.Context, string, string, []slotmodel.SlotInterval) error {
			t.Fatal("ensureSlotsForDate must not be called")

			return nil
		},
		listAvailableFn: func(context.Context, string, time.Time, time.Time) ([]slotmodel.Slot, error) {
			t.Fatal("listAvailable must not be called")

			return nil, nil
		},
	}, txManagerStub{
		withinTxFn: func(parent context.Context, fn func(ctx context.Context) error) error {
			return fn(parent)
		},
	})

	_, err := service.List(context.Background(), slotmodel.ListSlotsQuery{
		RoomID: "00000000-0000-0000-0000-000000000010",
		Date:   time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected room exists error %v, got %v", expectedErr, err)
	}
}

func TestServiceListReturnsRoomNotFound(t *testing.T) {
	t.Parallel()

	service := New(slotRepositoryStub{
		roomExistsFn: func(context.Context, string) (bool, error) {
			return false, nil
		},
		findScheduleFn: func(context.Context, string) (slotmodel.ScheduleSnapshot, bool, error) {
			t.Fatal("findSchedule must not be called")

			return slotmodel.ScheduleSnapshot{}, false, nil
		},
		ensureSlotsForDate: func(context.Context, string, string, []slotmodel.SlotInterval) error {
			t.Fatal("ensureSlotsForDate must not be called")

			return nil
		},
		listAvailableFn: func(context.Context, string, time.Time, time.Time) ([]slotmodel.Slot, error) {
			t.Fatal("listAvailable must not be called")

			return nil, nil
		},
	}, txManagerStub{
		withinTxFn: func(parent context.Context, fn func(ctx context.Context) error) error {
			return fn(parent)
		},
	})

	_, err := service.List(context.Background(), slotmodel.ListSlotsQuery{
		RoomID: "00000000-0000-0000-0000-000000000010",
		Date:   time.Now().UTC(),
	})
	if !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestServiceListReturnsFindScheduleError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("find schedule failed")
	service := New(slotRepositoryStub{
		roomExistsFn: func(context.Context, string) (bool, error) {
			return true, nil
		},
		findScheduleFn: func(context.Context, string) (slotmodel.ScheduleSnapshot, bool, error) {
			return slotmodel.ScheduleSnapshot{}, false, expectedErr
		},
		ensureSlotsForDate: func(context.Context, string, string, []slotmodel.SlotInterval) error {
			t.Fatal("ensureSlotsForDate must not be called")

			return nil
		},
		listAvailableFn: func(context.Context, string, time.Time, time.Time) ([]slotmodel.Slot, error) {
			t.Fatal("listAvailable must not be called")

			return nil, nil
		},
	}, txManagerStub{
		withinTxFn: func(parent context.Context, fn func(ctx context.Context) error) error {
			return fn(parent)
		},
	})

	_, err := service.List(context.Background(), slotmodel.ListSlotsQuery{
		RoomID: "00000000-0000-0000-0000-000000000010",
		Date:   time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected find schedule error %v, got %v", expectedErr, err)
	}
}

func TestServiceListReturnsEmptyWhenScheduleMissing(t *testing.T) {
	t.Parallel()

	service := New(slotRepositoryStub{
		roomExistsFn: func(context.Context, string) (bool, error) {
			return true, nil
		},
		findScheduleFn: func(context.Context, string) (slotmodel.ScheduleSnapshot, bool, error) {
			return slotmodel.ScheduleSnapshot{}, false, nil
		},
		ensureSlotsForDate: func(context.Context, string, string, []slotmodel.SlotInterval) error {
			t.Fatal("ensureSlotsForDate must not be called")

			return nil
		},
		listAvailableFn: func(context.Context, string, time.Time, time.Time) ([]slotmodel.Slot, error) {
			t.Fatal("listAvailable must not be called")

			return nil, nil
		},
	}, txManagerStub{
		withinTxFn: func(parent context.Context, fn func(ctx context.Context) error) error {
			return fn(parent)
		},
	})

	slots, err := service.List(context.Background(), slotmodel.ListSlotsQuery{
		RoomID: "00000000-0000-0000-0000-000000000010",
		Date:   time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if slots == nil || len(slots) != 0 {
		t.Fatalf("expected empty non-nil slice, got %#v", slots)
	}
}

func TestServiceListReturnsEmptyWhenScheduleDoesNotMatchDate(t *testing.T) {
	t.Parallel()

	service := New(slotRepositoryStub{
		roomExistsFn: func(context.Context, string) (bool, error) {
			return true, nil
		},
		findScheduleFn: func(context.Context, string) (slotmodel.ScheduleSnapshot, bool, error) {
			return slotmodel.ScheduleSnapshot{
				ID:         "schedule-id",
				DaysOfWeek: []int32{1},
				StartTime:  "09:00",
				EndTime:    "10:00",
			}, true, nil
		},
		ensureSlotsForDate: func(context.Context, string, string, []slotmodel.SlotInterval) error {
			t.Fatal("ensureSlotsForDate must not be called")

			return nil
		},
		listAvailableFn: func(context.Context, string, time.Time, time.Time) ([]slotmodel.Slot, error) {
			t.Fatal("listAvailable must not be called")

			return nil, nil
		},
	}, txManagerStub{
		withinTxFn: func(parent context.Context, fn func(ctx context.Context) error) error {
			return fn(parent)
		},
	})

	slots, err := service.List(context.Background(), slotmodel.ListSlotsQuery{
		RoomID: "00000000-0000-0000-0000-000000000010",
		Date:   time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if slots == nil || len(slots) != 0 {
		t.Fatalf("expected empty non-nil slice, got %#v", slots)
	}
}

func TestServiceListReturnsErrListSlotsWhenStartTimeInvalid(t *testing.T) {
	t.Parallel()

	service := New(slotRepositoryStub{
		roomExistsFn: func(context.Context, string) (bool, error) {
			return true, nil
		},
		findScheduleFn: func(context.Context, string) (slotmodel.ScheduleSnapshot, bool, error) {
			return slotmodel.ScheduleSnapshot{
				ID:         "schedule-id",
				DaysOfWeek: []int32{2},
				StartTime:  "bad-time",
				EndTime:    "10:00",
			}, true, nil
		},
		ensureSlotsForDate: func(context.Context, string, string, []slotmodel.SlotInterval) error {
			t.Fatal("ensureSlotsForDate must not be called")

			return nil
		},
		listAvailableFn: func(context.Context, string, time.Time, time.Time) ([]slotmodel.Slot, error) {
			t.Fatal("listAvailable must not be called")

			return nil, nil
		},
	}, txManagerStub{
		withinTxFn: func(parent context.Context, fn func(ctx context.Context) error) error {
			return fn(parent)
		},
	})

	_, err := service.List(context.Background(), slotmodel.ListSlotsQuery{
		RoomID: "00000000-0000-0000-0000-000000000010",
		Date:   time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, slotrepository.ErrListSlots) {
		t.Fatalf("expected ErrListSlots, got %v", err)
	}
}

func TestServiceListReturnsErrListSlotsWhenEndTimeInvalid(t *testing.T) {
	t.Parallel()

	service := New(slotRepositoryStub{
		roomExistsFn: func(context.Context, string) (bool, error) {
			return true, nil
		},
		findScheduleFn: func(context.Context, string) (slotmodel.ScheduleSnapshot, bool, error) {
			return slotmodel.ScheduleSnapshot{
				ID:         "schedule-id",
				DaysOfWeek: []int32{2},
				StartTime:  "09:00",
				EndTime:    "bad-time",
			}, true, nil
		},
		ensureSlotsForDate: func(context.Context, string, string, []slotmodel.SlotInterval) error {
			t.Fatal("ensureSlotsForDate must not be called")

			return nil
		},
		listAvailableFn: func(context.Context, string, time.Time, time.Time) ([]slotmodel.Slot, error) {
			t.Fatal("listAvailable must not be called")

			return nil, nil
		},
	}, txManagerStub{
		withinTxFn: func(parent context.Context, fn func(ctx context.Context) error) error {
			return fn(parent)
		},
	})

	_, err := service.List(context.Background(), slotmodel.ListSlotsQuery{
		RoomID: "00000000-0000-0000-0000-000000000010",
		Date:   time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, slotrepository.ErrListSlots) {
		t.Fatalf("expected ErrListSlots, got %v", err)
	}
}

func TestServiceListReturnsEnsureSlotsError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("ensure failed")
	service := New(slotRepositoryStub{
		roomExistsFn: func(context.Context, string) (bool, error) {
			return true, nil
		},
		findScheduleFn: func(context.Context, string) (slotmodel.ScheduleSnapshot, bool, error) {
			return slotmodel.ScheduleSnapshot{
				ID:         "schedule-id",
				DaysOfWeek: []int32{2},
				StartTime:  "09:00",
				EndTime:    "10:00",
			}, true, nil
		},
		ensureSlotsForDate: func(context.Context, string, string, []slotmodel.SlotInterval) error {
			return expectedErr
		},
		listAvailableFn: func(context.Context, string, time.Time, time.Time) ([]slotmodel.Slot, error) {
			t.Fatal("listAvailable must not be called")

			return nil, nil
		},
	}, txManagerStub{
		withinTxFn: func(parent context.Context, fn func(ctx context.Context) error) error {
			return fn(parent)
		},
	})

	_, err := service.List(context.Background(), slotmodel.ListSlotsQuery{
		RoomID: "00000000-0000-0000-0000-000000000010",
		Date:   time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected ensure error %v, got %v", expectedErr, err)
	}
}

func TestServiceListReturnsListAvailableError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("list failed")
	service := New(slotRepositoryStub{
		roomExistsFn: func(context.Context, string) (bool, error) {
			return true, nil
		},
		findScheduleFn: func(context.Context, string) (slotmodel.ScheduleSnapshot, bool, error) {
			return slotmodel.ScheduleSnapshot{
				ID:         "schedule-id",
				DaysOfWeek: []int32{2},
				StartTime:  "09:00",
				EndTime:    "10:00",
			}, true, nil
		},
		ensureSlotsForDate: func(context.Context, string, string, []slotmodel.SlotInterval) error {
			return nil
		},
		listAvailableFn: func(context.Context, string, time.Time, time.Time) ([]slotmodel.Slot, error) {
			return nil, expectedErr
		},
	}, txManagerStub{
		withinTxFn: func(parent context.Context, fn func(ctx context.Context) error) error {
			return fn(parent)
		},
	})

	_, err := service.List(context.Background(), slotmodel.ListSlotsQuery{
		RoomID: "00000000-0000-0000-0000-000000000010",
		Date:   time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected list error %v, got %v", expectedErr, err)
	}
}

func TestServiceListReturnsSlotsAndUsesTxContext(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}
	const marker = "tx-context"

	var (
		gotRoomID    string
		gotSchedule  string
		gotIntervals []slotmodel.SlotInterval
		gotDateStart time.Time
		gotDateEnd   time.Time
	)

	expectedSlots := []slotmodel.Slot{
		{
			ID:     "00000000-0000-0000-0000-000000000030",
			RoomID: "00000000-0000-0000-0000-000000000010",
			Start:  time.Date(2026, 3, 24, 9, 0, 0, 0, time.UTC),
			End:    time.Date(2026, 3, 24, 9, 30, 0, 0, time.UTC),
		},
	}

	service := New(slotRepositoryStub{
		roomExistsFn: func(ctx context.Context, roomID string) (bool, error) {
			if ctx.Value(ctxKey{}) != marker {
				t.Fatal("expected tx context marker in RoomExists")
			}

			return true, nil
		},
		findScheduleFn: func(ctx context.Context, roomID string) (slotmodel.ScheduleSnapshot, bool, error) {
			if ctx.Value(ctxKey{}) != marker {
				t.Fatal("expected tx context marker in FindScheduleByRoomID")
			}

			return slotmodel.ScheduleSnapshot{
				ID:         "schedule-id",
				DaysOfWeek: []int32{2},
				StartTime:  "09:00",
				EndTime:    "10:30",
			}, true, nil
		},
		ensureSlotsForDate: func(ctx context.Context, roomID string, scheduleID string, intervals []slotmodel.SlotInterval) error {
			if ctx.Value(ctxKey{}) != marker {
				t.Fatal("expected tx context marker in EnsureSlotsForDate")
			}

			gotRoomID = roomID
			gotSchedule = scheduleID
			gotIntervals = append([]slotmodel.SlotInterval(nil), intervals...)

			return nil
		},
		listAvailableFn: func(ctx context.Context, roomID string, dateStart time.Time, dateEnd time.Time) ([]slotmodel.Slot, error) {
			if ctx.Value(ctxKey{}) != marker {
				t.Fatal("expected tx context marker in ListAvailableForDate")
			}

			gotDateStart = dateStart
			gotDateEnd = dateEnd

			return expectedSlots, nil
		},
	}, txManagerStub{
		withinTxFn: func(parent context.Context, fn func(ctx context.Context) error) error {
			return fn(context.WithValue(parent, ctxKey{}, marker))
		},
	})

	query := slotmodel.ListSlotsQuery{
		RoomID: "00000000-0000-0000-0000-000000000010",
		Date:   time.Date(2026, 3, 24, 13, 45, 0, 0, time.UTC),
	}

	slots, err := service.List(context.Background(), query)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(slots) != len(expectedSlots) || slots[0].ID != expectedSlots[0].ID {
		t.Fatalf("unexpected slots: %#v", slots)
	}

	if gotRoomID != query.RoomID {
		t.Fatalf("expected roomID %q, got %q", query.RoomID, gotRoomID)
	}

	if gotSchedule != "schedule-id" {
		t.Fatalf("expected scheduleID %q, got %q", "schedule-id", gotSchedule)
	}

	if len(gotIntervals) != 3 {
		t.Fatalf("expected 3 intervals, got %d", len(gotIntervals))
	}

	expectedStart := time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC)
	expectedEnd := expectedStart.Add(24 * time.Hour)
	if !gotDateStart.Equal(expectedStart) || !gotDateEnd.Equal(expectedEnd) {
		t.Fatalf("unexpected day range: %v - %v", gotDateStart, gotDateEnd)
	}
}

func TestBuildSlotIntervalsReturnsParseErrorOnInvalidStart(t *testing.T) {
	t.Parallel()

	_, err := buildSlotIntervals(time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC), "bad", "10:00")
	if err == nil {
		t.Fatal("expected error for invalid start time")
	}
}

func TestBuildSlotIntervalsReturnsParseErrorOnInvalidEnd(t *testing.T) {
	t.Parallel()

	_, err := buildSlotIntervals(time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC), "09:00", "bad")
	if err == nil {
		t.Fatal("expected error for invalid end time")
	}
}

func TestBuildSlotIntervalsBuildsHalfHourIntervals(t *testing.T) {
	t.Parallel()

	intervals, err := buildSlotIntervals(
		time.Date(2026, 3, 24, 17, 10, 0, 0, time.UTC),
		"09:00",
		"10:30",
	)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(intervals) != 3 {
		t.Fatalf("expected 3 intervals, got %d", len(intervals))
	}

	if !intervals[0].Start.Equal(time.Date(2026, 3, 24, 9, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected first interval start: %v", intervals[0].Start)
	}

	if !intervals[2].End.Equal(time.Date(2026, 3, 24, 10, 30, 0, 0, time.UTC)) {
		t.Fatalf("unexpected last interval end: %v", intervals[2].End)
	}
}

func TestBuildDayRangeUTCReturnsMidnightBoundaries(t *testing.T) {
	t.Parallel()

	start, end := buildDayRangeUTC(time.Date(2026, 3, 24, 17, 10, 0, 0, time.UTC))
	expectedStart := time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC)
	expectedEnd := expectedStart.Add(24 * time.Hour)

	if !start.Equal(expectedStart) || !end.Equal(expectedEnd) {
		t.Fatalf("unexpected day range %v - %v", start, end)
	}
}

func TestScheduleMatchesDateReturnsTrueForIncludedDay(t *testing.T) {
	t.Parallel()

	matches := scheduleMatchesDate([]int32{1, 2, 5}, time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC))
	if !matches {
		t.Fatal("expected date to match day set")
	}
}

func TestScheduleMatchesDateReturnsFalseForExcludedDay(t *testing.T) {
	t.Parallel()

	matches := scheduleMatchesDate([]int32{1, 3, 5}, time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC))
	if matches {
		t.Fatal("expected date not to match day set")
	}
}

func TestIsoWeekdayMapsSundayToSeven(t *testing.T) {
	t.Parallel()

	weekday := isoWeekday(time.Date(2026, 3, 22, 0, 0, 0, 0, time.UTC))
	if weekday != 7 {
		t.Fatalf("expected Sunday to map to 7, got %d", weekday)
	}
}

func TestIsoWeekdayMapsWeekdayAsIs(t *testing.T) {
	t.Parallel()

	weekday := isoWeekday(time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC))
	if weekday != 2 {
		t.Fatalf("expected Tuesday to map to 2, got %d", weekday)
	}
}
