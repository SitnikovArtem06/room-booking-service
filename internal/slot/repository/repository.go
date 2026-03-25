package slotrepository

import (
	"context"
	"errors"
	"time"

	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/tx"
	slotmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/model"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	txManager tx.TransactionManager
}

func New(txManager tx.TransactionManager) *Repository {
	return &Repository{txManager: txManager}
}

func (r *Repository) RoomExists(ctx context.Context, roomID string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM rooms WHERE id = $1)`

	db := r.txManager.Connection(ctx)
	var exists bool
	if err := db.QueryRow(ctx, query, roomID).Scan(&exists); err != nil {
		return false, ErrListSlots
	}

	return exists, nil
}

func (r *Repository) FindScheduleByRoomID(ctx context.Context, roomID string) (slotmodel.ScheduleSnapshot, bool, error) {
	const query = `
		SELECT id, days_of_week, to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI')
		FROM schedules
		WHERE room_id = $1
	`

	db := r.txManager.Connection(ctx)
	var schedule slotmodel.ScheduleSnapshot
	err := db.QueryRow(
		ctx,
		query,
		roomID,
	).Scan(&schedule.ID, &schedule.DaysOfWeek, &schedule.StartTime, &schedule.EndTime)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return slotmodel.ScheduleSnapshot{}, false, nil
		}

		return slotmodel.ScheduleSnapshot{}, false, ErrListSlots
	}

	return schedule, true, nil
}

func (r *Repository) EnsureSlotsForDate(ctx context.Context, roomID string, scheduleID string, intervals []slotmodel.SlotInterval) error {
	const insertSlotQuery = `
		INSERT INTO slots (room_id, schedule_id, start_at, end_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (room_id, start_at, end_at) DO NOTHING
	`

	db := r.txManager.Connection(ctx)

	batch := &pgx.Batch{}
	for _, interval := range intervals {
		batch.Queue(
			insertSlotQuery,
			roomID,
			scheduleID,
			interval.Start,
			interval.End,
		)
	}

	results := db.SendBatch(ctx, batch)
	for range intervals {
		if _, err := results.Exec(); err != nil {
			_ = results.Close()

			return ErrListSlots
		}
	}

	if err := results.Close(); err != nil {
		return ErrListSlots
	}

	return nil
}

func (r *Repository) ListAvailableForDate(ctx context.Context, roomID string, dateStart time.Time, dateEnd time.Time) ([]slotmodel.Slot, error) {
	const query = `
		SELECT s.id, s.room_id, s.start_at, s.end_at
		FROM slots s
		LEFT JOIN bookings b
			ON b.slot_id = s.id
		   AND b.status = 'active'
		WHERE s.room_id = $1
		  AND s.start_at >= $2
		  AND s.start_at < $3
		  AND b.id IS NULL
		ORDER BY s.start_at ASC
	`

	db := r.txManager.Connection(ctx)

	rows, err := db.Query(
		ctx,
		query,
		roomID,
		dateStart,
		dateEnd,
	)
	if err != nil {
		return nil, ErrListSlots
	}
	defer rows.Close()

	slots := make([]slotmodel.Slot, 0)
	for rows.Next() {
		var slot slotmodel.Slot
		if err := rows.Scan(&slot.ID, &slot.RoomID, &slot.Start, &slot.End); err != nil {
			return nil, ErrListSlots
		}

		slots = append(slots, slot)
	}

	if rows.Err() != nil {
		return nil, ErrListSlots
	}

	return slots, nil
}
