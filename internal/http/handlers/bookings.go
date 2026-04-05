package handlers

import (
	"booking-service/internal/http/api"
	"booking-service/internal/http/middleware"
	"booking-service/internal/pkg/conference"
	"net/http"
	"encoding/json"
	"database/sql"
	"context"
)

type BookingRepository interface {
	Create(ctx context.Context, userID string, slotID string, conferenceLink *string) (*api.Booking, error)
	GetAll(ctx context.Context, page, pageSize int) ([]api.Booking, int, error)
	GetByUserID(ctx context.Context, userID string) ([]api.Booking, error)
	Cancel(ctx context.Context, bookingID api.BookingIdPath, userID string) (*api.Booking, error)
}


type BookingHandler struct {
	Repo BookingRepository
	ConfSrv  conference.ConferenceService
}

func (h *BookingHandler) PostBookingsCreate(w http.ResponseWriter, r *http.Request) {

	role, ok := r.Context().Value(middleware.RoleKey).(string)
	if !ok || role != "user" {
		http.Error(w, "only users can book", http.StatusForbidden)
		return
	}	

	userID, _ := r.Context().Value(middleware.UserIDKey).(string)

	var req api.PostBookingsCreateJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	
	var confLink *string
	
	if req.CreateConferenceLink != nil && *req.CreateConferenceLink {
        link, err := h.ConfSrv.CreateLink(r.Context(), req.SlotId.String())
		if err != nil {
		    http.Error(w, "failed to create conference link: "+err.Error(), http.StatusServiceUnavailable)
		    return
		}
		confLink = &link
	}

	booking, err := h.Repo.Create(r.Context(), userID, req.SlotId.String(), confLink)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "slot not found", http.StatusNotFound)
			return
		}
		if err == sql.ErrConnDone {
			http.Error(w, "cannot book slot in the past", http.StatusBadRequest)
			return
		}
		http.Error(w, "slot already booked", http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(api.PostBookingsCreate201JSONResponse{
		Booking: booking,
	}); err != nil {
		return
	}
}

func (h *BookingHandler) GetBookingsList(w http.ResponseWriter, r *http.Request, params api.GetBookingsListParams) {
	role, ok := r.Context().Value(middleware.RoleKey).(string)
	if !ok || role != "admin" {
		http.Error(w, "only admins can get books", http.StatusForbidden)
		return
	}	

	page := 1
	if params.Page != nil {
		page = *params.Page
	}

	pageSize := 20
	if params.PageSize != nil {
		pageSize = *params.PageSize
	}

	bookings, total, err := h.Repo.GetAll(r.Context(), page, pageSize)
	if err != nil {
		http.Error(w, "failed to fetch bookings: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(api.GetBookingsList200JSONResponse{
		Bookings: &bookings,
		Pagination: &api.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	}); err != nil {
		return
	} 
}

func (h *BookingHandler) GetBookingsMy(w http.ResponseWriter, r *http.Request) {
	role, ok := r.Context().Value(middleware.RoleKey).(string)
	if !ok || role != "user" {
		http.Error(w, "forbidden: user only", http.StatusForbidden)
		return
	}

	userID, _ := r.Context().Value(middleware.UserIDKey).(string)

	bookings, err := h.Repo.GetByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "failed to fetch your bookings: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(api.GetBookingsMy200JSONResponse{
		Bookings: &bookings,
	}); err != nil {
		return
	}
}

func (h *BookingHandler) PostBookingsBookingIdCancel(w http.ResponseWriter, r *http.Request, bookingId api.BookingIdPath) {
	role, ok := r.Context().Value(middleware.RoleKey).(string)
	if !ok || role != "user" {
		http.Error(w, "forbidden: user only", http.StatusForbidden)
		return
	}

	userID, _ := r.Context().Value(middleware.UserIDKey).(string)
	
	booking, err := h.Repo.Cancel(r.Context(), bookingId, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "booking not found", http.StatusNotFound)
			return
		}
		if err == sql.ErrConnDone {
			http.Error(w, "forbidden: cannot cancel another user's booking", http.StatusForbidden)
			return
		}
		http.Error(w, "failed to cancel: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(api.PostBookingsBookingIdCancel200JSONResponse{
		Booking: booking,
	}); err != nil {
		return
	}
}
