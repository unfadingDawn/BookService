package handlers

import (
	"booking-service/internal/http/api"
	"booking-service/internal/http/middleware"
	"net/http"
	"encoding/json"
	"database/sql"
	"context"
)

type ScheduleRepository interface {
	CreateSchedule(ctx context.Context, roomId api.RoomIdPath, schedule *api.Schedule) error
}

type ScheduleHandler struct {
	Repo ScheduleRepository
}

// PostRoomsRoomIdScheduleCreate
// @Summary      Настроить расписание комнаты
// @Description  Создает расписание и автоматически генерирует слоты на 14 дней вперед
// @Tags         Schedules
// @Security     BearerAuth
// @Param        roomId path string true "ID переговорки"
// @Param        body body api.Schedule true "Параметры расписания"
// @Success      201 {object} map[string]string
// @Router       /rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) PostRoomsRoomIdScheduleCreate(w http.ResponseWriter, r *http.Request, roomId api.RoomIdPath) {
	role, ok := r.Context().Value(middleware.RoleKey).(string)
	if !ok || role != "admin" {
		http.Error(w, "only admin can create schedule", http.StatusForbidden)
		return
	}	
	var req api.Schedule
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	err := h.Repo.CreateSchedule(r.Context(), roomId, &req)
	
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "room not found", http.StatusNotFound)
			return
		}
		http.Error(w, "schedule already exists: "+err.Error(), http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{"status": "success"}); err != nil{
		return
	}
}
