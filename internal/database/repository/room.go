package repository

import (
	"context"
	"database/sql"
	"booking-service/internal/http/api"
)

type RoomRepository struct {
	db *sql.DB
}

func NewRoomRepository(db *sql.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(ctx context.Context, room *api.PostRoomsCreateJSONRequestBody) (*api.Room, error) {
	query := `
		INSERT INTO rooms (name, description, capacity)
		VALUES ($1, $2, $3)
		RETURNING id, name, description, capacity, created_at
	`

	var createdRoom api.Room
	err := r.db.QueryRowContext(ctx, query, 
		room.Name, 
		room.Description, 
		room.Capacity,
	).Scan(
		&createdRoom.Id,
		&createdRoom.Name,
		&createdRoom.Description,
		&createdRoom.Capacity,
		&createdRoom.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &createdRoom, nil
}

func (r *RoomRepository) GetAll(ctx context.Context) ([]api.Room, error) {
	query := `SELECT * FROM rooms`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []api.Room
	for rows.Next() {
		var room api.Room
		err := rows.Scan(
			&room.Id,
			&room.Name,
			&room.Description,
			&room.Capacity,
			&room.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if rooms == nil {
		rooms = []api.Room{}
	}

	return rooms, nil
}
