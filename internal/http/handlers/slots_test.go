package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"booking-service/internal/http/api"
	"github.com/google/uuid"
	"github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSlotHandler_GetRoomsRoomIdSlotsList(t *testing.T) {
	testRoomUUID := uuid.New()
	testTime := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	testDate := types.Date{Time: testTime}

	type testCase struct {
		name           string
		params         api.GetRoomsRoomIdSlotsListParams
		setupMock      func(m *MockSlotRepository)
		expectedStatus int
		expectedCount  int
	}

	tests := []testCase{
		{
			name:   "Success - Get available slots",
			params: api.GetRoomsRoomIdSlotsListParams{Date: testDate},
			setupMock: func(m *MockSlotRepository) {
				m.On("GetAvailableSlots", mock.Anything, testRoomUUID, testTime).
					Return([]api.Slot{
						{Id: uuid.New(), RoomId: testRoomUUID, Start: testTime.Add(9 * time.Hour), End: testTime.Add(9*time.Hour + 30*time.Minute)},
						{Id: uuid.New(), RoomId: testRoomUUID, Start: testTime.Add(10 * time.Hour), End: testTime.Add(10*time.Hour + 30*time.Minute)},
					}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:   "Success - Empty list when no slots",
			params: api.GetRoomsRoomIdSlotsListParams{Date: testDate},
			setupMock: func(m *MockSlotRepository) {
				m.On("GetAvailableSlots", mock.Anything, testRoomUUID, testTime).
					Return([]api.Slot{}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedCount:  0,
		},
		{
			name:   "Internal Error - DB failure",
			params: api.GetRoomsRoomIdSlotsListParams{Date: testDate},
			setupMock: func(m *MockSlotRepository) {
				m.On("GetAvailableSlots", mock.Anything, testRoomUUID, testTime).
					Return(nil, errors.New("database timeout"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := NewMockSlotRepository(t)
			handler := &SlotHandler{Repo: mockRepo}

			tc.setupMock(mockRepo)

			req := httptest.NewRequest("GET", "/rooms/"+testRoomUUID.String()+"/slots/list?date=2024-06-10", nil)
			w := httptest.NewRecorder()

			handler.GetRoomsRoomIdSlotsList(w, req, testRoomUUID, tc.params)

			assert.Equal(t, tc.expectedStatus, w.Code)

			if tc.expectedStatus == http.StatusOK {
				var resp api.GetRoomsRoomIdSlotsList200JSONResponse
				err := json.Unmarshal(w.Body.Bytes(), &resp)
				assert.NoError(t, err)
				assert.NotNil(t, resp.Slots)
				assert.Len(t, *resp.Slots, tc.expectedCount)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestSlotHandler_GetRoomsRoomIdSlotsList_DBError(t *testing.T) {
    mockRepo := NewMockSlotRepository(t)
    h := &SlotHandler{Repo: mockRepo}
    
    testID := uuid.New()
    mockRepo.On("GetAvailableSlots", mock.Anything, mock.Anything, mock.Anything).
        Return(nil, errors.New("db crash"))

    req := httptest.NewRequest("GET", "/", nil)
    w := httptest.NewRecorder()
    
    h.GetRoomsRoomIdSlotsList(w, req, testID, api.GetRoomsRoomIdSlotsListParams{})
    
    assert.Equal(t, 500, w.Code)
}
