package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"booking-service/internal/http/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAuthHandler_PostDummyLogin(t *testing.T) {
	type testCase struct {
		name           string
		role           api.PostDummyLoginJSONBodyRole
		setupMock      func(m *MockTokenGenerator)
		expectedStatus int
		expectedToken  string
	}

	tests := []testCase{
		{
			name: "Success - Admin Login",
			role: api.PostDummyLoginJSONBodyRoleAdmin,
			setupMock: func(m *MockTokenGenerator) {
				m.On("GenerateToken", AdminUUID, string(api.PostDummyLoginJSONBodyRoleAdmin)).
					Return("fake-admin-token", nil)
			},
			expectedStatus: http.StatusOK,
			expectedToken:  "fake-admin-token",
		},
		{
			name: "Success - User Login",
			role: api.PostDummyLoginJSONBodyRoleUser,
			setupMock: func(m *MockTokenGenerator) {
				m.On("GenerateToken", UserUUID, string(api.PostDummyLoginJSONBodyRoleUser)).
					Return("fake-user-token", nil)
			},
			expectedStatus: http.StatusOK,
			expectedToken:  "fake-user-token",
		},
		{
			name: "Error - Token Generation Failed",
			role: api.PostDummyLoginJSONBodyRoleUser,
			setupMock: func(m *MockTokenGenerator) {
				m.On("GenerateToken", mock.Anything, mock.Anything).
					Return("", errors.New("crypto error"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name: "Error - Invalid Role",
			role: "hacker", 
			setupMock: func(m *MockTokenGenerator) {
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockGen := NewMockTokenGenerator(t)
			handler := &AuthHandler{TokenGen: mockGen}

			tc.setupMock(mockGen)

			body, _ := json.Marshal(api.PostDummyLoginJSONRequestBody{
				Role: tc.role,
			})
			req := httptest.NewRequest("POST", "/dummyLogin", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.PostDummyLogin(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)

			if tc.expectedStatus == http.StatusOK {
				var resp api.Token
				err := json.Unmarshal(w.Body.Bytes(), &resp)
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedToken, resp.Token)
			}

			mockGen.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_PostDummyLogin_InvalidJSON(t *testing.T) {
	mockGen := NewMockTokenGenerator(t)
	handler := &AuthHandler{TokenGen: mockGen}

	req := httptest.NewRequest("POST", "/dummyLogin", bytes.NewBufferString("{invalid"))
	w := httptest.NewRecorder()

	handler.PostDummyLogin(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
