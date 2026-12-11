package repository

import (
	"context"

	"github.com/PavelLymin/university-diploma-backend/services/users/internal/domain"
	"github.com/google/uuid"
)

type UsersRepository interface {
	CreateUser(
		ctx context.Context,
		user *domain.User,
	) (*domain.User, error)

	GetUserByID(
		ctx context.Context,
		id uuid.UUID,
	) (*domain.User, error)

	GetUserByPhoneNumber(
		ctx context.Context,
		phoneNumber string,
	) (*domain.User, error)

	UpdateUser(
		ctx context.Context,
		user *domain.User,
	) (*domain.User, error)
}
