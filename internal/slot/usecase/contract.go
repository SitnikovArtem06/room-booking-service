package slotusecase

import (
	"context"
	"time"

	slotmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/model"
)

type repository interface {
	RoomExists(ctx context.Context, roomID string) (bool, error)
	FindScheduleByRoomID(ctx context.Context, roomID string) (slotmodel.ScheduleSnapshot, bool, error)
	EnsureSlotsForDate(ctx context.Context, roomID string, scheduleID string, intervals []slotmodel.SlotInterval) error
	ListAvailableForDate(ctx context.Context, roomID string, dateStart time.Time, dateEnd time.Time) ([]slotmodel.Slot, error)
}

type txManager interface {
	WithinTx(parent context.Context, fn func(ctx context.Context) error) error
}
