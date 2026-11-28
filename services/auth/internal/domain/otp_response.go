package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ChallengeResponse struct {
	ChallengeID       uuid.UUID `json:"challengeId"`
	SentAt            time.Time `json:"sentAt"`
	ExpiresAt         time.Time `json:"expiresAt"`
	ResendAvailableAt time.Time `json:"resendAvailableAt"`
	ServerTime        time.Time `json:"serverTime"`
}

func NewChallengeResponse(
	challengeID uuid.UUID,
	sentAt time.Time,
	expiresAt time.Time,
	resendAvailableAt time.Time,
	serverTime time.Time,
) (*ChallengeResponse, error) {
	response := &ChallengeResponse{
		ChallengeID:       challengeID,
		SentAt:            sentAt.UTC(),
		ExpiresAt:         expiresAt.UTC(),
		ResendAvailableAt: resendAvailableAt.UTC(),
		ServerTime:        serverTime.UTC(),
	}

	if err := response.Validate(); err != nil {
		return nil, err
	}

	return response, nil
}

func (r ChallengeResponse) Validate() error {
	switch {
	case r.ChallengeID == uuid.Nil:
		return fmt.Errorf(
			"%w: challenge ID is empty",
			ErrInvalidChallengeResponse,
		)

	case r.SentAt.IsZero():
		return fmt.Errorf(
			"%w: sent at is zero",
			ErrInvalidChallengeResponse,
		)

	case r.ExpiresAt.IsZero():
		return fmt.Errorf(
			"%w: expires at is zero",
			ErrInvalidChallengeResponse,
		)

	case r.ResendAvailableAt.IsZero():
		return fmt.Errorf(
			"%w: resend available at is zero",
			ErrInvalidChallengeResponse,
		)

	case r.ServerTime.IsZero():
		return fmt.Errorf(
			"%w: server time is zero",
			ErrInvalidChallengeResponse,
		)

	case !r.ExpiresAt.After(r.SentAt):
		return fmt.Errorf(
			"%w: expiration must be after sent time",
			ErrInvalidChallengeResponse,
		)

	case r.ResendAvailableAt.Before(r.SentAt):
		return fmt.Errorf(
			"%w: resend available time cannot be before sent time",
			ErrInvalidChallengeResponse,
		)

	case !r.ResendAvailableAt.Before(r.ExpiresAt):
		return fmt.Errorf(
			"%w: resend available time must be before expiration",
			ErrInvalidChallengeResponse,
		)
	}

	return nil
}
