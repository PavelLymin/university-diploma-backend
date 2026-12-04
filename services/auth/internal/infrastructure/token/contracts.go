package token

import (
	"time"

	"github.com/google/uuid"
)

type IService interface {
	AccessTTL() time.Duration

	IssueAccessToken(
		userID uuid.UUID,
		sessionID uuid.UUID,
		now time.Time,
	) (string, error)

	GenerateRefreshToken() (
		raw string,
		hash []byte,
		err error,
	)
}
