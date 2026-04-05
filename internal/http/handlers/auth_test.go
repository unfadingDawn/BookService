package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"strings"

	"booking-service/internal/http/api"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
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

func TestAuthHandler_PostRegister(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := NewMockUserRepository(t)
		mockGen := NewMockTokenGenerator(t)
		h := &AuthHandler{Repo: mockRepo, TokenGen: mockGen}

		testUser := &api.User{Id: uuid.New(), Email: "new@test.ru"}
		
		mockRepo.On("Create", mock.Anything, "new@test.ru", mock.Anything, "user").
			Return(testUser, nil)

		body := `{"email": "new@test.ru", "password": "password", "role": "user"}`
		req := httptest.NewRequest("POST", "/register", bytes.NewBufferString(body))
		w := httptest.NewRecorder()

		h.PostRegister(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Already Exists", func(t *testing.T) {
		mockRepo := NewMockUserRepository(t)
		h := &AuthHandler{Repo: mockRepo}

		mockRepo.On("Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
			Return(nil, errors.New("conflict"))

		body := `{"email": "exists@test.ru", "password": "123", "role": "user"}`
		req := httptest.NewRequest("POST", "/register", bytes.NewBufferString(body))
		w := httptest.NewRecorder()

		h.PostRegister(w, req)

		assert.Equal(t, http.StatusConflict, w.Code)
	})
}

func TestAuthHandler_PostLogin(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := NewMockUserRepository(t)
		mockGen := NewMockTokenGenerator(t)
		h := &AuthHandler{Repo: mockRepo, TokenGen: mockGen}

		password := "secret"
		hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)

		mockRepo.On("GetByEmail", mock.Anything, "login@test.ru").
			Return("user-uuid", "user", string(hash), nil)
		
		mockGen.On("GenerateToken", "user-uuid", "user").
			Return("valid-jwt", nil)

		body := `{"email": "login@test.ru", "password": "secret"}`
		req := httptest.NewRequest("POST", "/login", bytes.NewBufferString(body))
		w := httptest.NewRecorder()

		h.PostLogin(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "valid-jwt")
	})

	t.Run("Wrong Password", func(t *testing.T) {
		mockRepo := NewMockUserRepository(t)
		h := &AuthHandler{Repo: mockRepo}

		hash, _ := bcrypt.GenerateFromPassword([]byte("correct-pass"), bcrypt.MinCost)
		mockRepo.On("GetByEmail", mock.Anything, "login@test.ru").
			Return("id", "user", string(hash), nil)

		body := `{"email": "login@test.ru", "password": "wrong-password"}`
		req := httptest.NewRequest("POST", "/login", bytes.NewBufferString(body))
		w := httptest.NewRecorder()

		h.PostLogin(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestAuthHandler_PostDummyLogin_ExtraErrors(t *testing.T) {
	t.Run("Token Gen Error", func(t *testing.T) {
		mockGen := NewMockTokenGenerator(t)
		h := &AuthHandler{TokenGen: mockGen}
		mockGen.On("GenerateToken", mock.Anything, mock.Anything).Return("", errors.New("fail"))

		body := `{"role":"admin"}`
		req := httptest.NewRequest("POST", "/", strings.NewReader(body))
		w := httptest.NewRecorder()
		h.PostDummyLogin(w, req)
		assert.Equal(t, 500, w.Code)
	})

	t.Run("Invalid Role", func(t *testing.T) {
		h := &AuthHandler{}
		body := `{"role":"hacker"}`
		req := httptest.NewRequest("POST", "/", strings.NewReader(body))
		w := httptest.NewRecorder()
		h.PostDummyLogin(w, req)
		assert.Equal(t, 400, w.Code)
	})
}
