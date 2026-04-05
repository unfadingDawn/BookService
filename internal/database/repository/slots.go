package repository

import (
	"context"
	"database/sql"
	"booking-service/internal/http/api"
	"time"
)

type SlotRepository struct {
	db *sql.DB
}

func NewSlotRepository(db *sql.DB) *SlotRepository {
	return &SlotRepository{db: db}
}

func (r *SlotRepository) GetAvailableSlots(ctx context.Context, roomId api.RoomIdPath, date time.Time) ([]api.Slot, error) {
	query := `
		SELECT s.id, s.room_id, s.start_at, s.end_at
		FROM slots s
		WHERE s.room_id = $1 
		  AND s.start_at::date = $2::date
		  AND NOT EXISTS (
		      SELECT 1 FROM bookings b 
		      WHERE b.slot_id = s.id AND b.status = 'active'
		  )
		ORDER BY s.start_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, roomId, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []api.Slot
	for rows.Next() {
		var s api.Slot
		err := rows.Scan(&s.Id, &s.RoomId, &s.Start, &s.End)
		if err != nil {
			return nil, err
		}
		slots = append(slots, s)
	}

	if slots == nil {
		slots = []api.Slot{}
	}

	return slots, nil
}
