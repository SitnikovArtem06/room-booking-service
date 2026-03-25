package slothandler

import (
	"errors"
	"net/http"
	"time"

	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/httpx"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/uuidx"
	slotmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/model"
	slotusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/usecase"
)

type Handler struct {
	service service
}

func New(service service) *Handler {
	return &Handler{service: service}
}

// ListSlots godoc
// @Summary List available room slots
// @Tags Slots
// @Produce json
// @Param roomId path string true "Room ID"
// @Param date query string true "Date in YYYY-MM-DD"
// @Success 200 {object} listSlotsResponse
// @Failure 400 {object} map[string]any
// @Failure 404 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Security BearerAuth
// @Router /rooms/{roomId}/slots/list [get]
func (h *Handler) ListSlots(w http.ResponseWriter, r *http.Request) {
	roomID := r.PathValue("roomId")
	if !uuidx.IsValid(roomID) {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid room path parameter")
		return
	}

	dateValue := r.URL.Query().Get("date")
	if dateValue == "" {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "date query parameter is required")
		return
	}

	date, err := time.Parse("2006-01-02", dateValue)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid date query parameter")
		return
	}

	slots, err := h.service.List(r.Context(), slotmodel.ListSlotsQuery{
		RoomID: roomID,
		Date:   date,
	})
	if err != nil {
		switch {
		case errors.Is(err, slotusecase.ErrInvalidRequest):
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		case errors.Is(err, slotusecase.ErrRoomNotFound):
			httpx.WriteError(w, http.StatusNotFound, "ROOM_NOT_FOUND", err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}

		return
	}

	httpx.WriteJSON(w, http.StatusOK, newListSlotsResponse(slots))
}
