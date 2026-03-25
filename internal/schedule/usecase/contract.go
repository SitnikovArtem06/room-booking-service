package scheduleusecase

import (
	"context"

	schedulemodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/model"
)

type repository interface {
	EnsureRoomExists(ctx context.Context, roomID string) error
	CreateSchedule(ctx context.Context, command schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error)
}
