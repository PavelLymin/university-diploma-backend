package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/PavelLymin/university-diploma-backend/services/users/internal/domain"
	"github.com/PavelLymin/university-diploma-backend/services/users/internal/infrastructure/repository"
	"github.com/google/uuid"
)

var (
	ErrUsersRepositoryRequired = errors.New("users repository is required")
	ErrUserIDRequired          = errors.New("user ID is required")
)

type UserUseCase struct {
	userRepository repository.UsersRepository
	clock          Clock
}

func NewUserUseCase(
	ur repository.UsersRepository,
	c Clock,
) (*UserUseCase, error) {
	if ur == nil {
		return nil, ErrUsersRepositoryRequired
	}

	if c == nil {
		c = systemClock{}
	}

	return &UserUseCase{
		userRepository: ur,
		clock:          c,
	}, nil
}

func (uc *UserUseCase) CreateUser(
	ctx context.Context,
	req domain.CreateUserRequest,
) (*domain.User, error) {
	user, err := domain.NewUser(req, uc.clock.Now())
	if err != nil {
		return nil, fmt.Errorf("create user entity: %w", err)
	}

	created, err := uc.userRepository.CreateUser(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("persist user: %w", err)
	}

	return created, nil
}

func (uc *UserUseCase) GetUserByID(
	ctx context.Context,
	userID uuid.UUID,
) (*domain.User, error) {
	if userID == uuid.Nil {
		return nil, ErrUserIDRequired
	}

	user, err := uc.userRepository.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user by ID: %w", err)
	}

	return user, nil
}

func (uc *UserUseCase) GetUserByPhoneNumber(
	ctx context.Context,
	phoneNumber string,
) (*domain.User, error) {
	phoneNumber = strings.TrimSpace(phoneNumber)

	if err := domain.ValidatePhoneNumber(phoneNumber); err != nil {
		return nil, err
	}

	user, err := uc.userRepository.GetUserByPhoneNumber(
		ctx,
		phoneNumber,
	)
	if err != nil {
		return nil, fmt.Errorf("get user by phone number: %w", err)
	}

	return user, nil
}

func (uc *UserUseCase) PatchUser(
	ctx context.Context,
	userID uuid.UUID,
	req domain.PatchUserRequest,
) (*domain.User, error) {
	if userID == uuid.Nil {
		return nil, ErrUserIDRequired
	}

	if err := req.Validate(); err != nil {
		return nil, err
	}

	user, err := uc.userRepository.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	if req.FullName.Set {
		user.FullName = strings.TrimSpace(*req.FullName.Value)
	}

	if req.PhotoURL.Set {
		if req.PhotoURL.Value == nil {
			user.PhotoURL = nil
		} else {
			photoURL := strings.TrimSpace(*req.PhotoURL.Value)
			user.PhotoURL = &photoURL
		}
	}

	if err := user.Validate(); err != nil {
		return nil, fmt.Errorf("validate updated user: %w", err)
	}

	updated, err := uc.userRepository.UpdateUser(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("update user profile: %w", err)
	}

	return updated, nil
}
