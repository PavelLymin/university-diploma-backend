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

type TokenService struct {
	signer *jwt.Signer
}

func NewTokenService(signer *jwt.Signer) (*TokenService, error) {
	if signer == nil {
		return nil, ErrSignerRequired
	}

	return &TokenService{
		signer: signer,
	}, nil
}

func (s *TokenService) IssueAccessToken(
	userID uuid.UUID,
	sessionID uuid.UUID,
	now time.Time,
) (string, error) {
	if s == nil || s.signer == nil {
		return "", ErrServiceRequired
	}

	return s.signer.IssueAccessToken(userID, sessionID, now)
}

func (s *TokenService) GenerateRefreshToken() (
	raw string,
	hash []byte,
	err error,
) {
	if s == nil {
		return "", nil, ErrServiceRequired
	}

	return generateRefreshToken()
}
