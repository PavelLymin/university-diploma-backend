package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"userId"`
	CreatedAt  time.Time  `json:"createdAt"`
	ExpiresAt  time.Time  `json:"expiresAt"`
	RevokedAt  *time.Time `json:"revokedAt,omitempty"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

func NewSession(
	userID uuid.UUID,
	ttl time.Duration,
	now time.Time,
) (*Session, error) {
	if ttl <= 0 {
		return nil, errors.New("session TTL must be positive")
	}
	now = now.UTC()
	session := &Session{
		ID:        uuid.New(),
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
	}
	if err := session.Validate(); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *Session) Validate() error {
	if s == nil || s.ID == uuid.Nil {
		return ErrEmptySessionID
	}
	if s.UserID == uuid.Nil {
		return ErrEmptyUserID
	}
	if s.CreatedAt.IsZero() || !s.ExpiresAt.After(s.CreatedAt) {
		return ErrInvalidSessionTTL
	}
	return nil
}

func (s *Session) IsExpired(now time.Time) bool {
	return s == nil || !now.UTC().Before(s.ExpiresAt)
}

func (s *Session) IsRevoked() bool {
	return s == nil || s.RevokedAt != nil
}

// Отмечает сессию как отозванную
func (s *Session) Revoke(now time.Time) error {
	if s == nil {
		return ErrSessionRequired
	}
	if s.RevokedAt != nil {
		return ErrSessionAlreadyRevoked
	}
	now = now.UTC()

	if now.Before(s.CreatedAt) {
		return ErrInvalidSessionRevocationTime
	}

	s.RevokedAt = &now
	return nil
}

// Проверяет, что сессия:
// - не отозвана;
// - не истекла
func (s *Session) Use(now time.Time) error {
	if s == nil {
		return ErrSessionRequired
	}
	if s.RevokedAt != nil {
		return ErrSessionAlreadyRevoked
	}
	if s.IsExpired(now) {
		return ErrSessionExpired
	}
	now = now.UTC()
	s.LastUsedAt = &now
	return nil
}
