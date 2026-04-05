package handlers

import (
	"booking-service/internal/http/api"
	"net/http"
	"encoding/json"
	"context"
	"time"
)


type SlotRepository interface {
	GetAvailableSlots(ctx context.Context, roomId api.RoomIdPath, date time.Time) ([]api.Slot, error)
}

type SlotHandler struct {
	Repo SlotRepository
}

func (h *SlotHandler) GetRoomsRoomIdSlotsList(w http.ResponseWriter, r *http.Request, roomId api.RoomIdPath, params api.GetRoomsRoomIdSlotsListParams) {
	searchDate := params.Date.Time

	slots, err := h.Repo.GetAvailableSlots(r.Context(), roomId, searchDate)
	if err != nil {
		http.Error(w, "failed to fetch slots: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(api.GetRoomsRoomIdSlotsList200JSONResponse{
		Slots: &slots,
	}); err != nil {
		return
	}
}
