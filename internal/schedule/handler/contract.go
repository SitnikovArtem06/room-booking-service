package schedulehandler

import (
	"context"

	schedulemodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/model"
)

type service interface {
	Create(ctx context.Context, command schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error)
}
