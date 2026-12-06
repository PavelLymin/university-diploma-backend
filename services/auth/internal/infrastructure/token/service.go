package token

import (
	"errors"
	"time"

	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/token/jwt"
	"github.com/google/uuid"
)

var (
	ErrSignerRequired  = errors.New("jwt signer is required")
	ErrServiceRequired = errors.New("token service is not configured")
)

type Service struct {
	signer *jwt.Signer
}

func NewService(signer *jwt.Signer) (*Service, error) {
	if signer == nil {
		return nil, ErrSignerRequired
	}

	return &Service{
		signer: signer,
	}, nil
}

func (s *Service) AccessTTL() time.Duration {
	return s.signer.AccessTTL()
}

func (s *Service) IssueAccessToken(
	userID uuid.UUID,
	sessionID uuid.UUID,
	now time.Time,
) (string, error) {
	if s == nil || s.signer == nil {
		return "", ErrServiceRequired
	}

	return s.signer.IssueAccessToken(userID, sessionID, now)
}

func (s *Service) GenerateRefreshToken() (
	raw string,
	hash []byte,
	err error,
) {
	if s == nil {
		return "", nil, ErrServiceRequired
	}

	return generateRefreshToken()
}
