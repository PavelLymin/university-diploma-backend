package domain

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/PavelLymin/university-diploma-backend/pkg/nullable"
	"github.com/PavelLymin/university-diploma-backend/pkg/phone"
	"github.com/google/uuid"
)

var (
	ErrUserRequired           = errors.New("user is required")
	ErrEmptyUserID            = errors.New("user ID is required")
	ErrInvalidUserPhoneNumber = errors.New("invalid user phone number")
	ErrInvalidUserFullName    = errors.New("invalid user full name")
	ErrInvalidUserPhotoURL    = errors.New("invalid user photo URL")
	ErrInvalidUserStatus      = errors.New("invalid user status")
	ErrInvalidUserRole        = errors.New("invalid user role")
	ErrInvalidUserTimestamps  = errors.New("invalid user timestamps")
	ErrUserNotFound           = errors.New("user not found")
	ErrUserAlreadyExists      = errors.New("user already exists")
	ErrUserBlocked            = errors.New("user is blocked")
	ErrEmptyUserPatch         = errors.New("at least one field must be provided")
	ErrUserFullNameRequired   = errors.New("full name cannot be null")
	ErrInvalidUserID          = errors.New("invalid user ID")
)

type UserStatus string

const (
	UserStatusActive  UserStatus = "active"
	UserStatusBlocked UserStatus = "blocked"
)

func (s UserStatus) IsValid() bool {
	switch s {
	case UserStatusActive, UserStatusBlocked:
		return true
	default:
		return false
	}
}

type UserRole string

const (
	UserRoleAdmin   UserRole = "admin"
	UserRoleManager UserRole = "manager"
	UserRoleWorker  UserRole = "worker"
)

func (r UserRole) IsValid() bool {
	switch r {
	case UserRoleAdmin, UserRoleManager, UserRoleWorker:
		return true
	default:
		return false
	}
}

type User struct {
	ID          uuid.UUID  `json:"id"`
	PhoneNumber string     `json:"phone_number"`
	FullName    string     `json:"full_name"`
	PhotoURL    *string    `json:"photo_url"`
	Status      UserStatus `json:"status"`
	Role        UserRole   `json:"role"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateUserRequest struct {
	PhoneNumber string  `json:"phone_number"`
	FullName    string  `json:"full_name"`
	PhotoURL    *string `json:"photo_url,omitempty"`
}

type PatchUserRequest struct {
	FullName nullable.Nullable[string] `json:"full_name"`
	PhotoURL nullable.Nullable[string] `json:"photo_url"`
}

func NewUser(
	req CreateUserRequest,
	now time.Time,
) (*User, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if now.IsZero() {
		return nil, ErrInvalidUserTimestamps
	}

	now = now.UTC()

	user := &User{
		ID:          uuid.New(),
		PhoneNumber: req.PhoneNumber,
		FullName:    strings.TrimSpace(req.FullName),
		PhotoURL:    normalizePhotoURL(req.PhotoURL),
		Status:      UserStatusActive,
		Role:        UserRoleWorker,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := user.Validate(); err != nil {
		return nil, err
	}

	return user, nil
}

func (r CreateUserRequest) Validate() error {
	if err := ValidatePhoneNumber(r.PhoneNumber); err != nil {
		return err
	}

	if err := validateFullName(r.FullName); err != nil {
		return err
	}

	if err := validatePhotoURL(normalizePhotoURL(r.PhotoURL)); err != nil {
		return err
	}

	return nil
}

func (r PatchUserRequest) Validate() error {
	if !r.FullName.Set && !r.PhotoURL.Set {
		return ErrEmptyUserPatch
	}

	if r.FullName.Set {
		if r.FullName.Value == nil {
			return ErrUserFullNameRequired
		}

		if err := validateFullName(*r.FullName.Value); err != nil {
			return err
		}
	}

	if r.PhotoURL.Set && r.PhotoURL.Value != nil {
		if err := validatePhotoURL(r.PhotoURL.Value); err != nil {
			return err
		}
	}

	return nil
}

func (u *User) Validate() error {
	if u == nil {
		return ErrUserRequired
	}

	if u.ID == uuid.Nil {
		return ErrEmptyUserID
	}

	if err := ValidatePhoneNumber(u.PhoneNumber); err != nil {
		return err
	}

	if err := validateFullName(u.FullName); err != nil {
		return err
	}

	if err := validatePhotoURL(u.PhotoURL); err != nil {
		return err
	}

	if !u.Status.IsValid() {
		return ErrInvalidUserStatus
	}

	if !u.Role.IsValid() {
		return ErrInvalidUserRole
	}

	if u.CreatedAt.IsZero() ||
		u.UpdatedAt.IsZero() ||
		u.UpdatedAt.Before(u.CreatedAt) {
		return ErrInvalidUserTimestamps
	}

	return nil
}

func ValidatePhoneNumber(phoneNumber string) error {
	if err := phone.ValidatePhone(phoneNumber, "Z"); err != nil {
		return fmt.Errorf(
			"%w: %v",
			ErrInvalidUserPhoneNumber,
			err,
		)
	}

	return nil
}

func validateFullName(name string) error {
	name = strings.TrimSpace(name)

	if name == "" ||
		!utf8.ValidString(name) ||
		utf8.RuneCountInString(name) > 255 {
		return ErrInvalidUserFullName
	}

	for _, char := range name {
		if unicode.IsControl(char) {
			return ErrInvalidUserFullName
		}
	}

	return nil
}

func validatePhotoURL(photoURL *string) error {
	if photoURL == nil {
		return nil
	}

	value := strings.TrimSpace(*photoURL)
	if value == "" {
		return nil
	}

	parsed, err := url.ParseRequestURI(value)
	if err != nil {
		return ErrInvalidUserPhotoURL
	}

	if !parsed.IsAbs() || parsed.Host == "" {
		return ErrInvalidUserPhotoURL
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ErrInvalidUserPhotoURL
	}

	return nil
}

func normalizePhotoURL(photoURL *string) *string {
	if photoURL == nil {
		return nil
	}

	value := strings.TrimSpace(*photoURL)
	if value == "" {
		return nil
	}

	return &value
}
