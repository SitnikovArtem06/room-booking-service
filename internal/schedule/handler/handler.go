package schedulehandler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/httpx"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/uuidx"
	schedulemodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/model"
	scheduleusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/usecase"
)

type Handler struct {
	service service
}

func New(service service) *Handler {
	return &Handler{service: service}
}

// CreateSchedule godoc
// @Summary Create room schedule
// @Tags Schedules
// @Accept json
// @Produce json
// @Param roomId path string true "Room ID"
// @Param request body createScheduleRequest true "Create schedule request"
// @Success 201 {object} createScheduleResponse
// @Failure 400 {object} map[string]any
// @Failure 404 {object} map[string]any
// @Failure 409 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Security BearerAuth
// @Router /rooms/{roomId}/schedule/create [post]
func (h *Handler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	roomID := r.PathValue("roomId")
	if !uuidx.IsValid(roomID) {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid room path parameter")
		return
	}

	var request createScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	schedule, err := h.service.Create(r.Context(), schedulemodel.CreateScheduleCommand{
		RoomID:     roomID,
		DaysOfWeek: request.DaysOfWeek,
		StartTime:  request.StartTime,
		EndTime:    request.EndTime,
	})
	if err != nil {
		switch {
		case errors.Is(err, scheduleusecase.ErrInvalidRequest):
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		case errors.Is(err, scheduleusecase.ErrRoomNotFound):
			httpx.WriteError(w, http.StatusNotFound, "ROOM_NOT_FOUND", err.Error())
		case errors.Is(err, scheduleusecase.ErrScheduleExists):
			httpx.WriteError(w, http.StatusConflict, "SCHEDULE_EXISTS", err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}

		return
	}

	httpx.WriteJSON(w, http.StatusCreated, newCreateScheduleResponse(schedule))
}

func newCreateScheduleResponse(schedule schedulemodel.Schedule) createScheduleResponse {
	return createScheduleResponse{
		Schedule: scheduleResponse{
			ID:         schedule.ID,
			RoomID:     schedule.RoomID,
			DaysOfWeek: schedule.DaysOfWeek,
			StartTime:  schedule.StartTime,
			EndTime:    schedule.EndTime,
		},
	}
}
