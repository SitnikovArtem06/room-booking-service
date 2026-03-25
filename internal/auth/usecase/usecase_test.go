package authusecase

import (
	"context"
	"errors"
	"testing"

	authmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/model"
	authrepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/repository"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/jwtx"
	"golang.org/x/crypto/bcrypt"
)

type authRepositoryStub struct {
	ensureFn      func(ctx context.Context, role authmodel.Role, userID string, email string) error
	createFn      func(ctx context.Context, user authmodel.User) (authmodel.User, error)
	findByEmailFn func(ctx context.Context, email string) (authmodel.User, error)
}

func (s authRepositoryStub) EnsureDummyUser(ctx context.Context, role authmodel.Role, userID string, email string) error {
	if s.ensureFn == nil {
		return nil
	}

	return s.ensureFn(ctx, role, userID, email)
}

func (s authRepositoryStub) Create(ctx context.Context, user authmodel.User) (authmodel.User, error) {
	if s.createFn == nil {
		return authmodel.User{}, nil
	}

	return s.createFn(ctx, user)
}

func (s authRepositoryStub) FindByEmail(ctx context.Context, email string) (authmodel.User, error) {
	if s.findByEmailFn == nil {
		return authmodel.User{}, nil
	}

	return s.findByEmailFn(ctx, email)
}

func TestDummyLoginRejectsInvalidRole(t *testing.T) {
	t.Parallel()

	service := New(authRepositoryStub{}, "secret")

	if _, err := service.DummyLogin(context.Background(), authmodel.DummyLoginCommand{Role: "guest"}); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}
}

func TestDummyLoginReturnsSignedToken(t *testing.T) {
	t.Parallel()

	service := New(authRepositoryStub{}, "secret")

	token, err := service.DummyLogin(context.Background(), authmodel.DummyLoginCommand{Role: authmodel.RoleAdmin})
	if err != nil {
		t.Fatalf("DummyLogin() error = %v", err)
	}

	claims, err := jwtx.Parse("secret", token.Token)
	if err != nil {
		t.Fatalf("jwtx.Parse() error = %v", err)
	}

	if claims.Role != "admin" {
		t.Fatalf("expected role admin, got %s", claims.Role)
	}
}

func TestRegisterMapsDuplicateEmail(t *testing.T) {
	t.Parallel()

	service := New(authRepositoryStub{
		createFn: func(context.Context, authmodel.User) (authmodel.User, error) {
			return authmodel.User{}, authrepository.ErrUserAlreadyExists
		},
	}, "secret")

	_, err := service.Register(context.Background(), authmodel.RegisterCommand{
		Email:    "user@example.com",
		Password: "password",
		Role:     authmodel.RoleUser,
	})
	if !errors.Is(err, ErrEmailAlreadyExists) {
		t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
	}
}

