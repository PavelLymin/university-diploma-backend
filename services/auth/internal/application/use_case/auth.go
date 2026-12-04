package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/domain"
	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/repository"
	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/security"
	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/token"
	"github.com/google/uuid"
)

var (
	ErrSessionRepositoryRequired = errors.New("session repository is required")
	ErrTokenServiceRequired      = errors.New("token service is required")
	ErrInvalidAuthConfig         = errors.New("invalid auth configuration")
)

type AuthUseCase struct {
	otpUseCase        OTPUseCase
	sessionRepository repository.ISessionRepository
	service           token.IService
	clock             Clock
	config            AuthConfig
}

func NewAuthUseCase(
	otpuc OTPUseCase,
	sr repository.ISessionRepository,
	ts token.IService,
	c Clock,
	cfg AuthConfig,
) (*AuthUseCase, error) {
	if sr == nil {
		return nil, ErrSessionRepositoryRequired
	}
	if ts == nil {
		return nil, ErrTokenServiceRequired
	}
	if c == nil {
		c = systemClock{}
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidAuthConfig, err)
	}

	return &AuthUseCase{
		otpUseCase:        otpuc,
		sessionRepository: sr,
		service:           ts,
		clock:             c,
		config:            cfg,
	}, nil
}

func (uc *AuthUseCase) Authenticate(
	ctx context.Context,
	challengeID uuid.UUID,
	req domain.VerifyRequest,
) (*domain.SessionResponse, error) {
	phone, err := uc.otpUseCase.VerifyAndConsume(ctx, challengeID, req)
	if err != nil {
		return nil, fmt.Errorf("verify OTP: %w", err)
	}

	// TODO: Получить или создать пользователя по phone через Users Service.
	// Временная заглушка исключительно для разработки.
	_ = phone
	userID := uuid.New()

	now := uc.clock.Now().UTC()

	session, err := domain.NewSession(userID, uc.config.SessionTTL, now)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	refreshTTL := uc.config.RefreshTokenTTL

	rawRefreshToken, refreshTokenHash, err := uc.service.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	refreshToken, err := domain.NewRefreshToken(
		session.ID,
		refreshTokenHash,
		refreshTTL,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("create refresh token: %w", err)
	}

	accessToken, err := uc.service.IssueAccessToken(
		userID,
		session.ID,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}

	response, err := domain.NewSessionResponse(
		domain.SessionStatusAuthenticated,
		accessToken,
		rawRefreshToken,
		domain.TokenTypeBearer,
		uc.service.AccessTTL(),
		refreshToken.ExpiresAt.Sub(now),
	)
	if err != nil {
		return nil, fmt.Errorf("create session response: %w", err)
	}

	if err := uc.sessionRepository.CreateSession(ctx, session, refreshToken); err != nil {
		return nil, fmt.Errorf("persist authentication session: %w", err)
	}

	return response, nil
}

func (uc *AuthUseCase) Refresh(
	ctx context.Context,
	req domain.RefreshRequest,
) (*domain.SessionResponse, error) {
	now := uc.clock.Now().UTC()

	hash := security.HashRefreshToken(req.RefreshToken)

	currentToken, session, err := uc.sessionRepository.GetRefreshTokenWithSession(ctx, hash)
	if err != nil {
		return nil, fmt.Errorf("get refresh token: %w", err)
	}

	if err := currentToken.CanUse(now); err != nil {
		return nil, err
	}
	if err := session.Validate(); err != nil {
		return nil, err
	}
	if session.IsExpired(now) {
		return nil, domain.ErrSessionExpired
	}
	if session.IsRevoked() {
		return nil, domain.ErrSessionAlreadyRevoked
	}
	if currentToken.SessionID != session.ID {
		return nil, domain.ErrRefreshTokenSessionMismatch
	}

	refreshTTL := min(
		uc.config.RefreshTokenTTL,
		session.ExpiresAt.Sub(now),
	)

	rawNewRefreshToken, newHash, err := uc.service.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	replacement, err := domain.NewRefreshToken(
		session.ID,
		newHash,
		refreshTTL,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("create refresh token: %w", err)
	}

	accessToken, err := uc.service.IssueAccessToken(
		session.UserID,
		session.ID,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}

	response, err := domain.NewSessionResponse(
		domain.SessionStatusAuthenticated,
		accessToken,
		rawNewRefreshToken,
		domain.TokenTypeBearer,
		uc.service.AccessTTL(),
		replacement.ExpiresAt.Sub(now),
	)
	if err != nil {
		return nil, fmt.Errorf("create session response: %w", err)
	}

	if err := uc.sessionRepository.RotateRefreshToken(
		ctx,
		currentToken.ID,
		replacement,
		now,
	); err != nil {
		return nil, fmt.Errorf("rotate refresh token: %w", err)
	}
	return response, nil
}

func (uc *AuthUseCase) Logout(
	ctx context.Context,
	sessionID uuid.UUID,
) error {

	if sessionID == uuid.Nil {
		return domain.ErrEmptySessionID
	}

	now := uc.clock.Now().UTC()

	if err := uc.sessionRepository.RevokeSession(ctx, sessionID, now); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}
