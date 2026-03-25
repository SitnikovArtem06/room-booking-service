package slothandler

import (
	"context"

	slotmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/model"
)

type service interface {
	List(ctx context.Context, query slotmodel.ListSlotsQuery) ([]slotmodel.Slot, error)
}
