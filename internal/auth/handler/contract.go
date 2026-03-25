package authhandler

import (
	"context"

	authmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/model"
)

type service interface {
	Register(ctx context.Context, command authmodel.RegisterCommand) (authmodel.User, error)
	Login(ctx context.Context, command authmodel.LoginCommand) (authmodel.Token, error)
	DummyLogin(ctx context.Context, command authmodel.DummyLoginCommand) (authmodel.Token, error)
}
