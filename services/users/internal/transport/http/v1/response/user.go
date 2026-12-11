package response

import (
	"time"

	"github.com/PavelLymin/university-diploma-backend/services/users/internal/domain"
	"github.com/google/uuid"
)

type UserStatusDTO string

const (
	UserStatusActive  UserStatusDTO = "active"
	UserStatusBlocked UserStatusDTO = "blocked"
)

type UserRoleDTO string

const (
	UserRoleAdmin   UserRoleDTO = "admin"
	UserRoleManager UserRoleDTO = "manager"
	UserRoleWorker  UserRoleDTO = "worker"
)

type UserDTO struct {
	ID          uuid.UUID     `json:"id"`
	PhoneNumber string        `json:"phone_number"`
	FullName    string        `json:"full_name"`
	PhotoURL    *string       `json:"photo_url"`
	Status      UserStatusDTO `json:"status"`
	Role        UserRoleDTO   `json:"role"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

func NewUserDTO(user *domain.User) UserDTO {
	return UserDTO{
		ID:          user.ID,
		PhoneNumber: user.PhoneNumber,
		FullName:    user.FullName,
		PhotoURL:    user.PhotoURL,
		Status:      UserStatusDTO(user.Status),
		Role:        UserRoleDTO(user.Role),
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}
