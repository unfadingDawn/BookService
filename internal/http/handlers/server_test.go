package handlers

import (
	"context"
	"net/http/httptest"
	"testing"
	"strings"

	"booking-service/internal/http/api"
	"booking-service/internal/http/middleware"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

func TestServer_Delegation(t *testing.T) {
	authMock := NewMockTokenGenerator(t)
	roomMock := NewMockRoomRepository(t)
	schedMock := NewMockScheduleRepository(t)
	slotMock := NewMockSlotRepository(t)
	bookMock := NewMockBookingRepository(t)
	userMock := NewMockUserRepository(t)

	authMock.On("GenerateToken", mock.Anything, mock.Anything).Return("token", nil).Maybe()
	
	roomMock.On("Create", mock.Anything, mock.Anything).Return(&api.Room{}, nil).Maybe()
	roomMock.On("GetAll", mock.Anything).Return([]api.Room{}, nil).Maybe()
	
	schedMock.On("CreateSchedule", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
	
	slotMock.On("GetAvailableSlots", mock.Anything, mock.Anything, mock.Anything).Return([]api.Slot{}, nil).Maybe()
	
	bookMock.On("Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&api.Booking{}, nil).Maybe()
	bookMock.On("GetAll", mock.Anything, mock.Anything, mock.Anything).Return([]api.Booking{}, 0, nil).Maybe()
	bookMock.On("GetByUserID", mock.Anything, mock.Anything).Return([]api.Booking{}, nil).Maybe()
	bookMock.On("Cancel", mock.Anything, mock.Anything, mock.Anything).Return(&api.Booking{}, nil).Maybe()

	srv := &Server{
		Auth:     &AuthHandler{TokenGen: authMock, Repo: userMock},
		Room:     &RoomHandler{Room: roomMock},
		Schedule: &ScheduleHandler{Repo: schedMock},
		Slot:    &SlotHandler{Repo: slotMock},
		Booking:  &BookingHandler{Repo: bookMock},
	}

	testID := uuid.New()
	w := httptest.NewRecorder()

	t.Run("PostDummyLogin", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/dummyLogin", strings.NewReader(`{middleware.RoleKey:"admin"}`))
		srv.PostDummyLogin(w, req)
	})

	t.Run("PostRoomsCreate", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/rooms/create", strings.NewReader(`{"name":"test"}`))
		ctx := context.WithValue(req.Context(), middleware.RoleKey, "admin") 
		srv.PostRoomsCreate(w, req.WithContext(ctx))
	})

	t.Run("GetRoomsList", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/rooms/list", nil)
		srv.GetRoomsList(w, req)
	})

	t.Run("PostRoomsRoomIdScheduleCreate", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{"startTime":"09:00","endTime":"10:00","daysOfWeek":[1]}`))
		ctx := context.WithValue(req.Context(), middleware.RoleKey, "admin")
		srv.PostRoomsRoomIdScheduleCreate(w, req.WithContext(ctx), testID)
	})

	t.Run("GetRoomsRoomIdSlotsList", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/?date=2024-01-01", nil)
		srv.GetRoomsRoomIdSlotsList(w, req, testID, api.GetRoomsRoomIdSlotsListParams{})
	})

	t.Run("PostBookingsCreate", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{"slotId":"`+testID.String()+`"}`))
		ctx := context.WithValue(req.Context(), middleware.RoleKey, "user")
		srv.PostBookingsCreate(w, req.WithContext(ctx))
	})

	t.Run("GetBookingsList", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, "admin")
		srv.GetBookingsList(w, req.WithContext(ctx), api.GetBookingsListParams{})
	})

	t.Run("GetBookingsMy", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, "user")
		srv.GetBookingsMy(w, req.WithContext(ctx))
	})

	t.Run("PostBookingsBookingIdCancel", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, "user")
		srv.PostBookingsBookingIdCancel(w, req.WithContext(ctx), testID)
	})
	t.Run("PostRegister", func(t *testing.T) {
		userMock.On("Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
			Return(&api.User{}, nil).Maybe()
		
		req := httptest.NewRequest("POST", "/register", strings.NewReader(`{"email":"t@t.ru","password":"123","role":"user"}`))
		srv.PostRegister(w, req)
	})

	t.Run("PostLogin", func(t *testing.T) {
		userMock.On("GetByEmail", mock.Anything, mock.Anything).
			Return("id", "role", "hash", nil).Maybe()
		
		req := httptest.NewRequest("POST", "/login", strings.NewReader(`{"email":"t@t.ru","password":"123"}`))
		srv.PostLogin(w, req)
	})
}
