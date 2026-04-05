package handlers

import (
	"booking-service/internal/http/api"
	"encoding/json"
	"net/http"
)

type TokenGenerator interface {
	GenerateToken(userID, role string) (string, error)
}

type AuthHandler struct {
	TokenGen TokenGenerator
}

const (
	AdminUUID = "497f6eca-6276-4993-bfeb-53cbbbba6f08"
	UserUUID  = "3e4666bf-d5e5-4aa7-b8ce-cefe41c79412"
)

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
