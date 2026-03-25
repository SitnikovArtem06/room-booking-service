package authhandler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"

	authmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/model"
	authusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/usecase"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/httpx"
)

type Handler struct {
	service service
}

func New(service service) *Handler {
	return &Handler{service: service}
}

// Register godoc
// @Summary Register user
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body registerRequest true "Register request"
// @Success 201 {object} registerResponse
// @Failure 400 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var request registerRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	if !isValidEmail(request.Email) || strings.TrimSpace(request.Password) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid auth request")
		return
	}

	user, err := h.service.Register(r.Context(), authmodel.RegisterCommand{
		Email:    request.Email,
		Password: request.Password,
		Role:     authmodel.Role(request.Role),
	})
	if err != nil {
		switch {
		case errors.Is(err, authusecase.ErrInvalidRole), errors.Is(err, authusecase.ErrEmailAlreadyExists):
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}

		return
	}

	httpx.WriteJSON(w, http.StatusCreated, newRegisterResponse(user))
}

// Login godoc
// @Summary Login user
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body loginRequest true "Login request"
// @Success 200 {object} loginResponse
// @Failure 400 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	if !isValidEmail(request.Email) || strings.TrimSpace(request.Password) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid auth request")
		return
	}

	token, err := h.service.Login(r.Context(), authmodel.LoginCommand{
		Email:    request.Email,
		Password: request.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, authusecase.ErrInvalidCredentials):
			httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}

		return
	}

	httpx.WriteJSON(w, http.StatusOK, newLoginResponse(token))
}

// DummyLogin godoc
// @Summary Get test token by role
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dummyLoginRequest true "Dummy login request"
// @Success 200 {object} dummyLoginResponse
// @Failure 400 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /dummyLogin [post]
func (h *Handler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var request dummyLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	token, err := h.service.DummyLogin(r.Context(), authmodel.DummyLoginCommand{
		Role: authmodel.Role(request.Role),
	})
	if err != nil {
		switch {
		case errors.Is(err, authusecase.ErrInvalidRole):
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}

		return
	}

	httpx.WriteJSON(w, http.StatusOK, newDummyLoginResponse(token))
}

func newRegisterResponse(user authmodel.User) registerResponse {
	return registerResponse{User: newUserResponse(user)}
}

func newLoginResponse(token authmodel.Token) loginResponse {
	return loginResponse{Token: token.Token}
}

func newDummyLoginResponse(token authmodel.Token) dummyLoginResponse {
	return dummyLoginResponse{Token: token.Token}
}

func newUserResponse(user authmodel.User) userResponse {
	response := userResponse{
		ID:    user.ID,
		Email: user.Email,
		Role:  string(user.Role),
	}

	if user.CreatedAt != nil {
		createdAt := user.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")
		response.CreatedAt = &createdAt
	}

	return response
}

func isValidEmail(email string) bool {
	email = strings.TrimSpace(email)
	if email == "" {
		return false
	}

	_, err := mail.ParseAddress(email)

	return err == nil
}
