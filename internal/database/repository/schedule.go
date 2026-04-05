package repository

import (
	"context"
	"database/sql"
	"booking-service/internal/http/api"
	"time"
)

type ScheduleRepository struct {
	db *sql.DB
}

func NewScheduleRepository(db *sql.DB) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

type SlotInterval struct {
	Start time.Time
	End   time.Time
}

func (r *ScheduleRepository) CreateSchedule(ctx context.Context, roomId api.RoomIdPath, schedule *api.Schedule) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
	    _ = tx.Rollback() 
	}()

	var exists bool
	err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM rooms WHERE id = $1)", roomId).Scan(&exists)
	if err != nil || !exists {
		return sql.ErrNoRows 
	}

	var scheduleExists bool
	err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM schedules WHERE room_id = $1)", roomId).Scan(&scheduleExists)
	if err != nil || scheduleExists {
		return sql.ErrConnDone 
	}

	for _, day := range schedule.DaysOfWeek {
		_, err = tx.ExecContext(ctx, 
			"INSERT INTO schedules (room_id, day_of_week, start_time, end_time) VALUES ($1, $2, $3, $4)",
			roomId, day, schedule.StartTime, schedule.EndTime,
		)
		if err != nil {
			return err
		}
	}

	err = r.generateSlots(ctx, tx, roomId, schedule)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *ScheduleRepository) generateSlots(ctx context.Context, tx *sql.Tx, roomId api.RoomIdPath, sched *api.Schedule) error {
	intervals, err := CalculateSlots(sched.DaysOfWeek, sched.StartTime, sched.EndTime, time.Now().UTC(), 14)
	if err != nil {
		return err
	}

	for _, interval := range intervals {
		_, err = tx.ExecContext(ctx,
			"INSERT INTO slots (room_id, start_at, end_at) VALUES ($1, $2, $3)",
			roomId, interval.Start, interval.End,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func CalculateSlots(daysOfWeek []int, startTimeStr, endTimeStr string, startDate time.Time, daysAhead int) ([]SlotInterval, error) {
	layout := "15:04"
	startTime, err := time.Parse(layout, startTimeStr)
	if err != nil {
		return nil, err
	}
	endTime, err := time.Parse(layout, endTimeStr)
	if err != nil {
		return nil, err
	}

	var intervals []SlotInterval

	for i := 0; i < daysAhead; i++ {
		date := startDate.AddDate(0, 0, i)
		
		dayOfWeek := int(date.Weekday())
		if dayOfWeek == 0 {
			dayOfWeek = 7
		}

		if !contains(daysOfWeek, dayOfWeek) {
			continue
		}

		current := time.Date(date.Year(), date.Month(), date.Day(), startTime.Hour(), startTime.Minute(), 0, 0, time.UTC)
		final := time.Date(date.Year(), date.Month(), date.Day(), endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)

		for {
			slotEnd := current.Add(30 * time.Minute)
			if slotEnd.After(final) {
				break
			}

			intervals = append(intervals, SlotInterval{
				Start: current,
				End:   slotEnd,
			})
			current = slotEnd
		}
	}
	return intervals, nil
}

func contains(slice []int, val int) bool {
	for _, item := range slice {
		if item == val { return true }
	}
	return false
}
