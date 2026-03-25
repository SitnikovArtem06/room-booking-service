package roomhandler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/httpx"
	roommodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/model"
	roomusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/usecase"
)

type Handler struct {
	service service
}

func New(service service) *Handler {
	return &Handler{service: service}
}

// ListRooms godoc
// @Summary List rooms
// @Tags Rooms
// @Produce json
// @Success 200 {object} listRoomsResponse
// @Failure 500 {object} map[string]any
// @Security BearerAuth
// @Router /rooms/list [get]
func (h *Handler) ListRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.service.List(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	httpx.WriteJSON(w, http.StatusOK, newListRoomsResponse(rooms))
}

// CreateRoom godoc
// @Summary Create room
// @Tags Rooms
// @Accept json
// @Produce json
// @Param request body createRoomRequest true "Create room request"
// @Success 201 {object} createRoomResponse
// @Failure 400 {object} map[string]any
// @Failure 401 {object} map[string]any
// @Failure 403 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Security BearerAuth
// @Router /rooms/create [post]
func (h *Handler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var request createRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	name := strings.TrimSpace(request.Name)
	if name == "" {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "room name must not be empty")
		return
	}

	command := roommodel.CreateRoomCommand{
		Name:        name,
		Description: request.Description,
		Capacity:    request.Capacity,
	}

	room, err := h.service.Create(r.Context(), command)
	if err != nil {
		switch {
		case errors.Is(err, roomusecase.ErrInvalidRequest):
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}

		return
	}

	httpx.WriteJSON(w, http.StatusCreated, newCreateRoomResponse(room))
}

func newListRoomsResponse(rooms []roommodel.Room) listRoomsResponse {
	response := listRoomsResponse{
		Rooms: make([]roomResponse, 0, len(rooms)),
	}

	for _, room := range rooms {
		response.Rooms = append(response.Rooms, newRoomResponse(room))
	}

	return response
}

func newCreateRoomResponse(room roommodel.Room) createRoomResponse {
	return createRoomResponse{Room: newRoomResponse(room)}
}

func newRoomResponse(room roommodel.Room) roomResponse {
	response := roomResponse{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
	}

	if room.CreatedAt != nil {
		createdAt := room.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")
		response.CreatedAt = &createdAt
	}

	return response
}
