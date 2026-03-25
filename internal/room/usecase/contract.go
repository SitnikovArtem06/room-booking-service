package roomusecase

import (
	"context"

	roommodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/model"
)

type repository interface {
	Create(ctx context.Context, command roommodel.CreateRoomCommand) (roommodel.Room, error)
	List(ctx context.Context) ([]roommodel.Room, error)
}
