package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"booking-service/internal/http/api"
	"booking-service/internal/http/middleware"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestScheduleHandler_PostRoomsRoomIdScheduleCreate(t *testing.T) {
	testRoomUUID := uuid.New()
	
	type testCase struct {
		name           string
		role           string
		body           interface{}
		setupMock      func(m *MockScheduleRepository)
		expectedStatus int
	}

	tests := []testCase{
		{
			name: "Success - Admin can create schedule",
			role: "admin",
			body: api.Schedule{
				DaysOfWeek: []int{1, 2, 3},
				StartTime:  "09:00",
				EndTime:    "18:00",
				RoomId:     testRoomUUID,
			},
			setupMock: func(m *MockScheduleRepository) {
				m.On("CreateSchedule", mock.Anything, testRoomUUID, mock.Anything).
					Return(nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Forbidden - User cannot create schedule",
			role: "user",
			body: api.Schedule{RoomId: testRoomUUID},
			setupMock: func(m *MockScheduleRepository) {
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name: "Not Found - Room does not exist",
			role: "admin",
			body: api.Schedule{RoomId: testRoomUUID, StartTime: "09:00", EndTime: "10:00", DaysOfWeek: []int{1}},
			setupMock: func(m *MockScheduleRepository) {
				m.On("CreateSchedule", mock.Anything, testRoomUUID, mock.Anything).
					Return(sql.ErrNoRows) 
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "Conflict - Already exists or DB error",
			role: "admin",
			body: api.Schedule{RoomId: testRoomUUID, StartTime: "09:00", EndTime: "10:00", DaysOfWeek: []int{1}},
			setupMock: func(m *MockScheduleRepository) {
				m.On("CreateSchedule", mock.Anything, testRoomUUID, mock.Anything).
					Return(sql.ErrConnDone) 
			},
			expectedStatus: http.StatusConflict,
		},
		{
			name:           "Bad Request - Invalid JSON",
			role:           "admin",
			body:           "invalid-json",
			setupMock:      func(m *MockScheduleRepository) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := NewMockScheduleRepository(t)
			handler := &ScheduleHandler{Repo: mockRepo}

			tc.setupMock(mockRepo)

			var buf bytes.Buffer
			if s, ok := tc.body.(string); ok {
				buf.WriteString(s)
			} else {
				err := json.NewEncoder(&buf).Encode(tc.body)
				assert.NoError(t, err)
			}

			req := httptest.NewRequest("POST", "/rooms/"+testRoomUUID.String()+"/schedule/create", &buf)
			
			ctx := context.WithValue(req.Context(), middleware.RoleKey, tc.role)
			req = req.WithContext(ctx)

			w := httptest.NewRecorder()

			handler.PostRoomsRoomIdScheduleCreate(w, req, testRoomUUID)

			assert.Equal(t, tc.expectedStatus, w.Code)
			mockRepo.AssertExpectations(t)
		})
	}
}
