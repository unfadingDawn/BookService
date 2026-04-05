package repository

import (
	"context"
	"database/sql"
	"booking-service/internal/http/api"
	"time"
)

type BookingRepository struct {
	db *sql.DB
}

func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, userID string, slotID string, conferenceLink *string) (*api.Booking, error) {
	var startAt time.Time
	err := r.db.QueryRowContext(ctx, "SELECT start_at FROM slots WHERE id = $1", slotID).Scan(&startAt)
	if err != nil {
		return nil, sql.ErrNoRows 
	}

	if startAt.Before(time.Now().UTC()) {
		return nil, sql.ErrConnDone 
	}

	query := `
        INSERT INTO bookings (user_id, slot_id, status, conference_link)
        VALUES ($1, $2, 'active', $3)
        RETURNING id, user_id, slot_id, status, conference_link
	`
	var b api.Booking
	err = r.db.QueryRowContext(ctx, query, userID, slotID, conferenceLink).Scan(
		&b.Id, &b.UserId, &b.SlotId, &b.Status, &b.ConferenceLink,
	)
	if err != nil {
		return nil, err 
	}

	return &b, nil
}

func (r *BookingRepository) GetAll(ctx context.Context, page, pageSize int) ([]api.Booking, int, error) {
	var total int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bookings").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize

	query := `
		SELECT id, user_id, slot_id, status 
		FROM bookings 
		ORDER BY id DESC 
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bookings []api.Booking
	for rows.Next() {
		var b api.Booking
		err := rows.Scan(&b.Id, &b.UserId, &b.SlotId, &b.Status)
		if err != nil {
			return nil, 0, err
		}
		bookings = append(bookings, b)
	}

	if bookings == nil {
		bookings = []api.Booking{}
	}

	return bookings, total, nil
}

func (r *BookingRepository) GetByUserID(ctx context.Context, userID string) ([]api.Booking, error) {
	query := `
		SELECT b.id, b.user_id, b.slot_id, b.status 
		FROM bookings b
		JOIN slots s ON b.slot_id = s.id
		WHERE b.user_id = $1 AND s.start_at >= NOW()
		ORDER BY s.start_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []api.Booking
	for rows.Next() {
		var b api.Booking
		err := rows.Scan(&b.Id, &b.UserId, &b.SlotId, &b.Status)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}

	if bookings == nil {
		bookings = []api.Booking{}
	}

	return bookings, nil
}

func (r *BookingRepository) Cancel(ctx context.Context, bookingID api.BookingIdPath, userID string) (*api.Booking, error) {
	var ownerID string
	var currentStatus string
    var slotID string
    
	err := r.db.QueryRowContext(ctx, "SELECT user_id, status, slot_id FROM bookings WHERE id = $1", bookingID).Scan(&ownerID, &currentStatus, &slotID)
	
	if err != nil {
		return nil, sql.ErrNoRows
	}

	if ownerID != userID {
		return nil, sql.ErrConnDone 
	}

	if currentStatus == "cancelled" {
		var b api.Booking
        err := r.db.QueryRowContext(ctx, "SELECT id, user_id, slot_id, status FROM bookings WHERE id = $1", bookingID).Scan(
            &b.Id, &b.UserId, &b.SlotId, &b.Status,
        )
        return &b, err
	}

	query := `UPDATE bookings SET status = 'cancelled' WHERE id = $1 RETURNING id, user_id, slot_id, status`

	var b api.Booking
	err = r.db.QueryRowContext(ctx, query, bookingID).Scan(
		&b.Id, &b.UserId, &b.SlotId, &b.Status,
	)
    
	return &b, err
}
