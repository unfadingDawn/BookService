package main

import (
	"log"
	"net/http"
	"booking-service/internal/config"
	"booking-service/internal/database"
	"booking-service/internal/database/repository"
	"booking-service/internal/http/api"
	"booking-service/internal/pkg/conference"
	"booking-service/internal/pkg/jwt"
	"booking-service/internal/http/handlers"
	"booking-service/internal/http/middleware"
	_ "booking-service/docs"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

// @title           Booking-service
// @version         1.0
// @description     Сервис бронирования переговорок. Реализованы регистрация, авторизация, генерация слотов и внешние ссылки на конференции.
// @host            localhost:8080
// @BasePath        /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer <JWT_TOKEN>
func main() {
	cfg := config.Load()

	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer db.Close()

	log.Println("Database connected successfully")

	r := chi.NewRouter()
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)


	r.Get("/_info", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})
	
	roomRepo := repository.NewRoomRepository(db)
	roomHandler := &handlers.RoomHandler{Room: roomRepo}
	scheduleRepo := repository.NewScheduleRepository(db)
	scheduleHandler := &handlers.ScheduleHandler{Repo: scheduleRepo}
	slotRepo := repository.NewSlotRepository(db)
	slotHandler := &handlers.SlotHandler{Repo: slotRepo}
	bookingRepo := repository.NewBookingRepository(db)
	bookingHandler := &handlers.BookingHandler{Repo: bookingRepo, ConfSrv: &conference.MockConferenceService{}}
	serverWrapper := &handlers.Server{
		Room: roomHandler,
		Schedule: scheduleHandler,
		Slot: slotHandler,
		Booking: bookingHandler,
	}
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))
		api.HandlerFromMux(serverWrapper, r)
	})
	jwtManager := jwt.NewJWTManager(cfg.JWTSecret)
	userRepo := repository.NewUserRepository(db)
	authHandler := &handlers.AuthHandler{TokenGen: jwtManager, Repo: userRepo}
	r.Post("/dummyLogin", authHandler.PostDummyLogin)
	r.Post("/register", authHandler.PostRegister)
	r.Post("/login", authHandler.PostLogin)
	r.Get("/swagger/*", httpSwagger.WrapHandler)


	

	log.Printf("Server starting on %s", cfg.ListenAddress)
	if err := http.ListenAndServe(cfg.ListenAddress, r); err != nil {
		log.Fatal(err)
	}
}
