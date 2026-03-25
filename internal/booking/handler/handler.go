package bookinghandler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	bookingmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/model"
	bookingusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/usecase"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/httpmw"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/httpx"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/uuidx"
)

type Handler struct {
	service service
}

func New(service service) *Handler {
	return &Handler{service: service}
}

// CreateBooking godoc
// @Summary Create booking
// @Tags Bookings
// @Accept json
// @Produce json
// @Param request body createBookingRequest true "Create booking request"
// @Success 201 {object} createBookingResponse
// @Failure 400 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Failure 403 {object} map[string]any
// @Failure 404 {object} map[string]any
// @Failure 409 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Security BearerAuth
// @Router /bookings/create [post]
func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var request createBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	claims := httpmw.ClaimsFromContext(r.Context())
	if !uuidx.IsValid(request.SlotID) {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	booking, err := h.service.Create(r.Context(), bookingmodel.CreateBookingCommand{
		SlotID:               request.SlotID,
		CreateConferenceLink: request.CreateConferenceLink,
		UserID:               claims.UserID,
	})
	if err != nil {
		switch {
		case errors.Is(err, bookingusecase.ErrInvalidRequest):
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		case errors.Is(err, bookingusecase.ErrSlotNotFound):
			httpx.WriteError(w, http.StatusNotFound, "SLOT_NOT_FOUND", err.Error())
		case errors.Is(err, bookingusecase.ErrSlotAlreadyBooked):
			httpx.WriteError(w, http.StatusConflict, "SLOT_ALREADY_BOOKED", err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}

		return
	}

	httpx.WriteJSON(w, http.StatusCreated, newCreateBookingResponse(booking))
}

// ListBookings godoc
// @Summary List all bookings
// @Tags Bookings
// @Produce json
// @Param page query int false "Page"
// @Param pageSize query int false "Page size"
// @Success 200 {object} listBookingsResponse
// @Failure 400 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Failure 403 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Security BearerAuth
// @Router /bookings/list [get]
func (h *Handler) ListBookings(w http.ResponseWriter, r *http.Request) {
	page, err := parseIntQuery(r, "page", 1)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid page query parameter")
		return
	}

	pageSize, err := parseIntQuery(r, "pageSize", 20)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid pageSize query parameter")
		return
	}

	bookings, pagination, err := h.service.ListAll(r.Context(), bookingmodel.ListBookingsQuery{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		switch {
		case errors.Is(err, bookingusecase.ErrInvalidRequest):
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}

		return
	}

	httpx.WriteJSON(w, http.StatusOK, newListBookingsResponse(bookings, pagination))
}

// ListMyBookings godoc
// @Summary List current user bookings
// @Tags Bookings
// @Produce json
// @Success 200 {object} listMyBookingsResponse
// @Failure 400 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Failure 403 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Security BearerAuth
// @Router /bookings/my [get]
func (h *Handler) ListMyBookings(w http.ResponseWriter, r *http.Request) {
	claims := httpmw.ClaimsFromContext(r.Context())

	bookings, err := h.service.ListMy(r.Context(), bookingmodel.ListMyBookingsQuery{
		UserID: claims.UserID,
		Now:    time.Now().UTC(),
	})
	if err != nil {
		switch {
		case errors.Is(err, bookingusecase.ErrInvalidRequest):
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}

		return
	}

	httpx.WriteJSON(w, http.StatusOK, newListMyBookingsResponse(bookings))
}

// CancelBooking godoc
// @Summary Cancel booking
// @Tags Bookings
// @Produce json
// @Param bookingId path string true "Booking ID"
// @Success 200 {object} cancelBookingResponse
// @Failure 400 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Failure 403 {object} map[string]any
// @Failure 404 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Security BearerAuth
// @Router /bookings/{bookingId}/cancel [post]
func (h *Handler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	bookingID := r.PathValue("bookingId")
	if bookingID == "" {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid booking path parameter")
		return
	}

	claims := httpmw.ClaimsFromContext(r.Context())
	if !uuidx.IsValid(bookingID) {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid booking path parameter")
		return
	}

	booking, err := h.service.Cancel(r.Context(), bookingmodel.CancelBookingCommand{
		BookingID: bookingID,
		UserID:    claims.UserID,
	})
	if err != nil {
		switch {
		case errors.Is(err, bookingusecase.ErrInvalidRequest):
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		case errors.Is(err, bookingusecase.ErrForbidden):
			httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", err.Error())
		case errors.Is(err, bookingusecase.ErrBookingNotFound):
			httpx.WriteError(w, http.StatusNotFound, "BOOKING_NOT_FOUND", err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}

		return
	}

	httpx.WriteJSON(w, http.StatusOK, newCancelBookingResponse(booking))
}

func parseIntQuery(r *http.Request, name string, fallback int) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}

	return value, nil
}

func newCreateBookingResponse(booking bookingmodel.Booking) createBookingResponse {
	return createBookingResponse{Booking: newBookingResponse(booking)}
}

func newListBookingsResponse(bookings []bookingmodel.Booking, pagination bookingmodel.Pagination) listBookingsResponse {
	response := listBookingsResponse{
		Bookings: make([]bookingResponse, 0, len(bookings)),
		Pagination: paginationResponse{
			Page:     pagination.Page,
			PageSize: pagination.PageSize,
			Total:    pagination.Total,
		},
	}

	for _, booking := range bookings {
		response.Bookings = append(response.Bookings, newBookingResponse(booking))
	}

	return response
}

func newListMyBookingsResponse(bookings []bookingmodel.Booking) listMyBookingsResponse {
	response := listMyBookingsResponse{
		Bookings: make([]bookingResponse, 0, len(bookings)),
	}

	for _, booking := range bookings {
		response.Bookings = append(response.Bookings, newBookingResponse(booking))
	}

	return response
}

func newCancelBookingResponse(booking bookingmodel.Booking) cancelBookingResponse {
	return cancelBookingResponse{Booking: newBookingResponse(booking)}
}

func newBookingResponse(booking bookingmodel.Booking) bookingResponse {
	response := bookingResponse{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         string(booking.Status),
		ConferenceLink: booking.ConferenceLink,
	}

	if booking.CreatedAt != nil {
		createdAt := booking.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")
		response.CreatedAt = &createdAt
	}

	return response
}
