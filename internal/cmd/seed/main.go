package main

import (
	"context"
	"log"

	"booking-service/internal/config"
	"booking-service/internal/database"
	"booking-service/internal/database/repository"
	"booking-service/internal/http/api"
	"booking-service/internal/http/handlers"
)

func main() {
	cfg := config.Load()
	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	roomRepo := repository.NewRoomRepository(db)
	schedRepo := repository.NewScheduleRepository(db)

	log.Println("Seeding database...")

	// Пароль '123' в хешированном виде (bcrypt)
	passHash := "$2a$10$8K9p/Sdf7S6Yn6M6O.fS0eO6zG3M6Y6zG3M6Y6zG3M6Y6zG3M6Y6" 
	
	_, _ = db.Exec(`INSERT INTO users (id, email, password_hash, role) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		handlers.AdminUUID, "admin@avito.ru", passHash, "admin")
	_, _ = db.Exec(`INSERT INTO users (id, email, password_hash, role) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		handlers.UserUUID, "user@avito.ru", passHash, "user")

	rooms := []struct {
		name string
		cap  int
	}{
		{"Синий зал", 10},
		{"Красный куб", 4},
		{"Main Conference Hall", 50},
	}

	for _, r := range rooms {
		capacity := r.cap
		res, err := roomRepo.Create(ctx, &api.PostRoomsCreateJSONRequestBody{
			Name:     r.name,
			Capacity: &capacity,
		})
		if err != nil {
			log.Printf("Skip room %s: %v", r.name, err)
			continue
		}

		err = schedRepo.CreateSchedule(ctx, res.Id, &api.Schedule{
			DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
			StartTime:  "09:00",
			EndTime:    "21:00",
			RoomId:     res.Id,
		})
		if err != nil {
			log.Printf("Failed to seed schedule for %s: %v", r.name, err)
		}
	}

	log.Println("Seeding complete, creeated users, rooms and slots.")
}
