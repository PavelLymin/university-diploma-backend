package authn

import (
	"github.com/google/uuid"
)

type AccessClaims struct {
	UserID    uuid.UUID `json:"user_id"`
	SessionID uuid.UUID `json:"sid"`
}
