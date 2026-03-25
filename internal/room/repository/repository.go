package roomrepository

import (
	"context"
	"database/sql"

	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/pgxutil"
	roommodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, command roommodel.CreateRoomCommand) (roommodel.Room, error) {
	const createRoomQuery = `
		INSERT INTO rooms (name, description, capacity)
		VALUES ($1, $2, $3)
		RETURNING id, name, description, capacity, created_at
	`

	var (
		room        roommodel.Room
		description sql.NullString
		capacity    sql.NullInt32
	)

	if err := r.db.QueryRow(
		ctx,
		createRoomQuery,
		command.Name,
		command.Description,
		command.Capacity,
	).Scan(
		&room.ID,
		&room.Name,
		&description,
		&capacity,
		&room.CreatedAt,
	); err != nil {
		return roommodel.Room{}, ErrCreateRoom
	}

	room.Description = pgxutil.StringPtr(description)
	room.Capacity = pgxutil.IntPtr(capacity)

	return room, nil
}

func (r *Repository) List(ctx context.Context) ([]roommodel.Room, error) {
	const listRoomsQuery = `
		SELECT id, name, description, capacity, created_at
		FROM rooms
		ORDER BY created_at DESC, id DESC
	`

	rows, err := r.db.Query(
		ctx,
		listRoomsQuery,
	)
	if err != nil {
		return nil, ErrListRooms
	}
	defer rows.Close()

	rooms := make([]roommodel.Room, 0)
	for rows.Next() {
		var (
			room        roommodel.Room
			description sql.NullString
			capacity    sql.NullInt32
		)

		if err := rows.Scan(&room.ID, &room.Name, &description, &capacity, &room.CreatedAt); err != nil {
			return nil, ErrListRooms
		}

		room.Description = pgxutil.StringPtr(description)
		room.Capacity = pgxutil.IntPtr(capacity)
		rooms = append(rooms, room)
	}

	if rows.Err() != nil {
		return nil, ErrListRooms
	}

	return rooms, nil
}
