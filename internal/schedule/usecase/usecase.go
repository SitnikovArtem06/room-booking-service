package scheduleusecase

import (
	"context"
	"errors"
	"sort"
	"time"

	schedulemodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/model"
	schedulerepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/repository"
)

const slotDuration = 30 * time.Minute

type Service struct {
	repository repository
}

func New(repository repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Create(ctx context.Context, command schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
	command.DaysOfWeek = normalizeDays(command.DaysOfWeek)
	if len(command.DaysOfWeek) == 0 {
		return schedulemodel.Schedule{}, ErrInvalidRequest
	}

	startTime, err := time.Parse("15:04", command.StartTime)
	if err != nil {
		return schedulemodel.Schedule{}, ErrInvalidRequest
	}

	endTime, err := time.Parse("15:04", command.EndTime)
	if err != nil {
		return schedulemodel.Schedule{}, ErrInvalidRequest
	}

	if !startTime.Before(endTime) {
		return schedulemodel.Schedule{}, ErrInvalidRequest
	}

	if endTime.Sub(startTime) < slotDuration || endTime.Sub(startTime)%slotDuration != 0 {
		return schedulemodel.Schedule{}, ErrInvalidRequest
	}

	if err = s.repository.EnsureRoomExists(ctx, command.RoomID); err != nil {
		if errors.Is(err, schedulerepository.ErrRoomNotFound) {
			return schedulemodel.Schedule{}, ErrRoomNotFound
		}

		return schedulemodel.Schedule{}, err
	}

	schedule, err := s.repository.CreateSchedule(ctx, command)
	if err != nil {
		if errors.Is(err, schedulerepository.ErrScheduleExists) {
			return schedulemodel.Schedule{}, ErrScheduleExists
		}

		return schedulemodel.Schedule{}, err
	}

	return schedule, nil
}

func normalizeDays(days []int) []int {
	seen := make(map[int]struct{}, len(days))
	result := make([]int, 0, len(days))

	for _, day := range days {
		if day < 1 || day > 7 {
			return nil
		}

		if _, ok := seen[day]; ok {
			continue
		}

		seen[day] = struct{}{}
		result = append(result, day)
	}

	sort.Ints(result)

	return result
}
