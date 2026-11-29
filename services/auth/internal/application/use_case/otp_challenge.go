package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/domain"
	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/repository"
	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/security"
	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/sms"
	"github.com/google/uuid"
)

var (
	ErrRepositoryRequired = errors.New("OTP repository is required")
	ErrCryptoRequired     = errors.New("OTP crypto is required")
	ErrDeliveryRequired   = errors.New("OTP delivery adapter is required")
	ErrInvalidConfig      = errors.New("invalid OTP configuration")
)

type UseCase struct {
	otpRepository repository.IOTPRepository // Хранение challenge
	crypto        *security.Crypto          // Генерация OTP и HMAC
	delivery      sms.IOTPDelivery          // Передача OTP пользователю
	clock         Clock                     // Получение времени
	config        Config                    // Настройки ограничений
}

func New(
	otpr repository.IOTPRepository,
	crypt *security.Crypto,
	d sms.IOTPDelivery,
	c Clock,
	cfg Config,
) (*UseCase, error) {
	if otpr == nil {
		return nil, ErrRepositoryRequired
	}
	if crypt == nil {
		return nil, ErrCryptoRequired
	}
	if d == nil {
		return nil, ErrDeliveryRequired
	}
	if c == nil {
		c = systemClock{}
	}
	if cfg.ChallengeTTL <= 0 ||
		cfg.ResendCooldown < 0 ||
		cfg.BlockDuration <= 0 ||
		cfg.IdempotencyTTL <= 0 ||
		cfg.MaxAttempts < 1 {
		return nil, ErrInvalidConfig
	}
	if cfg.ResendCooldown >= cfg.ChallengeTTL {
		return nil, fmt.Errorf(
			"%w: resend cooldown must be shorter than challenge TTL",
			ErrInvalidConfig,
		)
	}
	return &UseCase{
		otpRepository: otpr,
		crypto:        crypt,
		delivery:      d,
		clock:         c,
		config:        cfg,
	}, nil
}

func (uc *UseCase) CreateChallenges(
	ctx context.Context,
	req domain.CreateChallengeRequest,
) (*domain.ChallengeResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	code, err := uc.crypto.GenerateOTP()
	if err != nil {
		return nil, fmt.Errorf("generate OTP: %w", err)
	}
	challenge, err := domain.NewOTPChallenge(
		req.Phone,
		uc.crypto.HashToken(code),
		uc.config.ChallengeTTL,
		uc.config.ResendCooldown,
		uc.clock.Now(),
	)
	if err != nil {
		return nil, err
	}

	fingerprint := fingerprint("create", challenge.Phone, req.PersonalDataConsent)
	stored, created, err := uc.otpRepository.CreateChallenge(
		ctx,
		req.RequestID,
		fingerprint,
		challenge,
		uc.config.ChallengeTTL,
		uc.config.IdempotencyTTL,
	)
	if err != nil {
		return nil, err
	}

	if created {
		if err := uc.delivery.SendOTP(ctx, stored.Phone, code); err != nil {
			cleanupErr := uc.otpRepository.DeletePending(ctx, "create", req.RequestID, stored.ID, stored.Phone)
			if cleanupErr != nil {
				return nil, fmt.Errorf("%w:%w; challenge cleanup failed: %w", domain.ErrOTPDeliveryFailed, err, cleanupErr)
			}
			return nil, fmt.Errorf("%w: %w", domain.ErrOTPDeliveryFailed, err)
		}
	}
	serverTime, err := uc.otpRepository.ServerTime(ctx)
	if err != nil {
		return nil, err
	}
	return responseFromChallenge(stored, serverTime)
}

func (uc *UseCase) ResendChallenge(
	ctx context.Context,
	req domain.ResendChallengeRequest,
) (*domain.ChallengeResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	fingerprint := fingerprint("resend", req.ChallengeID.String())
	if previous, found, err := uc.otpRepository.GetIdempotentChallenge(ctx, "resend", req.RequestID, fingerprint); err != nil {
		return nil, err
	} else if found {
		serverTime, err := uc.otpRepository.ServerTime(ctx)
		if err != nil {
			return nil, err
		}
		return responseFromChallenge(previous, serverTime)
	}

	old, err := uc.otpRepository.GetByID(ctx, req.ChallengeID)
	if err != nil {
		return nil, err
	}
	code, err := uc.crypto.GenerateOTP()
	if err != nil {
		return nil, fmt.Errorf("generate replacement OTP: %w", err)
	}
	challenge, err := domain.NewOTPChallenge(
		old.Phone,
		uc.crypto.HashToken(code),
		uc.config.ChallengeTTL,
		uc.config.ResendCooldown,
		uc.clock.Now(),
	)
	if err != nil {
		return nil, err
	}
	stored, created, err := uc.otpRepository.ResendChallenge(
		ctx,
		req.RequestID,
		old.ID,
		fingerprint,
		challenge,
		uc.config.ChallengeTTL,
		uc.config.IdempotencyTTL,
	)
	if err != nil {
		return nil, err
	}

	if created {
		if err := uc.delivery.SendOTP(ctx, stored.Phone, code); err != nil {
			cleanupErr := uc.otpRepository.DeletePending(ctx, "resend", req.RequestID, stored.ID, stored.Phone)
			if cleanupErr != nil {
				return nil, fmt.Errorf("OTP delivery failed (%v); replacement challenge cleanup failed: %w", err, cleanupErr)
			}
			return nil, fmt.Errorf("%w: %v", domain.ErrOTPDeliveryFailed, err)
		}
	}
	serverTime, err := uc.otpRepository.ServerTime(ctx)
	if err != nil {
		return nil, err
	}
	return responseFromChallenge(stored, serverTime)
}

func (uc *UseCase) VerifyAndConsume(
	ctx context.Context,
	challengeID uuid.UUID,
	req domain.VerifyRequest,
) (string, error) {
	if challengeID == uuid.Nil {
		return "", domain.ErrEmptyChallengeID
	}
	if err := req.Validate(); err != nil {
		return "", err
	}

	challenge, err := uc.otpRepository.VerifyAndConsume(
		ctx,
		challengeID,
		uc.crypto.HashToken(req.Code),
		uc.config.MaxAttempts,
		uc.config.BlockDuration,
	)
	if err != nil {
		return "", err
	}
	return challenge.Phone, nil
}

func responseFromChallenge(
	challenge *domain.OTPChallenge,
	serverTime time.Time,
) (*domain.ChallengeResponse, error) {
	return domain.NewChallengeResponse(
		challenge.ID,
		challenge.CreatedAt,
		challenge.ExpiresAt,
		challenge.ResendAvailableAt,
		serverTime,
	)
}

func fingerprint(parts ...any) string {
	var value strings.Builder
	for _, part := range parts {
		value.WriteString(fmt.Sprint(part))
		value.WriteByte(0)
	}
	sum := sha256.Sum256([]byte(value.String()))
	return hex.EncodeToString(sum[:])
}
