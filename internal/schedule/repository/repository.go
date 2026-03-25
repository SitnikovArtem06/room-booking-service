package schedulerepository

import (
	"context"
	"errors"

	schedulemodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/model"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) EnsureRoomExists(ctx context.Context, roomID string) error {
	const query = `SELECT EXISTS(SELECT 1 FROM rooms WHERE id = $1)`

	var exists bool
	if err := r.db.QueryRow(
		ctx,
		query,
		roomID,
	).Scan(&exists); err != nil {
		return ErrRoomNotFound
	}

	if !exists {
		return ErrRoomNotFound
	}

	return nil
}

func (r *Repository) CreateSchedule(ctx context.Context, command schedulemodel.CreateScheduleCommand) (schedulemodel.Schedule, error) {
	const query = `
		INSERT INTO schedules (room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3::time, $4::time)
		RETURNING id
	`

	var scheduleID string
	if err := r.db.QueryRow(
		ctx,
		query,
		command.RoomID,
		intsToInt32(command.DaysOfWeek),
		command.StartTime,
		command.EndTime,
	).Scan(&scheduleID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return schedulemodel.Schedule{}, ErrScheduleExists
		}

		return schedulemodel.Schedule{}, ErrCreateSchedule
	}

	return schedulemodel.Schedule{
		ID:         scheduleID,
		RoomID:     command.RoomID,
		DaysOfWeek: append([]int(nil), command.DaysOfWeek...),
		StartTime:  command.StartTime,
		EndTime:    command.EndTime,
	}, nil
}

func intsToInt32(values []int) []int32 {
	result := make([]int32, 0, len(values))
	for _, value := range values {
		if value < 1 || value > 7 {
			continue
		}
		result = append(result, int32(value))
	}

	return result
}
