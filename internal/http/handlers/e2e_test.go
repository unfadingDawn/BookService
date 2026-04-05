package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"booking-service/internal/config"
	"booking-service/internal/database"
	"booking-service/internal/database/repository"
	"booking-service/internal/http/middleware"
	"booking-service/internal/http/api"
	"booking-service/internal/pkg/jwt"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

func TestBusinessFlow_E2E(t *testing.T) {
	cfg := config.Load()
	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		t.Skip("Propably no DB in CI, skipping E2E") 
	}
	defer db.Close()

	_, err = db.Exec("TRUNCATE rooms, bookings, slots, schedules, users CASCADE")
	assert.NoError(t, err)
    
	_, err = db.Exec("INSERT INTO users (id, email, password_hash, role) VALUES ($1, $2, $3, $4)", AdminUUID, "admin@test.ru", "hash", "admin")
	assert.NoError(t, err)
	_, err = db.Exec("INSERT INTO users (id, email, password_hash, role) VALUES ($1, $2, $3, $4)", UserUUID, "user@test.ru", "hash", "user")
	assert.NoError(t, err)

	jwtManager := jwt.NewJWTManager(cfg.JWTSecret)
	roomRepo := repository.NewRoomRepository(db)
	schedRepo := repository.NewScheduleRepository(db)
	bookRepo := repository.NewBookingRepository(db)
	slotRepo := repository.NewSlotRepository(db)

	srv := &Server{
		Auth:     &AuthHandler{TokenGen: jwtManager},
		Room:     &RoomHandler{Room: roomRepo},
		Schedule: &ScheduleHandler{Repo: schedRepo},
		Booking:  &BookingHandler{Repo: bookRepo},
		Slot:    &SlotHandler{Repo: slotRepo},
	}
	baseHandler := api.Handler(srv)

	protectedHandler := middleware.Auth(cfg.JWTSecret)(baseHandler)
	
	ts := httptest.NewServer(protectedHandler)
	defer ts.Close()

	adminToken, _ := jwtManager.GenerateToken(AdminUUID, "admin")
	userToken, _ := jwtManager.GenerateToken(UserUUID, "user")

	var roomID string

	t.Run("Step 1: Create Room", func(t *testing.T) {
		body := `{"name": "E2E Room", "capacity": 10}`
		req, _ := http.NewRequest("POST", ts.URL+"/rooms/create", bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var res api.PostRoomsCreate201JSONResponse
		err = json.NewDecoder(resp.Body).Decode(&res)
		assert.NoError(t, err)
		roomID = res.Room.Id.String()
	})

	t.Run("Step 2: Create Schedule", func(t *testing.T) {
		body := `{"daysOfWeek": [1,2,3,4,5,6,7], "startTime": "09:00", "endTime": "22:00", "roomId": "`+roomID+`"}`
		req, _ := http.NewRequest("POST", ts.URL+"/rooms/"+roomID+"/schedule/create", bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	var bookingID string
	t.Run("Step 3: Book Slot", func(t *testing.T) {
		date := time.Now().Format("2006-01-02")
		req, _ := http.NewRequest("GET", ts.URL+"/rooms/"+roomID+"/slots/list?date="+date, nil)
		req.Header.Set("Authorization", "Bearer "+userToken)
		
		resp, _ := http.DefaultClient.Do(req)
		var slotsRes api.GetRoomsRoomIdSlotsList200JSONResponse
		err = json.NewDecoder(resp.Body).Decode(&slotsRes)
		assert.NoError(t, err)

		slotID := (*slotsRes.Slots)[len(*slotsRes.Slots)-1].Id

		bookBody := `{"slotId": "`+slotID.String()+`"}`
		req, _ = http.NewRequest("POST", ts.URL+"/bookings/create", bytes.NewBufferString(bookBody))
		req.Header.Set("Authorization", "Bearer "+userToken)
		req.Header.Set("Content-Type", "application/json")

		resp, _ = http.DefaultClient.Do(req)
		var res api.PostBookingsCreate201JSONResponse
		err = json.NewDecoder(resp.Body).Decode(&res)
		assert.NoError(t, err)
		bookingID = res.Booking.Id.String()
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})
	t.Run("Step 4: Get My Bookings", func(t *testing.T) {
		req, _ := http.NewRequest("GET", ts.URL+"/bookings/my", nil)
		req.Header.Set("Authorization", "Bearer "+userToken)

		resp, err := http.DefaultClient.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		
		var res api.GetBookingsMy200JSONResponse
		err = json.NewDecoder(resp.Body).Decode(&res)
		assert.NoError(t, err)
		assert.NotEmpty(t, *res.Bookings)
	})

	t.Run("Step 5: Get All Bookings (Admin)", func(t *testing.T) {
		req, _ := http.NewRequest("GET", ts.URL+"/bookings/list?page=1&pageSize=10", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)

		resp, err := http.DefaultClient.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("Step 6: Cancel Booking", func(t *testing.T) {
		req, _ := http.NewRequest("POST", ts.URL+"/bookings/"+bookingID+"/cancel", nil)
		req.Header.Set("Authorization", "Bearer "+userToken)

		resp, err := http.DefaultClient.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		resp2, _ := http.DefaultClient.Do(req)
		assert.Equal(t, http.StatusOK, resp2.StatusCode)
	})
}

func TestAuthFlow_E2E(t *testing.T) {
	cfg := config.Load()
	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		t.Skip("DB not available")
	}
	defer db.Close()

	_, _ = db.Exec("DELETE FROM users WHERE email = $1", "e2e-auth@test.ru")

	jwtManager := jwt.NewJWTManager(cfg.JWTSecret)
	userRepo := repository.NewUserRepository(db)
	
	srv := &Server{
		Auth: &AuthHandler{
			TokenGen: jwtManager,
			Repo:     userRepo,
		},
		Room: &RoomHandler{Room: repository.NewRoomRepository(db)},
	}

	r := chi.NewRouter()

		r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))
		
		api.HandlerFromMux(srv, r)
	})

	r.Post("/register", srv.PostRegister)
	r.Post("/login", srv.PostLogin)
	r.Post("/dummyLogin", srv.PostDummyLogin)


	ts := httptest.NewServer(r)
	defer ts.Close()

	var authToken string

	t.Run("Register New User", func(t *testing.T) {
		body := `{"email": "e2e-auth@test.ru", "password": "secure-password", "role": "admin"}`
		req, _ := http.NewRequest("POST", ts.URL+"/register", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	t.Run("Login with New User", func(t *testing.T) {
		body := `{"email": "e2e-auth@test.ru", "password": "secure-password"}`
		req, _ := http.NewRequest("POST", ts.URL+"/login", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var loginRes api.Token
		err = json.NewDecoder(resp.Body).Decode(&loginRes)
		assert.NoError(t, err)
		assert.NotEmpty(t, loginRes.Token)
		
		authToken = loginRes.Token 
	})

	t.Run("Access Protected Route with Real JWT", func(t *testing.T) {
		req, _ := http.NewRequest("GET", ts.URL+"/rooms/list", nil)
		req.Header.Set("Authorization", "Bearer "+authToken)

		resp, err := http.DefaultClient.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}
