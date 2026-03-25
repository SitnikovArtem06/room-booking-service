package authusecase

import (
	"context"

	authmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/model"
)

type repository interface {
	EnsureDummyUser(ctx context.Context, role authmodel.Role, userID string, email string) error
	Create(ctx context.Context, user authmodel.User) (authmodel.User, error)
	FindByEmail(ctx context.Context, email string) (authmodel.User, error)
}
