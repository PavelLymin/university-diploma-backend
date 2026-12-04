package domain

import (
	"crypto/sha256"
	"time"

	"github.com/google/uuid"
)

type RefreshToken struct {
	ID           uuid.UUID  `json:"id"`
	SessionID    uuid.UUID  `json:"sessionId"`
	TokenHash    []byte     `json:"-"`
	CreatedAt    time.Time  `json:"createdAt"`
	ExpiresAt    time.Time  `json:"expiresAt"`
	RevokedAt    *time.Time `json:"revokedAt,omitempty"`
	ConsumedAt   *time.Time `json:"consumedAt,omitempty"`
	ReplacedByID *uuid.UUID `json:"replacedById,omitempty"`
}

func NewRefreshToken(
	sessionID uuid.UUID,
	tokenHash []byte,
	ttl time.Duration,
	now time.Time,
) (*RefreshToken, error) {
	if ttl <= 0 {
		return nil, ErrInvalidRefreshTokenTTL
	}

	now = now.UTC()
	token := &RefreshToken{
		ID:        uuid.New(),
		SessionID: sessionID,
		TokenHash: append([]byte(nil), tokenHash...),
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
	}

	if err := token.Validate(); err != nil {
		return nil, err
	}
	return token, nil
}

func (t *RefreshToken) Validate() error {
	if t == nil {
		return ErrRefreshTokenRequired
	}
	if t.ID == uuid.Nil {
		return ErrEmptyRefreshTokenID
	}
	if t.SessionID == uuid.Nil {
		return ErrEmptySessionID
	}
	if t.CreatedAt.IsZero() || !t.ExpiresAt.After(t.CreatedAt) {
		return ErrInvalidRefreshTokenTimestamps
	}
	if len(t.TokenHash) != sha256.Size {
		return ErrInvalidTokenHash
	}
	if t.ConsumedAt != nil && t.RevokedAt != nil {
		return ErrInvalidRefreshTokenState
	}
	if (t.ConsumedAt != nil) != (t.ReplacedByID != nil) {
		return ErrInvalidRefreshTokenState
	}

	createdAt := t.CreatedAt.UTC()
	expiresAt := t.ExpiresAt.UTC()
	if t.ConsumedAt != nil {
		consumedAt := t.ConsumedAt.UTC()

		if consumedAt.IsZero() ||
			consumedAt.Before(createdAt) ||
			!consumedAt.Before(expiresAt) {
			return ErrInvalidRefreshTokenTimestamps
		}
	}

	if t.RevokedAt != nil {
		revokedAt := t.RevokedAt.UTC()
		if revokedAt.IsZero() || revokedAt.Before(createdAt) {
			return ErrInvalidRefreshTokenTimestamps
		}
	}

	if t.ReplacedByID != nil {
		replacementID := *t.ReplacedByID
		if replacementID == uuid.Nil || replacementID == t.ID {
			return ErrInvalidReplacementTokenID
		}
	}
	return nil
}

func (t *RefreshToken) IsExpired(now time.Time) bool {
	return t == nil || !now.UTC().Before(t.ExpiresAt)
}

func (t *RefreshToken) IsConsumed() bool {
	return t != nil && t.ConsumedAt != nil
}

func (t *RefreshToken) IsRevoked() bool {
	return t == nil || t.RevokedAt != nil
}

func (t *RefreshToken) CanUse(now time.Time) error {
	if t == nil {
		return ErrRefreshTokenRequired
	}
	if err := t.Validate(); err != nil {
		return err
	}
	if t.IsConsumed() {
		return ErrRefreshTokenAlreadyConsumed
	}
	if t.IsRevoked() {
		return ErrRefreshTokenAlreadyRevoked
	}

	now = now.UTC()
	if now.Before(t.CreatedAt) {
		return ErrRefreshTokenNotYetValid
	}
	if t.IsExpired(now) {
		return ErrRefreshTokenExpired
	}
	return nil
}

func (t *RefreshToken) Consume(
	now time.Time,
	replacedByID uuid.UUID,
) error {
	if err := t.CanUse(now); err != nil {
		return err
	}
	if replacedByID == uuid.Nil || replacedByID == t.ID {
		return ErrInvalidReplacementTokenID
	}

	now = now.UTC()
	t.ConsumedAt = &now
	replacementID := replacedByID
	t.ReplacedByID = &replacementID
	return t.Validate()
}

func (t *RefreshToken) Revoke(now time.Time) error {
	if t == nil {
		return ErrRefreshTokenRequired
	}
	if err := t.Validate(); err != nil {
		return err
	}
	if t.IsRevoked() {
		return ErrRefreshTokenAlreadyRevoked
	}
	if t.IsConsumed() {
		return ErrRefreshTokenAlreadyConsumed
	}

	now = now.UTC()
	if now.Before(t.CreatedAt) {
		return ErrRefreshTokenNotYetValid
	}
	t.RevokedAt = &now
	return t.Validate()
}
