package authrepository

import (
	"context"
	"errors"

	authmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/model"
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

func (r *Repository) EnsureDummyUser(ctx context.Context, role authmodel.Role, userID string, email string) error {
	const query = `
		INSERT INTO users (id, email, role)
		VALUES ($1, $2, $3)
		ON CONFLICT (id) DO UPDATE
		SET email = EXCLUDED.email,
		    role = EXCLUDED.role
	`

	if _, err := r.db.Exec(
		ctx,
		query,
		userID,
		email,
		role,
	); err != nil {
		return ErrPersistDummyUser
	}

	return nil
}

func (r *Repository) Create(ctx context.Context, user authmodel.User) (authmodel.User, error) {
	const query = `
		INSERT INTO users (email, role, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, email, role, password_hash, created_at
	`

	var created authmodel.User
	if err := r.db.QueryRow(
		ctx,
		query,
		user.Email,
		user.Role,
		user.PasswordHash,
	).Scan(
		&created.ID,
		&created.Email,
		&created.Role,
		&created.PasswordHash,
		&created.CreatedAt,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return authmodel.User{}, ErrUserAlreadyExists
		}

		return authmodel.User{}, ErrCreateUser
	}

	return created, nil
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (authmodel.User, error) {
	const query = `
		SELECT id, email, role, COALESCE(password_hash, ''), created_at
		FROM users
		WHERE email = $1
	`

	var user authmodel.User
	if err := r.db.QueryRow(
		ctx,
		query,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Role,
		&user.PasswordHash,
		&user.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return authmodel.User{}, ErrUserNotFound
		}

		return authmodel.User{}, ErrFindUser
	}

	return user, nil
}
