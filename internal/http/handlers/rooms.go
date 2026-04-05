package handlers

import (
	"booking-service/internal/http/api"
	"booking-service/internal/http/middleware"
	"net/http"
	"encoding/json"
	"context"
)
type RoomRepository interface {
	Create(ctx context.Context, room *api.PostRoomsCreateJSONRequestBody) (*api.Room, error)
	GetAll(ctx context.Context) ([]api.Room, error)
}

type RoomHandler struct {
	Room RoomRepository
}

// PostRoomsCreate
// @Summary      Создать переговорку
// @Tags         Rooms
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body body api.PostRoomsCreateJSONRequestBody true "Данные комнаты"
// @Success      201 {object} api.PostRoomsCreate201JSONResponse
// @Router       /rooms/create [post]
func(h *RoomHandler) PostRoomsCreate(w http.ResponseWriter, r *http.Request){
	role, ok := r.Context().Value(middleware.RoleKey).(string)
	
	if !ok || role != "admin" {
		http.Error(w, "only admin can create rooms", http.StatusForbidden)
		return
	}

	var req api.PostRoomsCreateJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	room, err := h.Room.Create(r.Context(), &req)

	if err != nil{
		http.Error(w, "failed to create room: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(api.PostRoomsCreate201JSONResponse{
		Room: room,
	}); err != nil{
		return
	}
	

}

// GetRoomsList
// @Summary      Список всех переговорок
// @Tags         Rooms
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} api.GetRoomsList200JSONResponse
// @Router       /rooms/list [get]
func (h *RoomHandler) GetRoomsList(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.Room.GetAll(r.Context())
	if err != nil {
		http.Error(w, "failed to fetch rooms: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(api.GetRoomsList200JSONResponse{
		Rooms: &rooms,
	}); err != nil {
		return
	}
}


