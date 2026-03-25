package authusecase

import (
	"context"
	"errors"
	"strings"
	"time"

	authmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/model"
	authrepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/repository"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/jwtx"
	"golang.org/x/crypto/bcrypt"
)

const (
	adminUserID   = "00000000-0000-0000-0000-000000000001"
	regularUserID = "00000000-0000-0000-0000-000000000002"
	adminEmail    = "admin@example.com"
	regularEmail  = "user@example.com"
)

type Service struct {
	repository repository
	jwtSecret  string
}

func New(repository repository, jwtSecret string) *Service {
	return &Service{
		repository: repository,
		jwtSecret:  jwtSecret,
	}
}

func (s *Service) Register(ctx context.Context, command authmodel.RegisterCommand) (authmodel.User, error) {
	if command.Role != authmodel.RoleAdmin && command.Role != authmodel.RoleUser {
		return authmodel.User{}, ErrInvalidRole
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(command.Password), bcrypt.DefaultCost)
	if err != nil {
		return authmodel.User{}, ErrHashPassword
	}

	user, err := s.repository.Create(ctx, authmodel.User{
		Email:        strings.TrimSpace(command.Email),
		Role:         command.Role,
		PasswordHash: string(passwordHash),
	})
	if err != nil {
		if errors.Is(err, authrepository.ErrUserAlreadyExists) {
			return authmodel.User{}, ErrEmailAlreadyExists
		}

		return authmodel.User{}, err
	}

	user.PasswordHash = ""

	return user, nil
}

func (s *Service) Login(ctx context.Context, command authmodel.LoginCommand) (authmodel.Token, error) {
	user, err := s.repository.FindByEmail(ctx, strings.TrimSpace(command.Email))
	if err != nil {
		if errors.Is(err, authrepository.ErrUserNotFound) {
			return authmodel.Token{}, ErrInvalidCredentials
		}

		return authmodel.Token{}, err
	}

	if user.PasswordHash == "" || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(command.Password)) != nil {
		return authmodel.Token{}, ErrInvalidCredentials
	}

	return s.issueToken(user.ID, user.Role)
}

func (s *Service) DummyLogin(ctx context.Context, command authmodel.DummyLoginCommand) (authmodel.Token, error) {
	if command.Role != authmodel.RoleAdmin && command.Role != authmodel.RoleUser {
		return authmodel.Token{}, ErrInvalidRole
	}

	userID := regularUserID
	email := regularEmail
	if command.Role == authmodel.RoleAdmin {
		userID = adminUserID
		email = adminEmail
	}

	if err := s.repository.EnsureDummyUser(ctx, command.Role, userID, email); err != nil {
		return authmodel.Token{}, err
	}

	return s.issueToken(userID, command.Role)
}

func (s *Service) issueToken(userID string, role authmodel.Role) (authmodel.Token, error) {
	now := time.Now().UTC()
	token, err := jwtx.Sign(s.jwtSecret, jwtx.Claims{
		UserID: userID,
		Role:   string(role),
		Exp:    now.Add(24 * time.Hour).Unix(),
		Issued: now.Unix(),
	})
	if err != nil {
		return authmodel.Token{}, ErrIssueToken
	}

	return authmodel.Token{Token: token}, nil
}
