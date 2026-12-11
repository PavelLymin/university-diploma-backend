package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/PavelLymin/university-diploma-backend/services/users/internal/domain"
	"github.com/PavelLymin/university-diploma-backend/services/users/internal/infrastructure/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrPoolRequired = errors.New("postgres pool is required")
	ErrUserRequired = errors.New("user is required")
)

type usersRepository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) (*usersRepository, error) {
	if pool == nil {
		return nil, ErrPoolRequired
	}

	return &usersRepository{
		pool: pool,
	}, nil
}

var _ repository.UsersRepository = (*usersRepository)(nil)

const userColumns = `
	id,
	phone_number,
	full_name,
	photo_url,
	status,
	role,
	created_at,
	updated_at
`

func (r *usersRepository) CreateUser(
	ctx context.Context,
	user *domain.User,
) (*domain.User, error) {
	if user == nil {
		return nil, ErrUserRequired
	}

	if err := user.Validate(); err != nil {
		return nil, fmt.Errorf("validate user: %w", err)
	}

	query := `
		INSERT INTO users (
			id,
			phone_number,
			full_name,
			photo_url,
			status,
			role,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING ` + userColumns

	row := r.pool.QueryRow(
		ctx,
		query,
		user.ID,
		user.PhoneNumber,
		user.FullName,
		user.PhotoURL,
		user.Status,
		user.Role,
		user.CreatedAt,
		user.UpdatedAt,
	)

	var createdUser domain.User
	if err := scanUser(row, &createdUser); err != nil {
		return nil, err
	}

	return &createdUser, nil
}

func (r *usersRepository) GetUserByID(
	ctx context.Context,
	id uuid.UUID,
) (*domain.User, error) {
	if id == uuid.Nil {
		return nil, domain.ErrEmptyUserID
	}

	query := `
		SELECT ` + userColumns + `
		FROM users
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)

	var user domain.User
	if err := scanUser(row, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *usersRepository) GetUserByPhoneNumber(
	ctx context.Context,
	phoneNumber string,
) (*domain.User, error) {
	if phoneNumber == "" {
		return nil, domain.ErrInvalidUserPhoneNumber
	}

	query := `
		SELECT ` + userColumns + `
		FROM users
		WHERE phone_number = $1
	`

	row := r.pool.QueryRow(ctx, query, phoneNumber)

	var user domain.User
	if err := scanUser(row, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *usersRepository) UpdateUser(
	ctx context.Context,
	user *domain.User,
) (*domain.User, error) {
	if user == nil {
		return nil, ErrUserRequired
	}

	if err := user.Validate(); err != nil {
		return nil, fmt.Errorf("validate user: %w", err)
	}

	query := `
		UPDATE users
		SET
			full_name = $1,
			photo_url = $2
		WHERE id = $3
		RETURNING ` + userColumns

	row := r.pool.QueryRow(
		ctx,
		query,
		user.FullName,
		user.PhotoURL,
		user.ID,
	)

	var updatedUser domain.User
	if err := scanUser(row, &updatedUser); err != nil {
		return nil, err
	}

	return &updatedUser, nil
}

func scanUser(
	row pgx.Row,
	user *domain.User,
) error {
	var photoURL pgtype.Text

	if err := row.Scan(
		&user.ID,
		&user.PhoneNumber,
		&user.FullName,
		&photoURL,
		&user.Status,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return mapPostgresError("scan user", err)
	}

	if photoURL.Valid {
		value := photoURL.String
		user.PhotoURL = &value
	}

	return nil
}

func mapPostgresError(operation string, err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", operation, domain.ErrUserNotFound)
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return fmt.Errorf(
				"%s: %w",
				operation,
				domain.ErrUserAlreadyExists,
			)
		}
	}

	return fmt.Errorf("%s: %w", operation, err)
}
