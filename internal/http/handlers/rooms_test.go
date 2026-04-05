package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"strings"

	"booking-service/internal/http/api"
	"booking-service/internal/http/middleware"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRoomHandler_PostRoomsCreate(t *testing.T) {
	testID := uuid.New()

	type testCase struct {
		name           string
		role           string
		body           interface{}
		setupMock      func(m *MockRoomRepository)
		expectedStatus int
	}

	tests := []testCase{
		{
			name: "Success - Admin creates room",
			role: "admin",
			body: api.PostRoomsCreateJSONRequestBody{
				Name:        "Conference Hall",
				Capacity:    ptr(50),
				Description: ptr("Large room for events"),
			},
			setupMock: func(m *MockRoomRepository) {
				m.On("Create", mock.Anything, mock.MatchedBy(func(r *api.PostRoomsCreateJSONRequestBody) bool {
					return r.Name == "Conference Hall"
				})).Return(&api.Room{
					Id:   testID,
					Name: "Conference Hall",
				}, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Forbidden - User cannot create room",
			role:           "user",
			body:           api.PostRoomsCreateJSONRequestBody{Name: "Forbidden Room"},
			setupMock:      func(m *MockRoomRepository) {}, // Репозиторий не вызывается
			expectedStatus: http.StatusForbidden,
		},
		{
			name: "Internal Error - DB failure",
			role: "admin",
			body: api.PostRoomsCreateJSONRequestBody{Name: "Error Room"},
			setupMock: func(m *MockRoomRepository) {
				m.On("Create", mock.Anything, mock.Anything).
					Return(nil, errors.New("database connection failed"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "Bad Request - Invalid JSON",
			role:           "admin",
			body:           "{broken json}",
			setupMock:      func(m *MockRoomRepository) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := NewMockRoomRepository(t)
			handler := &RoomHandler{Room: mockRepo}

			tc.setupMock(mockRepo)

			var buf bytes.Buffer
			if s, ok := tc.body.(string); ok {
				buf.WriteString(s)
			} else {
				err := json.NewEncoder(&buf).Encode(tc.body)
				assert.NoError(t, err)
			}

			req := httptest.NewRequest("POST", "/rooms/create", &buf)
			ctx := context.WithValue(req.Context(), middleware.RoleKey, tc.role)
			req = req.WithContext(ctx)

			w := httptest.NewRecorder()
			handler.PostRoomsCreate(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestRoomHandler_GetRoomsList(t *testing.T) {
	testID := uuid.New()

	t.Run("Success - Get list of rooms", func(t *testing.T) {
		mockRepo := NewMockRoomRepository(t)
		handler := &RoomHandler{Room: mockRepo}

		expectedRooms := []api.Room{
			{Id: testID, Name: "Room 1"},
			{Id: uuid.New(), Name: "Room 2"},
		}

		mockRepo.On("GetAll", mock.Anything).Return(expectedRooms, nil)

		req := httptest.NewRequest("GET", "/rooms/list", nil)
		w := httptest.NewRecorder()

		handler.GetRoomsList(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp api.GetRoomsList200JSONResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Len(t, *resp.Rooms, 2)
		assert.Equal(t, "Room 1", (*resp.Rooms)[0].Name)
	})

	t.Run("Internal Error - DB failure", func(t *testing.T) {
		mockRepo := NewMockRoomRepository(t)
		handler := &RoomHandler{Room: mockRepo}

		mockRepo.On("GetAll", mock.Anything).Return(nil, errors.New("db error"))

		req := httptest.NewRequest("GET", "/rooms/list", nil)
		w := httptest.NewRecorder()

		handler.GetRoomsList(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestRoomHandler_PostRoomsCreate_InvalidJSON(t *testing.T) {
	h := &RoomHandler{}
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{invalid json`))
	ctx := context.WithValue(req.Context(), middleware.RoleKey, "admin")
	w := httptest.NewRecorder()
	h.PostRoomsCreate(w, req.WithContext(ctx))
	assert.Equal(t, 400, w.Code)
}

func ptr[T any](v T) *T {
	return &v
}
