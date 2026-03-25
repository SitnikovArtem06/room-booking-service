package slotusecase

import (
	"context"
	"time"

	slotmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/model"
	slotrepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/repository"
)

const slotDuration = 30 * time.Minute

type Service struct {
	repository repository
	txManager  txManager
}

func New(repository repository, txManager txManager) *Service {
	return &Service{
		repository: repository,
		txManager:  txManager,
	}
}

func (s *Service) List(ctx context.Context, query slotmodel.ListSlotsQuery) ([]slotmodel.Slot, error) {
	var slots []slotmodel.Slot
	err := s.txManager.WithinTx(ctx, func(txCtx context.Context) error {
		exists, err := s.repository.RoomExists(txCtx, query.RoomID)
		if err != nil {
			return err
		}

		if !exists {
			return ErrRoomNotFound
		}

		schedule, found, err := s.repository.FindScheduleByRoomID(txCtx, query.RoomID)
		if err != nil {
			return err
		}

		if !found || !scheduleMatchesDate(schedule.DaysOfWeek, query.Date) {
			slots = []slotmodel.Slot{}

			return nil
		}

		intervals, err := buildSlotIntervals(query.Date.UTC(), schedule.StartTime, schedule.EndTime)
		if err != nil {
			return slotrepository.ErrListSlots
		}

		if err = s.repository.EnsureSlotsForDate(txCtx, query.RoomID, schedule.ID, intervals); err != nil {
			return err
		}

		dateStart, dateEnd := buildDayRangeUTC(query.Date.UTC())
		slots, err = s.repository.ListAvailableForDate(txCtx, query.RoomID, dateStart, dateEnd)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return slots, nil
}

func buildSlotIntervals(date time.Time, startTime string, endTime string) ([]slotmodel.SlotInterval, error) {
	startClock, err := time.Parse("15:04", startTime)
	if err != nil {
		return nil, err
	}

	endClock, err := time.Parse("15:04", endTime)
	if err != nil {
		return nil, err
	}

	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), startClock.Hour(), startClock.Minute(), 0, 0, time.UTC)
	dayEnd := time.Date(date.Year(), date.Month(), date.Day(), endClock.Hour(), endClock.Minute(), 0, 0, time.UTC)

	intervals := make([]slotmodel.SlotInterval, 0)
	for start := dayStart; start.Before(dayEnd); start = start.Add(slotDuration) {
		intervals = append(intervals, slotmodel.SlotInterval{
			Start: start,
			End:   start.Add(slotDuration),
		})
	}

	return intervals, nil
}

func buildDayRangeUTC(date time.Time) (time.Time, time.Time) {
	dateStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dateEnd := dateStart.Add(24 * time.Hour)

	return dateStart, dateEnd
}

func scheduleMatchesDate(daysOfWeek []int32, date time.Time) bool {
	weekday := isoWeekday(date)
	for _, day := range daysOfWeek {
		if int(day) == weekday {
			return true
		}
	}

	return false
}

func isoWeekday(date time.Time) int {
	switch date.Weekday() {
	case time.Sunday:
		return 7
	default:
		return int(date.Weekday())
	}
}
