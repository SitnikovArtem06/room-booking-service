package bookingrepository

import (
	"context"
	"database/sql"
	"errors"

	bookingmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/model"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/pgxutil"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindSlotByID(ctx context.Context, slotID string) (bookingmodel.SlotSnapshot, error) {
	const query = `
		SELECT id, room_id, start_at, end_at
		FROM slots
		WHERE id = $1
	`

	var slot bookingmodel.SlotSnapshot
	if err := r.db.QueryRow(
		ctx,
		query,
		slotID,
	).Scan(&slot.ID, &slot.RoomID, &slot.StartAt, &slot.EndAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return bookingmodel.SlotSnapshot{}, ErrSlotNotFound
		}

		return bookingmodel.SlotSnapshot{}, ErrCreateBooking
	}

	return slot, nil
}

func (r *Repository) Create(ctx context.Context, booking bookingmodel.Booking) (bookingmodel.Booking, error) {
	const query = `
		INSERT INTO bookings (slot_id, user_id, status, conference_link)
		VALUES ($1, $2, $3, $4)
		RETURNING id, slot_id, user_id, status, conference_link, created_at
	`

	var (
		created        bookingmodel.Booking
		conferenceLink sql.NullString
	)

	if err := r.db.QueryRow(
		ctx,
		query,
		booking.SlotID,
		booking.UserID,
		booking.Status,
		booking.ConferenceLink,
	).Scan(
		&created.ID,
		&created.SlotID,
		&created.UserID,
		&created.Status,
		&conferenceLink,
		&created.CreatedAt,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && (pgErr.Code == "23505") {
			return bookingmodel.Booking{}, ErrSlotAlreadyBooked
		}

		return bookingmodel.Booking{}, ErrCreateBooking
	}

	created.ConferenceLink = pgxutil.StringPtr(conferenceLink)

	return created, nil
}

func (r *Repository) ListAll(ctx context.Context, query bookingmodel.ListBookingsQuery) ([]bookingmodel.Booking, int, error) {
	const (
		queryTotal = `SELECT COUNT(*) FROM bookings`
		queryList  = `
			SELECT id, slot_id, user_id, status, conference_link, created_at
			FROM bookings
			ORDER BY created_at DESC, id DESC
			LIMIT $1 OFFSET $2
		`
	)

	var total int
	if err := r.db.QueryRow(ctx, queryTotal).Scan(&total); err != nil {
		return nil, 0, ErrListBookings
	}

	rows, err := r.db.Query(
		ctx,
		queryList,
		query.PageSize,
		(query.Page-1)*query.PageSize,
	)
	if err != nil {
		return nil, 0, ErrListBookings
	}
	defer rows.Close()

	bookings, err := scanBookings(rows)
	if err != nil {
		return nil, 0, ErrListBookings
	}

	return bookings, total, nil
}

func (r *Repository) ListFutureByUser(ctx context.Context, query bookingmodel.ListMyBookingsQuery) ([]bookingmodel.Booking, error) {
	const queryList = `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		INNER JOIN slots s ON s.id = b.slot_id
		WHERE b.user_id = $1
		  AND s.start_at >= $2
		ORDER BY s.start_at ASC, b.created_at DESC
	`

	rows, err := r.db.Query(
		ctx,
		queryList,
		query.UserID,
		query.Now.UTC(),
	)
	if err != nil {
		return nil, ErrListBookings
	}
	defer rows.Close()

	bookings, err := scanBookings(rows)
	if err != nil {
		return nil, ErrListBookings
	}

	return bookings, nil
}

func (r *Repository) FindByID(ctx context.Context, bookingID string) (bookingmodel.Booking, error) {
	const query = `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		WHERE id = $1
	`

	var (
		booking        bookingmodel.Booking
		conferenceLink sql.NullString
	)

	if err := r.db.QueryRow(
		ctx,
		query,
		bookingID,
	).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
		&conferenceLink,
		&booking.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return bookingmodel.Booking{}, ErrBookingNotFound
		}

		return bookingmodel.Booking{}, ErrCancelBooking
	}

	booking.ConferenceLink = pgxutil.StringPtr(conferenceLink)

	return booking, nil
}

func (r *Repository) Cancel(ctx context.Context, bookingID string) (bookingmodel.Booking, error) {
	const query = `
		UPDATE bookings
		SET status = 'cancelled',
		    cancelled_at = COALESCE(cancelled_at, NOW())
		WHERE id = $1
		RETURNING id, slot_id, user_id, status, conference_link, created_at
	`

	var (
		booking        bookingmodel.Booking
		conferenceLink sql.NullString
	)

	if err := r.db.QueryRow(
		ctx,
		query,
		bookingID,
	).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
		&conferenceLink,
		&booking.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return bookingmodel.Booking{}, ErrBookingNotFound
		}

		return bookingmodel.Booking{}, ErrCancelBooking
	}

	booking.ConferenceLink = pgxutil.StringPtr(conferenceLink)

	return booking, nil
}

func scanBookings(rows pgx.Rows) ([]bookingmodel.Booking, error) {
	bookings := make([]bookingmodel.Booking, 0)

	for rows.Next() {
		var (
			booking        bookingmodel.Booking
			conferenceLink sql.NullString
		)

		if err := rows.Scan(
			&booking.ID,
			&booking.SlotID,
			&booking.UserID,
			&booking.Status,
			&conferenceLink,
			&booking.CreatedAt,
		); err != nil {
			return nil, err
		}

		booking.ConferenceLink = pgxutil.StringPtr(conferenceLink)
		bookings = append(bookings, booking)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return bookings, nil
}
