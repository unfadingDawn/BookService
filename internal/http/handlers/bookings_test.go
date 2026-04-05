package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"database/sql"

	"booking-service/internal/http/api"
	"booking-service/internal/http/middleware"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock" 
)

func TestPostBookingsCreate_Mockery(t *testing.T) {
	testSlotUUID := uuid.New()
	testUserUUID := uuid.New().String()
	testBookingUUID := uuid.New()

	type testCase struct {
		name           string
		role           string
		setupMock      func(m *MockBookingRepository) 
		expectedStatus int
	}

	tests := []testCase{
		{
			name: "Success - User can book",
			role: "user",
			setupMock: func(m *MockBookingRepository) {
				m.On("Create", mock.Anything, testUserUUID, testSlotUUID.String(), mock.Anything).
					Return(&api.Booking{
						Id:     testBookingUUID,
						SlotId: testSlotUUID,
						Status: api.Active,
					}, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Forbidden - Admin cannot book",
			role: "admin",
			setupMock: func(m *MockBookingRepository) {
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name: "Conflict - Slot already booked",
			role: "user",
			setupMock: func(m *MockBookingRepository) {
				m.On("Create", mock.Anything, testUserUUID, testSlotUUID.String(), mock.Anything).
					Return(nil, errors.New("slot already booked"))
			},
			expectedStatus: http.StatusConflict,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := NewMockBookingRepository(t)
			handler := &BookingHandler{Repo: mockRepo}

			tc.setupMock(mockRepo)

			body, _ := json.Marshal(api.PostBookingsCreateJSONRequestBody{
				SlotId: testSlotUUID,
			})
			req := httptest.NewRequest("POST", "/bookings/create", bytes.NewBuffer(body))
			
			ctx := context.WithValue(req.Context(), middleware.RoleKey, tc.role)
			ctx = context.WithValue(ctx, middleware.UserIDKey, testUserUUID)
			req = req.WithContext(ctx)

			w := httptest.NewRecorder()

			handler.PostBookingsCreate(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)
			
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestBookingHandler_GetBookingsMy(t *testing.T) {
	testUserUUID := uuid.New().String()

	t.Run("Success", func(t *testing.T) {
		mockRepo := NewMockBookingRepository(t)
		h := &BookingHandler{Repo: mockRepo}

		mockRepo.On("GetByUserID", mock.Anything, testUserUUID).
			Return([]api.Booking{{Id: uuid.New()}}, nil)

		req := httptest.NewRequest("GET", "/bookings/my", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, "user")
		ctx = context.WithValue(ctx, middleware.UserIDKey, testUserUUID)
		
		w := httptest.NewRecorder()
		h.GetBookingsMy(w, req.WithContext(ctx))

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestBookingHandler_PostBookingsBookingIdCancel(t *testing.T) {
	testUserUUID := uuid.New().String()
	testBookingID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		mockRepo := NewMockBookingRepository(t)
		h := &BookingHandler{Repo: mockRepo}

		mockRepo.On("Cancel", mock.Anything, testBookingID, testUserUUID).
			Return(&api.Booking{Id: testBookingID, Status: api.Cancelled}, nil)

		req := httptest.NewRequest("POST", "/bookings/"+testBookingID.String()+"/cancel", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, "user")
		ctx = context.WithValue(ctx, middleware.UserIDKey, testUserUUID)

		w := httptest.NewRecorder()
		h.PostBookingsBookingIdCancel(w, req.WithContext(ctx), testBookingID)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestBookingHandler_GetBookingsList(t *testing.T) {
	t.Run("Success Admin", func(t *testing.T) {
		mockRepo := NewMockBookingRepository(t)
		h := &BookingHandler{Repo: mockRepo}

		mockRepo.On("GetAll", mock.Anything, 1, 20).
			Return([]api.Booking{{Id: uuid.New()}}, 1, nil)

		req := httptest.NewRequest("GET", "/bookings/list", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, "admin")
		
		w := httptest.NewRecorder()
		h.GetBookingsList(w, req.WithContext(ctx), api.GetBookingsListParams{})

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestBookingHandler_PostBookingsBookingIdCancel_Errors(t *testing.T) {
	testBookingID := uuid.New()
	testUser := uuid.New().String()

	t.Run("Forbidden - Not User", func(t *testing.T) {
		mockRepo := NewMockBookingRepository(t)
		h := &BookingHandler{Repo: mockRepo}
		req := httptest.NewRequest("POST", "/", nil)
		h.PostBookingsBookingIdCancel(httptest.NewRecorder(), req, testBookingID)
	})

	t.Run("Not Found", func(t *testing.T) {
		mockRepo := NewMockBookingRepository(t)
		h := &BookingHandler{Repo: mockRepo}
		mockRepo.On("Cancel", mock.Anything, testBookingID, testUser).
			Return(nil, sql.ErrNoRows) 

		req := httptest.NewRequest("POST", "/", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, "user")
		ctx = context.WithValue(ctx, middleware.UserIDKey, testUser)

		w := httptest.NewRecorder()
		h.PostBookingsBookingIdCancel(w, req.WithContext(ctx), testBookingID)
		assert.Equal(t, 404, w.Code)
	})
}