func TestLoginRejectsInvalidPassword(t *testing.T) {
	t.Parallel()

	service := New(authRepositoryStub{
		findByEmailFn: func(context.Context, string) (authmodel.User, error) {
			return authmodel.User{
				ID:           "00000000-0000-0000-0000-000000000002",
				Email:        "user@example.com",
				Role:         authmodel.RoleUser,
				PasswordHash: "$2a$10$wHnVYDj4lA9mS2y8J4TzWecXWy6zB0SxGtIsfRSAxEPPYUajF1/qa",
			}, nil
		},
	}, "secret")

	_, err := service.Login(context.Background(), authmodel.LoginCommand{
		Email:    "user@example.com",
		Password: "wrong-password",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestRegisterRejectsInvalidRole(t *testing.T) {
	t.Parallel()

	service := New(authRepositoryStub{}, "secret")

	_, err := service.Register(context.Background(), authmodel.RegisterCommand{
		Email:    "user@example.com",
		Password: "password",
		Role:     "guest",
	})
	if !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}
}

func TestRegisterRejectsTooLongPassword(t *testing.T) {
	t.Parallel()

	service := New(authRepositoryStub{}, "secret")

	tooLongPassword := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	_, err := service.Register(context.Background(), authmodel.RegisterCommand{
		Email:    "user@example.com",
		Password: tooLongPassword,
		Role:     authmodel.RoleUser,
	})
	if !errors.Is(err, ErrHashPassword) {
		t.Fatalf("expected ErrHashPassword, got %v", err)
	}
}

func TestRegisterPropagatesCreateError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("repository unavailable")
	service := New(authRepositoryStub{
		createFn: func(context.Context, authmodel.User) (authmodel.User, error) {
			return authmodel.User{}, expectedErr
		},
	}, "secret")

	_, err := service.Register(context.Background(), authmodel.RegisterCommand{
		Email:    "user@example.com",
		Password: "password",
		Role:     authmodel.RoleUser,
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected propagated error, got %v", err)
	}
}

func TestRegisterSuccessTrimsEmailAndClearsPasswordHash(t *testing.T) {
	t.Parallel()

	service := New(authRepositoryStub{
		createFn: func(_ context.Context, user authmodel.User) (authmodel.User, error) {
			if user.Email != "user@example.com" {
				t.Fatalf("expected trimmed email, got %q", user.Email)
			}
			if user.PasswordHash == "" {
				t.Fatal("expected non-empty password hash before persistence")
			}

			return authmodel.User{
				ID:           "00000000-0000-0000-0000-000000000002",
				Email:        user.Email,
				Role:         user.Role,
				PasswordHash: user.PasswordHash,
			}, nil
		},
	}, "secret")

	user, err := service.Register(context.Background(), authmodel.RegisterCommand{
		Email:    "  user@example.com  ",
		Password: "password",
		Role:     authmodel.RoleUser,
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if user.Email != "user@example.com" {
		t.Fatalf("expected trimmed email, got %q", user.Email)
	}

	if user.PasswordHash != "" {
		t.Fatalf("expected empty password hash in result, got %q", user.PasswordHash)
	}
}

func TestLoginMapsUserNotFoundToInvalidCredentials(t *testing.T) {
	t.Parallel()

	service := New(authRepositoryStub{
		findByEmailFn: func(context.Context, string) (authmodel.User, error) {
			return authmodel.User{}, authrepository.ErrUserNotFound
		},
	}, "secret")

	_, err := service.Login(context.Background(), authmodel.LoginCommand{
		Email:    "user@example.com",
		Password: "password",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLoginPropagatesFindByEmailError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("db timeout")
	service := New(authRepositoryStub{
		findByEmailFn: func(context.Context, string) (authmodel.User, error) {
			return authmodel.User{}, expectedErr
		},
	}, "secret")

	_, err := service.Login(context.Background(), authmodel.LoginCommand{
		Email:    "user@example.com",
		Password: "password",
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected propagated error, got %v", err)
	}
}

func TestLoginRejectsUserWithoutPasswordHash(t *testing.T) {
	t.Parallel()

	service := New(authRepositoryStub{
		findByEmailFn: func(context.Context, string) (authmodel.User, error) {
			return authmodel.User{
				ID:    "00000000-0000-0000-0000-000000000002",
				Email: "user@example.com",
				Role:  authmodel.RoleUser,
			}, nil
		},
	}, "secret")

	_, err := service.Login(context.Background(), authmodel.LoginCommand{
		Email:    "user@example.com",
		Password: "password",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLoginReturnsTokenOnSuccess(t *testing.T) {
	t.Parallel()

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword() error = %v", err)
	}

	service := New(authRepositoryStub{
		findByEmailFn: func(context.Context, string) (authmodel.User, error) {
			return authmodel.User{
				ID:           "00000000-0000-0000-0000-000000000002",
				Email:        "user@example.com",
				Role:         authmodel.RoleUser,
				PasswordHash: string(passwordHash),
			}, nil
		},
	}, "secret")

	token, err := service.Login(context.Background(), authmodel.LoginCommand{
		Email:    "  user@example.com ",
		Password: "password",
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	claims, err := jwtx.Parse("secret", token.Token)
	if err != nil {
		t.Fatalf("jwtx.Parse() error = %v", err)
	}

	if claims.UserID != "00000000-0000-0000-0000-000000000002" {
		t.Fatalf("unexpected user_id: %s", claims.UserID)
	}

	if claims.Role != "user" {
		t.Fatalf("unexpected role: %s", claims.Role)
	}
}

func TestDummyLoginPassesAdminIdentifiersToRepository(t *testing.T) {
	t.Parallel()

	service := New(authRepositoryStub{
		ensureFn: func(_ context.Context, role authmodel.Role, userID string, email string) error {
			if role != authmodel.RoleAdmin {
				t.Fatalf("expected admin role, got %s", role)
			}
			if userID != "00000000-0000-0000-0000-000000000001" {
				t.Fatalf("unexpected admin userID: %s", userID)
			}
			if email != "admin@example.com" {
				t.Fatalf("unexpected admin email: %s", email)
			}

			return nil
		},
	}, "secret")

	if _, err := service.DummyLogin(context.Background(), authmodel.DummyLoginCommand{Role: authmodel.RoleAdmin}); err != nil {
		t.Fatalf("DummyLogin() error = %v", err)
	}
}

func TestDummyLoginPassesRegularIdentifiersToRepository(t *testing.T) {
	t.Parallel()

	service := New(authRepositoryStub{
		ensureFn: func(_ context.Context, role authmodel.Role, userID string, email string) error {
			if role != authmodel.RoleUser {
				t.Fatalf("expected user role, got %s", role)
			}
			if userID != "00000000-0000-0000-0000-000000000002" {
				t.Fatalf("unexpected regular userID: %s", userID)
			}
			if email != "user@example.com" {
				t.Fatalf("unexpected regular email: %s", email)
			}

			return nil
		},
	}, "secret")

	if _, err := service.DummyLogin(context.Background(), authmodel.DummyLoginCommand{Role: authmodel.RoleUser}); err != nil {
		t.Fatalf("DummyLogin() error = %v", err)
	}
}

func TestDummyLoginPropagatesEnsureError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("failed to persist dummy user")
	service := New(authRepositoryStub{
		ensureFn: func(context.Context, authmodel.Role, string, string) error {
			return expectedErr
		},
	}, "secret")

	_, err := service.DummyLogin(context.Background(), authmodel.DummyLoginCommand{Role: authmodel.RoleUser})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected propagated error, got %v", err)
	}
}
