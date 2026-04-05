package handlers

import (
	"booking-service/internal/http/api"	
	"golang.org/x/crypto/bcrypt"
	"encoding/json"
	"net/http"
	"context"
)

type TokenGenerator interface {
	GenerateToken(userID, role string) (string, error)
}

type UserRepository interface {
    Create(ctx context.Context, email, hash, role string) (*api.User, error)
    GetByEmail(ctx context.Context, email string) (string, string, string, error)
}

type AuthHandler struct {
	TokenGen TokenGenerator
	Repo UserRepository
}

const (
	AdminUUID = "497f6eca-6276-4993-bfeb-53cbbbba6f08"
	UserUUID  = "3e4666bf-d5e5-4aa7-b8ce-cefe41c79412"
)

// PostDummyLogin
// @Summary      Тестовый вход
// @Description  Возвращает фиксированный UUID и токен для выбранной роли
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body api.PostDummyLoginJSONRequestBody true "Данные входа"
// @Success      200 {object} api.Token
// @Router       /dummyLogin [post]
func (h *AuthHandler) PostDummyLogin(w http.ResponseWriter, r *http.Request) {
	var req api.PostDummyLoginJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	var targetUUID string
	if req.Role == api.PostDummyLoginJSONBodyRoleAdmin {
		targetUUID = AdminUUID
	} else if req.Role == api.PostDummyLoginJSONBodyRoleUser {
		targetUUID = UserUUID
	} else {
		http.Error(w, "invalid role", http.StatusBadRequest)
		return
	}

	token, err := h.TokenGen.GenerateToken(targetUUID, string(req.Role))
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(api.Token{Token: token}); err != nil {
		return 
	}
}

// PostRegister
// @Summary      Регистрация пользователя
// @Description  Создает нового пользователя с хешированным паролем
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body api.PostRegisterJSONRequestBody true "Данные регистрации"
// @Success      201 {object} api.PostRegister201JSONResponse
// @Router       /register [post]
func (h *AuthHandler) PostRegister(w http.ResponseWriter, r *http.Request) {
	var req api.PostRegisterJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	user, err := h.Repo.Create(r.Context(), string(req.Email), string(hash), string(req.Role))
	if err != nil {
		http.Error(w, "user already exists or DB error", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(api.PostRegister201JSONResponse{User: user})
}

// PostLogin
// @Summary      Вход по email
// @Description  Проверяет пароль и выдает JWT
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body api.PostLoginJSONRequestBody true "Данные входа"
// @Success      200 {object} api.Token
// @Router       /login [post]
func (h *AuthHandler) PostLogin(w http.ResponseWriter, r *http.Request) {
	var req api.PostLoginJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	id, role, hash, err := h.Repo.GetByEmail(r.Context(), string(req.Email))
	if err != nil {
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password))
	if err != nil {
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	token, _ := h.TokenGen.GenerateToken(id, role)
	_ = json.NewEncoder(w).Encode(api.Token{Token: token})
}
