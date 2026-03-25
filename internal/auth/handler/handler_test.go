package authhandler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/model"
	authusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/usecase"
)

type authServiceStub struct {
	registerFn   func(ctx context.Context, command authmodel.RegisterCommand) (authmodel.User, error)
	loginFn      func(ctx context.Context, command authmodel.LoginCommand) (authmodel.Token, error)
	dummyLoginFn func(ctx context.Context, command authmodel.DummyLoginCommand) (authmodel.Token, error)
}

func (s authServiceStub) Register(ctx context.Context, command authmodel.RegisterCommand) (authmodel.User, error) {
	return s.registerFn(ctx, command)
}

func (s authServiceStub) Login(ctx context.Context, command authmodel.LoginCommand) (authmodel.Token, error) {
	return s.loginFn(ctx, command)
}

func (s authServiceStub) DummyLogin(ctx context.Context, command authmodel.DummyLoginCommand) (authmodel.Token, error) {
	return s.dummyLoginFn(ctx, command)
}

func TestDummyLoginReturnsBadRequestOnInvalidBody(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()

	handler.DummyLogin(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestDummyLoginReturnsToken(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{Token: "jwt"}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBufferString(`{"role":"admin"}`))
	rec := httptest.NewRecorder()

	handler.DummyLogin(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestDummyLoginMapsInvalidRole(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, authusecase.ErrInvalidRole
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBufferString(`{"role":"guest"}`))
	rec := httptest.NewRecorder()

	handler.DummyLogin(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestLoginMapsInvalidCredentials(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, authusecase.ErrInvalidCredentials
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"user@example.com","password":"bad"}`))
	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestRegisterReturnsBadRequestOnInvalidAuthPayload(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			t.Fatal("service.Register must not be called for invalid payload")
			return authmodel.User{}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"email":"invalid","password":"   ","role":"user"}`))
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestLoginReturnsBadRequestOnInvalidAuthPayload(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			t.Fatal("service.Login must not be called for invalid payload")
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"invalid","password":"   "}`))
	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestLoginReturnsBadRequestOnEmptyEmail(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			t.Fatal("service.Login must not be called for empty email")
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"   ","password":"secret"}`))
	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestRegisterReturnsBadRequestOnInvalidBody(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			t.Fatal("service.Register must not be called for invalid body")
			return authmodel.User{}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestRegisterMapsInvalidRole(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, authusecase.ErrInvalidRole
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"email":"user@example.com","password":"secret","role":"guest"}`))
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestRegisterMapsEmailAlreadyExists(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, authusecase.ErrEmailAlreadyExists
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"email":"user@example.com","password":"secret","role":"user"}`))
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestRegisterMapsInternalError(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, errors.New("boom")
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"email":"user@example.com","password":"secret","role":"user"}`))
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestRegisterReturnsCreatedUser(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)

	handler := New(authServiceStub{
		registerFn: func(_ context.Context, command authmodel.RegisterCommand) (authmodel.User, error) {
			if command.Role != authmodel.RoleAdmin {
				t.Fatalf("expected role admin, got %s", command.Role)
			}

			return authmodel.User{
				ID:        "u1",
				Email:     command.Email,
				Role:      command.Role,
				CreatedAt: &createdAt,
			}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"email":"admin@example.com","password":"secret","role":"admin"}`))
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	var response registerResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.User.ID != "u1" {
		t.Fatalf("expected user id u1, got %s", response.User.ID)
	}

	if response.User.Role != "admin" {
		t.Fatalf("expected role admin, got %s", response.User.Role)
	}

	if response.User.CreatedAt == nil || *response.User.CreatedAt != "2026-01-02T03:04:05Z" {
		t.Fatalf("unexpected createdAt: %v", response.User.CreatedAt)
	}
}

func TestRegisterResponseOmitsCreatedAtWhenNil(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(_ context.Context, command authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{
				ID:    "u2",
				Email: command.Email,
				Role:  command.Role,
			}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"email":"user@example.com","password":"secret","role":"user"}`))
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	if bytes.Contains(rec.Body.Bytes(), []byte(`"createdAt"`)) {
		t.Fatalf("did not expect createdAt field in response: %s", rec.Body.String())
	}
}

func TestLoginReturnsBadRequestOnInvalidBody(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			t.Fatal("service.Login must not be called for invalid body")
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestLoginReturnsToken(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, nil
		},
		loginFn: func(_ context.Context, command authmodel.LoginCommand) (authmodel.Token, error) {
			if command.Email != "user@example.com" {
				t.Fatalf("unexpected email: %s", command.Email)
			}
			if command.Password != "secret" {
				t.Fatalf("unexpected password: %s", command.Password)
			}

			return authmodel.Token{Token: "jwt-login"}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"user@example.com","password":"secret"}`))
	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var response loginResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.Token != "jwt-login" {
		t.Fatalf("expected jwt-login token, got %s", response.Token)
	}
}

func TestLoginMapsInternalError(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, errors.New("boom")
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"user@example.com","password":"secret"}`))
	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestDummyLoginMapsInternalError(t *testing.T) {
	t.Parallel()

	handler := New(authServiceStub{
		registerFn: func(context.Context, authmodel.RegisterCommand) (authmodel.User, error) {
			return authmodel.User{}, nil
		},
		loginFn: func(context.Context, authmodel.LoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, nil
		},
		dummyLoginFn: func(context.Context, authmodel.DummyLoginCommand) (authmodel.Token, error) {
			return authmodel.Token{}, errors.New("db down")
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBufferString(`{"role":"admin"}`))
	rec := httptest.NewRecorder()

	handler.DummyLogin(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
